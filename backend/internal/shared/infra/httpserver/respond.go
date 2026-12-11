package httpserver

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/sahdoio/folego/backend/internal/shared/infra/i18n"
)

// WriteJSON sends v as JSON with status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write json", "err", err)
	}
}

// problem is an RFC 9457 problem detail with a stable code (spec 003).
type problem struct {
	Type   string              `json:"type"`
	Title  string              `json:"title"`
	Status int                 `json:"status"`
	Code   string              `json:"code"`
	Detail string              `json:"detail"`
	Errors map[string][]string `json:"errors,omitempty"`
}

// WriteProblem sends an application/problem+json error, translating code and the field
// keys for the request's Accept-Language.
func WriteProblem(w http.ResponseWriter, r *http.Request, status int, code string, fields map[string][]string) {
	locale := i18n.Negotiate(r.Header.Get("Accept-Language"))

	var errs map[string][]string
	if len(fields) > 0 {
		errs = make(map[string][]string, len(fields))
		for field, keys := range fields {
			for _, key := range keys {
				errs[field] = append(errs[field], i18n.Translate(locale, key))
			}
		}
	}

	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Content-Language", string(locale))
	w.Header().Add("Vary", "Accept-Language")
	w.WriteHeader(status)

	body := problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Code:   code,
		Detail: i18n.Translate(locale, code),
		Errors: errs,
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write problem", "err", err)
	}
}

// WriteError logs an unexpected error and answers 500 without exposing it.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "request_id", requestIDFrom(r.Context()), "err", err)
	WriteProblem(w, r, http.StatusInternalServerError, "http.internal_error", nil)
}

// Body is a decoded JSON object.
type Body map[string]any

// ReadBody decodes the request body (up to 1 MiB); a malformed body reads as no fields.
func ReadBody(w http.ResponseWriter, r *http.Request) Body {
	var decoded Body
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&decoded); err != nil {
		return Body{}
	}

	return decoded
}

// Text is a string field; anything else (missing, number, array) reads as "".
func (b Body) Text(name string) string {
	value, _ := b[name].(string)

	return value
}
