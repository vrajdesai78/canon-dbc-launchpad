package launch

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"strconv"

	"github.com/MeteoraAg/dbc-go/common"
	dbc "github.com/MeteoraAg/dbc-go/generated"
	"github.com/MeteoraAg/dbc-go/helpers"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

const dammConfig = "7F6dnUcRuyM2TwR8myT1dYypFXpPSxqwKNSFNkxyNESd"

// LockProof reports only a verified Canon v1 migration at a finalized snapshot.
type LockProof struct {
	Pool          solana.PublicKey `json:"pool"`
	MigrationSlot string           `json:"migrationSlot"`
	Slot          string           `json:"slot"`
	Total         string           `json:"totalLiquidity"`
	Builder       LockedPosition   `json:"builder"`
	Artist        LockedPosition   `json:"artist"`
}

// LockedPosition binds the position's raw liquidity to its current NFT owner.
type LockedPosition struct {
	Address   solana.PublicKey `json:"position"`
	Mint      solana.PublicKey `json:"nftMint"`
	NFT       solana.PublicKey `json:"nftAccount"`
	Owner     solana.PublicKey `json:"owner"`
	Permanent string           `json:"permanent"`
	Unlocked  string           `json:"unlocked"`
	Vested    string           `json:"vested"`
}

// VerifyLocks checks a finalized legacy SDK migration and both original positions.
// Fail closed if the pool has changed or the initial split is not exact.
func (s *Service) VerifyLocks(ctx context.Context, m Market, sig solana.Signature) (LockProof, error) {
	var proof LockProof
	if _, err := s.Config(ctx, m); err != nil {
		return proof, err
	}
	source, err := m.Pool()
	if err != nil {
		return proof, err
	}
	p, err := s.DBC.GetPool(ctx, source)
	if err != nil {
		return proof, err
	}
	if p.Config != m.Config || p.Creator != m.Builder || p.BaseMint != m.Mint || p.IsMigrated != 1 {
		return proof, errors.New("unmatched or unmigrated pool")
	}
	dest, err := helpers.FindDammV2PoolPDA(solana.MustPublicKeyFromBase58(dammConfig), m.Mint, m.quote())
	if err != nil {
		return proof, err
	}
	receipt, err := s.RPC.GetTransaction(ctx, sig, &rpc.GetTransactionOpts{Commitment: rpc.CommitmentFinalized, Encoding: solana.EncodingBase64})
	if err != nil {
		return proof, err
	}
	if receipt.Meta == nil || receipt.Meta.Err != nil || receipt.Transaction == nil {
		return proof, errors.New("failed migration")
	}
	tx, err := receipt.Transaction.GetTransaction()
	if err != nil {
		return proof, err
	}
	if len(tx.Signatures) == 0 || tx.Signatures[0] != sig {
		return proof, errors.New("wrong receipt")
	}
	keys := tx.Message.AccountKeys
	var accounts []solana.PublicKey
	for _, ix := range tx.Message.Instructions {
		if int(ix.ProgramIDIndex) >= len(keys) || keys[ix.ProgramIDIndex] != dbc.ProgramID || !bytes.Equal(ix.Data, dbc.MigrationDammV2Discriminator) {
			continue
		}
		for _, i := range ix.Accounts {
			if int(i) >= len(keys) {
				return proof, errors.New("unresolved account")
			}
			accounts = append(accounts, keys[i])
		}
	}
	// DBC MigrationDammV2 account order from the SDK's generated builder.
	if len(accounts) != 26 || accounts[0] != source || accounts[2] != m.Config || accounts[4] != dest || accounts[25].String() != dammConfig {
		return proof, errors.New("migration not bound to this market")
	}
	addresses := []solana.PublicKey{dest, accounts[7], accounts[6], accounts[10], accounts[9]}
	snapshot, err := s.RPC.GetMultipleAccountsWithOpts(ctx, addresses, &rpc.GetMultipleAccountsOpts{Encoding: solana.EncodingBase64, Commitment: rpc.CommitmentFinalized})
	if err != nil {
		return proof, err
	}
	if snapshot.Context.Slot < receipt.Slot || len(snapshot.Value) != 5 {
		return proof, errors.New("incomplete snapshot")
	}
	var data [5][]byte
	for i, a := range snapshot.Value {
		owner := solana.MustPublicKeyFromBase58(common.DammV2ProgramID)
		if i == 2 || i == 4 {
			owner = solana.Token2022ProgramID
		}
		if a == nil || a.Owner != owner || a.Data == nil {
			return proof, fmt.Errorf("invalid program owner for %s", addresses[i])
		}
		data[i] = a.Data.GetBinary()
	}
	proof, err = checkLocks(m, dest, accounts[5], accounts[8], addresses, data)
	if err != nil {
		return LockProof{}, err
	}
	proof.MigrationSlot = strconv.FormatUint(receipt.Slot, 10)
	proof.Slot = strconv.FormatUint(snapshot.Context.Slot, 10)
	return proof, nil
}

// DAMM v2 IDL a13081c, zero-copy layouts including the Anchor discriminator.
// Pool: fees[160], mints at 168/200, liquidity at 360, permanent at 552.
// Position: pool, NFT mint, checkpoints and fees, then three little-endian u128s.
func checkLocks(m Market, dest, first, second solana.PublicKey, addresses []solana.PublicKey, data [5][]byte) (LockProof, error) {
	var out LockProof
	pool := data[0]
	quote := m.quote()
	if len(pool) != 1112 || !bytes.Equal(pool[:8], []byte{241, 154, 109, 4, 17, 177, 109, 188}) || !bytes.Equal(pool[168:200], m.Mint[:]) || !bytes.Equal(pool[200:232], quote[:]) {
		return out, errors.New("unexpected DAMM pool layout or pair")
	}
	total := liquidity(pool[360:376])
	if total.Sign() == 0 || total.Cmp(liquidity(pool[552:568])) != 0 {
		return out, errors.New("pool liquidity is not entirely permanently locked")
	}
	var sum big.Int
	for i, mint := range []solana.PublicKey{first, second} {
		j := 1 + 2*i
		pos, nft := data[j], data[j+1]
		for k, seed := range []string{"position", "position_nft_account"} {
			key, _, err := solana.FindProgramAddress([][]byte{[]byte(seed), mint[:]}, solana.MustPublicKeyFromBase58(common.DammV2ProgramID))
			if err != nil || key != addresses[j+k] {
				return out, errors.New("position PDA mismatch")
			}
		}
		if len(pos) != 408 || !bytes.Equal(pos[:8], []byte{170, 188, 143, 228, 122, 64, 247, 208}) || !bytes.Equal(pos[8:40], dest[:]) || !bytes.Equal(pos[40:72], mint[:]) {
			return out, errors.New("unexpected position layout or mint")
		}
		owner, percent, record := m.Builder, int64(builderPercent), &out.Builder
		if i == 1 {
			owner, percent, record = m.Artist, artistPercent, &out.Artist
		}
		if len(nft) != 165 || !bytes.Equal(nft[:32], mint[:]) || !bytes.Equal(nft[32:64], owner[:]) || binary.LittleEndian.Uint64(nft[64:72]) != 1 || nft[108] != 1 {
			return out, errors.New("position NFT ownership mismatch")
		}
		unlocked, vested, locked := liquidity(pos[152:168]), liquidity(pos[168:184]), liquidity(pos[184:200])
		if unlocked.Sign() != 0 || vested.Sign() != 0 || locked.Cmp(expectedLock(total, i)) != 0 {
			return out, fmt.Errorf("position %s fails expected %d%% permanent lock", addresses[j], percent)
		}
		sum.Add(&sum, locked)
		*record = LockedPosition{addresses[j], mint, addresses[j+1], owner, locked.String(), unlocked.String(), vested.String()}
	}
	if sum.Cmp(total) != 0 {
		return LockProof{}, errors.New("positions do not cover pool liquidity")
	}
	out.Pool = dest
	out.Total = total.String()
	return out, nil
}

func liquidity(b []byte) *big.Int {
	var buf [16]byte
	for i, v := range b {
		buf[15-i] = v
	}
	return new(big.Int).SetBytes(buf[:])
}

// DAMM integer allocations round the partner share down. Any residual
// creator liquidity must also be permanently locked before trading.
func expectedLock(total *big.Int, index int) *big.Int {
	partner := new(big.Int).Mul(total, big.NewInt(artistPercent))
	partner.Quo(partner, big.NewInt(100))
	if index == 1 {
		return partner
	}
	return partner.Sub(total, partner)
}
