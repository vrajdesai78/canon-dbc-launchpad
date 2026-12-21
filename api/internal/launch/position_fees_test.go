package launch

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/MeteoraAg/dbc-go/common"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/programs/token"
	"github.com/gagliardetto/solana-go/rpc"
)

// The DBC client stops at graduation. These classic SPL trial instructions follow
// the DAMM v2 IDL in Meteora's dynamic-bonding-curve-sdk revision a13081c.
type ammTrial struct {
	ctx                                             context.Context
	r                                               *rpc.Client
	locks                                           LockProof
	program, mint, authority, event, vaultA, vaultB solana.PublicKey
	rent                                            uint64
}

func (a ammTrial) accounts(t *testing.T, user solana.PublicKey, fund uint64) (solana.PublicKey, *solana.Wallet, []solana.Instruction) {
	ata, _, err := solana.FindAssociatedTokenAddress(user, a.mint)
	check(t, err)
	temp := solana.NewWallet()
	return ata, temp, []solana.Instruction{
		system.NewCreateAccountInstruction(a.rent+fund, 165, solana.TokenProgramID, user, temp.PublicKey()).Build(),
		token.NewInitializeAccount3Instruction(user, temp.PublicKey(), solana.WrappedSol).Build(),
	}
}

func (a ammTrial) simulate(t *testing.T, user solana.PublicKey, ix []solana.Instruction, addresses ...solana.PublicKey) []uint64 {
	t.Helper()
	hash, err := a.r.GetLatestBlockhash(a.ctx, rpc.CommitmentConfirmed)
	check(t, err)
	tx, err := solana.NewTransaction(ix, hash.Value.Blockhash, solana.TransactionPayer(user))
	check(t, err)
	sim, err := a.r.SimulateTransactionWithOpts(a.ctx, tx, &rpc.SimulateTransactionOpts{
		Commitment: rpc.CommitmentConfirmed, Accounts: &rpc.SimulateTransactionAccountsOpts{Encoding: solana.EncodingBase64, Addresses: addresses},
	})
	check(t, err)
	if sim.Value.Err != nil {
		t.Fatalf("simulation %v %v", sim.Value.Err, sim.Value.Logs)
	}
	var result []uint64
	for i, acct := range sim.Value.Accounts {
		if addresses[i] == user {
			if acct == nil || sim.Value.Fee == nil || len(sim.Value.PreBalances) == 0 || acct.Lamports+*sim.Value.Fee < sim.Value.PreBalances[0] {
				t.Fatal("missing simulated SOL delta")
			}
			result = append(result, acct.Lamports+*sim.Value.Fee-sim.Value.PreBalances[0])
			continue
		}
		if acct == nil || acct.Owner != solana.TokenProgramID || len(acct.Data.GetBinary()) != 165 {
			t.Fatal("invalid simulation account")
		}
		result = append(result, binary.LittleEndian.Uint64(acct.Data.GetBinary()[64:72]))
	}
	if len(result) != len(addresses) {
		t.Fatal("missing simulated balances")
	}
	return result
}

func (a ammTrial) trade(t *testing.T, key solana.PrivateKey, buy bool, amount uint64) {
	user := key.PublicKey()
	var fund uint64
	if buy {
		fund = amount
	}
	ata, temp, ix := a.accounts(t, user, fund)
	input, output := ata, temp.PublicKey()
	if buy {
		input, output = output, input
	}
	before, err := a.r.GetTokenAccountBalance(a.ctx, ata, rpc.CommitmentConfirmed)
	check(t, err)
	start, err := strconv.ParseUint(before.Value.Amount, 10, 64)
	check(t, err)
	ro := solana.Meta
	w := func(k solana.PublicKey) *solana.AccountMeta { return ro(k).WRITE() }
	swap := func(minimum uint64) solana.Instruction {
		data := []byte{248, 198, 158, 145, 225, 117, 135, 200}
		data = binary.LittleEndian.AppendUint64(data, amount)
		data = binary.LittleEndian.AppendUint64(data, minimum)
		return solana.NewInstruction(a.program, solana.AccountMetaSlice{
			ro(a.authority), w(a.locks.Pool), w(input), w(output), w(a.vaultA), w(a.vaultB), ro(a.mint), ro(solana.WrappedSol), ro(user).SIGNER(), ro(solana.TokenProgramID), ro(solana.TokenProgramID), ro(a.program), ro(a.event), ro(a.program),
		}, data)
	}
	destination := user
	if buy {
		destination = ata
	}
	closeWSOL := token.NewCloseAccountInstruction(temp.PublicKey(), user, user, nil).Build()
	out := a.simulate(t, user, append(ix, swap(1), closeWSOL), destination)[0]
	label := "sell"
	if buy {
		label = "buy"
		if out <= start {
			t.Fatal("missing token output")
		}
		out -= start
	}
	if (!buy && out < 12_000_000) || (buy && out < 1_000_000_000) {
		t.Fatal("unexpectedly low quote", out)
	}
	t.Log(label, "in", amount, "simulated out", out)
	ix = append(ix, swap(out), closeWSOL)
	meta := send(t, a.ctx, a.r, label, ix, key, temp.PrivateKey)
	after, err := a.r.GetTokenAccountBalance(a.ctx, ata, rpc.CommitmentConfirmed)
	check(t, err)
	end, err := strconv.ParseUint(after.Value.Amount, 10, 64)
	check(t, err)
	if buy {
		if end != start+out || meta.PreBalances[0] != meta.PostBalances[0]+amount+meta.Fee {
			t.Fatal("buy balance mismatch")
		}
	} else if start != end+amount || meta.PreBalances[0]+out != meta.PostBalances[0]+meta.Fee {
		t.Fatal("sell balance mismatch")
	}
	t.Log(label, "confirmed", start, end, "SOL", meta.PreBalances[0], meta.PostBalances[0])
}

func (a ammTrial) claim(t *testing.T, key solana.PrivateKey, pos LockedPosition, label string) uint64 {
	user := key.PublicKey()
	if user != pos.Owner {
		t.Fatal("wrong owner")
	}
	ata, temp, ix := a.accounts(t, user, 0)
	ro := solana.Meta
	w := func(k solana.PublicKey) *solana.AccountMeta { return ro(k).WRITE() }
	claim := solana.NewInstruction(a.program, solana.AccountMetaSlice{
		ro(a.authority), ro(a.locks.Pool), w(pos.Address), w(ata), w(temp.PublicKey()), w(a.vaultA), w(a.vaultB), ro(a.mint), ro(solana.WrappedSol), ro(pos.NFT), ro(user).SIGNER(), ro(solana.TokenProgramID), ro(solana.TokenProgramID), ro(a.event), ro(a.program),
	}, []byte{180, 38, 154, 17, 133, 33, 162, 211})
	ix = append(ix, claim)
	payout := a.simulate(t, user, ix, ata, temp.PublicKey())
	t.Log(label, "simulated CANON balance and WSOL payout", payout)
	if payout[0] != 0 || payout[1] == 0 {
		t.Fatal("unexpected trial payout")
	}
	ix = append(ix, token.NewCloseAccountInstruction(temp.PublicKey(), user, user, nil).Build())
	meta := send(t, a.ctx, a.r, label, ix, key, temp.PrivateKey)
	if meta.PostBalances[0]+meta.Fee != meta.PreBalances[0]+payout[1] {
		t.Fatal("claim wallet mismatch")
	}
	t.Log(label, "gross", payout[1], "before", meta.PreBalances[0], "after", meta.PostBalances[0])
	return payout[1]
}

func (a ammTrial) fees(t *testing.T) (lp, protocol, builder, artist uint64) {
	info, err := a.r.GetMultipleAccountsWithOpts(a.ctx, []solana.PublicKey{a.locks.Pool, a.locks.Builder.Address, a.locks.Artist.Address}, &rpc.GetMultipleAccountsOpts{Encoding: solana.EncodingBase64, Commitment: rpc.CommitmentConfirmed})
	check(t, err)
	for i, v := range info.Value {
		if v == nil || v.Owner != a.program || len(v.Data.GetBinary()) != []int{1112, 408, 408}[i] {
			t.Fatal("unexpected DAMM account")
		}
	}
	pool := info.Value[0].Data.GetBinary()
	// PoolMetrics follows permanent_lock_liquidity. PositionMetrics follows permanent_locked_liquidity.
	if !liquidity(pool[584:600]).IsUint64() || liquidity(pool[568:584]).Sign() != 0 {
		t.Fatal("unexpected LP fee denomination")
	}
	lp = liquidity(pool[584:600]).Uint64()
	protocol = binary.LittleEndian.Uint64(pool[608:616])
	builder = binary.LittleEndian.Uint64(info.Value[1].Data.GetBinary()[208:216])
	artist = binary.LittleEndian.Uint64(info.Value[2].Data.GetBinary()[208:216])
	t.Log("slot", info.Context.Slot, "LP", lp, "protocol", protocol, "claimed", builder, artist)
	return
}

// TestDevnetPositionFees is a one-time Devnet trial with explicit step selection.
// Run sell, buy, builder, artist, audit in order. Never replay a completed step.
func TestDevnetPositionFees(t *testing.T) {
	step := os.Getenv("CANON_AMM_STEP")
	if step == "" {
		t.Skip("explicit trial step required")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	s, err := Open(ctx, os.Getenv("SOLANA_RPC_URL"))
	check(t, err)
	defer s.Close()
	var req struct {
		Market
		Migration string
	}
	raw, err := os.ReadFile("../../testdata/devnet.json")
	check(t, err)
	check(t, json.Unmarshal(raw, &req))
	locks, err := s.VerifyLocks(ctx, req.Market, solana.MustSignatureFromBase58(req.Migration))
	check(t, err)
	if locks.Pool.String() != "26XmjKztwkTUHeicEjSeixahjTepxbB4NsMQQ85emYyw" {
		t.Fatal("wrong pool")
	}
	a := ammTrial{ctx: ctx, r: s.RPC, program: solana.MustPublicKeyFromBase58(common.DammV2ProgramID), mint: req.Mint, locks: locks}
	derive := func(seed string, parts ...[]byte) solana.PublicKey {
		k, _, err := solana.FindProgramAddress(append([][]byte{[]byte(seed)}, parts...), a.program)
		check(t, err)
		return k
	}
	a.authority = derive("pool_authority")
	a.event = derive("__event_authority")
	a.vaultA = derive("token_vault", req.Mint[:], locks.Pool[:])
	a.vaultB = derive("token_vault", solana.WrappedSol[:], locks.Pool[:])
	a.rent, err = s.RPC.GetMinimumBalanceForRentExemption(ctx, 165, rpc.CommitmentConfirmed)
	check(t, err)
	lp, _, b, c := a.fees(t)
	dir := os.Getenv("CANON_AMM_DIR")
	load := func(name string) solana.PrivateKey {
		k, err := solana.PrivateKeyFromSolanaKeygenFile(name)
		check(t, err)
		return k
	}
	switch step {
	case "sell", "buy":
		if b != 0 || c != 0 || (step == "sell" && lp != 0) || (step == "buy" && lp != 33323) {
			t.Fatal("wrong trade stage")
		}
		buyer := load(filepath.Join(dir, "buyer.json"))
		if buyer.PublicKey().String() != "2KiGq47z3erbVyojKm8xFTDAtmA2EDNXFCUFbyskdSvq" {
			t.Fatal("wrong buyer")
		}
		if step == "sell" {
			a.trade(t, buyer, false, 5_000_000_000)
		} else {
			a.trade(t, buyer, true, 10_000_000)
		}
	case "builder":
		if lp == 0 || b != 0 || c != 0 {
			t.Fatal("wrong claim stage")
		}
		a.claim(t, load(os.Getenv("SOLANA_KEYPAIR_PATH")), locks.Builder, step)
	case "artist":
		if b == 0 || c != 0 {
			t.Fatal("wrong claim stage")
		}
		a.claim(t, load(filepath.Join(dir, "artist.json")), locks.Artist, step)
	case "audit":
		// Each claim round floors each position independently. Check the
		// recorded second round separately from the original trial.
		if lp == 57322+42584 {
			lp, b, c = lp-57322, b-45857, c-11464
		}
		if b == 0 || c == 0 || b != lp*80/100 || c != lp*20/100 {
			t.Fatal("claims differ from floor shares")
		}
		t.Log("LP remainder", lp-b-c, "permanent liquidity", locks.Total)
		return
	default:
		t.Fatal("unknown step")
	}
	a.fees(t)
}
