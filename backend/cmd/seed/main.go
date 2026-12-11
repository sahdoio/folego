// Command seed fills a development database with demo data. It is idempotent: running it
// twice changes nothing. The demo account is the only credential allowed in code.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/sahdoio/folego/backend/internal/modules/auth"
	authapp "github.com/sahdoio/folego/backend/internal/modules/auth/app"
	authdomain "github.com/sahdoio/folego/backend/internal/modules/auth/domain"
	"github.com/sahdoio/folego/backend/internal/shared/infra/postgres"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run() error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return fmt.Errorf("DATABASE_URL is not set: copy .env.example to .env (`make env`) and run through make")
	}

	ctx := context.Background()
	db, err := postgres.Open(ctx, url)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := postgres.RequireMigrated(ctx, db); err != nil {
		return err
	}

	authModule, err := auth.New(db)
	if err != nil {
		return err
	}

	return demoAccount(ctx, authModule.UseCases)
}

// demoAccount creates the documented local account demo@folego.app / folego123.
func demoAccount(ctx context.Context, useCases *authapp.UseCases) error {
	_, err := useCases.RegisterUser.Execute(ctx, authapp.RegisterUserInput{
		Name:                 "Demo Account",
		Email:                "demo@folego.app",
		Password:             "folego123",
		PasswordConfirmation: "folego123",
	})
	switch {
	case err == nil:
		slog.Info("demo account created", "email", "demo@folego.app")
	case errors.Is(err, authdomain.ErrEmailTaken):
		slog.Info("demo account already exists", "email", "demo@folego.app")
	default:
		return err
	}

	return nil
}
