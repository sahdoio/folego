package token

import "testing"

func TestNewAndDigest(t *testing.T) {
	var g Generator
	a, err := g.New()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := g.New()
	if a == b || len(a) != 43 {
		t.Fatalf("tokens must be random 256-bit values: %q %q", a, b)
	}
	if g.Digest(a) != g.Digest(a) || g.Digest(a) == g.Digest(b) || len(g.Digest(a)) != 64 {
		t.Fatal("digest must be a deterministic SHA-256 hex")
	}
}
