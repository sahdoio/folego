// Package httpapi is the auth module's HTTP adapter: its handlers and routes. It uses the
// shared plumbing in shared/infra/httpserver. Import it as authhttp.
package httpapi

import (
	"errors"
	"net/http"
	"time"

	authapp "github.com/sahdoio/folego/backend/internal/modules/auth/app"
	authdomain "github.com/sahdoio/folego/backend/internal/modules/auth/domain"
	"github.com/sahdoio/folego/backend/internal/shared/domain/validation"
	"github.com/sahdoio/folego/backend/internal/shared/infra/httpserver"
)

// CookieName carries the session token (spec 001 contract).
const CookieName = "FOLEGOSID"

// Handlers serves the auth routes over the module's use cases.
type Handlers struct {
	auth *authapp.UseCases
}

// New returns the auth handlers over useCases.
func New(useCases *authapp.UseCases) *Handlers {
	return &Handlers{auth: useCases}
}

// Routes registers the auth routes; sign-up and sign-in are rate limited.
func (h *Handlers) Routes(r *httpserver.Router) {
	r.Handle("POST /api/users", httpserver.RequireJSON(r.Throttle("register", 5, 10*time.Minute, http.HandlerFunc(h.signUp))))
	r.HandleFunc("GET /api/session", h.show)
	r.Handle("POST /api/session", httpserver.RequireJSON(r.Throttle("login", 5, time.Minute, http.HandlerFunc(h.logIn))))
	r.Handle("DELETE /api/session", httpserver.RequireJSON(http.HandlerFunc(h.logOut)))
}

// signUp — POST /api/users: create an account and sign it in.
func (h *Handlers) signUp(w http.ResponseWriter, r *http.Request) {
	body := httpserver.ReadBody(w, r)
	user, err := h.auth.RegisterUser.Execute(r.Context(), authapp.RegisterUserInput{
		Name:                 body.Text("name"),
		Email:                body.Text("email"),
		Password:             body.Text("password"),
		PasswordConfirmation: body.Text("password_confirmation"),
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}

	if err := h.enter(w, r, user); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	writeUser(w, http.StatusCreated, user)
}

// show — GET /api/session: who is signed in on this device.
func (h *Handlers) show(w http.ResponseWriter, r *http.Request) {
	user, err := h.auth.CurrentUser.Execute(r.Context(), sessionToken(r))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if user == nil {
		httpserver.WriteProblem(w, r, http.StatusUnauthorized, "auth.unauthenticated", nil)
		return
	}
	writeUser(w, http.StatusOK, user)
}

// logIn — POST /api/session: sign in with email and password.
func (h *Handlers) logIn(w http.ResponseWriter, r *http.Request) {
	body := httpserver.ReadBody(w, r)
	user, err := h.auth.LogIn.Execute(r.Context(), authapp.LogInInput{
		Email:    body.Text("email"),
		Password: body.Text("password"),
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}

	if err := h.enter(w, r, user); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	writeUser(w, http.StatusOK, user)
}

// logOut — DELETE /api/session: sign out; idempotent.
func (h *Handlers) logOut(w http.ResponseWriter, r *http.Request) {
	if err := h.auth.EndSession.Execute(r.Context(), sessionToken(r)); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	setSessionCookie(w, r, nil)
	w.WriteHeader(http.StatusNoContent)
}

// enter replaces this device's session with a fresh one (new id: fixation defence).
func (h *Handlers) enter(w http.ResponseWriter, r *http.Request, user *authdomain.User) error {
	if err := h.auth.EndSession.Execute(r.Context(), sessionToken(r)); err != nil {
		return err
	}
	session, err := h.auth.StartSession.Execute(r.Context(), user.ID)
	if err != nil {
		return err
	}
	setSessionCookie(w, r, session)

	return nil
}

// fail maps a domain failure to its problem response.
func (h *Handlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	var invalid *validation.Error
	switch {
	case errors.As(err, &invalid):
		httpserver.WriteProblem(w, r, http.StatusUnprocessableEntity, invalid.Error(), invalid.Fields)
	case errors.Is(err, authdomain.ErrEmailTaken):
		httpserver.WriteProblem(w, r, http.StatusConflict, err.Error(), nil)
	case errors.Is(err, authdomain.ErrInvalidCredentials):
		httpserver.WriteProblem(w, r, http.StatusUnauthorized, err.Error(), nil)
	default:
		httpserver.WriteError(w, r, err)
	}
}

// userJSON is the public JSON of an account — never the password.
type userJSON struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

func writeUser(w http.ResponseWriter, status int, user *authdomain.User) {
	httpserver.WriteJSON(w, status, map[string]userJSON{"user": {
		ID: user.ID, Name: user.Name, Email: user.Email, CreatedAt: user.CreatedAt.UTC().Format(time.RFC3339),
	}})
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(CookieName)
	if err != nil {
		return ""
	}

	return cookie.Value
}

// setSessionCookie writes the session cookie; a nil session expires it.
func setSessionCookie(w http.ResponseWriter, r *http.Request, session *authdomain.Session) {
	cookie := &http.Cookie{
		Name:     CookieName,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
	}
	if session == nil {
		cookie.MaxAge = -1
	} else {
		cookie.Value = session.Token
		cookie.Expires = session.Expires
		cookie.MaxAge = int(time.Until(session.Expires).Seconds())
	}
	http.SetCookie(w, cookie)
}
