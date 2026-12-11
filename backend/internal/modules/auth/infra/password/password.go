// Package password hashes and verifies passwords with argon2id, in PHC string format.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Policy: 64 MiB, 4 passes, 1 lane.
const (
	memory  = 64 * 1024
	passes  = 4
	threads = 1
	keyLen  = 32
	saltLen = 16
)

// Hasher hashes and verifies passwords. Its decoy hash lets callers spend the same time
// on an unknown account as on a known one.
type Hasher struct {
	decoy string
}

// New returns a Hasher with its decoy hash computed up front (one argon2id run).
func New() (*Hasher, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return nil, fmt.Errorf("password: decoy: %w", err)
	}
	h := &Hasher{}
	decoy, err := h.Hash(hex.EncodeToString(raw))
	if err != nil {
		return nil, err
	}
	h.decoy = decoy

	return h, nil
}

// Hash returns $argon2id$v=19$m=65536,t=4,p=1$<salt>$<key> with a fresh salt.
func (h *Hasher) Hash(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("password: salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, passes, memory, threads, keyLen)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memory, passes, threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// Verify reports whether password matches encoded, reading the cost parameters from the
// hash itself. A malformed hash never matches.
func (h *Hasher) Verify(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false
	}

	var mem, time uint32
	var lanes uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &mem, &time, &lanes); err != nil {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false
	}

	got := argon2.IDKey([]byte(password), salt, time, mem, lanes, uint32(len(want)))

	return subtle.ConstantTimeCompare(got, want) == 1
}

// Burn verifies password against the decoy hash and always fails: it costs what a real
// verification costs, so timing does not reveal whether an account exists.
func (h *Hasher) Burn(password string) {
	h.Verify(password, h.decoy)
}
