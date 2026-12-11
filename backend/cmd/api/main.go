// Command api serves the Fôlego REST API. It expects a migrated database
// (`make db-migrate`) and a reachable Redis.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/sahdoio/folego/backend/internal/modules/auth"
	"github.com/sahdoio/folego/backend/internal/shared/infra/httpserver"
	"github.com/sahdoio/folego/backend/internal/shared/infra/postgres"
	"github.com/sahdoio/folego/backend/internal/shared/infra/ratelimit"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr := env("ADDR", ":8090")
	databaseURL, err := required("DATABASE_URL")
	if err != nil {
		return err
	}
	redisURL, err := required("REDIS_URL")
	if err != nil {
		return err
	}

	db, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := postgres.RequireMigrated(ctx, db); err != nil {
		return err
	}

	redisOptions, err := redis.ParseURL(redisURL)
	if err != nil {
		return fmt.Errorf("REDIS_URL: %w", err)
	}
	cache := redis.NewClient(redisOptions)
	defer cache.Close()
	if err := cache.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis: ping: %w", err)
	}

	authModule, err := auth.New(db)
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr: addr,
		Handler: httpserver.New(httpserver.Options{
			TrustProxy: env("TRUST_PROXY", "0") == "1",
			Limiter:    ratelimit.NewRedis(cache, "folego:ratelimit:"),
		}, authModule),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errs := make(chan error, 1)
	go func() {
		slog.Info("api listening", "addr", addr)
		errs <- server.ListenAndServe()
	}()

	select {
	case err := <-errs:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}

	return fallback
}

func required(key string) (string, error) {
	if value := os.Getenv(key); value != "" {
		return value, nil
	}

	return "", fmt.Errorf("%s is not set: copy .env.example to .env (`make env`) and run through make", key)
}
