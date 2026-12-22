// Command keeper migrates completed Canon Devnet pools. It is read-only until
// -auto or -execute selects pools and CANON_KEEPER_KEYPAIR supplies a payer.
// With -burn it instead claims Canon's fees and burns half.
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

// keeper holds one run's signing policy. A nil payer never signs.
type keeper struct {
	service  *launch.Service
	payer    solana.PrivateKey
	auto     bool
	approved map[solana.PublicKey]bool
	budget   uint64
	spent    uint64
	dir      string
}

func main() {
	once := flag.Bool("once", false, "scan once")
	auto := flag.Bool("auto", false, "migrate every listed pair that uses the standard 1,000-token target")
	execute := flag.String("execute", "", "comma-separated child mints to migrate whatever their target")
	budget := flag.Uint64("max-spend", 100_000_000, "most lamports this process may spend")
	burn := flag.Bool("burn", false, "claim Canon's fees and burn half, instead of migrating")
	dry := flag.Bool("dry-run", false, "with -burn, report claims without a key")
	least := flag.Uint64("min-claim", 1, "with -burn, smallest claim in whole quote tokens")
	every := flag.Duration("every", 24*time.Hour, "with -burn, time between passes")
	daily := flag.Uint64("burn-spend", 20_000_000, "with -burn, most lamports per day")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *burn {
		err := errors.New("run -burn on its own, so migration never holds the treasury key")
		if !*auto && *execute == "" && *every >= time.Minute {
			err = runBurns(ctx, *once, *dry, *least, *daily, *every)
		}
		if err != nil && ctx.Err() == nil {
			slog.Error("burns stopped, check the flags, treasury key and SOL balance")
			os.Exit(1)
		}
		return
	}
	k := keeper{auto: *auto, budget: *budget, approved: map[solana.PublicKey]bool{}, dir: ".keeper"}
	if err := run(ctx, &k, *once, *execute); err != nil && ctx.Err() == nil {
		slog.Error("keeper stopped")
		os.Exit(1)
	}
}

func runBurns(ctx context.Context, once, dry bool, least, daily uint64, every time.Duration) error {
	b := burner{treasury: launch.Treasury(), min: least, budget: daily, dir: filepath.Join(".keeper", "burns"), now: time.Now, poll: 2 * time.Second, gap: 2 * time.Second}
	if !dry {
		var err error
		if b.signer, err = loadTreasury(os.Getenv("CANON_TREASURY_KEYPAIR")); err != nil {
			slog.Error("treasury key unavailable or wrong")
			return err
		}
	}
	s, err := launch.Open(ctx, os.Getenv("SOLANA_RPC_URL"))
	if err != nil {
		return err
	}
	defer s.Close()
	b.claims, b.chain = s, s.RPC
	slog.Info("burns enabled", "treasury", launch.Treasury().String(), "signing", !dry, "minClaim", least, "dailyLamports", daily)
	list := func() ([]launch.Market, error) { return markets(ctx, s, os.Getenv("CANON_API_URL")) }
	return b.run(ctx, list, once, every)
}

// loadPayer accepts a keypair file path, or the keypair JSON itself for hosts
// that only offer secret variables. Errors never include the value.
func loadPayer(value string) (solana.PrivateKey, error) {
	bad := errors.New("invalid keeper keypair")
	if !strings.HasPrefix(strings.TrimSpace(value), "[") {
		key, err := solana.PrivateKeyFromSolanaKeygenFile(value)
		if err != nil {
			return nil, bad
		}
		return key, nil
	}
	var numbers []uint8
	var wide []uint16
	if json.Unmarshal([]byte(value), &wide) != nil || len(wide) != ed25519.PrivateKeySize {
		return nil, bad
	}
	for _, n := range wide {
		if n > 255 {
			return nil, bad
		}
		numbers = append(numbers, uint8(n))
	}
	if !bytes.Equal(ed25519.NewKeyFromSeed(numbers[:ed25519.SeedSize]), numbers) {
		return nil, bad
	}
	return solana.PrivateKey(numbers), nil
}

func run(ctx context.Context, k *keeper, once bool, execute string) error {
	s, err := launch.Open(ctx, os.Getenv("SOLANA_RPC_URL"))
	if err != nil {
		return err
	}
	defer s.Close()
	k.service = s
	if execute != "" {
		for _, str := range strings.Split(execute, ",") {
			mint, e := solana.PublicKeyFromBase58(str)
			if e != nil {
				return e
			}
			k.approved[mint] = true
		}
	}
	if k.auto || execute != "" {
		if k.payer, err = loadPayer(os.Getenv("CANON_KEEPER_KEYPAIR")); err != nil {
			slog.Error("keeper keypair unavailable")
			return err
		}
		slog.Info("keeper signing enabled", "payer", k.payer.PublicKey().String(), "auto", k.auto, "maxSpendLamports", k.budget)
	}
	live := make(waker, 64)
	if !once {
		go live.follow(ctx, s, os.Getenv("SOLANA_RPC_URL"))
	}
	check := func(mint solana.PublicKey) { k.changed(ctx, mint) }
	for {
		rows, failed := []launch.Market{}, false
		if rows, err = markets(ctx, s, os.Getenv("CANON_API_URL")); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			slog.Error("market list unavailable")
			failed = true
		}
		for mint := range k.approved {
			if slices.ContainsFunc(rows, func(m launch.Market) bool { return m.Mint == mint }) {
				continue
			}
			// A named mint may be an unlisted pair.
			m, e := s.Find(ctx, mint)
			if e != nil {
				slog.Warn("named mint not found", "mint", mint.String())
				failed = true
				continue
			}
			rows = append(rows, m)
		}
		for _, m := range rows {
			if m.ParentSymbol() == "" {
				continue
			}
			op, cancel := context.WithTimeout(ctx, 25*time.Second)
			state, e := k.scan(op, m)
			cancel()
			if e != nil {
				failed = true
			}
			slog.Info("migration", "mint", m.Mint.String(), "state", state)
			if err := live.wait(ctx, scanGap, check); err != nil {
				return err
			}
		}
		if once {
			if failed {
				return errors.New("scan incomplete")
			}
			return nil
		}
		if err := live.wait(ctx, scanEvery, check); err != nil {
			return err
		}
	}
}

// markets reads the public list from a running API, or the local journal when
// no URL is set, plus the pools on shared configs. Every row is verified on chain before the keeper acts on it.
func markets(ctx context.Context, s *launch.Service, base string) ([]launch.Market, error) {
	if base == "" {
		st, err := launch.OpenStudio("studio.local.json")
		if err != nil {
			return nil, err
		}
		s.Studio = st
		if err = s.Refresh(ctx); err != nil {
			slog.Warn("market discovery incomplete")
		}
		return s.Markets()
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(base, "/")+"/v1/projects", nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("market list returned %d", res.StatusCode)
	}
	var body struct{ Projects []launch.Market }
	if err = json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&body); err != nil {
		return nil, err
	}
	return body.Projects, nil
}

func (k *keeper) selected(m launch.Market, target uint64) bool {
	return k.payer != nil && (k.approved[m.Mint] || (k.auto && launch.CurrentParent(m.QuoteMint) && launch.StandardTarget(target)))
}

// afford reserves the cost before sending, so an unclear result still counts.
func (k *keeper) afford(cost uint64) bool {
	if cost > k.budget || k.spent > k.budget-cost {
		return false
	}
	k.spent += cost
	return true
}

func (k *keeper) scan(ctx context.Context, m launch.Market) (string, error) {
	s := k.service
	pool, e := m.Pool()
	if e != nil {
		return "invalid", e
	}
	v, e := s.Inspect(ctx, m)
	if e != nil {
		return "inspection failed", e
	}
	if v.Pool.IsMigrated != 0 {
		sig, e := s.Migration(ctx, m)
		if e != nil {
			return "migrated, waiting for finality", e
		}
		if _, e = s.VerifyLocks(ctx, m, sig); e != nil {
			return "migrated, locks unverified", e
		}
		return "migrated, locks verified", nil
	}
	if v.Pool.QuoteReserve < v.Config.MigrationQuoteThreshold {
		return "trading", nil
	}
	if !k.selected(m, v.Config.MigrationQuoteThreshold) {
		return "ready", nil
	}
	path := filepath.Join(k.dir, pool.String())
	if state, e := k.settle(ctx, path); state != "" {
		return state, e
	}
	first, second := solana.NewWallet(), solana.NewWallet()
	ix, e := s.DBC.MigrateToDammV2(ctx, sdk.MigrateToDammV2Params{Pool: pool, Payer: k.payer.PublicKey(), FirstPositionMint: first.PublicKey(), SecondPositionMint: second.PublicKey()})
	if e != nil {
		return "build failed", e
	}
	block, e := s.RPC.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
	if e != nil {
		return "blockhash unavailable", e
	}
	tx, e := solana.NewTransaction(ix, block.Value.Blockhash, solana.TransactionPayer(k.payer.PublicKey()))
	if e != nil {
		return "invalid transaction", e
	}
	_, e = tx.Sign(func(p solana.PublicKey) *solana.PrivateKey {
		for _, key := range []solana.PrivateKey{k.payer, first.PrivateKey, second.PrivateKey} {
			if p == key.PublicKey() {
				return &key
			}
		}
		return nil
	})
	if e != nil {
		return "signing failed", e
	}
	sim, e := s.RPC.SimulateTransactionWithOpts(ctx, tx, &rpc.SimulateTransactionOpts{SigVerify: true, Commitment: rpc.CommitmentConfirmed})
	if e != nil {
		return "simulation unavailable", e
	}
	r := sim.Value
	if r == nil || r.Err != nil || len(r.PreBalances) == 0 || len(r.PostBalances) == 0 || r.PostBalances[0] > r.PreBalances[0] {
		return "simulation failed", errors.New("simulation failed")
	}
	cost := r.PreBalances[0] - r.PostBalances[0]
	if !k.afford(cost) {
		return "spending limit reached", errors.New("spending limit reached")
	}
	// Persist before submission. An ambiguous RPC result must never trigger another payment.
	if e = os.MkdirAll(k.dir, 0700); e != nil {
		return "storage error", e
	}
	if e = reserve(path, fmt.Sprintf("%s %d", tx.Signatures[0], block.Value.LastValidBlockHeight)); e != nil {
		return "receipt reserved", e
	}
	slog.Info("submitting migration", "mint", m.Mint.String(), "signature", tx.Signatures[0].String(), "lamports", cost)
	_, e = s.RPC.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed})
	if e != nil {
		return "submission unclear, checking receipt", e
	}
	return "submitted", nil
}

// settle resolves an earlier attempt for a pool that has not migrated. It
// returns an empty state only when no attempt can still land.
func (k *keeper) settle(ctx context.Context, path string) (string, error) {
	data, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return "", nil
	}
	if e != nil {
		return "receipt unavailable", e
	}
	sig, height, e := parseReceipt(string(data))
	if e != nil {
		return "invalid receipt, check manually", e
	}
	// Read the height first. A transaction missing after its last valid
	// finalized height can no longer land.
	now, e := k.service.RPC.GetBlockHeight(ctx, rpc.CommitmentFinalized)
	if e != nil {
		return "receipt unavailable", e
	}
	status, e := k.service.RPC.GetSignatureStatuses(ctx, true, sig)
	if e != nil || status == nil || len(status.Value) != 1 {
		return "receipt unavailable", errors.Join(e, errors.New("missing signature status"))
	}
	switch retry, state := outcome(status.Value[0], now, height); {
	case !retry && state == "failed on chain, check manually":
		return state, errors.New(state)
	case !retry:
		return state, nil
	}
	if e = os.Rename(path, path+".expired-"+sig.String()); e != nil {
		return "storage error", e
	}
	return "", nil
}

func outcome(status *rpc.SignatureStatusesResult, now, last uint64) (bool, string) {
	switch {
	case status != nil && status.Err != nil:
		return false, "failed on chain, check manually"
	case status != nil:
		return false, "submitted, waiting for confirmation"
	case now <= last:
		return false, "submitted, waiting for confirmation"
	default:
		return true, ""
	}
}

func parseReceipt(text string) (solana.Signature, uint64, error) {
	var id string
	var height uint64
	if n, e := fmt.Sscanf(text, "%s %d", &id, &height); e != nil || n != 2 || height == 0 {
		return solana.Signature{}, 0, errors.New("invalid receipt")
	}
	sig, e := solana.SignatureFromBase58(id)
	return sig, height, e
}

func reserve(path, sig string) error {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	if _, e = f.WriteString(sig); e != nil {
		return e
	}
	return f.Sync()
}
