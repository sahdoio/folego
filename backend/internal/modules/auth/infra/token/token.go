// Package token creates opaque session tokens and the digest stored in their place.
// Generator is the adapter of the auth.TokenGenerator port.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// Generator implements auth.TokenGenerator.
type Generator struct{}

// New returns a random 256-bit token, URL-safe base64.
func (Generator) New() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("token: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// Digest is the stored form of a token: its SHA-256, hex encoded.
func (Generator) Digest(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
