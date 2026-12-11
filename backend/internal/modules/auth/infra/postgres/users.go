// Package auth holds the PostgreSQL adapters of the auth domain's repository ports.
// It is the only place with the auth SQL. Import it as authpg.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/sahdoio/folego/backend/internal/modules/auth/domain"
)

// uniqueViolation is the PostgreSQL SQLSTATE of a broken unique constraint.
const uniqueViolation = "23505"

// Users implements domain.UserRepository on the users table.
type Users struct {
	db *sql.DB
}

var _ domain.UserRepository = (*Users)(nil)

// NewUsers returns the repository over db.
func NewUsers(db *sql.DB) *Users {
	return &Users{db: db}
}

// Create stores an account. The unique email index is the only duplicate gate, so
// concurrent sign-ups with one email create a single account.
func (u *Users) Create(ctx context.Context, user domain.NewUser) (*domain.User, error) {
	created := domain.User{Name: user.Name, Email: user.Email}
	err := u.db.QueryRowContext(ctx,
		`INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id, created_at`,
		user.Name, user.Email, user.PasswordHash,
	).Scan(&created.ID, &created.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return nil, domain.ErrEmailTaken
		}
		return nil, fmt.Errorf("postgres: insert user: %w", err)
	}

	return &created, nil
}

// FindByID returns the account with id, or nil when there is none.
func (u *Users) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	var user domain.User
	err := u.db.QueryRowContext(ctx,
		`SELECT id, name, email, created_at FROM users WHERE id = $1`, id,
	).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: find user: %w", err)
	}

	return &user, nil
}

// FindCredentials returns the credentials of an email, or nil when there is no account.
func (u *Users) FindCredentials(ctx context.Context, email string) (*domain.Credentials, error) {
	var credentials domain.Credentials
	err := u.db.QueryRowContext(ctx,
		`SELECT id, password FROM users WHERE email = $1`, email,
	).Scan(&credentials.UserID, &credentials.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: find credentials: %w", err)
	}

	return &credentials, nil
}
