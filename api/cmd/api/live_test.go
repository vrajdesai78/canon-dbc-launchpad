package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gorilla/websocket"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

func TestLiveFeed(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	var trades freshness
	h := newHub(ctx, 2, &trades)
	mux := routes(t.Context(), &launch.Service{})
	mux.HandleFunc("GET /v1/test-live", h.serve)
	server := httptest.NewServer(withAdmission(mux))
	defer server.Close()
	dial := func() (*websocket.Conn, int) {
		c, r, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/v1/test-live", nil)
		if err != nil {
			return nil, r.StatusCode
		}
		return c, 101
	}
	a, _ := dial()
	b, _ := dial()
	if a == nil || b == nil {
		t.Fatal("could not connect")
	}
	if _, code := dial(); code != 429 {
		t.Fatal("no listener limit", code)
	}
	mint := solana.NewWallet().PublicKey()
	h.changed(launch.Change{Mint: mint, New: true})
	h.changed(launch.Change{Mint: mint})
	h.changed(launch.Change{Mint: mint})
	for _, want := range []string{"launch", "market"} {
		for _, c := range []*websocket.Conn{a, b} {
			var e liveEvent
			_ = c.SetReadDeadline(time.Now().Add(6 * time.Second))
			require(t, c.ReadJSON(&e))
			if e.Type != want || e.Mint != mint.String() {
				t.Fatal(e, want)
			}
		}
	}
	if time.Since(trades.since(mint.String())) > time.Second {
		t.Fatal("market snapshot not marked stale")
	}
	b.Close()
	for range 50 { // The seat is free again once the browser leaves.
		if c, code := dial(); code == 101 {
			b = c
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	h.changed(launch.Change{Mint: mint})
	var e liveEvent
	_ = b.SetReadDeadline(time.Now().Add(6 * time.Second))
	require(t, b.ReadJSON(&e))
	stop()
	for { // Shutdown tells browsers to reconnect.
		if _, _, err := a.ReadMessage(); err != nil {
			if !websocket.IsCloseError(err, websocket.CloseServiceRestart) {
				t.Fatal(err)
			}
			break
		}
	}
}
