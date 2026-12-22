package launch

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
)

// TestStudioSignatures exercises the public journal without publishing or paying.
func TestStudioSignatures(t *testing.T) {
	path := filepath.Join(t.TempDir(), "records.json")
	journal, err := OpenStudio(path)
	check(t, err)
	s := &Service{Studio: journal}
	a, b := solana.NewWallet(), solana.NewWallet()
	sign := func(n note, k *solana.Wallet) StudioEntry {
		data, err := json.MarshalIndent(n, "", "  ")
		check(t, err)
		msg := prefix + string(data)
		sig, err := k.PrivateKey.Sign([]byte(msg))
		check(t, err)
		return StudioEntry{Message: msg, Signature: sig}
	}
	original := note{Action: "original", Wallet: a.PublicKey().String(), Title: "Ink", Details: "Credit the artist", URL: "https://example.org/work"}
	e := sign(original, a)
	check(t, s.Publish(t.Context(), e))
	if s.Publish(t.Context(), e) == nil {
		t.Fatal("replayed publish")
	}
	p := note{Action: "proposal", Wallet: b.PublicKey().String(), Title: "Journal", Symbol: "PEN", Details: "Journal remix", URL: "ipfs://bafkreidyfew4q47ztgpiyo7f7tp3ujasauflkclh6qymwaoy2s4bspgaca", Mint: solana.NewWallet().PublicKey().String(), Config: solana.NewWallet().PublicKey().String(), Deadline: time.Now().Add(time.Hour).UTC().Format(time.RFC3339), Parent: journal.Entries()[0].ID}
	check(t, s.Publish(t.Context(), sign(p, b)))
	p.Action = "approve"
	p.Wallet = a.PublicKey().String()
	p.Parent = journal.Entries()[1].ID
	if s.Publish(t.Context(), sign(p, b)) == nil {
		t.Fatal("wrong signer")
	}
	changed := p
	changed.Mint = solana.NewWallet().PublicKey().String()
	if s.Publish(t.Context(), sign(changed, a)) == nil {
		t.Fatal("substituted mint")
	}
	decision := sign(p, a)
	decline := p
	decline.Action = "decline"
	competing := sign(decline, a)
	// A separate journal lets either decision win without changing the bind fixture.
	race, err := OpenStudio(path)
	check(t, err)
	race.file = filepath.Join(t.TempDir(), "conflict.json")
	results := make(chan error, 2)
	for _, entry := range []StudioEntry{decision, competing} {
		go func() { results <- race.add(t.Context(), s, entry) }()
	}
	if (<-results == nil) == (<-results == nil) {
		t.Fatal("conflicting decisions")
	}
	check(t, s.Publish(t.Context(), decision))
	approved := p
	p.Action = "decline"
	if s.Publish(t.Context(), sign(p, a)) == nil {
		t.Fatal("changed completed decision")
	}
	reopened, err := OpenStudio(path)
	check(t, err)
	if len(reopened.Entries()) != 3 || len(reopened.markets) != 0 {
		t.Fatal("unbound listing or lost record")
	}

	approved.Action = "bind"
	approved.Parent = reopened.Entries()[2].ID
	bind := sign(approved, a)
	fixture := observedMarket{Snapshot{Name: approved.Title, Symbol: approved.Symbol, URI: "https://example.org/changed"}}
	if reopened.add(t.Context(), fixture, bind) == nil {
		t.Fatal("accepted changed metadata")
	}
	fixture.URI = approved.URL
	cancelGate := blockedInspector{fixture, make(chan struct{}, 1), make(chan struct{})}
	ctx, cancel := context.WithCancel(t.Context())
	cancelled := make(chan error, 1)
	go func() { cancelled <- reopened.add(ctx, cancelGate, bind) }()
	<-cancelGate.started
	cancel()
	close(cancelGate.release)
	if <-cancelled != context.Canceled || len(reopened.Entries()) != 3 {
		t.Fatal("cancelled bind")
	}
	gate := blockedInspector{fixture, make(chan struct{}, 2), make(chan struct{})}
	done := make(chan error, 2)
	for range 2 {
		go func() { done <- reopened.add(t.Context(), gate, bind) }()
	}
	<-gate.started
	<-gate.started
	if len(reopened.Entries()) != 3 {
		t.Fatal("premature bind")
	}
	close(gate.release)
	if (<-done == nil) == (<-done == nil) {
		t.Fatal("expected one bind")
	}
	if reopened.add(t.Context(), fixture, bind) == nil {
		t.Fatal("duplicate bind")
	}
	restored, err := OpenStudio(path)
	check(t, err)
	approved.Wallet = b.PublicKey().String()
	m, err := deployment(approved, original)
	check(t, err)
	if !restored.Listed(m) {
		t.Fatal("missing bound deployment after restart")
	}
	m.Mint = solana.NewWallet().PublicKey()
	if restored.Listed(m) {
		t.Fatal("copied mint accepted")
	}
}

type observedMarket struct{ Snapshot }

func (f observedMarket) Inspect(context.Context, Market) (Snapshot, error) { return f.Snapshot, nil }

type blockedInspector struct {
	observedMarket
	started, release chan struct{}
}

func (b blockedInspector) Inspect(ctx context.Context, m Market) (Snapshot, error) {
	b.started <- struct{}{}
	<-b.release
	return b.Snapshot, nil
}
