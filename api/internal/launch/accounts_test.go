package launch

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

func testKeys(n int) []solana.PublicKey {
	keys := make([]solana.PublicKey, n)
	for i := range keys {
		keys[i] = solana.NewWallet().PublicKey()
	}
	return keys
}

func TestAccountsBatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var sizes []int
		fetch := func(_ context.Context, keys []solana.PublicKey) ([]*rpc.Account, uint64, error) {
			mu.Lock()
			defer mu.Unlock()
			sizes = append(sizes, len(keys))
			rows := make([]*rpc.Account, len(keys))
			for i, k := range keys {
				rows[i] = &rpc.Account{Owner: k}
			}
			return rows, uint64(len(sizes)), nil
		}
		var l accountLoader
		shared := testKeys(1)[0]
		for range 20 {
			go func() {
				keys := append(testKeys(6), shared)
				rows, slot, err := l.load(t.Context(), keys, fetch)
				if err != nil || slot == 0 || len(rows) != 7 {
					t.Error(err, slot, len(rows))
					return
				}
				for i, k := range keys {
					if rows[i].Owner != k {
						t.Error("mixed up accounts")
					}
				}
			}()
		}
		time.Sleep(time.Second)
		synctest.Wait()
		total := 0
		for _, n := range sizes {
			total += n
			if n > accountLimit {
				t.Fatal("batch too large", n)
			}
		}
		if len(sizes) != 2 || total != 20*6+2 {
			t.Fatal("wrong batches", sizes)
		}
	})
}

func TestAccountsFailureReachesEveryone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bad := errors.New("rate limited")
		var l accountLoader
		for _, rows := range [][]*rpc.Account{nil, {}} {
			err := bad
			if rows != nil {
				err = nil // A short reply is a failure too.
			}
			for range 3 {
				go func() {
					if _, _, got := l.load(t.Context(), testKeys(2), func(context.Context, []solana.PublicKey) ([]*rpc.Account, uint64, error) {
						return rows, 1, err
					}); got == nil {
						t.Error("hid a failed batch")
					}
				}()
			}
			time.Sleep(time.Second)
		}
	})
}

func TestOpenRetriesBusyRPC(t *testing.T) {
	calls, reply := 0, devnet
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		if calls++; calls == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": reply})
	}))
	defer server.Close()
	s, err := Open(t.Context(), server.URL)
	check(t, err)
	s.Close()
	if calls != 2 {
		t.Fatal("calls", calls)
	}
	reply = solana.NewWallet().PublicKey().String()
	if _, err = Open(t.Context(), server.URL); !errors.Is(err, ErrWrongNetwork) {
		t.Fatal(err)
	}
	server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err = Open(ctx, server.URL); !errors.Is(err, ErrNoRPC) {
		t.Fatal(err)
	}
}
