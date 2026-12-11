package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/sahdoio/folego/backend/internal/shared/infra/ratelimit"
)

// RequireJSON refuses writes that are not application/json: a cross-site HTML form
// cannot send that type without a CORS preflight, which this API never allows.
func RequireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		kind := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
		if !strings.HasPrefix(kind, "application/json") {
			WriteProblem(w, r, http.StatusUnsupportedMediaType, "http.unsupported_media_type", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// throttle answers 429 with Retry-After once a client spends limit hits per window on
// scope. When the limiter's store fails, the request passes and the failure is logged:
// a Redis outage must not take sign-in down with it.
func throttle(limiter ratelimit.Limiter, scope string, limit int, window time.Duration, trustProxy bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		decision, err := limiter.Allow(r.Context(), scope+":"+clientIP(r, trustProxy), limit, window)
		if err != nil {
			slog.Error("rate limit unavailable", "scope", scope, "request_id", requestIDFrom(r.Context()), "err", err)
			next.ServeHTTP(w, r)
			return
		}
		if !decision.Allowed {
			seconds := int(decision.RetryAfter.Round(time.Second) / time.Second)
			w.Header().Set("Retry-After", strconv.Itoa(max(seconds, 1)))
			WriteProblem(w, r, http.StatusTooManyRequests, "http.too_many_requests", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP is the peer address. Only with trustProxy — behind a reverse proxy that appends
// the client to X-Forwarded-For — and a loopback or private peer, it is the last hop of that
// header. The Next.js rewrite proxy does not set the header, it relays the client's own,
// so it is never trusted by default.
func clientIP(r *http.Request, trustProxy bool) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}

	if ip := net.ParseIP(host); trustProxy && ip != nil && (ip.IsLoopback() || ip.IsPrivate()) {
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			hops := strings.Split(forwarded, ",")
			if last := strings.TrimSpace(hops[len(hops)-1]); last != "" {
				return last
			}
		}
	}

	return host
}

// requestIDKey keys the request id in a request context.
type requestIDKey struct{}

// requestIDFrom returns the id that requestID gave the request, or "".
func requestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// requestID tags each request with an id — the caller's X-Request-ID when it is a sane
// token, a random one otherwise — echoed in the response and attached to every log line.
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if !validRequestID(id) {
			raw := make([]byte, 8)
			_, _ = rand.Read(raw)
			id = hex.EncodeToString(raw)
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id)))
	})
}

func validRequestID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, c := range id {
		if !(c == '-' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			return false
		}
	}

	return true
}

// statusRecorder remembers the status a handler wrote.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	if s.status == 0 {
		s.status = status
	}
	s.ResponseWriter.WriteHeader(status)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (s *statusRecorder) Unwrap() http.ResponseWriter {
	return s.ResponseWriter
}

// logRequests writes one access log line per request: method, path, status, duration and
// request id. Never the query string, headers or body — they may carry secrets.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(recorder, r)

		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"duration_ms", time.Since(started).Milliseconds(),
			"request_id", requestIDFrom(r.Context()),
		)
	})
}

// recoverPanics turns a panicking handler into a logged, generic 500.
func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				slog.Error("panic", "request_id", requestIDFrom(r.Context()), "panic", v, "stack", string(debug.Stack()))
				WriteProblem(w, r, http.StatusInternalServerError, "http.internal_error", nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
