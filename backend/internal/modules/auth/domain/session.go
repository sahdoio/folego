package domain

import "time"

// Session is a signed-in device: the token to hand to the client and when it expires.
type Session struct {
	Token   string
	Expires time.Time
}

// StoredSession is a session as persisted: the token's digest, never the token.
type StoredSession struct {
	Digest  string
	UserID  int64
	Expires time.Time
}
