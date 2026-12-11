package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/sahdoio/folego/backend/internal/modules/auth/domain"
)

// Sessions implements domain.SessionRepository on the sessions table. It stores token
// digests, never tokens.
type Sessions struct {
	db *sql.DB
}

var _ domain.SessionRepository = (*Sessions)(nil)

// NewSessions returns the repository over db.
func NewSessions(db *sql.DB) *Sessions {
	return &Sessions{db: db}
}

// Create records a session and sweeps the expired ones.
func (s *Sessions) Create(ctx context.Context, session domain.StoredSession, now time.Time) error {
	if _, err := s.db.ExecContext(ctx,
		`DELETE FROM sessions WHERE expires_at <= $1`, now); err != nil {
		return fmt.Errorf("postgres: sweep sessions: %w", err)
	}

	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		session.Digest, session.UserID, session.Expires); err != nil {
		return fmt.Errorf("postgres: insert session: %w", err)
	}

	return nil
}

// FindUserID returns the user of a session still valid at now; found is false otherwise.
func (s *Sessions) FindUserID(ctx context.Context, digest string, now time.Time) (userID int64, found bool, err error) {
	err = s.db.QueryRowContext(ctx,
		`SELECT user_id FROM sessions WHERE token_hash = $1 AND expires_at > $2`, digest, now,
	).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("postgres: find session: %w", err)
	}

	return userID, true, nil
}

// Delete removes a session; deleting one that does not exist is not an error.
func (s *Sessions) Delete(ctx context.Context, digest string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = $1`, digest); err != nil {
		return fmt.Errorf("postgres: delete session: %w", err)
	}

	return nil
}
