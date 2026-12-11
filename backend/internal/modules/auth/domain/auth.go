// Package domain is the auth module's domain (accounts and sessions): its entities, its
// rules, its failures and the ports (interfaces) its use cases depend on. It imports
// nothing from app or infra; adapters in infra implement the ports. Outside the module,
// import it as authdomain.
package domain

import (
	"errors"
	"time"
)

// SessionTTL is how long a session lasts without signing in again (spec 001, FR-013).
const SessionTTL = 30 * 24 * time.Hour

// Domain failures; each message is a translation key.
var (
	ErrEmailTaken         = errors.New("auth.email_taken")
	ErrInvalidCredentials = errors.New("auth.invalid_credentials")
)
