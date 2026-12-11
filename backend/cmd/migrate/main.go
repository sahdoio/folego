// Command migrate manages the database schema with goose over the embedded migrations.
//
//	migrate up            apply every pending migration
//	migrate down          roll back the last migration
//	migrate status        list migrations and whether each is applied
//	migrate reset         roll back every migration
//	migrate fresh         reset, then up (drops all data)
//	migrate create NAME   write internal/shared/infra/postgres/migrations/NNNNN_NAME.sql
package main

import (
	"context"
	"fmt"
	"os"
	"regexp"

	"github.com/pressly/goose/v3"

	"github.com/sahdoio/folego/backend/internal/shared/infra/postgres"
)

const usage = "usage: migrate up | down | status | reset | fresh | create NAME"

var migrationName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf(usage)
	}

	if args[0] == "create" {
		if len(args) != 2 || !migrationName.MatchString(args[1]) {
			return fmt.Errorf("create needs a snake_case name, e.g. `make db-migration create_students`")
		}
		goose.SetSequential(true)
		return goose.Create(nil, postgres.MigrationsDir, args[1], "sql")
	}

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

	provider, err := postgres.Migrator(db)
	if err != nil {
		return err
	}

	var results []*goose.MigrationResult
	switch args[0] {
	case "up":
		results, err = provider.Up(ctx)
	case "down":
		var result *goose.MigrationResult
		if result, err = provider.Down(ctx); result != nil {
			results = append(results, result)
		}
	case "reset":
		results, err = provider.DownTo(ctx, 0)
	case "fresh":
		if results, err = provider.DownTo(ctx, 0); err == nil {
			var up []*goose.MigrationResult
			up, err = provider.Up(ctx)
			results = append(results, up...)
		}
	case "status":
		return status(ctx, provider)
	default:
		return fmt.Errorf(usage)
	}

	for _, result := range results {
		fmt.Println(result)
	}
	if err == nil && len(results) == 0 {
		fmt.Println("nothing to do")
	}

	return err
}

func status(ctx context.Context, provider *goose.Provider) error {
	statuses, err := provider.Status(ctx)
	if err != nil {
		return err
	}
	for _, s := range statuses {
		applied := "pending"
		if s.State == goose.StateApplied {
			applied = "applied " + s.AppliedAt.Format("2006-01-02 15:04:05")
		}
		fmt.Printf("%-40s %s\n", s.Source.Path, applied)
	}

	return nil
}
