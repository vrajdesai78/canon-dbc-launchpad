package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

// signer signs for the treasury. A hosted or MPC wallet can replace the local key.
type signer interface {
	Address() solana.PublicKey
	Sign(context.Context, *solana.Transaction) error
}

type localKey solana.PrivateKey

func (k localKey) Address() solana.PublicKey { return solana.PrivateKey(k).PublicKey() }

func (k localKey) Sign(_ context.Context, tx *solana.Transaction) error {
	key := solana.PrivateKey(k)
	_, err := tx.Sign(func(p solana.PublicKey) *solana.PrivateKey {
		if p == key.PublicKey() {
			return &key
		}
		return nil
	})
	return err
}

type claims interface {
	Inspect(context.Context, launch.Market) (launch.Snapshot, error)
	PrepareClaim(context.Context, launch.Claim) (launch.Prepared, error)
}

type chain interface {
	GetBlockHeight(context.Context, rpc.CommitmentType) (uint64, error)
	GetSignatureStatuses(context.Context, bool, ...solana.Signature) (*rpc.GetSignatureStatusesResult, error)
	SendTransactionWithOpts(context.Context, *solana.Transaction, rpc.TransactionOpts) (solana.Signature, error)
}

// burner claims Canon's fees and burns half in the same transaction. A nil
// signer only reports what it would do.
type burner struct {
	claims claims
	chain  chain
	signer signer
	// treasury is the only wallet a claim may name.
	treasury solana.PublicKey
	min      uint64 // Whole quote tokens a claim must reach.
	budget   uint64 // Lamports per UTC day.
	spent    uint64
	day      int64
	dir      string
	now      func() time.Time
	poll     time.Duration
	gap      time.Duration // Pause between markets, for rate-limited RPCs.
}

// loadTreasury refuses any key other than the treasury fixed in the configs.
func loadTreasury(value string) (signer, error) {
	key, err := loadPayer(value)
	if err != nil {
		return nil, err
	}
	if key.PublicKey() != launch.Treasury() {
		return nil, errors.New("CANON_TREASURY_KEYPAIR is not the treasury wallet")
	}
	return localKey(key), nil
}

func (b *burner) run(ctx context.Context, list func() ([]launch.Market, error), once bool, every time.Duration) error {
	for {
		rows, err := list()
		if err != nil {
			slog.Error("market list unavailable")
		} else {
			err = b.pass(ctx, rows)
		}
		if once || ctx.Err() != nil {
			return errors.Join(err, ctx.Err())
		}
		wait := every
		if err != nil {
			wait = min(every, 10*time.Minute)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

func (b *burner) pass(ctx context.Context, rows []launch.Market) error {
	var failed error
	for _, m := range rows {
		// Unlisted parents could be worthless tokens made to waste SOL.
		if !launch.CurrentParent(m.QuoteMint) {
			continue
		}
		if err := sleep(ctx, b.gap); err != nil {
			return err
		}
		op, cancel := context.WithTimeout(ctx, 40*time.Second)
		v, err := b.claims.Inspect(op, m)
		if err != nil && sleep(op, 5*b.gap) == nil {
			v, err = b.claims.Inspect(op, m)
		}
		cancel()
		if err != nil {
			slog.Warn("burn", "mint", m.Mint.String(), "state", "market unavailable")
			failed = errors.Join(failed, err)
			continue
		}
		sources := []string{}
		if v.Pool.PartnerQuoteFee > 0 {
			sources = append(sources, "dbc")
		}
		if v.Pool.IsMigrated != 0 {
			sources = append(sources, "damm")
		}
		for _, source := range sources {
			op, cancel := context.WithTimeout(ctx, 75*time.Second)
			state, err := b.claim(op, m, source)
			cancel()
			slog.Info("burn", "mint", m.Mint.String(), "source", source, "state", state)
			failed = errors.Join(failed, err)
			if err := sleep(ctx, b.gap); err != nil {
				return err
			}
		}
	}
	return failed
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func (b *burner) claim(ctx context.Context, m launch.Market, source string) (string, error) {
	path := filepath.Join(b.dir, m.Mint.String()+"-"+source)
	if state, err := b.settle(ctx, path); state != "" {
		return state, err
	}
	p, err := b.claims.PrepareClaim(ctx, launch.Claim{Mint: m.Mint, Wallet: b.treasury, Role: "treasury", Source: source})
	if errors.Is(err, launch.ErrNoFees) {
		return "nothing to claim", nil
	}
	if err != nil {
		return "claim could not be built, check the treasury has SOL", err
	}
	q := p.Quote
	scale := uint64(1)
	for range m.QuoteDecimals() {
		scale *= 10
	}
	if q.Out/scale < b.min {
		return "below the minimum claim", nil
	}
	tx, err := solana.TransactionFromBase64(p.Transaction)
	if err != nil {
		return "invalid transaction", err
	}
	if q.Burn == 0 || q.Burn != q.Out/2 || q.QuoteMint != m.QuoteMint || q.Wallet != b.treasury ||
		tx.Message.Header.NumRequiredSignatures != 1 || tx.Message.AccountKeys[0] != b.treasury {
		return "claim does not match policy", errors.New("claim does not match policy")
	}
	amounts := []any{"mint", m.Mint.String(), "source", source, "claimedUnits", q.Out, "burnedUnits", q.Burn, "lamports", q.Fee + q.Rent}
	if b.signer == nil {
		slog.Info("would claim and burn", amounts...)
		return "dry run", nil
	}
	if !b.afford(q.Fee + q.Rent) {
		return "daily SOL limit reached", errors.New("daily SOL limit reached")
	}
	if err = b.signer.Sign(ctx, tx); err != nil || len(tx.Signatures) != 1 || tx.VerifySignatures() != nil {
		return "signing failed", errors.New("signing failed")
	}
	sig := tx.Signatures[0]
	if err = os.MkdirAll(b.dir, 0700); err != nil {
		return "storage error", err
	}
	// Persist before submission, as for migrations.
	if err = reserve(path, fmt.Sprintf("%s %d", sig, p.Height)); err != nil {
		return "receipt reserved", err
	}
	slog.Info("submitting burn", append(amounts, "signature", sig.String())...)
	if _, err = b.chain.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed}); err != nil {
		return "submission unclear, checking next pass", err
	}
	for {
		select {
		case <-ctx.Done():
			return "submitted, checking next pass", nil
		case <-time.After(b.poll):
		}
		state, err := b.settle(ctx, path)
		if state == "" {
			return "claimed and burned", nil
		}
		if err != nil {
			return state, err
		}
	}
}

// settle resolves an earlier claim. An empty state means nothing is pending:
// it succeeded, or its signature can no longer land. Every claim burns half of
// whatever is unclaimed, so a later one never repeats an earlier one.
func (b *burner) settle(ctx context.Context, path string) (string, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "receipt unavailable", err
	}
	sig, last, err := parseReceipt(string(data))
	if err != nil {
		return "invalid receipt, check manually", err
	}
	height, err := b.chain.GetBlockHeight(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return "receipt unavailable", err
	}
	status, err := b.chain.GetSignatureStatuses(ctx, true, sig)
	if err != nil || status == nil || len(status.Value) != 1 {
		return "receipt unavailable", errors.Join(err, errors.New("missing signature status"))
	}
	if retry, state := outcome(status.Value[0], height, last); !retry {
		if status.Value[0] == nil {
			return state, nil
		}
		if status.Value[0].Err != nil {
			return state, errors.New(state)
		}
		if status.Value[0].ConfirmationStatus != rpc.ConfirmationStatusFinalized {
			return state, nil
		}
	}
	if err = os.Remove(path); err != nil {
		return "storage error", err
	}
	return "", nil
}

func (b *burner) afford(cost uint64) bool {
	if day := b.now().UTC().Unix() / 86400; day != b.day {
		b.day, b.spent = day, 0
	}
	if cost > b.budget || b.spent > b.budget-cost {
		return false
	}
	b.spent += cost
	return true
}
