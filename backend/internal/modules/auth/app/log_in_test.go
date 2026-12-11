package app_test

import (
	"context"
	"errors"
	"testing"

	authapp "github.com/sahdoio/folego/backend/internal/modules/auth/app"
	"github.com/sahdoio/folego/backend/internal/modules/auth/domain"
)

func TestLogIn(t *testing.T) {
	ctx := context.Background()
	useCases, _ := setup(t)
	if _, err := useCases.RegisterUser.Execute(ctx, authapp.RegisterUserInput{
		Name: "Ana", Email: "ana@email.com", Password: "secret123", PasswordConfirmation: "secret123",
	}); err != nil {
		t.Fatal(err)
	}

	user, err := useCases.LogIn.Execute(ctx, authapp.LogInInput{Email: " ANA@email.com", Password: "secret123"})
	if err != nil || user.Email != "ana@email.com" {
		t.Fatalf("log in: %v %+v", err, user)
	}

	for _, email := range []string{"ana@email.com", "nobody@email.com"} {
		if _, err := useCases.LogIn.Execute(ctx, authapp.LogInInput{Email: email, Password: "wrong123"}); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Errorf("%s: want domain.ErrInvalidCredentials, got %v", email, err)
		}
	}

	_, err = useCases.LogIn.Execute(ctx, authapp.LogInInput{})
	assertFields(t, err, map[string]string{
		"email":    "auth.email_required",
		"password": "auth.password_required",
	})
}
