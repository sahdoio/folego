package app

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/sahdoio/folego/backend/internal/modules/auth/domain"
	"github.com/sahdoio/folego/backend/internal/shared/domain/validation"
)

// RegisterUserInput is what a sign-up form sends.
type RegisterUserInput struct {
	Name                 string
	Email                string
	Password             string
	PasswordConfirmation string
}

// RegisterUser creates an account.
type RegisterUser struct {
	users  domain.UserRepository
	hasher domain.PasswordHasher
}

// NewRegisterUser returns the use case.
func NewRegisterUser(users domain.UserRepository, hasher domain.PasswordHasher) *RegisterUser {
	return &RegisterUser{users: users, hasher: hasher}
}

// Execute validates the input and creates the account. It returns *validation.Error when
// a field breaks a rule and domain.ErrEmailTaken when the email is already registered.
func (u *RegisterUser) Execute(ctx context.Context, in RegisterUserInput) (*domain.User, error) {
	name := strings.TrimSpace(in.Name)
	email := domain.NormalizeEmail(in.Email)

	fields := validation.Fields{}
	switch {
	case name == "":
		fields.Add("name", "auth.name_required")
	case utf8.RuneCountInString(name) > 120:
		fields.Add("name", "auth.name_too_long")
	}
	if !domain.ValidEmail(email) {
		fields.Add("email", "auth.email_invalid")
	}
	if utf8.RuneCountInString(in.Password) < 8 {
		fields.Add("password", "auth.password_too_short")
	}
	if in.PasswordConfirmation != in.Password {
		fields.Add("password_confirmation", "auth.password_confirmation_mismatch")
	}
	if err := fields.Err(); err != nil {
		return nil, err
	}

	hash, err := u.hasher.Hash(in.Password)
	if err != nil {
		return nil, err
	}

	return u.users.Create(ctx, domain.NewUser{Name: name, Email: email, PasswordHash: hash})
}
