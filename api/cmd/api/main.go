// Command api serves Canon's Devnet API on loopback.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

type request struct {
	launch.Market
	Name, Symbol, URI, Migration string
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func handler(s *launch.Service) http.Handler {
	mux := http.NewServeMux()
	trading(mux, s)
	history(mux, s)
	studio(mux, s)
	metadataRoutes(mux, "uploads.local", os.Getenv("CANON_METADATA_ORIGIN"))
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]string{"network": "devnet", "preset": "canon-v1"})
	})
	// Coalesce simultaneous catalog reads without caching trading or signing requests.
	var catalogMu sync.Mutex
	type marketRead struct {
		result any
		until  time.Time
	}
	reads := make(map[launch.Market]marketRead)
	mux.HandleFunc("GET /v1/projects", func(w http.ResponseWriter, r *http.Request) {
		catalogMu.Lock()
		defer catalogMu.Unlock()
		markets, err := s.Markets()
		if err != nil {
			reply(w, 500, map[string]string{"error": "catalog is unreadable"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
		defer cancel()
		projects := make([]any, 0, len(markets))
		unread := make([]map[string]string, 0)
		for _, m := range markets {
			if cached, ok := reads[m]; ok && time.Now().Before(cached.until) {
				projects = append(projects, cached.result)
				continue
			}
			if ctx.Err() != nil {
				unread = append(unread, map[string]string{"mint": m.Mint.String(), "error": "market unavailable"})
				continue
			}
			result, err := execute(ctx, s, "inspect", request{Market: m})
			if err != nil && ctx.Err() == nil {
				time.Sleep(250 * time.Millisecond)
				result, err = execute(ctx, s, "inspect", request{Market: m})
			}
			if err != nil {
				unread = append(unread, map[string]string{"mint": m.Mint.String(), "error": "cannot verify this Devnet project"})
				continue
			}
			if fields, ok := result.(map[string]any); ok && fields["stats"] != nil {
				reads[m] = marketRead{result, time.Now().Add(25 * time.Second)}
			}
			projects = append(projects, result)
		}
		reply(w, 200, map[string]any{"network": "devnet", "projects": projects, "unread": unread})
	})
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
		result, err := execute(ctx, s, r.PathValue("step"), req)
		if err != nil {
			// Never echo RPC URLs or raw network errors to the client.
			reply(w, 422, map[string]string{"error": "cannot verify or build this Devnet launch", "status": "unverified"})
			return
		}
		reply(w, 200, result)
	})
	return mux
}

func raw(n uint64) string { return strconv.FormatUint(n, 10) }

func execute(ctx context.Context, s *launch.Service, step string, q request) (any, error) {
	var ix []solana.Instruction
	var err error
	m := q.Market
	switch step {
	case "list":
		return map[string]any{"mint": m.Mint}, s.ListParent(ctx, m)
	case "config":
		ix, err = s.ConfigInstructions(ctx, m)
	case "pool":
		if len(q.Name) == 0 || len(q.Name) > 32 || len(q.Symbol) == 0 || len(q.Symbol) > 10 || len(q.URI) > 200 {
			return nil, errors.New("invalid metadata lengths")
		}
		ix, err = s.PoolInstructions(ctx, m, q.Name, q.Symbol, q.URI)
	case "locks":
		sig, err := solana.SignatureFromBase58(q.Migration)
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
			"status": status, "approval": approval, "positionLocks": "unverified",
		}
		out["quoteMint"] = c.QuoteMint
		if metrics, e := s.Metrics(ctx, m, v); e == nil {
			out["stats"] = metrics
		}
		if !m.QuoteMint.IsZero() {
			out["preset"] = "parent-v1"
			out["quoteSymbol"] = m.ParentSymbol()
			out["quoteDecimals"] = 6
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
	return map[string]any{"network": "devnet", "unsignedTransaction": encoded, "signers": tx.Message.AccountKeys[:tx.Message.Header.NumRequiredSignatures], "lastValidBlockHeight": raw(h.Value.LastValidBlockHeight)}, nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	s, err := launch.Open(ctx, os.Getenv("SOLANA_RPC_URL"))
	cancel()
	if err != nil {
		log.Fatal("set SOLANA_RPC_URL to a reachable Devnet RPC")
	}
	defer s.Close()
	s.Studio, err = launch.OpenStudio("studio.local.json")
	if err != nil {
		log.Fatal("cannot load signed Studio records")
	}
	server := &http.Server{Addr: "127.0.0.1:8080", Handler: handler(s), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second}
	log.Print("Canon Devnet API on ", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Print(err)
	}
}
