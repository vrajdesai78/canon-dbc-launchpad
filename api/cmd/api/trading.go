package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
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
	if errors.Is(err, launch.ErrBusy) {
		limited(w, 2)
		return
	}
	reply(w, 503, map[string]string{"error": "unable to verify Devnet state, retry with a fresh quote"})
}

// Keep only short-lived unsigned messages. Clients cannot override limits or accounts.
func trading(mux *http.ServeMux, s *launch.Service) {
	var quotes quoteCache
	mux.HandleFunc("POST /v1/quote/preview", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Mint                                  solana.PublicKey
			Side, Mode, Amount, Migration, Budget string
			SlippageBps                           *uint16
		}
		if !decode(w, r, &req) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
		defer cancel()
		q, err := s.Estimate(ctx, launch.Order{Mint: req.Mint, Side: req.Side, Mode: req.Mode, Amount: req.Amount, Migration: req.Migration, Budget: req.Budget, SlippageBps: req.SlippageBps})
		if err != nil {
			tradeError(w, err)
			return
		}
		now := time.Now().UTC()
		reply(w, 200, map[string]any{"quote": q, "quotedAt": now, "expiresAt": now.Add(10 * time.Second)})
	})
	mux.HandleFunc("POST /v1/quote", quoteHandler(&quotes, s.Prepare, rand.Reader))
	for _, side := range []string{"buy", "sell"} {
		mux.HandleFunc("POST /v1/"+side, func(w http.ResponseWriter, r *http.Request) {
			var q struct {
				QuoteID string
				Wallet  solana.PublicKey
			}
			if !decode(w, r, &q) {
				return
			}
			v, ok := quotes.get(q.QuoteID)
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

func quoteHandler(quotes *quoteCache, prepare func(context.Context, launch.Order) (launch.Prepared, error), random io.Reader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var q launch.Order
		if !decode(w, r, &q) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
		defer cancel()
		var nonce [16]byte
		if _, err := io.ReadFull(random, nonce[:]); err != nil {
			tradeError(w, err)
			return
		}
		id := hex.EncodeToString(nonce[:])
		if !quotes.reserve(id) {
			limited(w, 1)
			return
		}
		defer quotes.release(id)
		trade, err := prepare(ctx, q)
		if err == nil {
			err = ctx.Err()
		}
		if err != nil {
			tradeError(w, err)
			return
		}
		now := time.Now().UTC()
		expires := now.Add(10 * time.Second)
		quotes.complete(id, trade, expires)
		reply(w, 200, map[string]any{"quoteId": id, "quotedAt": now, "expiresAt": expires, "quote": trade.Quote})
	}
}
