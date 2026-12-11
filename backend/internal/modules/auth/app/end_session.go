package app

import (
	"context"

	"github.com/sahdoio/folego/backend/internal/modules/auth/domain"
)

// EndSession closes a session.
type EndSession struct {
	sessions domain.SessionRepository
	tokens   domain.TokenGenerator
}

// NewEndSession returns the use case.
func NewEndSession(sessions domain.SessionRepository, tokens domain.TokenGenerator) *EndSession {
	return &EndSession{sessions: sessions, tokens: tokens}
}

// Execute removes the session of sessionToken. An empty or unknown token is not an error.
func (u *EndSession) Execute(ctx context.Context, sessionToken string) error {
	if sessionToken == "" {
		return nil
	}

	return u.sessions.Delete(ctx, u.tokens.Digest(sessionToken))
}
