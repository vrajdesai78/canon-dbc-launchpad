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
	"strconv"
	"strings"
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

// listenAddr keeps local runs on loopback. A platform that sets PORT, such as
// Railway, needs the process to accept connections on every interface.
func listenAddr() (string, error) {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		return "127.0.0.1:8080", nil
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
		return "", errors.New("invalid PORT")
	}
	return net.JoinHostPort("0.0.0.0", port), nil
}

func run(ctx context.Context) error {
	startup, cancel := context.WithTimeout(ctx, 3*time.Minute)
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
	watch, stop := context.WithCancel(ctx)
	defer stop()
	go s.Watch(watch, time.Minute, func(error) {
		// The error can carry the RPC URL. The last good list stays in use.
		slog.Warn("market discovery incomplete", "category", "server")
	})
	addr, err := listenAddr()
	if err != nil {
		return err
	}
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	server := &http.Server{Handler: withAdmission(routes(watch, s)), ErrorLog: log.New(io.Discard, "", 0), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second}
	return serve(ctx, server, l, timeout)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		reason := "see configuration, storage or port"
		if errors.Is(err, launch.ErrNoRPC) || errors.Is(err, launch.ErrWrongNetwork) {
			reason = err.Error()
		}
		slog.Error("api stopped", "category", "server", "reason", reason)
		os.Exit(1)
	}
}
