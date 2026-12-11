package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sahdoio/folego/backend/internal/shared/infra/ratelimit"
)

func TestClientIP(t *testing.T) {
	cases := []struct {
		remote, forwarded string
		trust             bool
		want              string
	}{
		{"203.0.113.9:5000", "", true, "203.0.113.9"},
		{"203.0.113.9:5000", "1.2.3.4", true, "203.0.113.9"},
		{"127.0.0.1:5000", "1.2.3.4", false, "127.0.0.1"},
		{"127.0.0.1:5000", "1.2.3.4, 198.51.100.7", true, "198.51.100.7"},
		{"10.0.0.2:5000", "198.51.100.7", true, "198.51.100.7"},
		{"[::1]:5000", "", true, "::1"},
	}
	for _, tc := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = tc.remote
		if tc.forwarded != "" {
			r.Header.Set("X-Forwarded-For", tc.forwarded)
		}
		if got := clientIP(r, tc.trust); got != tc.want {
			t.Errorf("%s / %q / trust=%v: want %s, got %s", tc.remote, tc.forwarded, tc.trust, tc.want, got)
		}
	}
}

func TestRequestIDIsEchoedOrCreated(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/health", nil)
	req.Header.Set("X-Request-ID", "abc-123")
	rec := httptest.NewRecorder()
	requestID(http.HandlerFunc(health)).ServeHTTP(rec, req)
	if got := rec.Header().Get("X-Request-ID"); got != "abc-123" {
		t.Fatalf("a sane caller id is kept, got %q", got)
	}

	req.Header.Set("X-Request-ID", "bad id\nwith newline")
	rec = httptest.NewRecorder()
	requestID(http.HandlerFunc(health)).ServeHTTP(rec, req)
	if got := rec.Header().Get("X-Request-ID"); got == "bad id\nwith newline" || len(got) != 16 {
		t.Fatalf("an unsafe caller id is replaced, got %q", got)
	}
}

func TestPanicBecomesGeneric500(t *testing.T) {
	boom := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()

	requestID(logRequests(recoverPanics(boom))).ServeHTTP(rec, req)

	if rec.Code != 500 || rec.Header().Get("Content-Type") != "application/problem+json" ||
		strings.Contains(rec.Body.String(), "boom") {
		t.Fatalf("want a generic 500 problem, got %d %s", rec.Code, rec.Body.String())
	}
}

// failingLimiter is a store that is down.
type failingLimiter struct{}

func (failingLimiter) Allow(context.Context, string, int, time.Duration) (ratelimit.Decision, error) {
	return ratelimit.Decision{}, errors.New("connection refused")
}

func TestThrottleFailsOpenWhenTheStoreIsDown(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	handler := throttle(failingLimiter{}, "login", 1, time.Minute, false, ok)

	for attempt := 1; attempt <= 3; attempt++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("POST", "/api/session", nil))
		if rec.Code != 204 {
			t.Fatalf("attempt %d: want 204, got %d", attempt, rec.Code)
		}
	}
}
