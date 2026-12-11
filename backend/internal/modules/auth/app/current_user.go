package app

import (
	"context"
	"time"

	"github.com/sahdoio/folego/backend/internal/modules/auth/domain"
)

// CurrentUser resolves the account signed in with a session token.
type CurrentUser struct {
	users    domain.UserRepository
	sessions domain.SessionRepository
	tokens   domain.TokenGenerator
	now      func() time.Time
}

// NewCurrentUser returns the use case.
func NewCurrentUser(users domain.UserRepository, sessions domain.SessionRepository, tokens domain.TokenGenerator, now func() time.Time) *CurrentUser {
	return &CurrentUser{users: users, sessions: sessions, tokens: tokens, now: now}
}

// Execute returns the account, or nil when the session is missing, expired, or its
// account is gone.
func (u *CurrentUser) Execute(ctx context.Context, sessionToken string) (*domain.User, error) {
	if sessionToken == "" {
		return nil, nil
	}

	userID, found, err := u.sessions.FindUserID(ctx, u.tokens.Digest(sessionToken), u.now())
	if err != nil || !found {
		return nil, err
	}

	return u.users.FindByID(ctx, userID)
}
