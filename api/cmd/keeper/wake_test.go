package main

import (
	"context"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

func TestWakeBeforeTimer(t *testing.T) {
	w := make(waker, 4)
	a, b := solana.NewWallet().PublicKey(), solana.NewWallet().PublicKey()
	for _, mint := range []solana.PublicKey{a, a, b, a, b, b} { // The last two do not fit.
		w.notify(launch.Change{Mint: mint})
	}
	ctx, cancel := context.WithCancel(t.Context())
	start := time.Now()
	var got []solana.PublicKey
	err := w.wait(ctx, time.Hour, func(mint solana.PublicKey) {
		if got = append(got, mint); len(got) == 2 {
			cancel()
		}
	})
	if err != context.Canceled || time.Since(start) > time.Second {
		t.Fatal(err, time.Since(start))
	}
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatal("wrong checks", got)
	}
	if err := w.wait(t.Context(), 10*time.Millisecond, func(solana.PublicKey) { t.Fatal("nothing changed") }); err != nil {
		t.Fatal(err)
	}
}
