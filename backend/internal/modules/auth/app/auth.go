// Package app holds the use cases of the auth module: accounts and sessions.
// Each use case is one struct with a single Execute method. Use cases depend only on the
// domain and its ports; the module facade (modules/auth) hands them the adapters.
// Import it as authapp.
package app

import (
	"time"

	"github.com/sahdoio/folego/backend/internal/modules/auth/domain"
)

// Deps are the ports the auth use cases need.
type Deps struct {
	Users    domain.UserRepository
	Sessions domain.SessionRepository
	Hasher   domain.PasswordHasher
	Tokens   domain.TokenGenerator
	// Now is the clock; nil means time.Now.
	Now func() time.Time
}

// UseCases bundles every use case of the domain.
type UseCases struct {
	RegisterUser *RegisterUser
	LogIn        *LogIn
	StartSession *StartSession
	EndSession   *EndSession
	CurrentUser  *CurrentUser
}

// New builds the auth use cases over deps.
func New(deps Deps) *UseCases {
	if deps.Now == nil {
		deps.Now = time.Now
	}

	return &UseCases{
		RegisterUser: NewRegisterUser(deps.Users, deps.Hasher),
		LogIn:        NewLogIn(deps.Users, deps.Hasher),
		StartSession: NewStartSession(deps.Sessions, deps.Tokens, deps.Now),
		EndSession:   NewEndSession(deps.Sessions, deps.Tokens),
		CurrentUser:  NewCurrentUser(deps.Users, deps.Sessions, deps.Tokens, deps.Now),
	}
}
