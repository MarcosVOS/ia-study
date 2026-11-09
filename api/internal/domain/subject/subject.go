// Package subject is the Subject aggregate (ADR-0021): a student's subject. It holds
// invariant 3, the name, as pure rules; the name without case and accents (name_key) is
// the database's, computed by the generated column (ADR-0001).
package subject

import (
	"errors"
	"strings"
	"unicode/utf8"
	"uuid"
)

// Subject is a student's subject.
type Subject struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Name   string
}

// Field rule violations of the name, one per FieldErrorCode of the contract.
var (
	ErrRequired = errors.New("required")
	ErrTooLong  = errors.New("too long")
)

// ErrNameTaken means the student already has a subject with this name, ignoring case and
// accents; the unique index subjects_user_id_name_key_key raises it against a race.
var ErrNameTaken = errors.New("subject name taken")

// ErrNotFound means the student has no subject with this id. A subject of another
// student is the same answer, and never a different one (RF-39).
var ErrNotFound = errors.New("subject not found")

const maxName = 100

// NormalizeName is the form a name is stored in: trimmed at both ends, untouched inside.
func NormalizeName(name string) string { return strings.TrimSpace(name) }

// ValidateName checks a normalised name: 1 to 100 characters, counted in code points.
func ValidateName(name string) error {
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		return ErrRequired
	case n > maxName:
		return ErrTooLong
	}
	return nil
}
