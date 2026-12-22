package launch

import (
	"bytes"
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
)

const (
	discoverEvery = 50 * time.Second
	discoverGap   = 4 * time.Second
)

// discovery keeps the last complete pool list for each shared config.
type discovery struct {
	sync.RWMutex
	pools map[solana.PublicKey][]Market
	done  time.Time // Last complete pass.
}

// Watch refreshes listed markets and burns from the chain until ctx ends.
func (s *Service) Watch(ctx context.Context, every time.Duration, report func(error)) {
	for {
		op, cancel := context.WithTimeout(ctx, 40*time.Second)
		err := s.Refresh(op)
		cancel()
		op, cancel = context.WithTimeout(ctx, 40*time.Second)
		err = errors.Join(err, s.RefreshBurns(op))
		cancel()
		if err != nil && ctx.Err() == nil {
			report(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

// Refresh reads every pool created on a listed parent's shared config. A failed
// query keeps that parent's previous list. Calls soon after a complete pass do nothing.
func (s *Service) Refresh(ctx context.Context) error {
	s.discovered.RLock()
	last := s.discovered.done
	s.discovered.RUnlock()
	if time.Since(last) < discoverEvery {
		return nil
	}
	var failed error
	for i, p := range listedParents {
		// Public RPCs allow about ten program queries every ten seconds.
		if i > 0 && !last.IsZero() {
			select {
			case <-ctx.Done():
				return errors.Join(failed, ctx.Err())
			case <-time.After(discoverGap):
			}
		}
		rows, err := s.poolsOn(ctx, p)
		if err != nil {
			failed = errors.Join(failed, err)
			continue
		}
		s.discovered.Lock()
		if s.discovered.pools == nil {
			s.discovered.pools = map[solana.PublicKey][]Market{}
		}
		s.discovered.pools[p.Config] = rows
		s.discovered.Unlock()
	}
	if failed == nil {
		s.discovered.Lock()
		s.discovered.done = time.Now()
		s.discovered.Unlock()
	}
	return failed
}

func (s *Service) poolsOn(ctx context.Context, p Parent) ([]Market, error) {
	rows, err := s.DBC.GetPoolsByConfig(ctx, p.Config)
	if err != nil {
		return nil, err
	}
	found := []Market{}
	for _, row := range rows {
		if m, ok := poolMarket(p, row.Address, row.State.Creator, row.State.BaseMint); ok {
			found = append(found, m)
		}
	}
	slices.SortFunc(found, func(a, b Market) int { return bytes.Compare(a.Mint[:], b.Mint[:]) })
	return found, nil
}

// poolMarket rebuilds a market from its creator and mint, and accepts it only
// when those derive the address the pool was found at.
func poolMarket(p Parent, address, creator, mint solana.PublicKey) (Market, bool) {
	m := Market{Builder: creator, Artist: treasury, Config: p.Config, Mint: mint, QuoteMint: p.Mint}
	pool, err := m.Pool()
	return m, err == nil && pool == address && m.validate() == nil
}

func (s *Service) discoveredMarkets() []Market {
	s.discovered.RLock()
	defer s.discovered.RUnlock()
	var rows []Market
	for _, p := range listedParents {
		rows = append(rows, s.discovered.pools[p.Config]...)
	}
	return rows
}

// hidden holds mints the operator keeps off the public list.
func hidden() map[string]bool {
	mints := map[string]bool{}
	for _, mint := range strings.Split(os.Getenv("CANON_HIDDEN_MINTS"), ",") {
		if mint = strings.TrimSpace(mint); mint != "" {
			mints[mint] = true
		}
	}
	return mints
}

// known lists every market this server has already identified, hidden or not.
func (s *Service) known() ([]Market, error) {
	rows, err := Catalog()
	if err != nil {
		return nil, err
	}
	rows = append(slices.Clone(rows), s.discoveredMarkets()...)
	if s.Studio != nil {
		s.Studio.mu.RLock()
		rows = append(rows, s.Studio.parents...)
		s.Studio.mu.RUnlock()
	}
	return rows, nil
}

// Markets lists the embedded catalog, then pools found on shared configs, then
// markets this server saved itself, which covers a pool no query has found yet.
func (s *Service) Markets() ([]Market, error) {
	rows, err := s.known()
	if err != nil {
		return nil, err
	}
	skip := hidden()
	listed := []Market{}
	for _, m := range rows {
		if skip[m.Mint.String()] || (!m.QuoteMint.IsZero() && !CurrentParent(m.QuoteMint)) {
			continue
		}
		skip[m.Mint.String()] = true
		listed = append(listed, m)
	}
	return listed, nil
}

// Listed reports whether a market appears on the public list.
func (s *Service) Listed(mint solana.PublicKey) bool {
	rows, err := s.Markets()
	return err == nil && slices.ContainsFunc(rows, func(m Market) bool { return m.Mint == mint })
}
