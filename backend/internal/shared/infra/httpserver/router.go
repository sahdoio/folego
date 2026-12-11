// Package httpserver is the HTTP plumbing shared by every module: the router modules
// register their routes on, the global middlewares, JSON and translated problem+json
// responses. Handlers live in each module (modules/<name>/infra/httpapi); they read the
// request, call use cases and write the response — no SQL, no business rules.
package httpserver

import (
	"net/http"
	"time"

	"github.com/sahdoio/folego/backend/internal/shared/infra/ratelimit"
)

// Options tune the HTTP layer.
type Options struct {
	// TrustProxy reads the client address from X-Forwarded-For (see clientIP).
	TrustProxy bool
	// Limiter stores the rate-limit counters; nil means an in-process ratelimit.Memory.
	Limiter ratelimit.Limiter
}

// Module is a module's HTTP adapter: it registers its routes on the router.
type Module interface {
	Routes(router *Router)
}

// Router is what modules register routes on. It carries the shared rate limiter.
type Router struct {
	mux        *http.ServeMux
	limiter    ratelimit.Limiter
	trustProxy bool
}

// Handle registers handler for a method pattern such as "POST /api/users".
func (r *Router) Handle(pattern string, handler http.Handler) {
	r.mux.Handle(pattern, handler)
}

// HandleFunc registers a handler function for a method pattern.
func (r *Router) HandleFunc(pattern string, handler http.HandlerFunc) {
	r.mux.Handle(pattern, handler)
}

// Throttle wraps handler with a rate limit of limit hits per window and client on scope.
func (r *Router) Throttle(scope string, limit int, window time.Duration, handler http.Handler) http.Handler {
	return throttle(r.limiter, scope, limit, window, r.trustProxy, handler)
}

// New returns the API handler: the shared routes plus every module's routes, wrapped in
// the global middlewares.
//
// Global (every request, outermost first): requestID → logRequests → recoverPanics.
// Per route (chosen by each module): RequireJSON on writes, Throttle on sensitive routes.
func New(options Options, modules ...Module) http.Handler {
	limiter := options.Limiter
	if limiter == nil {
		limiter = ratelimit.NewMemory()
	}
	router := &Router{mux: http.NewServeMux(), limiter: limiter, trustProxy: options.TrustProxy}

	router.HandleFunc("GET /api/health", health)
	for _, module := range modules {
		module.Routes(router)
	}
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		WriteProblem(w, r, http.StatusNotFound, "http.not_found", nil)
	})

	return requestID(logRequests(recoverPanics(router.mux)))
}
