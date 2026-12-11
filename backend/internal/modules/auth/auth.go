// Package auth is the auth module (accounts and sessions) and its composition root: it
// plugs the module's infra adapters into the ports its use cases depend on, and exposes
// the use cases and the HTTP routes to the rest of the app.
//
//	domain/  entities, rules, errors, ports
//	app/     use cases
//	infra/   adapters: postgres (repositories), password, token, httpapi (handlers)
package auth

import (
	"database/sql"

	authapp "github.com/sahdoio/folego/backend/internal/modules/auth/app"
	authhttp "github.com/sahdoio/folego/backend/internal/modules/auth/infra/httpapi"
	"github.com/sahdoio/folego/backend/internal/modules/auth/infra/password"
	authpg "github.com/sahdoio/folego/backend/internal/modules/auth/infra/postgres"
	"github.com/sahdoio/folego/backend/internal/modules/auth/infra/token"
	"github.com/sahdoio/folego/backend/internal/shared/infra/httpserver"
)

// Module is the wired auth module.
type Module struct {
	UseCases *authapp.UseCases
	handlers *authhttp.Handlers
}

var _ httpserver.Module = (*Module)(nil)

// Deps returns the production adapters of the auth ports over db. It computes the password
// decoy hash up front. Tests may swap a dependency (the clock) before FromDeps.
func Deps(db *sql.DB) (authapp.Deps, error) {
	hasher, err := password.New()
	if err != nil {
		return authapp.Deps{}, err
	}

	return authapp.Deps{
		Users:    authpg.NewUsers(db),
		Sessions: authpg.NewSessions(db),
		Hasher:   hasher,
		Tokens:   token.Generator{},
	}, nil
}

// New returns the auth module wired to the production adapters over db.
func New(db *sql.DB) (*Module, error) {
	deps, err := Deps(db)
	if err != nil {
		return nil, err
	}

	return FromDeps(deps), nil
}

// FromDeps returns the auth module over the given ports.
func FromDeps(deps authapp.Deps) *Module {
	useCases := authapp.New(deps)

	return &Module{UseCases: useCases, handlers: authhttp.New(useCases)}
}

// Routes registers the module's HTTP routes.
func (m *Module) Routes(router *httpserver.Router) {
	m.handlers.Routes(router)
}
