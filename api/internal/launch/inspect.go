package launch

import (
	"context"
	"errors"
	"fmt"
	"github.com/MeteoraAg/dbc-go/common"
	"github.com/MeteoraAg/dbc-go/helpers"
	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/token"
	"github.com/gagliardetto/solana-go/rpc"
	"strings"
)

// Snapshot includes confirmed observations of the original DBC accounts. Liquidity locks are configuration only.
type Snapshot struct {
	Config            *common.PoolConfig
	Pool              *common.Pool
	Name, Symbol, URI string
	Slot              uint64
	Issued            uint64
}

type creator struct {
	Address  solana.PublicKey
	Verified bool
	Share    uint8
}

// Only the stable prefix of Metaplex MetadataV1 is required.
type metadata struct {
	Key                  uint8
	Authority, Mint      solana.PublicKey
	Name, Symbol, URI    string
	SellerFee            uint16
	Creators             *[]creator `bin:"optional"`
	PrimarySale, Mutable bool
}

// Inspect checks the market against its expected participants and Canon v1 preset.
func (s *Service) Inspect(ctx context.Context, m Market) (Snapshot, error) {
	var v Snapshot
	c, err := s.Config(ctx, m)
	if err != nil {
		return v, err
	}
	addr, err := m.Pool()
	if err != nil {
		return v, err
	}
	p, err := s.DBC.GetPool(ctx, addr)
	if err != nil {
		return v, err
	}
	if p.Config != m.Config || p.BaseMint != m.Mint || p.Creator != m.Builder {
		return v, errors.New("pool identity changed")
	}
	info, err := s.RPC.GetMultipleAccountsWithOpts(ctx, []solana.PublicKey{m.Mint, p.BaseVault, p.QuoteVault, helpers.DeriveMintMetadataPDA(m.Mint)}, &rpc.GetMultipleAccountsOpts{Encoding: solana.EncodingBase64, Commitment: rpc.CommitmentConfirmed})
	if err != nil {
		return v, err
	}
	if len(info.Value) != 4 {
		return v, errors.New("incomplete accounts")
	}
	for i, owner := range []solana.PublicKey{solana.TokenProgramID, solana.TokenProgramID, solana.TokenProgramID, solana.TokenMetadataProgramID} {
		a := info.Value[i]
		if a == nil || a.Owner != owner || a.Data == nil {
			return v, fmt.Errorf("unexpected account at index %d", i)
		}
	}
	var base token.Mint
	if err := bin.NewBinDecoder(info.Value[0].Data.GetBinary()).Decode(&base); err != nil {
		return v, err
	}
	if base.MintAuthority != nil || base.FreezeAuthority != nil || !base.IsInitialized || base.Decimals != 6 || (base.Supply != supply && (parents[m.Mint] == "" || base.Supply > supply)) {
		return v, errors.New("mint policy mismatch")
	}
	for i, k := range []solana.PublicKey{m.Mint, m.quote()} {
		var vault token.Account
		if err := bin.NewBinDecoder(info.Value[i+1].Data.GetBinary()).Decode(&vault); err != nil {
			return v, err
		}
		if vault.Owner != helpers.DerivePoolAuthorityPDA() || vault.Mint != k {
			return v, errors.New("wrong vault authority or mint")
		}
	}
	var meta metadata
	if err := bin.NewBorshDecoder(info.Value[3].Data.GetBinary()).Decode(&meta); err != nil {
		return v, err
	}
	if meta.Key != 4 || meta.Mint != m.Mint || meta.Mutable {
		return v, fmt.Errorf("unexpected metadata key %d mint %s mutable %t", meta.Key, meta.Mint, meta.Mutable)
	}
	return Snapshot{c, p, strings.TrimRight(meta.Name, "\x00"), strings.TrimRight(meta.Symbol, "\x00"), strings.TrimRight(meta.URI, "\x00"), info.Context.Slot, base.Supply}, nil
}
