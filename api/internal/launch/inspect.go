package launch

import (
	"context"
	"errors"
	"fmt"
	"github.com/MeteoraAg/dbc-go/common"
	dbc "github.com/MeteoraAg/dbc-go/generated"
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
	damm              *rpc.Account // The migrated pool, from the same read.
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

// Inspect checks the market against its expected participants and Canon v1
// preset. Every account it needs has a derived address, so one read covers all.
func (s *Service) Inspect(ctx context.Context, m Market) (Snapshot, error) {
	var v Snapshot
	if err := m.validate(); err != nil {
		return v, err
	}
	pool, err := m.Pool()
	if err != nil {
		return v, err
	}
	damm, err := helpers.FindDammV2PoolPDA(solana.MustPublicKeyFromBase58(dammConfig), m.Mint, m.quote())
	if err != nil {
		return v, err
	}
	baseVault, quoteVault := helpers.DeriveTokenVaultPDA(pool, m.Mint), helpers.DeriveTokenVaultPDA(pool, m.quote())
	accounts, slot, err := s.readAccounts(ctx, []solana.PublicKey{m.Config, pool, m.Mint, baseVault, quoteVault, helpers.DeriveMintMetadataPDA(m.Mint), damm})
	if err != nil {
		return v, err
	}
	for i, owner := range []solana.PublicKey{dbc.ProgramID, dbc.ProgramID, solana.TokenProgramID, solana.TokenProgramID, solana.TokenProgramID, solana.TokenMetadataProgramID} {
		a := accounts[i]
		if a == nil || a.Owner != owner || a.Data == nil {
			return v, fmt.Errorf("unexpected account at index %d", i)
		}
	}
	data := func(i int) []byte { return accounts[i].Data.GetBinary() }
	c, err := helpers.DeserializePoolConfig(data(0))
	if err != nil {
		return v, err
	}
	if err = m.check(c); err != nil {
		return v, fmt.Errorf("config %s: %w", m.Config, err)
	}
	p, err := helpers.DeserializePool(data(1))
	if err != nil {
		return v, err
	}
	if p.Config != m.Config || p.BaseMint != m.Mint || p.Creator != m.Builder || p.BaseVault != baseVault || p.QuoteVault != quoteVault {
		return v, errors.New("pool identity changed")
	}
	var base token.Mint
	if err := bin.NewBinDecoder(data(2)).Decode(&base); err != nil {
		return v, err
	}
	if base.MintAuthority != nil || base.FreezeAuthority != nil || !base.IsInitialized || base.Decimals != 6 || base.Supply == 0 || base.Supply > supply {
		return v, errors.New("mint policy mismatch")
	}
	for i, k := range []solana.PublicKey{m.Mint, m.quote()} {
		var vault token.Account
		if err := bin.NewBinDecoder(data(3 + i)).Decode(&vault); err != nil {
			return v, err
		}
		if vault.Owner != helpers.DerivePoolAuthorityPDA() || vault.Mint != k {
			return v, errors.New("wrong vault authority or mint")
		}
	}
	var meta metadata
	if err := bin.NewBorshDecoder(data(5)).Decode(&meta); err != nil {
		return v, err
	}
	if meta.Key != 4 || meta.Mint != m.Mint || meta.Mutable {
		return v, fmt.Errorf("unexpected metadata key %d mint %s mutable %t", meta.Key, meta.Mint, meta.Mutable)
	}
	return Snapshot{c, p, strings.TrimRight(meta.Name, "\x00"), strings.TrimRight(meta.Symbol, "\x00"), strings.TrimRight(meta.URI, "\x00"), slot, base.Supply, accounts[6]}, nil
}
