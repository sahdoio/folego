package postgres_test

import (
	"context"
	"testing"

	"github.com/sahdoio/folego/backend/internal/shared/infra/postgres"
	"github.com/sahdoio/folego/backend/internal/shared/infra/postgres/postgrestest"
)

func TestMigrationsGoUpDownAndUpAgain(t *testing.T) {
	ctx := context.Background()
	db := postgrestest.New(t) // already migrated up

	if err := postgres.RequireMigrated(ctx, db); err != nil {
		t.Fatalf("after up: %v", err)
	}

	provider, err := postgres.Migrator(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 0); err != nil {
		t.Fatalf("every migration must roll back: %v", err)
	}
	if err := postgres.RequireMigrated(ctx, db); err == nil {
		t.Fatal("after down, the schema must report pending migrations")
	}

	if err := postgres.Migrate(ctx, db); err != nil {
		t.Fatalf("up after down: %v", err)
	}
	if err := postgres.Migrate(ctx, db); err != nil {
		t.Fatalf("a second up must be a no-op: %v", err)
	}
}
