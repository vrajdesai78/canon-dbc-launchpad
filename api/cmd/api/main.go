// Command api serves Canon's Devnet API.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

type request struct {
	launch.Market
	Name, Symbol, URI, Migration string
	TargetUnits                  string
	FirstBuyUnits                string
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func handler(s *launch.Service) http.Handler {
	return withAdmission(routes(context.Background(), s))
}

// routes serves the API. Live updates run until ctx ends.
func routes(ctx context.Context, s *launch.Service) *http.ServeMux {
	mux := http.NewServeMux()
	documentation(mux)
	trading(mux, s)
	var trades freshness
	history(mux, s, &trades)
	live := newHub(ctx, setting("CANON_MAX_LISTENERS", 500), &trades)
	mux.HandleFunc("GET /v1/live", live.serve)
	if ctx.Done() != nil && s.RPC != nil {
		migrations := &migrationLog{stage: s.Stage, migrator: s.Migrator, settle: time.Second, retry: 5 * time.Second,
			remind: []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour, 6 * time.Hour}}
		go func() {
			_ = s.Follow(ctx, os.Getenv("SOLANA_RPC_URL"), func() { live.send(liveEvent{Type: "resume"}) }, func(c launch.Change) {
				live.changed(c)
				migrations.observe(ctx, c.Mint)
			})
		}()
	}
	studio(mux, s)
	origin := os.Getenv("CANON_METADATA_ORIGIN")
	metadataRoutes(mux, "uploads.local", origin)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]string{"network": "devnet", "preset": "canon-v1"})
	})
	mux.HandleFunc("GET /v1/projects", catalog(s.Markets, func(ctx context.Context, m launch.Market) (any, error) {
		return execute(ctx, s, "inspect", request{Market: m})
	}, &trades))
	mux.HandleFunc("GET /v1/projects/{mint}", project(s))
	mux.HandleFunc("POST /v1/launch/{step}", func(w http.ResponseWriter, r *http.Request) {
		var req request
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		d.DisallowUnknownFields()
		if d.Decode(&req) != nil || d.Decode(new(any)) != io.EOF {
			reply(w, 400, map[string]string{"error": "invalid launch request"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		if r.PathValue("step") == "pool" {
			if err := verifyMetadata(ctx, publicAssets, origin, req); err != nil {
				reply(w, 422, map[string]string{"error": err.Error(), "status": "unverified"})
				return
			}
		}
		result, err := execute(ctx, s, r.PathValue("step"), req)
		if err != nil {
			if errors.Is(err, launch.ErrTargetUnavailable) {
				reply(w, 422, map[string]string{"error": launch.ErrTargetUnavailable.Error(), "status": "unverified"})
				return
			}
			var invalid launch.Invalid
			if errors.As(err, &invalid) {
				reply(w, 422, map[string]string{"error": invalid.Error(), "status": "unverified"})
				return
			}
			// Never echo RPC URLs or raw network errors to the client.
			reply(w, 422, map[string]string{"error": "cannot verify or build this Devnet launch", "status": "unverified"})
			return
		}
		reply(w, 200, result)
	})
	return mux
}

func chosenTarget(p launch.Parent, units string) (uint64, error) {
	if units == "" {
		return p.DefaultTarget(), nil
	}
	n, err := strconv.ParseUint(units, 10, 64)
	if err != nil || !p.Accepts(n) {
		return 0, launch.Invalid("unsupported graduation target")
	}
	return n, nil
}

// maxTransaction is the size limit of a Solana packet.
const maxTransaction = 1232

func raw(n uint64) string { return strconv.FormatUint(n, 10) }

func execute(ctx context.Context, s *launch.Service, step string, q request) (any, error) {
	var ix []solana.Instruction
	var firstBuy *launch.FirstBuy
	var err error
	m := q.Market
	if !m.QuoteMint.IsZero() {
		if _, err = s.LearnParent(ctx, m.QuoteMint); err != nil {
			return nil, err
		}
	}
	switch step {
	case "target":
		parent, err := s.LearnParent(ctx, m.QuoteMint)
		if err != nil {
			return nil, err
		}
		target, err := chosenTarget(parent, q.TargetUnits)
		if err != nil {
			return nil, err
		}
		out := map[string]any{"network": "devnet", "quoteMint": m.QuoteMint, "quoteSymbol": parent.Symbol, "quoteDecimals": parent.Decimals, "thresholdUnits": raw(target), "listed": launch.CurrentParent(m.QuoteMint)}
		config, found, err := s.SharedConfig(ctx, parent, target)
		if err != nil {
			return nil, err
		}
		if found {
			out["config"] = config
		}
		return out, nil
	case "list":
		return map[string]any{"mint": m.Mint}, s.ListParent(ctx, m)
	case "config":
		if q.TargetUnits == "" {
			ix, err = s.ConfigInstructions(ctx, m)
			break
		}
		parent, ok := launch.ListedParent(m.QuoteMint)
		if !ok {
			if parent, err = s.LearnParent(ctx, m.QuoteMint); err != nil {
				return nil, err
			}
		}
		target, err := chosenTarget(parent, q.TargetUnits)
		if err != nil {
			return nil, err
		}
		if ix, err = s.ConfigWithTarget(ctx, m, target); err != nil {
			return nil, err
		}
	case "pool":
		if len(q.Name) == 0 || len(q.Name) > 32 || len(q.Symbol) == 0 || len(q.Symbol) > 10 || len(q.URI) > 200 {
			return nil, errors.New("invalid metadata lengths")
		}
		var spend uint64
		if q.FirstBuyUnits != "" {
			if spend, err = strconv.ParseUint(q.FirstBuyUnits, 10, 64); err != nil || spend == 0 {
				return nil, launch.Invalid("first buy must be a positive whole number of base units")
			}
		}
		ix, firstBuy, err = s.LaunchInstructions(ctx, m, q.Name, q.Symbol, q.URI, spend)
	case "locks":
		var sig solana.Signature
		if q.Migration == "" {
			sig, err = s.Migration(ctx, m)
		} else {
			sig, err = solana.SignatureFromBase58(q.Migration)
		}
		if err != nil {
			return nil, err
		}
		return s.VerifyLocks(ctx, m, sig)
	case "inspect":
		v, err := s.Inspect(ctx, m)
		if err != nil {
			return nil, err
		}
		pool, err := m.Pool()
		if err != nil {
			return nil, err
		}
		approval := "unchecked"
		if s.Studio != nil && s.Studio.Listed(m) {
			approval = "approved"
		}
		c, p := v.Config, v.Pool
		status := "active"
		if p.IsMigrated != 0 {
			status = "graduated"
		} else if p.QuoteReserve >= c.MigrationQuoteThreshold {
			status = "awaiting-migration"
		}
		out := map[string]any{
			"network": "devnet", "preset": "canon-v1", "pool": pool, "mint": m.Mint, "config": m.Config,
			"builder": p.Creator, "artist": c.FeeClaimer, "leftoverReceiver": c.LeftoverReceiver,
			"name": v.Name, "symbol": v.Symbol, "uri": v.URI, "mintAccountsSlot": raw(v.Slot),
			"supplyBaseUnits": raw(c.PreMigrationTokenSupply), "decimals": c.TokenDecimal,
			"quoteReserveLamports": raw(p.QuoteReserve), "thresholdLamports": raw(c.MigrationQuoteThreshold),
			"builderTradingSharePercent": c.CreatorTradingFeePercentage, "artistTradingSharePercent": 100 - c.CreatorTradingFeePercentage,
			"builderLockedPercentConfigured": c.CreatorPermanentLockedLiquidityPercentage,
			"artistLockedPercentConfigured":  c.PartnerPermanentLockedLiquidityPercentage,
			"builderUnclaimedLamports":       raw(p.CreatorQuoteFee), "artistUnclaimedLamports": raw(p.PartnerQuoteFee),
			"protocolUnclaimedLamports": raw(p.ProtocolQuoteFee), "lifetimeDistributableLamports": raw(p.Metrics.TotalTradingQuoteFee),
			"launchSlot": raw(p.ActivationPoint),
			"status":     status, "approval": approval, "positionLocks": "unverified",
		}
		out["quoteMint"] = c.QuoteMint
		out["listed"] = s.Listed(m.Mint)
		if burns := s.Burns(m.Mint); len(burns) > 0 {
			out["burns"] = burns
		}
		if metrics, e := s.Metrics(m, v); e == nil {
			out["stats"] = metrics
		}
		if !m.QuoteMint.IsZero() {
			out["preset"] = "parent-v1"
			out["quoteSymbol"] = m.ParentSymbol()
			out["quoteDecimals"] = m.QuoteDecimals()
			out["treasury"] = m.Artist
			out["burnPercentOfTreasury"] = 50
			out["approval"] = "independent"
			for _, key := range []string{"quoteReserve", "threshold", "builderUnclaimed", "artistUnclaimed", "protocolUnclaimed", "lifetimeDistributable"} {
				out[key+"Units"] = out[key+"Lamports"]
				delete(out, key+"Lamports")
			}
		}
		return out, nil
	default:
		return nil, errors.New("unknown step")
	}
	if err != nil {
		return nil, err
	}
	h, err := s.RPC.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
	if err != nil {
		return nil, err
	}
	tx, err := solana.NewTransaction(ix, h.Value.Blockhash, solana.TransactionPayer(m.Builder))
	if err != nil {
		return nil, err
	}
	encoded, err := tx.ToBase64()
	if err != nil {
		return nil, err
	}
	data, err := tx.MarshalBinary()
	if err != nil {
		return nil, err
	}
	if len(data) > maxTransaction {
		return nil, launch.Invalid("the token details are too long to include a first buy")
	}
	out := map[string]any{"network": "devnet", "unsignedTransaction": encoded, "signers": tx.Message.AccountKeys[:tx.Message.Header.NumRequiredSignatures], "lastValidBlockHeight": raw(h.Value.LastValidBlockHeight)}
	if firstBuy != nil {
		out["firstBuy"] = firstBuy
	}
	return out, nil
}
