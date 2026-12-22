package main

import (
	"context"
	"errors"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vrajdesai78/canon/api/internal/launch"
)

func serve(ctx context.Context, s *http.Server, l net.Listener, timeout time.Duration) error {
	done := make(chan error, 1)
	go func() { done <- s.Serve(l) }()
	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
	}
	drain, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	shutdown := s.Shutdown(drain)
	if shutdown != nil {
		_ = s.Close()
	}
	if err == nil {
		err = <-done
	}
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	return errors.Join(err, shutdown)
}

func run(ctx context.Context) error {
	startup, cancel := context.WithTimeout(ctx, 15*time.Second)
	s, err := launch.Open(startup, os.Getenv("SOLANA_RPC_URL"))
	cancel()
	if err != nil {
		return err
	}
	defer s.Close()
	s.Studio, err = launch.OpenStudio("studio.local.json")
	if err != nil {
		return err
	}
	timeout := 25 * time.Second
	if raw := os.Getenv("CANON_SHUTDOWN_TIMEOUT"); raw != "" {
		timeout, err = time.ParseDuration(raw)
		if err != nil || timeout <= 0 {
			return errors.New("invalid shutdown timeout")
		}
	}
	l, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		return err
	}
	server := &http.Server{Handler: handler(s), ErrorLog: log.New(io.Discard, "", 0), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second}
	return serve(ctx, server, l, timeout)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		slog.Error("api stopped", "category", "server")
		os.Exit(1)
	}
}
