package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vrajdesai78/canon/api/internal/launch"
)

func TestCatalogConcurrency(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rows, err := launch.Catalog()
		require(t, err)
		count := 0
		h := catalog(func() ([]launch.Market, error) { return rows[:2], nil }, func(ctx context.Context, m launch.Market) (any, error) {
			if m == rows[0] {
				<-ctx.Done()
				return nil, ctx.Err()
			}
			count++
			return "ready", nil
		}, &freshness{})
		for range 2 {
			w := httptest.NewRecorder()
			h(w, httptest.NewRequest("GET", "/", nil))
			if !strings.Contains(w.Body.String(), "ready") {
				t.Fatal(w.Body.String())
			}
		}
		if count != 1 {
			t.Fatal(count)
		}
		time.Sleep(20 * time.Second) // Let the background read reach its own deadline.
	})
}

// A new trade makes an older snapshot stale before its 25 seconds are up.
// A market slower than the partial-response window must appear on a later read.
func TestCatalogSlowMarket(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rows, err := launch.Catalog()
		require(t, err)
		h := catalog(func() ([]launch.Market, error) { return rows[:2], nil }, func(ctx context.Context, m launch.Market) (any, error) {
			if m == rows[0] {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(5 * time.Second):
				}
			}
			return m.Mint, nil
		}, &freshness{})
		read := func() string {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			w := httptest.NewRecorder()
			h(w, httptest.NewRequest("GET", "/", nil).WithContext(ctx))
			return w.Body.String()
		}
		if !strings.Contains(read(), "market unavailable") {
			t.Fatal("first read should be partial")
		}
		time.Sleep(3 * time.Second)
		if strings.Contains(read(), "market unavailable") {
			t.Fatal("slow market never cached")
		}
	})
}

// Known markets stay visible, at once, when later reads are slow or failing.
func TestCatalogKeepsKnownMarkets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rows, err := launch.Catalog()
		require(t, err)
		var failing atomic.Bool
		var count atomic.Int32
		h := catalog(func() ([]launch.Market, error) { return rows[:4], nil }, func(ctx context.Context, m launch.Market) (any, error) {
			if failing.Load() {
				<-ctx.Done()
				return nil, ctx.Err()
			}
			count.Add(1)
			return m.Mint, nil
		}, &freshness{})
		read := func(limit time.Duration, missing int) {
			t.Helper()
			start, w := time.Now(), httptest.NewRecorder()
			h(w, httptest.NewRequest("GET", "/", nil))
			if n := strings.Count(w.Body.String(), "market unavailable"); n != missing || time.Since(start) > limit {
				t.Fatal("missing", n, "after", time.Since(start))
			}
		}
		read(0, 0)
		time.Sleep(time.Minute)
		read(0, 0) // Stale figures now, fresh ones behind them.
		synctest.Wait()
		if count.Load() != 8 {
			t.Fatal("no background refresh", count.Load())
		}
		failing.Store(true)
		time.Sleep(time.Minute)
		read(0, 0)
		time.Sleep(4 * time.Minute)
		read(19*time.Second, 0)
		time.Sleep(10 * time.Minute)
		read(19*time.Second, 4)
		time.Sleep(20 * time.Second)
	})
}

func TestCatalogFreshness(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rows, err := launch.Catalog()
		require(t, err)
		count := 0
		var trades freshness
		h := catalog(func() ([]launch.Market, error) { return rows[:1], nil }, func(context.Context, launch.Market) (any, error) {
			count++
			return "ready", nil
		}, &trades)
		read := func(want int) {
			t.Helper()
			time.Sleep(time.Second)
			h(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
			if count != want {
				t.Fatal(count, want)
			}
		}
		read(1)
		read(1)
		trades.touch(rows[1].Mint.String())
		read(1)
		trades.touch(rows[0].Mint.String())
		read(2)
		read(2)
	})
}

func TestLimits(t *testing.T) {
	a := admission{limit: 1}
	now := time.Unix(0, 0)
	if !a.allow("a", now) || a.allow("a", now) || !a.allow("b", now) || !a.allow("a", now.Add(time.Minute)) || len(a.counts) != 1 {
		t.Fatal("window")
	}
	t.Setenv("CANON_MAX_IN_FLIGHT_POSTS", "1")
	t.Setenv("CANON_POST_RATE_LIMIT", "3")
	mux := http.NewServeMux()
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	mux.HandleFunc("POST /v1/launch/{step}", func(w http.ResponseWriter, r *http.Request) { started <- struct{}{}; <-release })
	h := withAdmission(mux)
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	defer slog.SetDefault(old)
	call := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/v1/launch/SECRET?token=SECRET", strings.NewReader("SECRET"))
		r.Header.Set("X-Forwarded-For", time.Now().String())
		h.ServeHTTP(w, r)
		return w
	}
	done := make(chan int)
	go func() { done <- call().Code }()
	<-started
	w := call()
	close(release)
	if <-done != 200 || w.Code != 429 || w.Header().Get("Retry-After") != "1" || call().Code != 200 || call().Code != 429 {
		t.Fatal("admission")
	}
	if strings.Contains(logs.String(), "SECRET") || !strings.Contains(logs.String(), "{step}") {
		t.Fatal("unsafe log")
	}
}

func TestCapacity(t *testing.T) {
	var c quoteCache
	for i := range 1024 {
		if !c.reserve(fmt.Sprint(i)) {
			t.Fatal(i)
		}
	}
	if c.reserve("extra") {
		t.Fatal("overbooked")
	}
	if _, ok := c.get("0"); ok {
		t.Fatal("pending")
	}
	c.release("0")
	if !c.reserve("extra") {
		t.Fatal("leaked")
	}
	c.complete("extra", launch.Prepared{}, time.Now().Add(-time.Second))
	if _, ok := c.get("extra"); ok || !c.reserve("0") {
		t.Fatal("expired")
	}
	mux := http.NewServeMux()
	metadataWithLimit(mux, t.TempDir(), "", 0)
	exercise(t, mux, "/v1/metadata", "invalid", 503, nil)
}

func TestListenAddr(t *testing.T) {
	t.Setenv("PORT", "")
	addr, err := listenAddr()
	require(t, err)
	if addr != "127.0.0.1:8080" {
		t.Fatal(addr)
	}
	t.Setenv("PORT", "8080")
	addr, err = listenAddr()
	require(t, err)
	if addr != "0.0.0.0:8080" {
		t.Fatal(addr)
	}
	for _, port := range []string{"0", "65536", "08", "http", "+8080"} {
		t.Setenv("PORT", port)
		if _, err := listenAddr(); err == nil {
			t.Fatal(port)
		}
	}
}

func TestDrain(t *testing.T) {
	for _, force := range []bool{false, true} {
		l, e := net.Listen("tcp", "127.0.0.1:0")
		require(t, e)
		ctx, cancel := context.WithCancel(t.Context())
		started := make(chan struct{})
		release := make(chan struct{})
		finished := make(chan struct{})
		s := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer close(finished)
			close(started)
			select {
			case <-release:
			case <-r.Context().Done():
			}
		})}
		done := make(chan error, 1)
		timeout := 2 * time.Second
		if force {
			timeout = 40 * time.Millisecond
		}
		go func() { done <- serve(ctx, s, l, timeout) }()
		result := make(chan error, 1)
		go func() {
			res, err := http.Get("http://" + l.Addr().String())
			if res != nil {
				res.Body.Close()
			}
			result <- err
		}()
		<-started
		cancel()
		if !force {
			close(release)
		}
		err := <-done
		clientErr := <-result
		<-finished
		if force {
			if !errors.Is(err, context.DeadlineExceeded) || clientErr == nil {
				t.Fatal(err, clientErr)
			}
		} else if err != nil || clientErr != nil {
			t.Fatal(err, clientErr)
		}
	}
}

func TestQuoteAdmissionBeforePrepare(t *testing.T) {
	var cache quoteCache
	calls := 0
	prepare := func(context.Context, launch.Order) (launch.Prepared, error) {
		calls++
		return launch.Prepared{}, launch.Invalid("failed")
	}
	h := quoteHandler(&cache, prepare, bytes.NewReader(make([]byte, 32)))
	exercise(t, h, "/v1/quote", map[string]string{}, 422, nil)
	if len(cache.entries) != 0 || calls != 1 {
		t.Fatal("leaked reservation")
	}
	for i := range 1024 {
		cache.reserve(fmt.Sprint(i))
	}
	exercise(t, h, "/v1/quote", map[string]string{}, 429, nil)
	exercise(t, h, "/v1/quote", map[string]string{}, 503, nil)
	if calls != 1 {
		t.Fatal("unexpected preparation")
	}
}
