package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	authapp "github.com/sahdoio/folego/backend/internal/modules/auth/app"
	"github.com/sahdoio/folego/backend/internal/modules/auth/domain"
)

func TestRegisterUser(t *testing.T) {
	ctx := context.Background()
	useCases, db := setup(t)

	user, err := useCases.RegisterUser.Execute(ctx, authapp.RegisterUserInput{
		Name: "  Ana ", Email: " Ana@Email.com ", Password: "secret123", PasswordConfirmation: "secret123",
	})
	if err != nil {
		t.Fatal(err)
	}
	if user.ID == 0 || user.Name != "Ana" || user.Email != "ana@email.com" || user.CreatedAt.IsZero() {
		t.Fatalf("unexpected user %+v", user)
	}

	var hash string
	if err := db.QueryRow(`SELECT password FROM users WHERE id = $1`, user.ID).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("password not stored as argon2id: %q", hash)
	}

	_, err = useCases.RegisterUser.Execute(ctx, authapp.RegisterUserInput{
		Name: "Ana 2", Email: "ANA@email.com", Password: "secret123", PasswordConfirmation: "secret123",
	})
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("want domain.ErrEmailTaken, got %v", err)
	}
}

func TestRegisterUserValidation(t *testing.T) {
	useCases, _ := setup(t)

	_, err := useCases.RegisterUser.Execute(context.Background(), authapp.RegisterUserInput{
		Name: "", Email: "x", Password: "123", PasswordConfirmation: "456",
	})
	assertFields(t, err, map[string]string{
		"name":                  "auth.name_required",
		"email":                 "auth.email_invalid",
		"password":              "auth.password_too_short",
		"password_confirmation": "auth.password_confirmation_mismatch",
	})

	_, err = useCases.RegisterUser.Execute(context.Background(), authapp.RegisterUserInput{
		Name: strings.Repeat("a", 121), Email: "a@b.com", Password: "12345678", PasswordConfirmation: "12345678",
	})
	assertFields(t, err, map[string]string{"name": "auth.name_too_long"})
}
