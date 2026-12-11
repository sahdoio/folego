package app

import (
	"context"
	"time"

	"github.com/sahdoio/folego/backend/internal/modules/auth/domain"
)

// StartSession opens a session for a user.
type StartSession struct {
	sessions domain.SessionRepository
	tokens   domain.TokenGenerator
	now      func() time.Time
}

// NewStartSession returns the use case.
func NewStartSession(sessions domain.SessionRepository, tokens domain.TokenGenerator, now func() time.Time) *StartSession {
	return &StartSession{sessions: sessions, tokens: tokens, now: now}
}

// Execute creates a session for userID; only the token's digest is stored.
func (u *StartSession) Execute(ctx context.Context, userID int64) (*domain.Session, error) {
	value, err := u.tokens.New()
	if err != nil {
		return nil, err
	}
	now := u.now()
	expires := now.Add(domain.SessionTTL)

	stored := domain.StoredSession{Digest: u.tokens.Digest(value), UserID: userID, Expires: expires}
	if err := u.sessions.Create(ctx, stored, now); err != nil {
		return nil, err
	}

	return &domain.Session{Token: value, Expires: expires}, nil
}
