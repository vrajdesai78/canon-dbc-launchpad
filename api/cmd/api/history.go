package main

import (
	"context"
	"github.com/vrajdesai78/canon/api/internal/launch"
	"net/http"
	"sync"
	"time"
)

func history(mux *http.ServeMux, s *launch.Service, trades *freshness) {
	var mu sync.Mutex
	cache := map[string]launch.History{}
	mux.HandleFunc("GET /v1/history/{mint}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("mint")
		mu.Lock()
		h, ok := cache[id]
		mu.Unlock()
		if ok && time.Now().Unix()-h.AsOf < 10 && (r.URL.Query().Get("refresh") != "1" || time.Now().Unix()-h.AsOf < 3) {
			reply(w, 200, h)
			return
		}
		markets, e := s.Markets()
		if e == nil {
			for _, m := range markets {
				if m.Mint.String() == id {
					ctx, cancel := context.WithTimeout(r.Context(), 17*time.Second)
					defer cancel()
					v, e := s.Recent(ctx, m)
					if e != nil || (!v.Complete && len(v.Fills) == 0) {
						reply(w, 503, map[string]string{"error": "History unavailable"})
						return
					}
					mu.Lock()
					last := cache[id]
					cache[id] = v
					mu.Unlock()
					if len(v.Fills) > 0 && (len(last.Fills) == 0 || last.Fills[0].Signature != v.Fills[0].Signature) {
						trades.touch(id)
					}
					reply(w, 200, v)
					return
				}
			}
		}
		reply(w, 404, map[string]string{"error": "Unknown market"})
	})
}
