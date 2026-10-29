// Package user is the User aggregate (ADR-0021): the student, their login sessions and
// the counter of failed logins (ADR-0006). It holds the pure rules of an account.
package user

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"
)

// User is a student's account.
type User struct {
	ID    uuid.UUID
	Email string
}

// Field rule violations, one per FieldErrorCode of the contract.
var (
	ErrRequired      = errors.New("required")
	ErrInvalidFormat = errors.New("invalid format")
	ErrTooShort      = errors.New("too short")
	ErrTooLong       = errors.New("too long")
	// ErrInvalidPassword is the confirmation of a destructive action that did not match
	// the account's password (US-05). It is not a rule about the typed value, so no
	// Validate* function returns it.
	ErrInvalidPassword = errors.New("invalid password")
)

// ErrEmailTaken means the normalised email already has an account; the unique index
// users_email_key raises it against a race.
var ErrEmailTaken = errors.New("email taken")

const (
	maxEmail    = 254
	minPassword = 8
	maxPassword = 128
)

// NormalizeEmail is the form an email is stored and matched in: trimmed and lowercased.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidateEmail checks a normalised email: one @ with a non-empty local part, a domain
// containing a dot, no space, at most 254 characters. It is not RFC 5322; it catches
// typos.
func ValidateEmail(email string) error {
	switch {
	case email == "":
		return ErrRequired
	case utf8.RuneCountInString(email) > maxEmail:
		return ErrTooLong
	case strings.IndexFunc(email, unicode.IsSpace) >= 0:
		return ErrInvalidFormat
	}
	local, domain, ok := strings.Cut(email, "@")
	if !ok || local == "" || strings.Contains(domain, "@") || !strings.Contains(domain, ".") {
		return ErrInvalidFormat
	}
	return nil
}

// ValidatePassword checks the length of a password, counted in code points.
func ValidatePassword(password string) error {
	n := utf8.RuneCountInString(password)
	switch {
	case n == 0:
		return ErrRequired
	case n < minPassword:
		return ErrTooShort
	case n > maxPassword:
		return ErrTooLong
	}
	return nil
}

// FieldError is a rule violation of one input field.
type FieldError struct {
	Field string
	Err   error
}

// ValidationError lists every field that broke its rule.
type ValidationError struct{ Fields []FieldError }

func (e *ValidationError) Error() string { return "invalid fields" }

// ValidateCredentials checks a normalised email and a password, reporting both fields.
func ValidateCredentials(email, password string) error {
	var fields []FieldError
	if err := ValidateEmail(email); err != nil {
		fields = append(fields, FieldError{Field: "email", Err: err})
	}
	if err := ValidatePassword(password); err != nil {
		fields = append(fields, FieldError{Field: "password", Err: err})
	}
	if fields == nil {
		return nil
	}
	return &ValidationError{Fields: fields}
}

// Session is a login session. The cookie carries a random token; only its SHA-256 is
// stored (ADR-0006).
type Session struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	TokenHash  []byte
	LastUsedAt time.Time
}

const (
	// SessionMaxIdle is how long an unused session stays valid (RNF-22).
	SessionMaxIdle = 30 * 24 * time.Hour
	// sessionTouchAfter bounds the writes to last_used_at to one per hour.
	sessionTouchAfter = time.Hour
)

// Expired reports whether s went unused for longer than SessionMaxIdle.
func (s Session) Expired(now time.Time) bool { return now.Sub(s.LastUsedAt) > SessionMaxIdle }

// NeedsTouch reports whether last_used_at is old enough to be written again.
func (s Session) NeedsTouch(now time.Time) bool { return now.Sub(s.LastUsedAt) > sessionTouchAfter }

// The login attempt limit (RNF-19): 5 failures of an email within 15 minutes.
const (
	MaxFailures   = 5
	FailureWindow = 15 * time.Minute
)

// Blocked takes the most recent failures of an email within FailureWindow, newest
// first, at most MaxFailures of them. While there are MaxFailures, logins are refused
// until the oldest of them leaves the window, which is the wait returned.
func Blocked(failures []time.Time, now time.Time) (bool, time.Duration) {
	if len(failures) < MaxFailures {
		return false, 0
	}
	return true, failures[MaxFailures-1].Add(FailureWindow).Sub(now)
}

// PasswordReset is a password reset link (glossary: Link de recuperação de senha). It is
// created without a token; the worker sets the token's SHA-256 and the expiry when it
// sends the email (ADR-0006).
type PasswordReset struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	ExpiresAt time.Time
	Used      bool
}

// The password reset limits: 3 links per account per hour (RNF-20), each valid for 1 hour
// after it is sent and used once (RNF-21).
const (
	MaxPasswordResets   = 3
	PasswordResetWindow = time.Hour
	PasswordResetTTL    = time.Hour
)

// Valid reports whether r can still be used at now.
func (r PasswordReset) Valid(now time.Time) bool { return !r.Used && now.Before(r.ExpiresAt) }
