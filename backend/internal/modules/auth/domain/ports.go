package domain

import (
	"context"
	"time"
)

// Ports of the auth domain. Use cases depend on these interfaces; adapters in infra
// implement them (infra/postgres, infra/password, infra/token) and the module facade
// (modules/auth) wires them together.

// UserRepository stores accounts.
type UserRepository interface {
	// Create stores a new account. It returns ErrEmailTaken when the email is taken.
	Create(ctx context.Context, user NewUser) (*User, error)
	// FindByID returns the account with id, or nil when there is none.
	FindByID(ctx context.Context, id int64) (*User, error)
	// FindCredentials returns the credentials of an email, or nil when there is no account.
	FindCredentials(ctx context.Context, email string) (*Credentials, error)
}

// SessionRepository stores sessions by token digest.
type SessionRepository interface {
	// Create stores a session and drops those already expired at now.
	Create(ctx context.Context, session StoredSession, now time.Time) error
	// FindUserID returns the user of a session still valid at now; found is false otherwise.
	FindUserID(ctx context.Context, digest string, now time.Time) (userID int64, found bool, err error)
	// Delete removes a session; deleting one that does not exist is not an error.
	Delete(ctx context.Context, digest string) error
}

// PasswordHasher hashes and verifies passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, hash string) bool
	// Burn costs as much as Verify, so a missing account answers as slowly as a wrong password.
	Burn(password string)
}

// TokenGenerator creates opaque session tokens and the digest stored in their place.
type TokenGenerator interface {
	New() (string, error)
	Digest(token string) string
}
