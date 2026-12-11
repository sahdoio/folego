package password

import (
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	h, err := New()
	if err != nil {
		t.Fatal(err)
	}

	hash, err := h.Hash("secret123")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=4,p=1$") || strings.Contains(hash, "secret123") {
		t.Fatalf("unexpected hash %q", hash)
	}
	if !h.Verify("secret123", hash) || h.Verify("secret124", hash) {
		t.Fatal("verify mismatch")
	}
	if h.Verify("x", "not-a-hash") || h.Verify("x", "$argon2id$v=19$m=1,t=1,p=1$$") {
		t.Fatal("a malformed hash must never match")
	}
}
