package launch

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gorilla/websocket"
)

// TestFollow drives a stand-in RPC socket through a trade, a launch, a forged
// pool, a migration and a dropped connection.
func TestFollow(t *testing.T) {
	parent := listedParents[0]
	fresh := Market{Builder: solana.NewWallet().PublicKey(), Treasury: treasury, Config: parent.Curves[0].Config, Mint: solana.NewWallet().PublicKey(), QuoteMint: parent.Mint}
	pool, err := fresh.Pool()
	check(t, err)
	old, err := (&Service{}).Markets()
	check(t, err)
	type ask struct {
		ID     uint64
		Method string
		Params []any
	}
	var mu sync.Mutex
	dials, drops := 0, make(chan func(), 4)
	subs := map[string]uint64{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		mu.Lock()
		dials++
		first := dials == 1
		mu.Unlock()
		drops <- func() { conn.Close() }
		push := func(sub uint64, key solana.PublicKey, data []byte) {
			_ = conn.WriteJSON(map[string]any{"method": "programNotification", "params": map[string]any{"subscription": sub, "result": map[string]any{
				"value": map[string]any{"pubkey": key, "account": map[string]any{"data": []string{base64.StdEncoding.EncodeToString(data), "base64"}}}}}})
		}
		for {
			var a ask
			if conn.ReadJSON(&a) != nil {
				return
			}
			key := a.Params[0].(string)
			if a.Method == "programSubscribe" {
				filters := a.Params[1].(map[string]any)["filters"].([]any)
				key = filters[1].(map[string]any)["memcmp"].(map[string]any)["bytes"].(string)
			}
			_ = conn.WriteJSON(map[string]any{"id": a.ID, "result": a.ID + 1000})
			mu.Lock()
			subs[key] = a.ID + 1000
			mu.Unlock()
			if !first {
				continue
			}
			if key == parent.Curves[0].Config.String() {
				forged := solana.NewWallet().PublicKey()
				push(a.ID+1000, forged, append(fresh.Builder.Bytes(), fresh.Mint.Bytes()...))
				push(a.ID+1000, pool, []byte("short"))
				push(a.ID+1000, pool, append(fresh.Builder.Bytes(), fresh.Mint.Bytes()...))
				push(a.ID+1000, pool, append(fresh.Builder.Bytes(), fresh.Mint.Bytes()...))
			}
			if key == old[4].Config.String() {
				p, _ := old[4].Pool()
				push(a.ID+1000, p, append(old[4].Builder.Bytes(), old[4].Mint.Bytes()...))
			}
		}
	}))
	defer server.Close()
	s := &Service{}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	resumed, changes := make(chan struct{}, 4), make(chan Change, 32)
	go func() {
		_ = s.Follow(ctx, server.URL, func() { resumed <- struct{}{} }, func(c Change) { changes <- c })
	}()
	next := func() Change {
		t.Helper()
		select {
		case c := <-changes:
			return c
		case <-ctx.Done():
			t.Fatal("no change")
			return Change{}
		}
	}
	got := map[Change]int{}
	for range 3 {
		got[next()]++
	}
	if got[Change{fresh.Mint, true}] != 1 || got[Change{Mint: fresh.Mint}] != 1 || got[Change{Mint: old[4].Mint}] != 1 {
		t.Fatal(got)
	}
	if !s.Listed(fresh.Mint) {
		t.Fatal("launch not listed")
	}
	<-resumed
	(<-drops)()
	select { // It comes back by itself and asks callers to reread.
	case <-resumed:
	case <-ctx.Done():
		t.Fatal("did not reconnect")
	}
}

func TestSocketURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://devnet.example.com/?api-key=k": "wss://devnet.example.com/?api-key=k",
		"http://127.0.0.1:8899":                 "ws://127.0.0.1:8899",
		"ftp://example.com":                     "",
	} {
		if got, err := socketURL(in); got != want || (err == nil) != (want != "") {
			t.Fatal(in, got, err)
		}
	}
}
