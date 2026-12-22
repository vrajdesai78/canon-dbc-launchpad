package launch

import (
	"bytes"
	"context"
	"sync"

	dbc "github.com/MeteoraAg/dbc-go/generated"
	"github.com/MeteoraAg/dbc-go/helpers"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

type migrationCache struct {
	sync.Mutex
	found map[solana.PublicKey]solana.Signature
}

// StandardTarget reports whether a parent-pair threshold is the current preset.
func StandardTarget(units uint64) bool { return units == parentGraduationUnits }

// migrationAccounts returns the DBC MigrationDammV2 accounts, in the SDK's
// generated order, only when the instruction is bound to this market.
func migrationAccounts(tx *solana.Transaction, source, config, dest solana.PublicKey) []solana.PublicKey {
	keys := tx.Message.AccountKeys
	var accounts []solana.PublicKey
	for _, ix := range tx.Message.Instructions {
		if int(ix.ProgramIDIndex) >= len(keys) || keys[ix.ProgramIDIndex] != dbc.ProgramID || !bytes.Equal(ix.Data, dbc.MigrationDammV2Discriminator) {
			continue
		}
		for _, i := range ix.Accounts {
			if int(i) >= len(keys) {
				return nil
			}
			accounts = append(accounts, keys[i])
		}
	}
	if len(accounts) != 26 || accounts[0] != source || accounts[2] != config || accounts[4] != dest || accounts[25].String() != dammConfig {
		return nil
	}
	return accounts
}

// Migration finds the finalized transaction that moved a market to DAMM v2,
// whoever submitted it. A curve stops trading before it migrates, so only
// claims and the migration itself can precede it in this scan.
func (s *Service) Migration(ctx context.Context, m Market) (solana.Signature, error) {
	var none solana.Signature
	source, err := m.Pool()
	if err != nil {
		return none, err
	}
	s.migrations.Lock()
	sig, ok := s.migrations.found[source]
	s.migrations.Unlock()
	if ok {
		return sig, nil
	}
	dest, err := helpers.FindDammV2PoolPDA(solana.MustPublicKeyFromBase58(dammConfig), m.Mint, m.quote())
	if err != nil {
		return none, err
	}
	limit := 100
	rows, err := s.RPC.GetSignaturesForAddressWithOpts(ctx, source, &rpc.GetSignaturesForAddressOpts{Limit: &limit, Commitment: rpc.CommitmentFinalized})
	if err != nil {
		return none, err
	}
	for _, row := range rows {
		if row.Err != nil {
			continue
		}
		receipt, err := s.readReceipt(ctx, row.Signature)
		if err != nil {
			return none, err
		}
		if receipt == nil || receipt.Transaction == nil {
			continue
		}
		tx, err := receipt.Transaction.GetTransaction()
		if err != nil || migrationAccounts(tx, source, m.Config, dest) == nil {
			continue
		}
		s.migrations.Lock()
		if s.migrations.found == nil {
			s.migrations.found = map[solana.PublicKey]solana.Signature{}
		}
		s.migrations.found[source] = row.Signature
		s.migrations.Unlock()
		return row.Signature, nil
	}
	return none, Invalid("Migration is still finalizing. Try again shortly.")
}

// Stage reports where a listed market is: trading, filled or migrated.
func (s *Service) Stage(ctx context.Context, mint solana.PublicKey) (string, error) {
	m, err := s.Find(ctx, mint)
	if err != nil {
		return "", err
	}
	address, err := m.Pool()
	if err != nil {
		return "", err
	}
	pool, err := s.DBC.GetPool(ctx, address)
	if err != nil {
		return "", err
	}
	if pool.IsMigrated != 0 {
		return "migrated", nil
	}
	config, err := s.DBC.GetPoolConfig(ctx, m.Config)
	if err != nil {
		return "", err
	}
	if pool.QuoteReserve >= config.MigrationQuoteThreshold {
		return "filled", nil
	}
	return "trading", nil
}

// Migrator reports the finalized migration and the wallet that paid for it.
func (s *Service) Migrator(ctx context.Context, mint solana.PublicKey) (solana.Signature, solana.PublicKey, error) {
	m, err := s.Find(ctx, mint)
	if err != nil {
		return solana.Signature{}, solana.PublicKey{}, err
	}
	sig, err := s.Migration(ctx, m)
	if err != nil {
		return sig, solana.PublicKey{}, err
	}
	receipt, err := s.readReceipt(ctx, sig)
	if err != nil {
		return sig, solana.PublicKey{}, err
	}
	if receipt == nil || receipt.Transaction == nil {
		return sig, solana.PublicKey{}, Invalid("Migration is still finalizing. Try again shortly.")
	}
	tx, err := receipt.Transaction.GetTransaction()
	if err != nil {
		return sig, solana.PublicKey{}, err
	}
	return sig, tx.Message.AccountKeys[0], nil
}
