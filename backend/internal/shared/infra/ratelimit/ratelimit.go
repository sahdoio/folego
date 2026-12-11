// Package ratelimit counts hits per key in fixed windows. Redis is the store the API runs
// with, so every API process shares the same budget; Memory serves tests and tools.
package ratelimit

import (
	"context"
	"time"
)

// Decision is the outcome of one hit.
type Decision struct {
	Allowed bool
	// RetryAfter is how long until the window resets; zero when Allowed.
	RetryAfter time.Duration
}

// Limiter counts one hit for key and decides whether it stays within limit per window.
type Limiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (Decision, error)
}
