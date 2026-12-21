package launch

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"math"
	"math/big"

	"github.com/MeteoraAg/dbc-go/common"
	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	ata "github.com/gagliardetto/solana-go/programs/associated-token-account"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/programs/token"
	"github.com/gagliardetto/solana-go/rpc"
)

// Simulate first for price discovery, then rebuild and simulate with the actual
// wallet limit. The provisional instruction is never returned for signing.
func (s *Service) dammTrade(ctx context.Context, q Preview, o Order, mode sdk.SwapMode, n uint64, bps uint16) (Prepared, error) {
	var empty Prepared
	limit := uint64(1)
	if mode == sdk.ExactOut {
		var err error
		limit, err = amount(o.Budget)
		if err != nil {
			return empty, Invalid("exactOut requires a positive input budget on DAMM")
		}
	} else if o.Budget != "" {
		return empty, Invalid("budget is only for DAMM exactOut")
	}
	ix, err := s.dammInstructions(ctx, q, nil, mode, n, limit)
	if err != nil {
		return empty, err
	}
	probe, err := s.build(ctx, q, ix)
	if err != nil {
		return empty, err
	}
	q = probe.Quote
	if mode == sdk.ExactOut {
		if q.Out != n || q.In > limit {
			return empty, Invalid("output or budget mismatch")
		}
		maxInput := scale(q.In, 10000+uint64(bps))
		q.Max = limit
		if maxInput.IsUint64() {
			q.Max = min(limit, maxInput.Uint64())
		}
		limit = q.Max
	} else {
		if q.In > n || (mode == sdk.ExactIn && q.In != n) {
			return empty, Invalid("input mismatch")
		}
		q.Min = scale(q.Out, 10000-uint64(bps)).Uint64()
		if q.Min == 0 {
			return empty, Invalid("zero minimum output")
		}
		limit = q.Min
	}
	ix, err = s.dammInstructions(ctx, q, nil, mode, n, limit)
	if err != nil {
		return empty, err
	}
	return s.build(ctx, q, ix)
}

func scale(n, multiplier uint64) *big.Int {
	v := new(big.Int).Mul(new(big.Int).SetUint64(n), new(big.Int).SetUint64(multiplier))
	return v.Quo(v, big.NewInt(10000))
}

// Classic SPL Canon v1 only. Account ordering and discriminators follow the
// DAMM v2 IDL in Meteora's dynamic-bonding-curve-sdk at a13081c.
func (s *Service) dammInstructions(ctx context.Context, q Preview, pos *LockedPosition, mode sdk.SwapMode, n, limit uint64) ([]solana.Instruction, error) {
	program := solana.MustPublicKeyFromBase58(common.DammV2ProgramID)
	var authority, event, vaultA, vaultB solana.PublicKey
	for target, seeds := range map[*solana.PublicKey][][]byte{
		&authority: {[]byte("pool_authority")}, &event: {[]byte("__event_authority")},
		&vaultA: {[]byte("token_vault"), q.Mint[:], q.Pool[:]},
		&vaultB: {[]byte("token_vault"), q.QuoteMint[:], q.Pool[:]},
	} {
		key, _, err := solana.FindProgramAddress(seeds, program)
		if err != nil {
			return nil, err
		}
		*target = key
	}
	user := q.Wallet
	base, _, err := solana.FindAssociatedTokenAddress(user, q.Mint)
	if err != nil {
		return nil, err
	}
	ix := []solana.Instruction{ata.NewCreateIdempotentInstruction(user, user, q.Mint).Build()}
	temp, _, err := solana.FindAssociatedTokenAddress(user, q.QuoteMint)
	if err != nil {
		return nil, err
	}
	if q.QuoteMint != solana.WrappedSol {
		ix = append(ix, ata.NewCreateIdempotentInstruction(user, user, q.QuoteMint).Build())
	} else {
		rent, err := s.RPC.GetMinimumBalanceForRentExemption(ctx, 165, rpc.CommitmentConfirmed)
		if err != nil {
			return nil, err
		}
		var fund uint64
		if q.Side == "buy" {
			fund = n
			if mode == sdk.ExactOut {
				fund = limit
			}
		}
		if fund > math.MaxUint64-rent {
			return nil, Invalid("funding overflow")
		}
		var nonce [16]byte
		rand.Read(nonce[:])
		seed := hex.EncodeToString(nonce[:])
		temp, err = solana.CreateWithSeed(user, seed, solana.TokenProgramID)
		if err != nil {
			return nil, err
		}
		ix = append(ix,
			system.NewTransferInstruction(fund+rent, user, temp).Build(),
			system.NewAllocateWithSeedInstruction(user, seed, 165, solana.TokenProgramID, temp, user).Build(),
			token.NewInitializeAccount3Instruction(user, temp, solana.WrappedSol).Build())
	}
	ro := solana.Meta
	w := func(k solana.PublicKey) *solana.AccountMeta { return ro(k).WRITE() }
	if pos != nil {
		if pos.Owner != user {
			return nil, Invalid("position owner mismatch")
		}
		ix = append(ix, solana.NewInstruction(program, solana.AccountMetaSlice{
			ro(authority), ro(q.Pool), w(pos.Address), w(base), w(temp),
			w(vaultA), w(vaultB), ro(q.Mint), ro(q.QuoteMint), ro(pos.NFT), ro(user).SIGNER(),
			ro(solana.TokenProgramID), ro(solana.TokenProgramID), ro(event), ro(program),
		}, []byte{180, 38, 154, 17, 133, 33, 162, 211}))
	} else {
		input, output := base, temp
		if q.Side == "buy" {
			input, output = temp, base
		}
		data := []byte{65, 75, 63, 76, 235, 91, 91, 136}
		data = binary.LittleEndian.AppendUint64(data, n)
		data = binary.LittleEndian.AppendUint64(data, limit)
		data = append(data, byte(mode))
		ix = append(ix, solana.NewInstruction(program, solana.AccountMetaSlice{
			ro(authority), w(q.Pool), w(input), w(output), w(vaultA), w(vaultB), ro(q.Mint), ro(q.QuoteMint), ro(user).SIGNER(),
			ro(solana.TokenProgramID), ro(solana.TokenProgramID), ro(program), ro(event), ro(program),
		}, data))
	}
	if q.QuoteMint != solana.WrappedSol {
		return ix, nil
	}
	return append(ix, token.NewCloseAccountInstruction(temp, user, user, nil).Build()), nil
}
