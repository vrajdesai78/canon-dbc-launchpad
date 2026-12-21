package main

import (
	"context"
	"github.com/vrajdesai78/canon/api/internal/launch"
	"net/http"
	"time"
)

func studio(mux *http.ServeMux, s *launch.Service) {
	mux.HandleFunc("GET /v1/studio", func(w http.ResponseWriter, r *http.Request) { reply(w, 200, s.Studio.Entries()) })
	mux.HandleFunc("POST /v1/studio", func(w http.ResponseWriter, r *http.Request) {
		var e launch.StudioEntry
		if !decode(w, r, &e) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		if err := s.Publish(ctx, e); err != nil {
			tradeError(w, err)
			return
		}
		reply(w, 200, s.Studio.Entries())
	})
}
