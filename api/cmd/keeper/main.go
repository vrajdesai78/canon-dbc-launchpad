// Command keeper watches Canon Devnet pools. Signing requires an explicit mint allowlist.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

func main() {
	once := flag.Bool("once", false, "scan once")
	execute := flag.String("execute", "", "comma-separated approved child mints (default read-only)")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *once, *execute); err != nil && ctx.Err() == nil {
		slog.Error("keeper stopped")
		os.Exit(1)
	}
}

func run(ctx context.Context, once bool, execute string) error {
	s, err := launch.Open(ctx, os.Getenv("SOLANA_RPC_URL"))
	if err != nil {
		return err
	}
	defer s.Close()
	approved := map[solana.PublicKey]bool{}
	var payer solana.PrivateKey
	if execute != "" {
		for _, str := range strings.Split(execute, ",") {
			mint, e := solana.PublicKeyFromBase58(str)
			if e != nil {
				return e
			}
			approved[mint] = true
		}
		payer, err = solana.PrivateKeyFromSolanaKeygenFile(os.Getenv("CANON_KEEPER_KEYPAIR"))
		if err != nil {
			return err
		}
	}
	for {
		s.Studio, err = launch.OpenStudio("studio.local.json")
		if err != nil {
			return err
		}
		rows, e := s.Markets()
		if e != nil {
			return e
		}
		var failed bool
		for _, m := range rows {
			if m.ParentSymbol() == "" || (execute != "" && !approved[m.Mint]) {
				continue
			}
			op, cancel := context.WithTimeout(ctx, 20*time.Second)
			state, e := scan(op, s, m, payer)
			cancel()
			if e != nil {
				failed = true
			}
			slog.Info("migration", "mint", m.Mint.String(), "state", state)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
		}
		if once {
			if failed {
				return errors.New("scan incomplete")
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(20 * time.Second):
		}
	}
}

func scan(ctx context.Context, s *launch.Service, m launch.Market, payer solana.PrivateKey) (string, error) {
	pool, e := m.Pool()
	if e != nil {
		return "invalid", e
	}
	path := filepath.Join(".keeper", pool.String())
	data, e := os.ReadFile(path)
	if e == nil {
		sig, e := solana.SignatureFromBase58(string(data))
		if e != nil {
			return "invalid receipt", e
		}
		if _, e = s.VerifyLocks(ctx, m, sig); e != nil {
			return "pending or unverified", e
		}
		return "locks verified", nil
	}
	if !os.IsNotExist(e) {
		return "receipt unavailable", e
	}
	v, e := s.Inspect(ctx, m)
	if e != nil {
		return "inspection failed", e
	}
	if v.Pool.IsMigrated != 0 {
		return "already migrated", nil
	}
	if v.Pool.QuoteReserve < v.Config.MigrationQuoteThreshold {
		return "trading", nil
	}
	if payer == nil {
		return "ready", nil
	}
	first, second := solana.NewWallet(), solana.NewWallet()
	ix, e := s.DBC.MigrateToDammV2(ctx, sdk.MigrateToDammV2Params{Pool: pool, Payer: payer.PublicKey(), FirstPositionMint: first.PublicKey(), SecondPositionMint: second.PublicKey()})
	if e != nil {
		return "build failed", e
	}
	block, e := s.RPC.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
	if e != nil {
		return "blockhash unavailable", e
	}
	tx, e := solana.NewTransaction(ix, block.Value.Blockhash, solana.TransactionPayer(payer.PublicKey()))
	if e != nil {
		return "invalid transaction", e
	}
	_, e = tx.Sign(func(k solana.PublicKey) *solana.PrivateKey {
		for _, key := range []solana.PrivateKey{payer, first.PrivateKey, second.PrivateKey} {
			if k == key.PublicKey() {
				return &key
			}
		}
		return nil
	})
	if e != nil {
		return "signing failed", e
	}
	// Persist before submission. An ambiguous RPC result must never trigger another payment.
	if e = os.MkdirAll(".keeper", 0700); e != nil {
		return "storage error", e
	}
	if e = reserve(path, tx.Signatures[0].String()); e != nil {
		return "receipt reserved", e
	}
	_, e = s.RPC.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed})
	if e != nil {
		return "check receipt", e
	}
	return "submitted", nil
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
