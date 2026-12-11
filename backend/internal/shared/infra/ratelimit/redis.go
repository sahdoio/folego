package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// hit increments the window counter, starts its expiry on the first hit (or when a
// counter lost it), and returns the count and the milliseconds left — atomically.
var hit = redis.NewScript(`
local count = redis.call('INCR', KEYS[1])
local ttl = redis.call('PTTL', KEYS[1])
if ttl < 0 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
  ttl = tonumber(ARGV[1])
end
return {count, ttl}
`)

// Redis is a Limiter shared by every process that uses the same Redis.
type Redis struct {
	client *redis.Client
	prefix string
}

// NewRedis returns a limiter whose keys start with prefix (for example "folego:ratelimit:").
func NewRedis(client *redis.Client, prefix string) *Redis {
	return &Redis{client: client, prefix: prefix}
}

// Allow implements Limiter.
func (r *Redis) Allow(ctx context.Context, key string, limit int, window time.Duration) (Decision, error) {
	result, err := hit.Run(ctx, r.client, []string{r.prefix + key}, window.Milliseconds()).Int64Slice()
	if err != nil {
		return Decision{}, fmt.Errorf("ratelimit: redis: %w", err)
	}
	if len(result) != 2 {
		return Decision{}, fmt.Errorf("ratelimit: redis: unexpected reply %v", result)
	}

	if int(result[0]) > limit {
		return Decision{RetryAfter: time.Duration(result[1]) * time.Millisecond}, nil
	}

	return Decision{Allowed: true}, nil
}
