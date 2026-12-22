package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

const (
	livePing    = 25 * time.Second
	liveSilence = 60 * time.Second
	// An RPC node can lag its own notifications, so each change is announced twice.
	liveFirst  = 300 * time.Millisecond
	liveSecond = 3 * time.Second
)

// liveEvent names what to reread. It carries no figures, so a missed or
// repeated event can never show a wrong price.
type liveEvent struct {
	Type string `json:"type"` // market, launch or resume
	Mint string `json:"mint,omitempty"`
}

// hub fans chain changes out to browsers.
type hub struct {
	mu      sync.Mutex
	clients map[chan []byte]bool
	pending map[string]bool
	limit   int
	done    <-chan struct{}
	trades  *freshness
}

func newHub(ctx context.Context, limit int, trades *freshness) *hub {
	return &hub{clients: map[chan []byte]bool{}, pending: map[string]bool{}, limit: limit, done: ctx.Done(), trades: trades}
}

func (h *hub) send(e liveEvent) {
	data, _ := json.Marshal(e)
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		select {
		case c <- data:
		default: // A browser this slow reconnects and rereads instead.
			delete(h.clients, c)
			close(c)
		}
	}
}

// changed announces a market, merging bursts of trades into one pair of events.
func (h *hub) changed(c launch.Change) {
	mint, kind := c.Mint.String(), "market"
	if c.New {
		kind = "launch"
	}
	h.mu.Lock()
	busy := h.pending[mint]
	h.pending[mint] = true
	h.mu.Unlock()
	if busy && !c.New {
		return
	}
	announce := func(kind string) {
		h.trades.touch(mint)
		h.send(liveEvent{kind, mint})
	}
	time.AfterFunc(liveFirst, func() { announce(kind) })
	time.AfterFunc(liveSecond, func() {
		h.mu.Lock()
		delete(h.pending, mint)
		h.mu.Unlock()
		announce("market")
	})
}

func (h *hub) join() (chan []byte, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.clients) >= h.limit {
		return nil, false
	}
	c := make(chan []byte, 32)
	h.clients[c] = true
	return c, true
}

func (h *hub) leave(c chan []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c] {
		delete(h.clients, c)
		close(c)
	}
}

// The feed is public, read-only and uses no cookies, so any origin may listen.
var upgrader = websocket.Upgrader{HandshakeTimeout: 5 * time.Second, CheckOrigin: func(*http.Request) bool { return true }}

func (h *hub) serve(w http.ResponseWriter, r *http.Request) {
	if !websocket.IsWebSocketUpgrade(r) {
		h.mu.Lock()
		n := len(h.clients)
		h.mu.Unlock()
		reply(w, 200, map[string]int{"listeners": n})
		return
	}
	c, ok := h.join()
	if !ok {
		limited(w, 30)
		return
	}
	defer h.leave(c)
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	conn.SetReadLimit(256)
	alive := func(string) error { return conn.SetReadDeadline(time.Now().Add(liveSilence)) }
	_ = alive("")
	conn.SetPongHandler(alive)
	gone := make(chan struct{})
	go func() { // Browsers only listen. Reading notices pongs and closes.
		defer close(gone)
		for {
			if _, _, err := conn.NextReader(); err != nil {
				return
			}
		}
	}()
	ping := time.NewTicker(livePing)
	defer ping.Stop()
	for {
		select {
		case <-h.done:
			_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseServiceRestart, ""), time.Now().Add(time.Second))
			return
		case <-gone:
			return
		case data, ok := <-c:
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok || conn.WriteMessage(websocket.TextMessage, data) != nil {
				return
			}
		case <-ping.C:
			if conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(10*time.Second)) != nil {
				return
			}
		}
	}
}

// Hijack lets the request log wrapper hand over a websocket.
func (w *response) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	w.status = http.StatusSwitchingProtocols
	return http.NewResponseController(w.ResponseWriter).Hijack()
}
