package main

import (
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

func setting(name string, fallback int) int {
	v, e := strconv.Atoi(os.Getenv(name))
	if e != nil || v < 1 {
		return fallback
	}
	return v
}

type response struct {
	http.ResponseWriter
	status int
}

func (w *response) WriteHeader(s int) { w.status = s; w.ResponseWriter.WriteHeader(s) }
func limited(w http.ResponseWriter, seconds int) {
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	reply(w, 429, map[string]string{"error": "request capacity reached"})
}

type admission struct {
	mu     sync.Mutex
	window int64
	counts map[string]int
	limit  int
	slots  chan struct{}
}

func (a *admission) allow(ip string, now time.Time) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	minute := now.Unix() / 60
	if minute != a.window || a.counts == nil {
		a.window = minute
		a.counts = map[string]int{}
	}
	if a.counts[ip] >= a.limit {
		return false
	}
	a.counts[ip]++
	return true
}
func withAdmission(mux *http.ServeMux) http.Handler {
	a := admission{limit: setting("CANON_POST_RATE_LIMIT", 30), slots: make(chan struct{}, setting("CANON_MAX_IN_FLIGHT_POSTS", 8))}
	return http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
		start := time.Now()
		w := &response{out, 200}
		_, pattern := mux.Handler(r)
		// Redirect targets may contain caller-controlled paths.
		if !strings.HasPrefix(pattern, "GET ") && !strings.HasPrefix(pattern, "POST ") {
			pattern = "unmatched"
		}
		method := r.Method
		switch method {
		case "GET", "POST", "HEAD", "OPTIONS":
		default:
			method = "other"
		}
		defer func() {
			category := "none"
			switch {
			case w.status == 429:
				category = "capacity"
			case w.status >= 500:
				category = "server"
			case w.status >= 400:
				category = "request"
			}
			slog.Info("http", "method", method, "route", pattern, "status", w.status, "duration", time.Since(start), "category", category)
		}()
		if r.Method == "POST" && strings.HasPrefix(pattern, "POST /v1/") {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			if !a.allow(ip, start) {
				limited(w, 60-start.Second())
				return
			}
			select {
			case a.slots <- struct{}{}:
				defer func() { <-a.slots }()
			default:
				limited(w, 1)
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}
