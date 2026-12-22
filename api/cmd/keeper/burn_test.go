package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MeteoraAg/dbc-go/common"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

type fake struct {
	key      solana.PrivateKey
	out      uint64
	burn     uint64
	err      error
	flaky    int // Inspect failures before it succeeds.
	migrated uint8
	claims   int
	sent     []solana.Signature
	sendErr  error
	status   *rpc.SignatureStatusesResult
	height   uint64
}

func (f *fake) Inspect(context.Context, launch.Market) (launch.Snapshot, error) {
	if f.flaky > 0 {
		f.flaky--
		return launch.Snapshot{}, errors.New("rate limited")
	}
	p := common.Pool{}
	p.PartnerQuoteFee, p.IsMigrated = f.out, f.migrated
	return launch.Snapshot{Pool: &p}, nil
}

func (f *fake) PrepareClaim(_ context.Context, c launch.Claim) (launch.Prepared, error) {
	f.claims++
	if f.err != nil {
		return launch.Prepared{}, f.err
	}
	me := f.key.PublicKey()
	tx, err := solana.NewTransaction([]solana.Instruction{system.NewTransferInstruction(1, me, me).Build()}, solana.Hash{1}, solana.TransactionPayer(me))
	if err != nil {
		return launch.Prepared{}, err
	}
	data, err := tx.ToBase64()
	return launch.Prepared{Quote: launch.Preview{Wallet: c.Wallet, QuoteMint: bonk, Out: f.out, Burn: f.burn, Fee: 5000}, Transaction: data, Height: 100}, err
}

func (f *fake) GetBlockHeight(context.Context, rpc.CommitmentType) (uint64, error) {
	return f.height, nil
}

func (f *fake) GetSignatureStatuses(context.Context, bool, ...solana.Signature) (*rpc.GetSignatureStatusesResult, error) {
	return &rpc.GetSignatureStatusesResult{Value: []*rpc.SignatureStatusesResult{f.status}}, nil
}

func (f *fake) SendTransactionWithOpts(_ context.Context, tx *solana.Transaction, _ rpc.TransactionOpts) (solana.Signature, error) {
	f.sent = append(f.sent, tx.Signatures[0])
	return tx.Signatures[0], f.sendErr
}

var bonk = solana.MustPublicKeyFromBase58("3ra1Bph8S7N4y6mwk6UnfEKuJs6jm5WHZjgjnD7tepdw")

func burnCase(t *testing.T) (*fake, *burner, launch.Market) {
	f := &fake{key: solana.NewWallet().PrivateKey, out: 5_000_001, burn: 2_500_000, height: 50, status: &rpc.SignatureStatusesResult{ConfirmationStatus: rpc.ConfirmationStatusFinalized}}
	b := &burner{claims: f, chain: f, signer: localKey(f.key), treasury: f.key.PublicKey(), min: 1, budget: 100_000, dir: t.TempDir(), now: time.Now, poll: time.Millisecond}
	return f, b, launch.Market{Mint: solana.NewWallet().PublicKey(), QuoteMint: bonk}
}

func pending(t *testing.T, b *burner) int {
	files, err := os.ReadDir(b.dir)
	if err != nil {
		t.Fatal(err)
	}
	return len(files)
}

func TestBurnClaims(t *testing.T) {
	f, b, m := burnCase(t)
	if err := b.pass(t.Context(), []launch.Market{m}); err != nil || len(f.sent) != 1 || pending(t, b) != 0 {
		t.Fatal(err, len(f.sent), pending(t, b))
	}
	unlisted := m
	unlisted.QuoteMint = solana.NewWallet().PublicKey()
	if err := b.pass(t.Context(), []launch.Market{unlisted}); err != nil || f.claims != 1 {
		t.Fatal("claimed an unlisted parent")
	}
}

func TestBurnRetriesRead(t *testing.T) {
	f, b, m := burnCase(t)
	f.flaky = 1
	if err := b.pass(t.Context(), []launch.Market{m}); err != nil || len(f.sent) != 1 {
		t.Fatal("one failed read stopped the claim", err)
	}
	f.flaky = 2
	if b.pass(t.Context(), []launch.Market{m}) == nil {
		t.Fatal("hid an unavailable market")
	}
}

func TestBurnRefusals(t *testing.T) {
	for name, change := range map[string]func(*fake, *burner){
		"below minimum":  func(_ *fake, b *burner) { b.min = 6 },
		"no burn":        func(f *fake, _ *burner) { f.burn = 0 },
		"wrong burn":     func(f *fake, _ *burner) { f.burn-- },
		"other wallet":   func(_ *fake, b *burner) { b.treasury = solana.NewWallet().PublicKey() },
		"over budget":    func(_ *fake, b *burner) { b.budget = 4999 },
		"dry run":        func(_ *fake, b *burner) { b.signer = nil },
		"wrong key":      func(_ *fake, b *burner) { b.signer = localKey(solana.NewWallet().PrivateKey) },
		"nothing to pay": func(f *fake, _ *burner) { f.err = launch.ErrNoFees },
	} {
		f, b, m := burnCase(t)
		change(f, b)
		_ = b.pass(t.Context(), []launch.Market{m})
		if len(f.sent) != 0 || pending(t, b) != 0 {
			t.Error(name, "sent a claim")
		}
	}
}

// An unclear send must not be repeated until its signature cannot land.
func TestBurnRetry(t *testing.T) {
	f, b, m := burnCase(t)
	f.sendErr, f.status = errors.New("timeout"), nil
	if b.pass(t.Context(), []launch.Market{m}) == nil || pending(t, b) != 1 {
		t.Fatal("lost an unclear receipt")
	}
	_ = b.pass(t.Context(), []launch.Market{m})
	if len(f.sent) != 1 {
		t.Fatal("repeated a pending claim")
	}
	f.sendErr, f.height, f.status = nil, 101, nil
	if state, err := b.settle(t.Context(), filepath.Join(b.dir, m.Mint.String()+"-dbc")); state != "" || err != nil {
		t.Fatal("expired claim still blocks", state, err)
	}
	f.status = &rpc.SignatureStatusesResult{Err: "failed"}
	if b.pass(t.Context(), []launch.Market{m}) == nil || len(f.sent) != 2 {
		t.Fatal("failure on chain not reported", len(f.sent))
	}
	_ = b.pass(t.Context(), []launch.Market{m})
	if len(f.sent) != 2 {
		t.Fatal("retried a failed claim without a check")
	}
}

func TestBurnDailyLimit(t *testing.T) {
	day := time.Unix(0, 0)
	b := burner{budget: 10, now: func() time.Time { return day }}
	if !b.afford(10) || b.afford(1) {
		t.Fatal("limit")
	}
	day = day.Add(24 * time.Hour)
	if !b.afford(10) {
		t.Fatal("limit did not reset")
	}
}

func TestTreasuryKeyMustMatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(path, []byte(keyJSON(solana.NewWallet().PrivateKey)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTreasury(path); err == nil {
		t.Fatal("accepted a different wallet")
	}
}
