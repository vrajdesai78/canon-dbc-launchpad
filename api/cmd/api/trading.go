package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

type cachedTrade struct {
	trade   launch.Prepared
	expires time.Time
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		reply(w, 400, map[string]string{"error": "invalid request"})
		return false
	}
	return true
}

func tradeError(w http.ResponseWriter, err error) {
	var invalid launch.Invalid
	if errors.As(err, &invalid) {
		reply(w, 422, map[string]string{"error": invalid.Error()})
		return
	}
	reply(w, 503, map[string]string{"error": "unable to verify Devnet state, retry with a fresh quote"})
}

// Keep only short-lived unsigned messages. Clients cannot override limits or accounts.
func trading(mux *http.ServeMux, s *launch.Service) {
	var mu sync.Mutex
	quotes := map[string]cachedTrade{}
	mux.HandleFunc("POST /v1/quote", func(w http.ResponseWriter, r *http.Request) {
		var q launch.Order
		if !decode(w, r, &q) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
		defer cancel()
		trade, err := s.Prepare(ctx, q)
		if err != nil {
			tradeError(w, err)
			return
		}
		var nonce [16]byte
		rand.Read(nonce[:])
		id := hex.EncodeToString(nonce[:])
		expires := time.Now().Add(10 * time.Second)
		mu.Lock()
		for k, v := range quotes {
			if time.Now().After(v.expires) {
				delete(quotes, k)
			}
		}
		if len(quotes) >= 1024 {
			mu.Unlock()
			reply(w, 429, map[string]string{"error": "too many open quotes"})
			return
		}
		quotes[id] = cachedTrade{trade, expires}
		mu.Unlock()
		reply(w, 200, map[string]any{"quoteId": id, "expiresAt": expires.UTC(), "quote": trade.Quote})
	})
	for _, side := range []string{"buy", "sell"} {
		mux.HandleFunc("POST /v1/"+side, func(w http.ResponseWriter, r *http.Request) {
			var q struct {
				QuoteID string
				Wallet  solana.PublicKey
			}
			if !decode(w, r, &q) {
				return
			}
			mu.Lock()
			v, ok := quotes[q.QuoteID]
			mu.Unlock()
			if !ok || v.trade.Quote.Side != side || v.trade.Quote.Wallet != q.Wallet || time.Now().After(v.expires) {
				reply(w, 409, map[string]string{"error": "missing, expired or mismatched quote"})
				return
			}
			ctx, cancel := context.WithDeadline(r.Context(), v.expires)
			defer cancel()
			if err := s.Recheck(ctx, v.trade); err != nil || ctx.Err() != nil {
				reply(w, 409, map[string]string{"error": "quote changed or unavailable, request a fresh quote"})
				return
			}
			reply(w, 200, v.trade)
		})
	}
	mux.HandleFunc("POST /v1/fees/claim", func(w http.ResponseWriter, r *http.Request) {
		var q launch.Claim
		if !decode(w, r, &q) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
		defer cancel()
		result, err := s.PrepareClaim(ctx, q)
		if err != nil {
			tradeError(w, err)
			return
		}
		reply(w, 200, result)
	})
}
