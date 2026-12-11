// Package apitest is a small HTTP client for handler tests: it talks to a test server,
// keeps cookies, sends Accept-Language and decodes JSON responses.
package apitest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
)

// JSON is the Content-Type of API writes.
const JSON = "application/json"

// Client talks to a test server, keeping cookies across requests.
type Client struct {
	t    *testing.T
	base string
	http *http.Client
	// Locale is sent as Accept-Language when not empty.
	Locale string
}

// Response is a decoded API response.
type Response struct {
	Status int
	Header http.Header
	Body   map[string]any
}

// New starts a test server for handler and returns a client for it.
func New(t *testing.T, handler http.Handler) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	jar, _ := cookiejar.New(nil)

	return &Client{t: t, base: server.URL, http: &http.Client{Jar: jar}}
}

// Do sends a request with an optional Content-Type and the client's Accept-Language.
func (c *Client) Do(method, path, contentType, payload string) Response {
	c.t.Helper()
	req, _ := http.NewRequest(method, c.base+path, strings.NewReader(payload))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.Locale != "" {
		req.Header.Set("Accept-Language", c.Locale)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()

	raw, _ := io.ReadAll(res.Body)
	var decoded map[string]any
	_ = json.Unmarshal(raw, &decoded)

	return Response{Status: res.StatusCode, Header: res.Header, Body: decoded}
}

// ExpectProblem asserts a problem+json response with status, code and detail.
func ExpectProblem(t *testing.T, res Response, status int, code, detail string) {
	t.Helper()
	if res.Status != status || res.Header.Get("Content-Type") != "application/problem+json" ||
		res.Body["status"] != float64(status) || res.Body["code"] != code || res.Body["detail"] != detail {
		t.Fatalf("want %d %s %q, got %d %v", status, code, detail, res.Status, res.Body)
	}
}
