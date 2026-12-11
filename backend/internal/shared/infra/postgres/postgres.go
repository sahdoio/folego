// Package postgres opens the PostgreSQL connection pool and runs the embedded goose
// migrations (migrations/NNNNN_name.sql, each with an Up and a Down section).
package postgres

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
	"github.com/pressly/goose/v3"
)

// MigrationsDir is where `make db-migration` writes new files, relative to backend/.
const MigrationsDir = "internal/shared/infra/postgres/migrations"

//go:embed migrations/*.sql
var migrations embed.FS

// Open connects to the database at url (postgres://user:pass@host:port/name?sslmode=…)
// and checks that it answers.
func Open(ctx context.Context, url string) (*sql.DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, fmt.Errorf("database: open: %w", err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxIdleTime(5 * time.Minute)

	ping, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(ping); err != nil {
		db.Close()
		return nil, fmt.Errorf("database: ping: %w", err)
	}

	return db, nil
}

// Migrator returns the goose provider over the embedded migrations.
func Migrator(db *sql.DB) (*goose.Provider, error) {
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return nil, fmt.Errorf("database: migrations: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db, files)
	if err != nil {
		return nil, fmt.Errorf("database: migrator: %w", err)
	}

	return provider, nil
}

// Migrate applies every pending migration.
func Migrate(ctx context.Context, db *sql.DB) error {
	provider, err := Migrator(db)
	if err != nil {
		return err
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("database: migrate: %w", err)
	}

	return nil
}

// RequireMigrated fails when a migration has not been applied yet, so the API never
// serves an outdated schema.
func RequireMigrated(ctx context.Context, db *sql.DB) error {
	provider, err := Migrator(db)
	if err != nil {
		return err
	}
	pending, err := provider.HasPending(ctx)
	if err != nil {
		return fmt.Errorf("database: check migrations: %w", err)
	}
	if pending {
		return fmt.Errorf("database: pending migrations, run `make db-migrate`")
	}

	return nil
}
