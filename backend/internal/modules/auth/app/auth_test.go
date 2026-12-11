package app_test

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/sahdoio/folego/backend/internal/modules/auth"
	authapp "github.com/sahdoio/folego/backend/internal/modules/auth/app"
	"github.com/sahdoio/folego/backend/internal/shared/domain/validation"
	"github.com/sahdoio/folego/backend/internal/shared/infra/postgres/postgrestest"
)

// setup returns the domain's use cases wired to the real adapters over a fresh, migrated
// PostgreSQL schema. now, when given, replaces the clock.
func setup(t *testing.T, now ...func() time.Time) (*authapp.UseCases, *sql.DB) {
	t.Helper()
	db := postgrestest.New(t)

	deps, err := auth.Deps(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(now) > 0 {
		deps.Now = now[0]
	}

	return authapp.New(deps), db
}

// assertFields checks that a validation error maps each field to exactly one key.
func assertFields(t *testing.T, err error, want map[string]string) {
	t.Helper()
	var invalid *validation.Error
	if !errors.As(err, &invalid) {
		t.Fatalf("want *validation.Error, got %v", err)
	}
	if len(invalid.Fields) != len(want) {
		t.Errorf("want %d invalid fields, got %v", len(want), invalid.Fields)
	}
	for field, key := range want {
		if got := invalid.Fields[field]; len(got) != 1 || got[0] != key {
			t.Errorf("%s: want [%s], got %v", field, key, got)
		}
	}
}
