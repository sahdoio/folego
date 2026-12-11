package httpapi_test

import (
	"strings"
	"testing"

	"github.com/sahdoio/folego/backend/internal/modules/auth"
	authhttp "github.com/sahdoio/folego/backend/internal/modules/auth/infra/httpapi"
	"github.com/sahdoio/folego/backend/internal/shared/infra/httpserver"
	"github.com/sahdoio/folego/backend/internal/shared/infra/httpserver/apitest"
	"github.com/sahdoio/folego/backend/internal/shared/infra/i18n"
	"github.com/sahdoio/folego/backend/internal/shared/infra/postgres/postgrestest"
)

// newClient serves the API with the auth module over a fresh database schema.
func newClient(t *testing.T) *apitest.Client {
	t.Helper()
	module, err := auth.New(postgrestest.New(t))
	if err != nil {
		t.Fatal(err)
	}

	return apitest.New(t, httpserver.New(httpserver.Options{}, module))
}

const anaSignUp = `{"name":"Ana","email":" Ana@Email.com ","password":"secret123","password_confirmation":"secret123"}`

func TestAuthFlow(t *testing.T) {
	c := newClient(t)

	// US3 — no session.
	apitest.ExpectProblem(t, c.Do("GET", "/api/session", "", ""), 401, "auth.unauthenticated", "Not authenticated.")

	// US1 — sign up with a normalized email, signed in.
	res := c.Do("POST", "/api/users", apitest.JSON, anaSignUp)
	if res.Status != 201 {
		t.Fatalf("sign up: %d %v", res.Status, res.Body)
	}
	user := res.Body["user"].(map[string]any)
	if user["email"] != "ana@email.com" || user["password"] != nil || user["created_at"] == "" {
		t.Fatalf("user: %v", user)
	}
	cookie := res.Header.Get("Set-Cookie")
	for _, part := range []string{authhttp.CookieName + "=", "HttpOnly", "SameSite=Lax", "Path=/"} {
		if !strings.Contains(cookie, part) {
			t.Errorf("cookie %q lacks %q", cookie, part)
		}
	}

	res = c.Do("GET", "/api/session", "", "")
	if res.Status != 200 || res.Body["user"].(map[string]any)["name"] != "Ana" {
		t.Fatalf("session: %d %v", res.Status, res.Body)
	}

	// US1 — duplicate and validation.
	apitest.ExpectProblem(t, c.Do("POST", "/api/users", apitest.JSON,
		`{"name":"Ana 2","email":"ana@email.com","password":"secret123","password_confirmation":"secret123"}`),
		409, "auth.email_taken", "This email is already registered.")

	res = c.Do("POST", "/api/users", apitest.JSON, `{"name":"","email":"x","password":"123","password_confirmation":"456"}`)
	apitest.ExpectProblem(t, res, 422, "validation.failed", "Check the fields you entered.")
	errs := res.Body["errors"].(map[string]any)
	if len(errs) != 4 || errs["email"].([]any)[0] != "Enter a valid email address." {
		t.Fatalf("field errors: %v", errs)
	}

	// Writes must be JSON.
	apitest.ExpectProblem(t, c.Do("POST", "/api/session", "application/x-www-form-urlencoded", "email=a&password=b"),
		415, "http.unsupported_media_type", "Send the body as application/json.")

	// US2 — sign out (idempotent), then anonymous.
	if res := c.Do("DELETE", "/api/session", apitest.JSON, ""); res.Status != 204 {
		t.Fatalf("sign out: %d", res.Status)
	}
	if res := c.Do("GET", "/api/session", "", ""); res.Status != 401 {
		t.Fatalf("after sign out: %d", res.Status)
	}
	if res := c.Do("DELETE", "/api/session", apitest.JSON, ""); res.Status != 204 {
		t.Fatalf("sign out twice: %d", res.Status)
	}

	// US2 — sign in; a wrong password and an unknown email fail alike.
	if res := c.Do("POST", "/api/session", apitest.JSON, `{"email":"ana@email.com","password":"secret123"}`); res.Status != 200 {
		t.Fatalf("sign in: %d", res.Status)
	}
	for _, payload := range []string{
		`{"email":"ana@email.com","password":"wrong123"}`,
		`{"email":"nobody@email.com","password":"wrong123"}`,
	} {
		apitest.ExpectProblem(t, c.Do("POST", "/api/session", apitest.JSON, payload), 401, "auth.invalid_credentials", "Invalid email or password.")
	}
}

func TestAuthMessagesInPortuguese(t *testing.T) {
	c := newClient(t)
	c.Locale = "pt-BR"
	pt := func(key string) string { return i18n.Translate(i18n.Portuguese, key) }

	apitest.ExpectProblem(t, c.Do("GET", "/api/session", "", ""), 401, "auth.unauthenticated", pt("auth.unauthenticated"))
	apitest.ExpectProblem(t, c.Do("POST", "/api/session", apitest.JSON, `{"email":"nobody@email.com","password":"wrong123"}`),
		401, "auth.invalid_credentials", pt("auth.invalid_credentials"))

	res := c.Do("POST", "/api/users", apitest.JSON, `{"name":"","email":"x","password":"123","password_confirmation":"456"}`)
	apitest.ExpectProblem(t, res, 422, "validation.failed", pt("validation.failed"))
	if got := res.Body["errors"].(map[string]any)["name"].([]any)[0]; got != pt("auth.name_required") {
		t.Fatalf("name error: %v", got)
	}

	c.Do("POST", "/api/users", apitest.JSON, anaSignUp)
	apitest.ExpectProblem(t, c.Do("POST", "/api/users", apitest.JSON, anaSignUp), 409, "auth.email_taken", pt("auth.email_taken"))
}

func TestSignInRotatesSession(t *testing.T) {
	c := newClient(t)
	first := c.Do("POST", "/api/users", apitest.JSON, anaSignUp)
	second := c.Do("POST", "/api/session", apitest.JSON, `{"email":"ana@email.com","password":"secret123"}`)

	if first.Header.Get("Set-Cookie") == second.Header.Get("Set-Cookie") {
		t.Fatal("sign in must issue a new session id")
	}
}

func TestLogInRateLimit(t *testing.T) {
	c := newClient(t)

	for attempt := 1; attempt <= 5; attempt++ {
		if res := c.Do("POST", "/api/session", apitest.JSON, `{"email":"x@x.com","password":"12345678"}`); res.Status != 401 {
			t.Fatalf("attempt %d: %d", attempt, res.Status)
		}
	}

	res := c.Do("POST", "/api/session", apitest.JSON, `{"email":"x@x.com","password":"12345678"}`)
	apitest.ExpectProblem(t, res, 429, "http.too_many_requests", "Too many attempts. Wait a moment and try again.")
	if res.Header.Get("Retry-After") == "" {
		t.Fatal("429 must carry Retry-After")
	}
}
