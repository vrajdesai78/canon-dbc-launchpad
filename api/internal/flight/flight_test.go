package flight

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
)

func TestSharing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g Group[int, int]
		leader, cancel := context.WithCancel(t.Context())
		follower, leave := context.WithCancel(t.Context())
		calls := 0
		fn := func(ctx context.Context) (int, error) { calls++; <-ctx.Done(); return 2, nil }
		done := make(chan error, 3)
		run := func(ctx context.Context) { _, e := g.Do(ctx, 1, fn); done <- e }
		go run(leader)
		synctest.Wait()
		go run(follower)
		go run(t.Context())
		synctest.Wait()
		leave()
		if <-done != context.Canceled {
			t.Fatal("follower")
		}
		ok := func(context.Context) (int, error) { return 3, nil }
		if n, e := g.Do(t.Context(), 2, ok); n != 3 || e != nil {
			t.Fatal("other key")
		}
		cancel()
		if <-done != context.Canceled || <-done != context.Canceled || calls != 1 {
			t.Fatal("leader")
		}
		fail := errors.New("fail")
		if _, e := g.Do(t.Context(), 1, func(context.Context) (int, error) { return 0, fail }); e != fail {
			t.Fatal(e)
		}
		if n, e := g.Do(t.Context(), 1, ok); n != 3 || e != nil {
			t.Fatal("retry")
		}
		if len(g.calls) != 0 {
			t.Fatal("retained result")
		}
	})
}
