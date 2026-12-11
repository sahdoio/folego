// Package validation holds the failure every domain uses when input breaks a rule.
package validation

// Key is the translation key of a validation failure as a whole.
const Key = "validation.failed"

// Error maps each invalid field to the translation keys of the rules it breaks.
type Error struct {
	Fields map[string][]string
}

// Error returns the translation key of the failure as a whole.
func (e *Error) Error() string {
	return Key
}

// Fields collects invalid fields while a use case validates its input.
type Fields map[string][]string

// Add records that field breaks the rule named by key.
func (f Fields) Add(field, key string) {
	f[field] = append(f[field], key)
}

// Err returns a *Error when any field is invalid, nil otherwise.
func (f Fields) Err() error {
	if len(f) == 0 {
		return nil
	}

	return &Error{Fields: f}
}
