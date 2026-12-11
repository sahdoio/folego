package ratelimit

import (
	"context"
	"sync"
	"time"
)

// Memory is a Limiter held in this process. It does not share counts between processes.
type Memory struct {
	now func() time.Time

	mu      sync.Mutex
	windows map[string]*memoryWindow
}

type memoryWindow struct {
	count int
	reset time.Time
}

// NewMemory returns an empty in-process limiter.
func NewMemory() *Memory {
	return &Memory{now: time.Now, windows: map[string]*memoryWindow{}}
}

// Allow implements Limiter.
func (m *Memory) Allow(_ context.Context, key string, limit int, window time.Duration) (Decision, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.now()
	if len(m.windows) > 10_000 {
		for k, w := range m.windows {
			if !now.Before(w.reset) {
				delete(m.windows, k)
			}
		}
	}

	w, ok := m.windows[key]
	if !ok || !now.Before(w.reset) {
		w = &memoryWindow{reset: now.Add(window)}
		m.windows[key] = w
	}
	w.count++

	if w.count > limit {
		return Decision{RetryAfter: w.reset.Sub(now)}, nil
	}

	return Decision{Allowed: true}, nil
}
