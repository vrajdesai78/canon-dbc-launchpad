package launch

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
)

// StudioEntry preserves the exact signed UTF-8 message for independent verification.
type StudioEntry struct {
	ID        string           `json:"id"`
	Message   string           `json:"message"`
	Signature solana.Signature `json:"signature"`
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

const prefix = "Canon v1 • Solana Devnet • Public record • 80% builder / 20% artist\n"

var localMetadata = regexp.MustCompile("^ipfs://bafkrei[a-z2-7]{52}$")
var ticker = regexp.MustCompile("^[A-Z0-9]{1,10}$")

// Studio stores public records for a single local API instance.
type Studio struct {
	mu      sync.RWMutex
	file    string
	entries []StudioEntry
	notes   map[string]note
	closed  map[string]bool
	parents []Market
	markets []Market
}

type inspector interface {
	Inspect(context.Context, Market) (Snapshot, error)
}

func (s *Studio) validate(live bool, e StudioEntry) (note, *Market, error) {
	bad := Invalid("invalid or outdated Studio record")
	var n note
	body, ok := strings.CutPrefix(e.Message, prefix)
	if !ok || json.Unmarshal([]byte(body), &n) != nil {
		return n, nil, bad
	}
	// Require canonical field names and order. Do not sign ambiguous JSON.
	canonical, _ := json.MarshalIndent(n, "", "  ")
	if body != string(canonical) {
		return n, nil, bad
	}
	wallet, err := solana.PublicKeyFromBase58(n.Wallet)
	if err != nil || !ed25519.Verify(wallet[:], []byte(e.Message), e.Signature[:]) {
		return n, nil, Invalid("wallet signature did not match")
	}
	if _, exists := s.notes[e.ID]; exists {
		return n, nil, Invalid("record already saved")
	}
	u, err := url.Parse(n.URL)
	validURL := err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && len(n.URL) <= 200
	validText := strings.TrimSpace(n.Title) != "" && strings.TrimSpace(n.Details) != "" && len(n.Details) <= 2400
	parent, exists := s.notes[n.Parent]
	if n.Action == "original" && n.Parent == "" && n.Mint == "" && n.Config == "" && n.Symbol == "" && n.Deadline == "" && validText && validURL && len(n.Title) <= 120 {
		return n, nil, nil
	}
	if !exists || s.closed[n.Parent] {
		return n, nil, bad
	}
	if n.Action == "proposal" && parent.Action == "original" && validText && (validURL || localMetadata.MatchString(n.URL)) && len(n.Title) <= 32 && ticker.MatchString(n.Symbol) && n.Wallet != parent.Wallet {
		m, err := deployment(n, parent)
		until, dErr := time.Parse(time.RFC3339, n.Deadline)
		if err != nil || dErr != nil || (live && (until.Before(time.Now()) || until.After(time.Now().Add(8*24*time.Hour)))) {
			return n, nil, bad
		}
		for _, other := range s.notes {
			if other.Action == "proposal" && (other.Config == n.Config || other.Mint == n.Mint) {
				return n, nil, bad
			}
		}
		rows, _ := Catalog()
		for _, row := range rows {
			if row.Mint == m.Mint || row.Config == m.Config {
				return n, nil, bad
			}
		}
		return n, nil, nil
	}
	proposal := parent
	if n.Action == "bind" && parent.Action == "approve" {
		proposal = s.notes[parent.Parent]
	} else if (n.Action != "approve" && n.Action != "decline") || parent.Action != "proposal" {
		return n, nil, bad
	}
	original := s.notes[proposal.Parent]
	until, _ := time.Parse(time.RFC3339, proposal.Deadline)
	if n.Wallet != original.Wallet || n.Config != proposal.Config || n.Mint != proposal.Mint || n.Title != proposal.Title || n.Deadline != proposal.Deadline || n.URL != proposal.URL || n.Symbol != proposal.Symbol || n.Details != proposal.Details || (live && time.Now().After(until)) {
		return n, nil, bad
	}
	if n.Action != "bind" {
		return n, nil, nil
	}
	m, err := deployment(proposal, original)
	if err != nil {
		return n, nil, bad
	}
	return n, &m, nil
}
func deployment(p, o note) (Market, error) {
	var m Market
	for dest, value := range map[*solana.PublicKey]string{&m.Builder: p.Wallet, &m.Artist: o.Wallet, &m.Mint: p.Mint, &m.Config: p.Config} {
		k, err := solana.PublicKeyFromBase58(value)
		if err != nil {
			return m, err
		}
		*dest = k
	}
	return m, m.validate()
}

// OpenStudio replays signed records from the local journal.
func OpenStudio(path string) (*Studio, error) {
	s := &Studio{file: path, entries: []StudioEntry{}, notes: map[string]note{}, closed: map[string]bool{}}
	if err := s.loadParents(); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []StudioEntry
	if err = json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	for _, e := range entries {
		if err = s.add(context.Background(), nil, e); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Publish verifies the signer, preceding records and final chain identity.
func (svc *Service) Publish(ctx context.Context, e StudioEntry) error {
	s := svc.Studio
	return s.add(ctx, svc, e)
}
func (s *Studio) add(ctx context.Context, svc inspector, e StudioEntry) error {
	hash := sha256.Sum256([]byte(e.Message))
	e.ID = hex.EncodeToString(hash[:])
	s.mu.Lock()
	n, m, err := s.validate(svc != nil, e)
	if err == nil && m != nil && svc != nil {
		s.mu.Unlock()
		v, inspectErr := svc.Inspect(ctx, *m)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if inspectErr != nil || v.Name != n.Title || v.Symbol != n.Symbol || v.URI != n.URL {
			return Invalid("deployment does not match the signed proposal or is still confirming")
		}
		s.mu.Lock()
		n, m, err = s.validate(svc != nil, e)
	}
	defer s.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return err
	}
	entries := append(s.entries, e)
	if svc != nil {
		data, err := json.Marshal(entries)
		if err != nil {
			return err
		}
		if err = os.WriteFile(s.file+".tmp", data, 0600); err != nil {
			return err
		}
		if ctx.Err() != nil {
			os.Remove(s.file + ".tmp")
			return ctx.Err()
		}
		if err = os.Rename(s.file+".tmp", s.file); err != nil {
			return err
		}
	}
	s.entries = entries
	s.notes[e.ID] = n
	if n.Action != "proposal" && n.Parent != "" {
		s.closed[n.Parent] = true
	}
	if m != nil {
		s.markets = append(s.markets, *m)
	}
	return nil
}

// Entries returns a snapshot of public signed messages.
func (s *Studio) Entries() []StudioEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]StudioEntry{}, s.entries...)
}

// Markets lists the embedded public catalog and later parent-v1 listings.
// Artist-bound studio markets and earlier quote tokens stay off the public list.
func (svc *Service) Markets() ([]Market, error) {
	rows, err := Catalog()
	if err != nil || svc.Studio == nil {
		return rows, err
	}
	svc.Studio.mu.RLock()
	defer svc.Studio.mu.RUnlock()
	listed := append([]Market{}, rows...)
	seen := map[solana.PublicKey]bool{}
	for _, m := range listed {
		seen[m.Mint] = true
	}
	for _, m := range svc.Studio.parents {
		if seen[m.Mint] || !CurrentParent(m.QuoteMint) {
			continue
		}
		listed = append(listed, m)
		seen[m.Mint] = true
	}
	return listed, nil
}

// Listed reports whether the artist signed this deployment after inspection.
func (s *Studio) Listed(m Market) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, row := range s.markets {
		if row == m {
			return true
		}
	}
	return false
}
