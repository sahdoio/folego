package app_test

import (
	"context"
	"testing"
	"time"

	authapp "github.com/sahdoio/folego/backend/internal/modules/auth/app"
	"github.com/sahdoio/folego/backend/internal/modules/auth/domain"
)

func TestSessionLifecycle(t *testing.T) {
	ctx := context.Background()
	useCases, db := setup(t)
	user, err := useCases.RegisterUser.Execute(ctx, authapp.RegisterUserInput{
		Name: "Ana", Email: "ana@email.com", Password: "secret123", PasswordConfirmation: "secret123",
	})
	if err != nil {
		t.Fatal(err)
	}

	session, err := useCases.StartSession.Execute(ctx, user.ID)
	if err != nil || session.Token == "" || time.Until(session.Expires) < domain.SessionTTL-time.Minute {
		t.Fatalf("start: %v %+v", err, session)
	}

	current, err := useCases.CurrentUser.Execute(ctx, session.Token)
	if err != nil || current == nil || current.ID != user.ID {
		t.Fatalf("current: %v %+v", err, current)
	}

	var stored string
	if err := db.QueryRow(`SELECT token_hash FROM sessions`).Scan(&stored); err != nil || stored == session.Token {
		t.Fatalf("the token must be stored as a digest: %v", err)
	}

	if err := useCases.EndSession.Execute(ctx, session.Token); err != nil {
		t.Fatal(err)
	}
	if current, _ := useCases.CurrentUser.Execute(ctx, session.Token); current != nil {
		t.Fatal("the session must be over")
	}
	if err := useCases.EndSession.Execute(ctx, session.Token); err != nil {
		t.Fatal("ending a session twice must be fine")
	}
	if current, err := useCases.CurrentUser.Execute(ctx, ""); err != nil || current != nil {
		t.Fatal("no token means no user")
	}
}

func TestCurrentUserExpiredSession(t *testing.T) {
	ctx := context.Background()
	clock := time.Now()
	useCases, _ := setup(t, func() time.Time { return clock })
	user, _ := useCases.RegisterUser.Execute(ctx, authapp.RegisterUserInput{
		Name: "Ana", Email: "ana@email.com", Password: "secret123", PasswordConfirmation: "secret123",
	})
	session, _ := useCases.StartSession.Execute(ctx, user.ID)

	clock = clock.Add(domain.SessionTTL + time.Hour)
	if current, _ := useCases.CurrentUser.Execute(ctx, session.Token); current != nil {
		t.Fatal("an expired session must not resolve")
	}
}

func TestCurrentUserRemovedAccount(t *testing.T) {
	ctx := context.Background()
	useCases, db := setup(t)
	user, _ := useCases.RegisterUser.Execute(ctx, authapp.RegisterUserInput{
		Name: "Ana", Email: "ana@email.com", Password: "secret123", PasswordConfirmation: "secret123",
	})
	session, _ := useCases.StartSession.Execute(ctx, user.ID)

	if _, err := db.Exec(`DELETE FROM users WHERE id = $1`, user.ID); err != nil {
		t.Fatal(err)
	}
	if current, err := useCases.CurrentUser.Execute(ctx, session.Token); err != nil || current != nil {
		t.Fatalf("removed account: %v %+v", err, current)
	}
}
