package launch

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"os"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
)

// TestFinalizedLocks is read-only and only runs against an explicitly selected Devnet RPC.
func TestFinalizedLocks(t *testing.T) {
	url := os.Getenv("CANON_VERIFY_RPC")
	if url == "" {
		t.Skip("set CANON_VERIFY_RPC for read-only verification")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	s, err := Open(ctx, url)
	check(t, err)
	defer s.Close()
	var req struct {
		Market
		Migration string
	}
	raw, err := os.ReadFile("../../testdata/devnet.json")
	check(t, err)
	check(t, json.Unmarshal(raw, &req))
	proof, err := s.VerifyLocks(ctx, req.Market, solana.MustSignatureFromBase58(req.Migration))
	check(t, err)
	t.Logf("%+v", proof)
}

// TestPositionTampering checks exact amounts against the finalized snapshot at slot 534458584.
func TestPositionTampering(t *testing.T) {
	var m Market
	raw, err := os.ReadFile("../../testdata/devnet.json")
	check(t, err)
	check(t, json.Unmarshal(raw, &m))
	var encoded [5]string
	raw, err = os.ReadFile("../../testdata/damm-534458584.json")
	check(t, err)
	check(t, json.Unmarshal(raw, &encoded))
	var data [5][]byte
	for i, v := range encoded {
		data[i], err = base64.StdEncoding.DecodeString(v)
		check(t, err)
	}
	var keys []solana.PublicKey
	for _, k := range []string{"26XmjKztwkTUHeicEjSeixahjTepxbB4NsMQQ85emYyw", "6D9HJn6Jo92RWVPzJ4z2w7iXmj1TYGNWf9cZjbBhgMgy", "4w1Z8RhFJrRTa15mKrbbrtVoZTT6RRitrnsZKNahQdpp", "AdKzCeVmLbq5mDXixRTY4GbsqLpgbfKhM5xr7RohsEp1", "Cq8gBCapas9xU4ecYXMGKgzncmfqiStz89tdpSrQNsvH"} {
		keys = append(keys, solana.MustPublicKeyFromBase58(k))
	}
	verify := func() error {
		_, err := checkLocks(m, keys[0], solana.PublicKeyFromBytes(data[2][:32]), solana.PublicKeyFromBytes(data[4][:32]), keys, data)
		return err
	}
	check(t, verify())
	// Migration rounding can leave a few raw units unlocked. Nothing larger passes.
	move := func(n byte) {
		data[1][152] += n
		for _, at := range [][]byte{data[1][184:200], data[0][552:568]} {
			v := new(big.Int).Sub(liquidity(at), big.NewInt(int64(n)))
			for i := range at {
				at[i] = byte(new(big.Int).Rsh(v, uint(8*i)).Uint64())
			}
		}
	}
	move(1)
	check(t, verify())
	move(lockDust - 1)
	check(t, verify())
	move(1)
	if verify() == nil {
		t.Error("accepted unlocked liquidity above the rounding limit")
	}
	raw, err = os.ReadFile("../../testdata/damm-534458584.json")
	check(t, err)
	check(t, json.Unmarshal(raw, &encoded))
	for i, v := range encoded {
		data[i], err = base64.StdEncoding.DecodeString(v)
		check(t, err)
	}
	for _, tc := range []struct {
		name          string
		index, offset int
	}{
		{"unlocked dust", 1, 152}, {"vesting", 3, 168}, {"wrong owner", 2, 32}, {"changed split", 3, 184}, {"wrong pool", 1, 8}, {"pool lock mismatch", 0, 552},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data[tc.index][tc.offset] ^= 1
			if verify() == nil {
				t.Error("accepted tampered snapshot")
			}
			data[tc.index][tc.offset] ^= 1
		})
	}
}

// The first case is a migration with a 1,000,000-token, nine-decimal target.
func TestNearSplit(t *testing.T) {
	n := func(s string) *big.Int { v, _ := new(big.Int).SetString(s, 10); return v }
	total := n("92049252927917731778118956099555")
	if !nearSplit(n("73639402342334259209471459803752"), total, 0) {
		t.Fatal("rejected DBC rounding")
	}
	for _, bad := range []string{"73639402342434259209471459803752", "64434477049542412244683269269688", "0"} {
		if nearSplit(n(bad), total, 0) {
			t.Fatal("accepted a changed split", bad)
		}
	}
}
