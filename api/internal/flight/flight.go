// Package flight shares concurrent work without retaining completed results.
package flight

import (
	"context"
	"sync"
)

type call[V any] struct {
	done  chan struct{}
	value V
	err   error
}

// Group coalesces operations by key. Its zero value is ready for use.
type Group[K comparable, V any] struct {
	mu    sync.Mutex
	calls map[K]*call[V]
}

// Do runs fn under the first caller's context. Followers may leave independently.
func (g *Group[K, V]) Do(ctx context.Context, key K, fn func(context.Context) (V, error)) (V, error) {
	var zero V
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	g.mu.Lock()
	if c := g.calls[key]; c != nil {
		g.mu.Unlock()
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case <-c.done:
			return c.value, c.err
		}
	}
	if g.calls == nil {
		g.calls = make(map[K]*call[V])
	}
	c := &call[V]{done: make(chan struct{}), err: context.Canceled}
	g.calls[key] = c
	g.mu.Unlock()
	defer func() { g.mu.Lock(); delete(g.calls, key); close(c.done); g.mu.Unlock() }()
	c.value, c.err = fn(ctx)
	if ctx.Err() != nil {
		c.value, c.err = zero, ctx.Err()
	}
	return c.value, c.err
}
