package app

import (
	"context"

	"github.com/sahdoio/folego/backend/internal/modules/auth/domain"
	"github.com/sahdoio/folego/backend/internal/shared/domain/validation"
)

// LogInInput is what a sign-in form sends.
type LogInInput struct {
	Email    string
	Password string
}

// LogIn verifies an email and password.
type LogIn struct {
	users  domain.UserRepository
	hasher domain.PasswordHasher
}

// NewLogIn returns the use case.
func NewLogIn(users domain.UserRepository, hasher domain.PasswordHasher) *LogIn {
	return &LogIn{users: users, hasher: hasher}
}

// Execute returns the account behind the credentials. Every mismatch is
// domain.ErrInvalidCredentials, and an unknown email still costs one hash verification,
// so neither the answer nor its timing reveals whether the account exists.
func (u *LogIn) Execute(ctx context.Context, in LogInInput) (*domain.User, error) {
	email := domain.NormalizeEmail(in.Email)

	fields := validation.Fields{}
	if email == "" {
		fields.Add("email", "auth.email_required")
	}
	if in.Password == "" {
		fields.Add("password", "auth.password_required")
	}
	if err := fields.Err(); err != nil {
		return nil, err
	}

	credentials, err := u.users.FindCredentials(ctx, email)
	if err != nil {
		return nil, err
	}
	if credentials == nil {
		u.hasher.Burn(in.Password)
		return nil, domain.ErrInvalidCredentials
	}
	if !u.hasher.Verify(in.Password, credentials.PasswordHash) {
		return nil, domain.ErrInvalidCredentials
	}

	user, err := u.users.FindByID(ctx, credentials.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, domain.ErrInvalidCredentials
	}

	return user, nil
}
