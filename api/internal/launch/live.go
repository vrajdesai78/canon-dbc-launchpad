package launch

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"time"

	dbc "github.com/MeteoraAg/dbc-go/generated"
	"github.com/MeteoraAg/dbc-go/helpers"
	"github.com/gagliardetto/solana-go"
	"github.com/gorilla/websocket"
)

const (
	poolConfigAt  = 72  // Config offset in a DBC pool account, followed by the creator and mint.
	poolCreatorAt = 104 // Creator offset, followed by the base mint.
	livePing      = 30 * time.Second
	liveSilence   = 75 * time.Second // Longer than two missed pings.
)

// Change says that a listed market traded, migrated or was just launched.
type Change struct {
	Mint solana.PublicKey
	New  bool
}

// Follow reports changes to listed markets as the chain confirms them, until
// ctx ends. It reconnects by itself, calling resumed after each connection
// because changes can be missed while it is down.
func (s *Service) Follow(ctx context.Context, endpoint string, resumed func(), changed func(Change)) error {
	address, err := socketURL(endpoint)
	if err != nil {
		return err
	}
	for wait := time.Second; ctx.Err() == nil; wait = min(2*wait, 30*time.Second) {
		start := time.Now()
		_ = s.follow(ctx, address, resumed, changed) // The error can carry the RPC key.
		if time.Since(start) > time.Minute {
			wait = time.Second
		}
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
	}
	return ctx.Err()
}

func socketURL(endpoint string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", errors.New("invalid RPC endpoint")
	}
	switch u.Scheme {
	case "https":
		u.Scheme = "wss"
	case "http":
		u.Scheme = "ws"
	default:
		return "", errors.New("invalid RPC endpoint")
	}
	return u.String(), nil
}

// watched is one subscription. A config reports every pool created on it. A
// mint reports its pool after migration.
type watched struct {
	config, mint solana.PublicKey
}

type notice struct {
	ID     uint64          `json:"id"`
	Error  json.RawMessage `json:"error"`
	Result json.RawMessage `json:"result"`
	Params struct {
		Subscription uint64 `json:"subscription"`
		Result       struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
	} `json:"params"`
}

func (s *Service) follow(ctx context.Context, address string, resumed func(), changed func(Change)) error {
	dial, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	conn, _, err := websocket.DefaultDialer.DialContext(dial, address, nil)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetReadLimit(1 << 20)
	alive := func(string) error { return conn.SetReadDeadline(time.Now().Add(liveSilence)) }
	_ = alive("")
	conn.SetPongHandler(alive)

	in, closed := make(chan notice, 256), make(chan error, 1)
	go func() {
		for {
			var n notice
			if err := conn.ReadJSON(&n); err != nil {
				closed <- err
				return
			}
			select {
			case in <- n:
			default: // Too far behind. Start again and reread everything.
				closed <- errors.New("live updates overflowed")
				return
			}
		}
	}()

	asked, active, have := map[uint64]watched{}, map[uint64]watched{}, map[watched]bool{}
	var id uint64
	subscribe := func() error {
		rows, err := s.Markets()
		if err != nil {
			return err
		}
		var want []watched
		for _, p := range listedParents {
			want = append(want, watched{config: p.Config})
		}
		for _, m := range rows {
			want = append(want, watched{config: m.Config}, watched{mint: m.Mint})
		}
		for _, w := range want {
			if have[w] {
				continue
			}
			i := slices.IndexFunc(rows, func(m Market) bool { return m.Mint == w.mint })
			method, params, err := w.request(rows, i)
			if err != nil {
				return err
			}
			id++
			have[w], asked[id] = true, w
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteJSON(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
				return err
			}
		}
		return nil
	}
	if err := subscribe(); err != nil {
		return err
	}
	resumed()
	ping := time.NewTicker(livePing)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-closed:
			return err
		case <-ping.C:
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(10*time.Second)); err != nil {
				return err
			}
			// Markets found by the regular scan also need a subscription.
			if err := subscribe(); err != nil {
				return err
			}
		case n := <-in:
			if w, ok := asked[n.ID]; ok && n.ID != 0 {
				delete(asked, n.ID)
				var sub uint64
				if n.Error != nil || json.Unmarshal(n.Result, &sub) != nil {
					return errors.New("subscription refused")
				}
				active[sub] = w
				continue
			}
			w, ok := active[n.Params.Subscription]
			if !ok {
				continue
			}
			if !w.mint.IsZero() {
				changed(Change{Mint: w.mint})
				continue
			}
			if c, ok := s.poolChange(w.config, n.Params.Result.Value); ok {
				changed(c)
				if c.New {
					if err := subscribe(); err != nil {
						return err
					}
				}
			}
		}
	}
}

func (w watched) request(rows []Market, i int) (string, []any, error) {
	if w.mint.IsZero() {
		return "programSubscribe", []any{dbc.ProgramID, map[string]any{
			"commitment": "confirmed", "encoding": "base64",
			"dataSlice": map[string]int{"offset": poolCreatorAt, "length": 64},
			"filters": []any{
				map[string]any{"memcmp": map[string]any{"offset": 0, "bytes": solana.Base58(dbc.VirtualPoolDiscriminator[:]).String()}},
				map[string]any{"memcmp": map[string]any{"offset": poolConfigAt, "bytes": w.config.String()}},
			},
		}}, nil
	}
	pool, err := helpers.FindDammV2PoolPDA(solana.MustPublicKeyFromBase58(dammConfig), rows[i].Mint, rows[i].quote())
	return "accountSubscribe", []any{pool, map[string]any{
		"commitment": "confirmed", "encoding": "base64", "dataSlice": map[string]int{"offset": 0, "length": 0},
	}}, err
}

// poolChange matches a notified pool to its market. A pool nobody has seen is
// accepted only when its creator and mint derive the address it was found at.
func (s *Service) poolChange(config solana.PublicKey, value json.RawMessage) (Change, bool) {
	var v struct {
		Pubkey  solana.PublicKey
		Account struct{ Data [2]string }
	}
	if json.Unmarshal(value, &v) != nil {
		return Change{}, false
	}
	data, err := base64.StdEncoding.DecodeString(v.Account.Data[0])
	if err != nil || len(data) != 64 {
		return Change{}, false
	}
	creator, mint := solana.PublicKeyFromBytes(data[:32]), solana.PublicKeyFromBytes(data[32:])
	if s.Listed(mint) {
		return Change{Mint: mint}, true
	}
	i := slices.IndexFunc(listedParents, func(p Parent) bool { return p.Config == config })
	if i < 0 {
		return Change{}, false
	}
	m, ok := poolMarket(listedParents[i], v.Pubkey, creator, mint)
	if !ok {
		return Change{}, false
	}
	s.discovered.Lock()
	if s.discovered.pools == nil {
		s.discovered.pools = map[solana.PublicKey][]Market{}
	}
	if !slices.Contains(s.discovered.pools[config], m) {
		s.discovered.pools[config] = append(slices.Clone(s.discovered.pools[config]), m)
	}
	s.discovered.Unlock()
	return Change{Mint: mint, New: true}, s.Listed(mint)
}
