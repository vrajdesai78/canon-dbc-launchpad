package launch

import (
	"context"
	"os"
	"testing"
	"time"
)

func verifyService(t *testing.T) (context.Context, *Service) {
	url := os.Getenv("CANON_VERIFY_RPC")
	if url == "" {
		t.Skip("set CANON_VERIFY_RPC for read-only verification")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	t.Cleanup(cancel)
	s, err := Open(ctx, url)
	check(t, err)
	t.Cleanup(s.Close)
	return ctx, s
}

// TestDiscoverMigration finds a known migration without being given its signature.
func TestDiscoverMigration(t *testing.T) {
	ctx, s := verifyService(t)
	rows, err := Catalog()
	check(t, err)
	sig, err := s.Migration(ctx, rows[0])
	check(t, err)
	if sig.String() != "5GaNvKjyCWj9deQGppc7X9tFaurjVQcUxKN48j4BxTYTAs8kCgvTkfT5TZNKxpfmxEhfHWy56JTepvasmRHEaWzH" {
		t.Fatal(sig)
	}
	proof, err := s.positions(ctx, rows[0], "")
	check(t, err)
	if proof.Migration != sig {
		t.Fatal(proof.Migration)
	}
}
