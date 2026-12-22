package main

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/vrajdesai78/canon/api/internal/flight"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

type inspectFunc func(context.Context, launch.Market) (any, error)
type marketRead struct {
	result any
	at     time.Time
}

// freshness records when a new trade was seen, so older snapshots are re-read.
type freshness struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

func (f *freshness) touch(mint string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.seen == nil {
		f.seen = map[string]time.Time{}
	}
	f.seen[mint] = time.Now()
}

func (f *freshness) since(mint string) time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.seen[mint]
}

func catalog(markets func() ([]launch.Market, error), inspect inspectFunc, trades *freshness) http.HandlerFunc {
	var mu sync.Mutex
	reads := map[launch.Market]marketRead{}
	var group flight.Group[launch.Market, any]
	slots := make(chan struct{}, 64) // Reads join into batched RPC calls.
	cached := func(m launch.Market) (any, bool) {
		mu.Lock()
		defer mu.Unlock()
		v, ok := reads[m]
		return v.result, ok && time.Since(v.at) < 25*time.Second && v.at.After(trades.since(m.Mint.String()))
	}
	// last returns an expired snapshot, so a slow or failed read hides nothing.
	last := func(m launch.Market) (any, time.Duration) {
		mu.Lock()
		defer mu.Unlock()
		v, ok := reads[m]
		if age := time.Since(v.at); ok && age < 10*time.Minute {
			return v.result, age
		}
		return nil, 0
	}
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := markets()
		if err != nil {
			reply(w, 500, map[string]string{"error": "catalog is unreadable"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
		defer cancel()
		type item struct {
			i int
			v any
		}
		results := make(chan item, len(rows))
		values := make([]any, len(rows))
		ready := false
		pending := 0
		for i, m := range rows {
			if v, ok := cached(m); ok {
				ready = true
				values[i] = v
				continue
			}
			// Show recent figures at once and refresh them behind the response.
			// After a new trade or a longer gap, wait briefly for fresh ones.
			old, age := last(m)
			values[i] = old
			instant := old != nil && age < 2*time.Minute && !trades.since(m.Mint.String()).After(time.Now().Add(-age))
			if instant {
				ready = true
			} else {
				ready = ready || old != nil
				pending++
			}
			go func() {
				// A slow read outlives this request so the next one can use it.
				ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 18*time.Second)
				defer cancel()
				v, err := group.Do(ctx, m, func(ctx context.Context) (any, error) {
					select {
					case slots <- struct{}{}:
						defer func() { <-slots }()
					case <-ctx.Done():
						return nil, ctx.Err()
					}
					if v, ok := cached(m); ok {
						return v, nil
					}
					start := time.Now()
					v, e := inspect(ctx, m)
					if e != nil {
						select {
						case <-ctx.Done():
							return nil, ctx.Err()
						case <-time.After(250 * time.Millisecond):
						}
						start = time.Now()
						v, e = inspect(ctx, m)
					}
					if e == nil && ctx.Err() == nil {
						mu.Lock()
						reads[m] = marketRead{v, start}
						mu.Unlock()
					}
					return v, e
				})
				if err != nil {
					v = old
				}
				if !instant {
					results <- item{i, v}
				}
			}()
		}
		// Bound the wait for a partial response once usable results exist.
		var grace <-chan time.Time
		for pending > 0 {
			if grace == nil && ready {
				grace = time.After(3 * time.Second)
			}
			select {
			case it := <-results:
				ready = ready || it.v != nil
				values[it.i] = it.v
				pending--
			case <-ctx.Done():
				pending = 0
			case <-grace:
				pending = 0
			}
		}
		projects := []any{}
		unread := []map[string]string{}
		for i, v := range values {
			if v != nil {
				projects = append(projects, v)
			} else {
				unread = append(unread, map[string]string{"mint": rows[i].Mint.String(), "error": "market unavailable"})
			}
		}
		reply(w, 200, map[string]any{"network": "devnet", "projects": projects, "unread": unread})
	}
}
