package main

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
)

// canonKeeper is the public address of the wallet cmd/keeper migrates from.
const canonKeeper = "DaQMmqDWE1ghfgCLTQmWZjw2rHb4N7PoEQ1tXk4csHzp"

// migrationLog records who migrates each filled curve and how long it waited.
// It only reads, so it shows whether anyone else migrates when our keeper is off.
type migrationLog struct {
	stage    func(context.Context, solana.PublicKey) (string, error)
	migrator func(context.Context, solana.PublicKey) (solana.Signature, solana.PublicKey, error)
	settle   time.Duration // Wait before reading, so an RPC node catches up.
	retry    time.Duration // Between attempts to read a finalizing migration.
	remind   []time.Duration

	mu     sync.Mutex
	busy   map[solana.PublicKey]bool
	filled map[solana.PublicKey]time.Time
	done   map[solana.PublicKey]bool
}

// observe checks one market after it changed. Changes that arrive during a
// check are covered by the read that follows them.
func (l *migrationLog) observe(ctx context.Context, mint solana.PublicKey) {
	l.mu.Lock()
	if l.busy == nil {
		l.busy, l.filled, l.done = map[solana.PublicKey]bool{}, map[solana.PublicKey]time.Time{}, map[solana.PublicKey]bool{}
	}
	if l.busy[mint] || l.done[mint] {
		l.mu.Unlock()
		return
	}
	l.busy[mint] = true
	l.mu.Unlock()
	go func() {
		if !pause(ctx, l.settle) {
			return
		}
		l.mu.Lock()
		delete(l.busy, mint) // A later change needs its own read.
		l.mu.Unlock()
		op, cancel := context.WithTimeout(ctx, 15*time.Second)
		stage, err := l.stage(op, mint)
		cancel()
		if err != nil {
			return // The next change or reminder reads again.
		}
		l.record(ctx, mint, stage)
	}()
}

func (l *migrationLog) record(ctx context.Context, mint solana.PublicKey, stage string) {
	l.mu.Lock()
	since, waiting := l.filled[mint]
	first := stage == "filled" && !waiting
	finished := stage == "migrated" && waiting
	if first {
		since = time.Now()
		l.filled[mint] = since
	}
	if finished {
		delete(l.filled, mint)
		l.done[mint] = true
	}
	l.mu.Unlock()
	if first {
		slog.Info("curve filled", "mint", mint.String())
		go l.wait(ctx, mint, since)
	}
	if finished {
		waited := time.Since(since)
		for range 20 { // The transaction is readable once finalized.
			op, cancel := context.WithTimeout(ctx, 15*time.Second)
			sig, payer, err := l.migrator(op, mint)
			cancel()
			if err == nil {
				slog.Info("curve migrated", "mint", mint.String(), "by", payer.String(), "canonKeeper", payer.String() == canonKeeper, "waitedSeconds", int(waited.Seconds()), "signature", sig.String())
				return
			}
			if !pause(ctx, l.retry) {
				return
			}
		}
		slog.Warn("curve migrated, sender unknown", "mint", mint.String())
	}
}

// wait reports a curve that nobody has migrated, and rereads it each time.
func (l *migrationLog) wait(ctx context.Context, mint solana.PublicKey, since time.Time) {
	for _, after := range l.remind {
		if !pause(ctx, time.Until(since.Add(after))) {
			return
		}
		l.mu.Lock()
		_, waiting := l.filled[mint]
		l.mu.Unlock()
		if !waiting {
			return
		}
		slog.Info("curve still waiting for migration", "mint", mint.String(), "waitedSeconds", int(time.Since(since).Seconds()))
		l.observe(ctx, mint)
	}
}

func pause(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
