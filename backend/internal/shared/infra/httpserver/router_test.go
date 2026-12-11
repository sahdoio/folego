package httpserver_test

import (
	"testing"

	"github.com/sahdoio/folego/backend/internal/shared/infra/httpserver"
	"github.com/sahdoio/folego/backend/internal/shared/infra/httpserver/apitest"
	"github.com/sahdoio/folego/backend/internal/shared/infra/i18n"
)

func TestHealth(t *testing.T) {
	res := apitest.New(t, httpserver.New(httpserver.Options{})).Do("GET", "/api/health", "", "")
	if res.Status != 200 || res.Body["status"] != "ok" {
		t.Fatalf("health: %d %v", res.Status, res.Body)
	}
	if id := res.Header.Get("X-Request-ID"); len(id) != 16 {
		t.Fatalf("a request without an id gets a random one, got %q", id)
	}
}

func TestNotFoundInBothLocales(t *testing.T) {
	c := apitest.New(t, httpserver.New(httpserver.Options{}))
	res := c.Do("GET", "/api/nothing", "", "")
	apitest.ExpectProblem(t, res, 404, "http.not_found", "No route matches this path.")
	if res.Header.Get("Content-Language") != "en" || res.Header.Get("Vary") != "Accept-Language" {
		t.Fatalf("locale headers: %v", res.Header)
	}

	c.Locale = "fr;q=0.9, pt;q=0.8"
	res = c.Do("GET", "/api/nothing", "", "")
	apitest.ExpectProblem(t, res, 404, "http.not_found", i18n.Translate(i18n.Portuguese, "http.not_found"))
	if res.Header.Get("Content-Language") != "pt-BR" {
		t.Fatalf("Content-Language: %q", res.Header.Get("Content-Language"))
	}
}
