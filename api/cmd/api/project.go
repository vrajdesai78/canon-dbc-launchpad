package main

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/vrajdesai78/canon/api/internal/flight"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

// project reads one market by mint, including unlisted ones the catalog omits.
func project(s *launch.Service) http.HandlerFunc {
	var mu sync.Mutex
	reads := map[solana.PublicKey]marketRead{}
	var group flight.Group[solana.PublicKey, any]
	return func(w http.ResponseWriter, r *http.Request) {
		mint, err := solana.PublicKeyFromBase58(r.PathValue("mint"))
		if err != nil {
			reply(w, 404, map[string]string{"error": "Unknown market"})
			return
		}
		mu.Lock()
		v, ok := reads[mint]
		mu.Unlock()
		if ok && time.Since(v.at) < 10*time.Second {
			reply(w, 200, v.result)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 17*time.Second)
		defer cancel()
		result, err := group.Do(ctx, mint, func(ctx context.Context) (any, error) {
			start := time.Now()
			m, err := s.Find(ctx, mint)
			if err != nil {
				return nil, err
			}
			result, err := execute(ctx, s, "inspect", request{Market: m})
			if err != nil {
				return nil, err
			}
			mu.Lock()
			defer mu.Unlock()
			if len(reads) >= 256 {
				clear(reads)
			}
			reads[mint] = marketRead{result, start}
			return result, nil
		})
		if err != nil {
			lookupError(w, err)
			return
		}
		reply(w, 200, result)
	}
}

func lookupError(w http.ResponseWriter, err error) {
	var invalid launch.Invalid
	switch {
	case errors.As(err, &invalid):
		reply(w, 404, map[string]string{"error": "Unknown market"})
	case errors.Is(err, launch.ErrBusy):
		limited(w, 2)
	default:
		reply(w, 503, map[string]string{"error": "Market unavailable"})
	}
}
