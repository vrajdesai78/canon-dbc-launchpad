package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
)

type safeBuffer struct {
	sync.Mutex
	bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.Lock()
	defer b.Unlock()
	return b.Buffer.Write(p)
}
func (b *safeBuffer) text() string { b.Lock(); defer b.Unlock(); return b.String() }

func TestMigrationLog(t *testing.T) {
	var out safeBuffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&out, nil)))
	defer slog.SetDefault(old)
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	var mu sync.Mutex
	stage, reads := "trading", 0
	stranger, mint := solana.NewWallet().PublicKey(), solana.NewWallet().PublicKey()
	l := &migrationLog{settle: time.Millisecond, retry: time.Millisecond, remind: []time.Duration{40 * time.Millisecond, time.Hour},
		stage: func(context.Context, solana.PublicKey) (string, error) {
			mu.Lock()
			defer mu.Unlock()
			return stage, nil
		},
		migrator: func(context.Context, solana.PublicKey) (solana.Signature, solana.PublicKey, error) {
			mu.Lock()
			defer mu.Unlock()
			if reads++; reads < 3 {
				return solana.Signature{}, solana.PublicKey{}, errors.New("not final")
			}
			return solana.Signature{1}, stranger, nil
		}}
	step := func(next, want string) {
		t.Helper()
		mu.Lock()
		stage = next
		mu.Unlock()
		l.observe(ctx, mint)
		for range 300 {
			if strings.Contains(out.text(), want) {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("missing", want, out.text())
	}
	l.observe(ctx, mint)
	time.Sleep(20 * time.Millisecond)
	if out.text() != "" {
		t.Fatal("logged a trading curve", out.text())
	}
	step("filled", "curve filled")
	step("filled", "still waiting for migration")
	step("migrated", "by="+stranger.String()+" canonKeeper=false")
	l.observe(ctx, mint)
	time.Sleep(20 * time.Millisecond)
	if strings.Count(out.text(), "curve migrated") != 1 || strings.Count(out.text(), "curve filled") != 1 {
		t.Fatal(out.text())
	}
}
