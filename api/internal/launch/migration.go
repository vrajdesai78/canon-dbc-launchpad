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

// SiteCurve reports whether a pair graduates at an amount the site offers.
func SiteCurve(quote solana.PublicKey, units uint64) bool {
	p, ok := ListedParent(quote)
	return ok && p.Accepts(units)
}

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
