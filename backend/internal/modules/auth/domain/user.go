package domain

import (
	"net/mail"
	"strings"
	"time"
)

// User is an account as the rest of the app sees it. The password hash never enters it.
type User struct {
	ID        int64
	Name      string
	Email     string
	CreatedAt time.Time
}

// NewUser is an account about to be stored, its password already hashed.
type NewUser struct {
	Name         string
	Email        string
	PasswordHash string
}

// Credentials are what sign-in checks a password against.
type Credentials struct {
	UserID       int64
	PasswordHash string
}

// NormalizeEmail gives one canonical form of an email: trimmed, lowercase.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidEmail accepts a bare, normalized address (no display name) with a dotted domain.
func ValidEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return false
	}
	at := strings.LastIndexByte(email, '@')

	return at > 0 && strings.Contains(email[at+1:], ".")
}
