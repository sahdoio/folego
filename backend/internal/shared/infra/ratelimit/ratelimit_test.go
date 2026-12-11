package ratelimit

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// exercise checks the behaviour every Limiter shares.
func exercise(t *testing.T, limiter Limiter) {
	t.Helper()
	ctx := context.Background()

	for hit := 1; hit <= 3; hit++ {
		decision, err := limiter.Allow(ctx, "login:203.0.113.9", 3, time.Minute)
		if err != nil || !decision.Allowed {
			t.Fatalf("hit %d must pass: %+v %v", hit, decision, err)
		}
	}

	decision, err := limiter.Allow(ctx, "login:203.0.113.9", 3, time.Minute)
	if err != nil || decision.Allowed || decision.RetryAfter <= 0 || decision.RetryAfter > time.Minute {
		t.Fatalf("the 4th hit must be refused with a retry within the window: %+v %v", decision, err)
	}

	if decision, _ := limiter.Allow(ctx, "login:198.51.100.7", 3, time.Minute); !decision.Allowed {
		t.Fatal("another key has its own budget")
	}
}

func TestMemory(t *testing.T) {
	limiter := NewMemory()
	exercise(t, limiter)

	limiter.now = func() time.Time { return time.Now().Add(2 * time.Minute) }
	if decision, _ := limiter.Allow(context.Background(), "login:203.0.113.9", 3, time.Minute); !decision.Allowed {
		t.Fatal("a new window starts a new budget")
	}
}

func TestRedis(t *testing.T) {
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Fatal("TEST_REDIS_URL is not set: run the tests with `make test`")
	}
	options, err := redis.ParseURL(url)
	if err != nil {
		t.Fatal(err)
	}
	client := redis.NewClient(options)
	t.Cleanup(func() { client.Close() })

	suffix := make([]byte, 6)
	rand.Read(suffix)
	prefix := "test:" + hex.EncodeToString(suffix) + ":"
	t.Cleanup(func() {
		ctx := context.Background()
		keys, _ := client.Keys(ctx, prefix+"*").Result()
		if len(keys) > 0 {
			client.Del(ctx, keys...)
		}
	})

	exercise(t, NewRedis(client, prefix))
}
