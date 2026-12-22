package launch

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

const (
	accountLimit = 100 // getMultipleAccounts maximum.
	batchWindow  = 10 * time.Millisecond
	batchTimeout = 15 * time.Second
)

type accountsRead struct {
	accounts []*rpc.Account
	slot     uint64
	err      error
}

type accountsWanted struct {
	keys []solana.PublicKey
	done chan accountsRead
}

type accountFetch func(context.Context, []solana.PublicKey) ([]*rpc.Account, uint64, error)

// accountLoader joins reads that arrive together into one RPC call. Each
// caller's accounts always come from the same slot.
type accountLoader struct {
	mu      sync.Mutex
	waiting []accountsWanted
}

func (l *accountLoader) load(ctx context.Context, keys []solana.PublicKey, fetch accountFetch) ([]*rpc.Account, uint64, error) {
	if len(keys) == 0 || len(keys) > accountLimit {
		return nil, 0, errors.New("invalid account request")
	}
	want := accountsWanted{keys, make(chan accountsRead, 1)}
	l.mu.Lock()
	l.waiting = append(l.waiting, want)
	if len(l.waiting) == 1 {
		time.AfterFunc(batchWindow, func() { l.flush(fetch) })
	}
	l.mu.Unlock()
	select {
	case <-ctx.Done():
		return nil, 0, ctx.Err()
	case r := <-want.done:
		return r.accounts, r.slot, r.err
	}
}

func (l *accountLoader) flush(fetch accountFetch) {
	l.mu.Lock()
	waiting := l.waiting
	l.waiting = nil
	l.mu.Unlock()
	for len(waiting) > 0 {
		index := map[solana.PublicKey]int{}
		var keys []solana.PublicKey
		n := 0
		for ; n < len(waiting); n++ {
			var fresh []solana.PublicKey
			for _, k := range waiting[n].keys {
				if _, ok := index[k]; !ok {
					fresh = append(fresh, k)
				}
			}
			if len(keys)+len(fresh) > accountLimit {
				break
			}
			for _, k := range fresh {
				if _, ok := index[k]; !ok {
					index[k] = len(keys)
					keys = append(keys, k)
				}
			}
		}
		go readBatch(fetch, keys, index, waiting[:n])
		waiting = waiting[n:]
	}
}

func readBatch(fetch accountFetch, keys []solana.PublicKey, index map[solana.PublicKey]int, waiting []accountsWanted) {
	ctx, cancel := context.WithTimeout(context.Background(), batchTimeout)
	defer cancel()
	rows, slot, err := fetch(ctx, keys)
	if err == nil && len(rows) != len(keys) {
		err = errors.New("incomplete accounts")
	}
	for _, w := range waiting {
		r := accountsRead{slot: slot, err: err}
		if err == nil {
			for _, k := range w.keys {
				r.accounts = append(r.accounts, rows[index[k]])
			}
		}
		w.done <- r
	}
}

func (s *Service) readAccounts(ctx context.Context, keys []solana.PublicKey) ([]*rpc.Account, uint64, error) {
	return s.accounts.load(ctx, keys, func(ctx context.Context, keys []solana.PublicKey) ([]*rpc.Account, uint64, error) {
		res, err := s.RPC.GetMultipleAccountsWithOpts(ctx, keys, &rpc.GetMultipleAccountsOpts{Encoding: solana.EncodingBase64, Commitment: rpc.CommitmentConfirmed})
		if err != nil {
			return nil, 0, err
		}
		return res.Value, res.Context.Slot, nil
	})
}
