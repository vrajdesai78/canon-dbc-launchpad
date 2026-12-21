package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

// TestCreatorDevnet runs against the local Go API. Opting in creates two
// Devnet accounts/transactions and four persistent signed Studio records.
// Reuse the same private run directory to reconcile an interrupted run.
func TestCreatorDevnet(t *testing.T) {
	if os.Getenv("CANON_CREATOR_STEP") == "" {
		t.Skip("explicit Devnet creator step required")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	svc, err := launch.Open(ctx, os.Getenv("SOLANA_RPC_URL"))
	require(t, err)
	defer svc.Close()
	dir := os.Getenv("CANON_CREATOR_DIR")
	if !filepath.IsAbs(dir) {
		t.Fatal("use an absolute private run directory outside the repo")
	}
	require(t, os.MkdirAll(dir, 0700))
	info, err := os.Lstat(dir)
	require(t, err)
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		t.Fatal("private directory required")
	}
	file := func(name string) string { return filepath.Join(dir, name) }
	save := func(name string, data []byte) {
		f, err := os.OpenFile(file(name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		require(t, err)
		_, err = f.Write(data)
		require(t, err)
		require(t, f.Sync())
		require(t, f.Close())
	}
	read := func(name string) string {
		data, err := os.ReadFile(file(name))
		if errors.Is(err, os.ErrNotExist) {
			return ""
		}
		require(t, err)
		if len(data) == 0 {
			t.Fatal("empty recovery file", name)
		}
		return string(data)
	}
	load := func(path string) solana.PrivateKey {
		key, err := solana.PrivateKeyFromSolanaKeygenFile(path)
		require(t, err)
		return key
	}
	fresh := func(name string) solana.PrivateKey {
		if read(name) == "" {
			var raw [64]byte
			copy(raw[:], solana.NewWallet().PrivateKey)
			data, err := json.Marshal(raw)
			require(t, err)
			save(name, data)
		}
		return load(file(name))
	}
	builder, artist := load(os.Getenv("SOLANA_KEYPAIR_PATH")), load(os.Getenv("CANON_ARTIST_KEYPAIR"))
	var fixture launch.Market
	data, err := os.ReadFile("../../testdata/devnet.json")
	require(t, err)
	require(t, json.Unmarshal(data, &fixture))
	if builder.PublicKey() != fixture.Builder || artist.PublicKey() != fixture.Artist {
		t.Fatal("unexpected Devnet trial wallets")
	}
	config, mint := fresh("config.json"), fresh("mint.json")
	m := launch.Market{Builder: builder.PublicKey(), Artist: artist.PublicKey(), Config: config.PublicKey(), Mint: mint.PublicKey()}
	pool, err := m.Pool()
	require(t, err)
	t.Log("config", m.Config, "mint", m.Mint, "pool", pool)
	client := http.Client{Timeout: 24 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	call := func(path string, input any, expected int, out any) {
		t.Helper()
		method := "GET"
		var body []byte
		if input != nil {
			method = "POST"
			data, err := json.Marshal(input)
			require(t, err)
			body = data
		}
		req, err := http.NewRequestWithContext(ctx, method, "http://127.0.0.1:8080"+path, bytes.NewReader(body))
		require(t, err)
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		require(t, err)
		defer res.Body.Close()
		if res.StatusCode != expected {
			var msg struct{ Error string }
			_ = json.NewDecoder(res.Body).Decode(&msg)
			t.Fatalf("%s got %d: %s", path, res.StatusCode, msg.Error)
		}
		if out != nil {
			require(t, json.NewDecoder(res.Body).Decode(out))
		}
	}
	var health struct{ Network, Preset string }
	call("/health", nil, 200, &health)
	if health.Network != "devnet" || health.Preset != "canon-v1" {
		t.Fatal("wrong server")
	}
	if read("deadline") == "" {
		save("deadline", []byte(time.Now().UTC().Add(7*24*time.Hour).Format(time.RFC3339)))
	}
	url := func(s string) string {
		return "https://httpbingo.org/base64/" + base64.StdEncoding.EncodeToString([]byte(s))
	}
	type note struct {
		Action   string `json:"action"`
		Wallet   string `json:"wallet"`
		Parent   string `json:"parent"`
		Title    string `json:"title"`
		Details  string `json:"details"`
		URL      string `json:"url"`
		Symbol   string `json:"symbol"`
		Config   string `json:"config"`
		Mint     string `json:"mint"`
		Deadline string `json:"deadline"`
	}
	record := func(n note, key solana.PrivateKey) launch.StudioEntry {
		n.Wallet = key.PublicKey().String()
		data, err := json.MarshalIndent(n, "", "  ")
		require(t, err)
		msg := "Canon v1 • Solana Devnet • Public record • 80% builder / 20% artist\n" + string(data)
		sig, err := key.Sign([]byte(msg))
		require(t, err)
		return launch.StudioEntry{ID: fmt.Sprintf("%x", sha256.Sum256([]byte(msg))), Message: msg, Signature: sig}
	}
	original := record(note{Action: "original", Title: "Silver Key", Details: "Original micro-poem for the Canon Devnet test. Permit an attributed test-only remix. No commercial rights or endorsement.", URL: url("At low tide, the moon leaves a silver key on the sand.")}, artist)
	n := note{Action: "proposal", Parent: original.ID, Title: "Silver Tide", Symbol: "TIDE", Details: "An attributed remix of Silver Key for the Canon Devnet demonstration only. Test tokens convey no rights.", URL: url(`{"name":"Silver Tide","symbol":"TIDE","description":"A Canon Devnet remix of Silver Key. Test tokens only."}`), Mint: m.Mint.String(), Config: m.Config.String(), Deadline: read("deadline")}
	proposal := record(n, builder)
	n.Action = "approve"
	n.Parent = proposal.ID
	approval := record(n, artist)
	n.Action = "bind"
	n.Parent = approval.ID
	binding := record(n, artist)
	req := request{Market: m, Name: n.Title, Symbol: n.Symbol, URI: n.URL}
	var entries []launch.StudioEntry
	call("/v1/studio", nil, 200, &entries)
	has := func(e launch.StudioEntry) bool {
		for _, row := range entries {
			if row == e {
				return true
			}
		}
		return false
	}
	submit := func(e launch.StudioEntry) {
		if !has(e) {
			call("/v1/studio", map[string]any{"message": e.Message, "signature": e.Signature}, 200, &entries)
		}
		if !has(e) {
			t.Fatal("missing signed record", e.ID)
		}
		t.Log("verified record", e.ID)
	}
	type project struct {
		Mint, Pool, Config, Builder, Artist, Name, Symbol, URI, Approval, Status, SupplyBaseUnits, ThresholdLamports, QuoteReserveLamports, MintAccountsSlot string
		BuilderTradingSharePercent, ArtistTradingSharePercent                                                                                                int
	}
	expectedStatus := "active"
	if os.Getenv("CANON_CREATOR_STEP") == "verify" {
		var tide request
		raw, err := os.ReadFile("../../testdata/silver-tide.json")
		require(t, err)
		require(t, json.Unmarshal(raw, &tide))
		if tide.Market == m && tide.Migration != "" {
			var proof launch.LockProof
			call("/v1/launch/locks", tide, 200, &proof)
			if proof.Builder.Owner != m.Builder || proof.Artist.Owner != m.Artist {
				t.Fatal("unexpected migrated beneficiaries")
			}
			expectedStatus = "graduated"
		}
	}
	checkProject := func(v project, approved bool) {
		want := "unchecked"
		if approved {
			want = "approved"
		}
		if v.Mint != n.Mint || v.Config != n.Config || v.Builder != m.Builder.String() || v.Artist != m.Artist.String() || v.Pool != pool.String() || v.Name != n.Title || v.Symbol != n.Symbol || v.URI != n.URL || v.Approval != want || v.Status != expectedStatus || v.SupplyBaseUnits != "100000000000" || v.ThresholdLamports != "100000000" || v.BuilderTradingSharePercent != 80 || v.ArtistTradingSharePercent != 20 {
			t.Fatalf("market mismatch %+v", v)
		}
		t.Log(v.Name, v.Symbol, v.Approval, v.Status, "reserve", v.QuoteReserveLamports, "slot", v.MintAccountsSlot)
	}
	inspect := func(approved bool) {
		var v project
		call("/v1/launch/inspect", req, 200, &v)
		checkProject(v, approved)
	}
	catalog := func(listed bool) {
		var c struct {
			Projects []project
			Unread   []struct{ Mint string }
		}
		call("/v1/projects", nil, 200, &c)
		found := 0
		for _, p := range c.Projects {
			if p.Mint == n.Mint {
				found++
				checkProject(p, true)
			}
		}
		for _, p := range c.Unread {
			if p.Mint == n.Mint {
				t.Fatal("unread test project")
			}
		}
		if (listed && found != 1) || (!listed && found != 0) {
			t.Fatal("unexpected listing count", found)
		}
		t.Log("Explore projects", len(c.Projects), "unread", len(c.Unread), "matching mint", found)
	}
	switch os.Getenv("CANON_CREATOR_STEP") {
	case "approve":
		submit(original)
		submit(proposal)
		submit(approval)
		if !has(binding) {
			catalog(false)
		}
	case "config", "pool":
		if !has(approval) || has(binding) {
			t.Fatal("expected approved unbound proposal")
		}
		until, err := time.Parse(time.RFC3339, n.Deadline)
		require(t, err)
		if !time.Now().Before(until) {
			t.Fatal("approval expired")
		}
		step := os.Getenv("CANON_CREATOR_STEP")
		key := config
		limit := uint64(4_000_000)
		if step == "pool" {
			key = mint
			limit = 17_000_000
		}
		prior := read(step + ".sig")
		if prior == "" {
			_, err := svc.RPC.GetAccountInfoWithOpts(ctx, key.PublicKey(), &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentConfirmed})
			if !errors.Is(err, rpc.ErrNotFound) {
				t.Fatal("account is not confirmed absent, reconcile manually", err)
			}
			var built struct {
				Network, UnsignedTransaction string
				Signers                      []solana.PublicKey
			}
			call("/v1/launch/"+step, req, 200, &built)
			tx, err := solana.TransactionFromBase64(built.UnsignedTransaction)
			require(t, err)
			if built.Network != "devnet" || len(built.Signers) != 2 || built.Signers[0] != m.Builder || built.Signers[1] != key.PublicKey() {
				t.Fatal("wrong signer set")
			}
			// Reconstruct the expected SDK instructions independently before signing.
			var ix []solana.Instruction
			if step == "config" {
				ix, err = svc.ConfigInstructions(ctx, m)
			} else {
				ix, err = svc.PoolInstructions(ctx, m, n.Title, n.Symbol, n.URL)
			}
			require(t, err)
			expected, err := solana.NewTransaction(ix, tx.Message.RecentBlockhash, solana.TransactionPayer(m.Builder))
			require(t, err)
			want, err := expected.Message.MarshalBinary()
			require(t, err)
			actual, err := tx.Message.MarshalBinary()
			require(t, err)
			if !bytes.Equal(actual, want) {
				t.Fatal("unexpected transaction instructions")
			}
			_, err = tx.Sign(func(pub solana.PublicKey) *solana.PrivateKey {
				if pub == m.Builder {
					return &builder
				}
				if pub == key.PublicKey() {
					return &key
				}
				return nil
			})
			require(t, err)
			sim, err := svc.RPC.SimulateTransactionWithOpts(ctx, tx, &rpc.SimulateTransactionOpts{Commitment: rpc.CommitmentConfirmed, SigVerify: true})
			require(t, err)
			if sim.Value.Err != nil || len(sim.Value.PreBalances) == 0 || len(sim.Value.PostBalances) == 0 || sim.Value.PreBalances[0]-sim.Value.PostBalances[0] > limit {
				t.Fatal("simulation or cost check failed", sim.Value.Err)
			}
			prior = tx.Signatures[0].String()
			save(step+".sig", []byte(prior))
			t.Log("submitting", step, prior)
			sent, err := svc.RPC.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed})
			require(t, err)
			if sent.String() != prior {
				t.Fatal("signature mismatch")
			}
		}
		sig, err := solana.SignatureFromBase58(strings.TrimSpace(prior))
		require(t, err)
		for {
			if ctx.Err() != nil {
				t.Fatal("check existing signature", prior)
			}
			result, err := svc.RPC.GetTransaction(ctx, sig, &rpc.GetTransactionOpts{Commitment: rpc.CommitmentFinalized, Encoding: solana.EncodingBase64})
			if err != nil {
				time.Sleep(2 * time.Second)
				continue
			}
			if result.Meta == nil || result.Meta.Err != nil {
				t.Fatal("failed transaction", prior)
			}
			t.Log("finalized", step, prior, "slot", result.Slot, "debit", result.Meta.PreBalances[0]-result.Meta.PostBalances[0], "network fee", result.Meta.Fee)
			break
		}
		_, err = svc.Config(ctx, m)
		require(t, err)
		if step == "pool" {
			inspect(false)
			catalog(false)
		}
	case "bind", "verify":
		if !has(original) || !has(proposal) || !has(approval) {
			t.Fatal("signed chain incomplete")
		}
		if !has(binding) && os.Getenv("CANON_CREATOR_STEP") == "bind" {
			inspect(false)
			catalog(false)
			submit(binding)
		}
		call("/v1/studio", nil, 200, &entries)
		if !has(binding) {
			t.Fatal("no exact final binding")
		}
		inspect(true)
		catalog(true)
	default:
		t.Fatal("select approve, config, pool, bind or verify")
	}
}
