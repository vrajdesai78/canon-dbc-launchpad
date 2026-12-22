package launch

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/MeteoraAg/dbc-go/helpers"
	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/token"
	"github.com/gagliardetto/solana-go/rpc"
)

// Parent is a quote token. The site lists the ones in parents.json, where every
// new launch reuses one immutable config. Other tokens are learned from chain.
type Parent struct {
	Symbol   string           `json:"symbol"`
	Mint     solana.PublicKey `json:"mint"`
	Decimals uint8            `json:"decimals"`
	Config   solana.PublicKey `json:"config"`
	Target   uint64           `json:"target,string"`
	Image    string           `json:"image"`
}

// web/lib/parents.json is an identical copy for the browser's own checks.
//
//go:embed parents.json
var parentsJSON []byte

var listedParents = func() []Parent {
	var rows []Parent
	if err := json.Unmarshal(parentsJSON, &rows); err != nil {
		panic(err)
	}
	return rows
}()

// parents names every six-decimal quote mint Canon has used, including retired ones.
var parents = func() map[solana.PublicKey]string {
	names := map[solana.PublicKey]string{
		tide: "TIDE",
		solana.MustPublicKeyFromBase58("4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE"): "NOTES",
		solana.MustPublicKeyFromBase58("5qRrmr76HHngg825tMyz5XJbGntKoZDQT2LCTeHRfDbD"): "PROOF",
		solana.MustPublicKeyFromBase58("AUp3umzCoMauG7PxM6WpATobCBzvFH3aaj2T9SD8zHz5"): "CANON",
	}
	for _, p := range listedParents {
		names[p.Mint] = p.Symbol
	}
	return names
}()

// ListedParent returns the site's entry for a quote mint.
func ListedParent(mint solana.PublicKey) (Parent, bool) {
	for _, p := range listedParents {
		if p.Mint == mint {
			return p, true
		}
	}
	return Parent{}, false
}

// CurrentParent reports whether the site lists markets priced in this mint.
func CurrentParent(mint solana.PublicKey) bool {
	_, ok := ListedParent(mint)
	return ok
}

// learned holds unlisted parents that passed LearnParent. Their mint, decimals
// and absent freeze authority cannot change.
var learned sync.Map

const maxLearned = 4096

func parentOf(mint solana.PublicKey) (Parent, bool) {
	if p, ok := ListedParent(mint); ok {
		return p, true
	}
	if name := parents[mint]; name != "" {
		return Parent{Symbol: name, Mint: mint, Decimals: 6}, true
	}
	if v, ok := learned.Load(mint); ok {
		return v.(Parent), true
	}
	return Parent{}, false
}

func pow10(n uint8) uint64 {
	v := uint64(1)
	for range n {
		v *= 10
	}
	return v
}

// wholeTargets are the graduation amounts an unlisted parent may choose from.
var wholeTargets = []uint64{1_000, 10_000, 100_000, 1_000_000}

// Accepts reports whether new launches may use this graduation target.
func (p Parent) Accepts(units uint64) bool {
	if p.Target != 0 {
		return units == p.Target
	}
	scale := pow10(p.Decimals)
	return units%scale == 0 && slices.Contains(wholeTargets, units/scale)
}

// DefaultTarget is the listed amount, or 1,000 whole tokens.
func (p Parent) DefaultTarget() uint64 {
	if p.Target != 0 {
		return p.Target
	}
	return wholeTargets[0] * pow10(p.Decimals)
}

var parentTicker = regexp.MustCompile("^[A-Za-z0-9$._-]{1,10}$")

// LearnParent checks an unlisted quote token before Canon builds or reads
// anything priced in it.
func (s *Service) LearnParent(ctx context.Context, mint solana.PublicKey) (Parent, error) {
	if p, ok := parentOf(mint); ok {
		return p, nil
	}
	if mint.IsZero() || mint == solana.WrappedSol {
		return Parent{}, Invalid("omit quoteMint for SOL pairs")
	}
	info, err := s.RPC.GetMultipleAccountsWithOpts(ctx, []solana.PublicKey{mint, helpers.DeriveMintMetadataPDA(mint)}, &rpc.GetMultipleAccountsOpts{Encoding: solana.EncodingBase64, Commitment: rpc.CommitmentConfirmed})
	if err != nil {
		return Parent{}, err
	}
	if len(info.Value) != 2 {
		return Parent{}, errors.New("incomplete accounts")
	}
	a := info.Value[0]
	if a == nil || a.Data == nil || a.Owner != solana.TokenProgramID || len(a.Data.GetBinary()) != token.MINT_SIZE {
		return Parent{}, Invalid("the parent must be a standard SPL token")
	}
	var base token.Mint
	if err = bin.NewBinDecoder(a.Data.GetBinary()).Decode(&base); err != nil {
		return Parent{}, err
	}
	switch {
	case !base.IsInitialized || base.Supply == 0:
		return Parent{}, Invalid("the parent token has no supply")
	case base.FreezeAuthority != nil:
		return Parent{}, Invalid("the parent token can be frozen by its issuer")
	case base.Decimals < 5 || base.Decimals > 9:
		return Parent{}, Invalid("the parent token must have 5 to 9 decimals")
	}
	p := Parent{Symbol: shortMint(mint), Mint: mint, Decimals: base.Decimals}
	if m := info.Value[1]; m != nil && m.Data != nil && m.Owner == solana.TokenMetadataProgramID {
		var meta metadata
		if bin.NewBorshDecoder(m.Data.GetBinary()).Decode(&meta) == nil && meta.Mint == mint {
			p.Symbol = safeSymbol(meta.Symbol, mint)
		}
	}
	count := 0
	learned.Range(func(any, any) bool { count++; return count < maxLearned })
	if count >= maxLearned {
		learned.Clear()
	}
	learned.Store(mint, p)
	return p, nil
}

func shortMint(mint solana.PublicKey) string {
	s := mint.String()
	return s[:4] + "…" + s[len(s)-4:]
}

// safeSymbol falls back to the address when a token's own ticker is unusable or
// copies a listed parent or SOL.
func safeSymbol(raw string, mint solana.PublicKey) string {
	symbol := strings.TrimRight(raw, "\x00")
	if !parentTicker.MatchString(symbol) || strings.EqualFold(symbol, "SOL") || strings.EqualFold(symbol, "WSOL") {
		return shortMint(mint)
	}
	for _, p := range listedParents {
		if strings.EqualFold(p.Symbol, symbol) {
			return shortMint(mint)
		}
	}
	return symbol
}
