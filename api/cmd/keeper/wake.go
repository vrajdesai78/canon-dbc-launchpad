package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

const (
	scanGap   = time.Second
	scanEvery = 20 * time.Second
	// An RPC node can lag its own notice, so a curve that still looks open is
	// read once more.
	recheck = 1500 * time.Millisecond
)

// waker passes on-chain changes to the one goroutine that scans and pays. A
// lost notice only means waiting for the regular scan.
type waker chan solana.PublicKey

func (w waker) notify(c launch.Change) {
	select {
	case w <- c.Mint:
	default:
	}
}

// wait sleeps for d, checking any market that changes in the meantime. It runs
// on the caller's goroutine, so two scans can never pay at the same time.
func (w waker) wait(ctx context.Context, d time.Duration, check func(solana.PublicKey)) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			return nil
		case mint := <-w:
			changed := []solana.PublicKey{mint}
			seen := map[solana.PublicKey]bool{mint: true}
			for len(w) > 0 { // Several trades in one market need one check.
				if mint := <-w; !seen[mint] {
					seen[mint] = true
					changed = append(changed, mint)
				}
			}
			for _, mint := range changed {
				check(mint)
			}
		}
	}
}

// follow wakes the scan when a listed pool changes.
func (w waker) follow(ctx context.Context, s *launch.Service, endpoint string) {
	_ = s.Follow(ctx, endpoint, func() { slog.Info("following pools live") }, w.notify)
}

// changed looks at one market right after it moved. It goes through the same
// scan, limits and receipts as the timer.
func (k *keeper) changed(ctx context.Context, mint solana.PublicKey) {
	started := time.Now()
	op, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	m, err := k.service.Find(op, mint)
	if err != nil || m.ParentSymbol() == "" {
		return
	}
	state, _ := k.scan(op, m)
	if state == "trading" {
		select {
		case <-op.Done():
			return
		case <-time.After(recheck):
		}
		state, _ = k.scan(op, m)
	}
	slog.Info("migration", "mint", mint.String(), "state", state, "source", "live", "tookMs", time.Since(started).Milliseconds())
}
