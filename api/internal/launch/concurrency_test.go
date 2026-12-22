package launch

import (
	"context"
	"math/big"
	"testing"
	"testing/synctest"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

func TestReceiptConcurrency(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c receiptCache
		started := make(chan struct{}, 3)
		release := make(chan struct{})
		get := func(k byte) {
			_, _ = c.read(t.Context(), solana.Signature{k}, func(context.Context) (*rpc.GetTransactionResult, error) {
				started <- struct{}{}
				<-release
				return &rpc.GetTransactionResult{}, nil
			})
		}
		go get(1)
		go get(1)
		go get(2)
		synctest.Wait()
		if len(started) != 2 {
			t.Fatal(len(started))
		}
		close(release)
		synctest.Wait()
		get(1)
		if len(started) != 2 {
			t.Fatal("cache miss")
		}
	})
}

func TestImpact(t *testing.T) {
	one := new(big.Int).Lsh(big.NewInt(1), 64)
	for _, q := range []Preview{{Side: "buy", In: 101, Out: 100}, {Side: "sell", In: 100, Out: 99}, {Side: "buy", Mode: "partialFill", Requested: 200, In: 101, Out: 100}, {Side: "sell", Mode: "exactOut", In: 100, Out: 99}} {
		if v := priceImpact(q, one); v == nil || *v != 100 {
			t.Fatal(q, v)
		}
	}
	if *priceImpact(Preview{In: 1, Out: 1}, one) != 0 || *priceImpact(Preview{Side: "buy", In: 4, Out: 1}, one) != 30000 || priceImpact(Preview{In: 1, Out: ^uint64(0)}, one) != nil {
		t.Fatal("impact bounds")
	}
}
