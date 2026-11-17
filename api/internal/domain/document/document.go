// Package document is the Document aggregate (ADR-0021): the PDFs of a subject and the
// text of their pages. It holds invariants 4 and 19 and the rules that decide whether a
// PDF can be used, as pure rules; the name without case and accents (name_key) is the
// database's, computed by the generated column (ADR-0001).
package document

import (
	"bytes"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"
)

// Status is where a PDF is between the upload and being usable in a quiz.
type Status string

// The states of docs/glossary.md.
const (
	Processing Status = "processing"
	Ready      Status = "ready"
	Rejected   Status = "rejected"
)

// Reason is why a PDF was rejected while being processed (RF-14).
type Reason string

// The five reasons of RF-14. The refusals that happen during the upload never reach a
// row: the upload is refused before anything is stored.
const (
	Scanned           Reason = "scanned"
	Corrupted         Reason = "corrupted"
	PasswordProtected Reason = "password_protected"
	TooManyPages      Reason = "too_many_pages"
	ProcessingFailed  Reason = "processing_failed"
)

// Document is one PDF of a subject.
type Document struct {
	ID        uuid.UUID
	SubjectID uuid.UUID
	Name      string
	Status    Status
	// Reason is empty outside Rejected and PageCount is zero outside Ready, which the
	// two CHECK constraints of the table keep true.
	Reason    Reason
	PageCount int
	CreatedAt time.Time
}

// Page is the text of one page of a PDF, numbered from 1 (invariant 19).
type Page struct {
	Number int
	Text   string
}

// ErrNameTaken means the subject already has a processing or ready PDF with this name,
// ignoring case and accents; the partial unique index raises it against a race
// (invariant 4).
var ErrNameTaken = errors.New("document name taken")

// ErrNotFound means the student has no PDF with this id. A PDF of another student is the
// same answer, and never a different one (RF-39).
var ErrNotFound = errors.New("document not found")

// Refusals of the upload itself, before anything is stored (RF-14).
var (
	ErrNotPDF    = errors.New("not a pdf")
	ErrTooLarge  = errors.New("file too large")
	ErrBadName   = errors.New("name outside 1 to 255 characters")
	ErrNoContent = errors.New("no file in the upload")
)

// The limits of RNF-07, and the length of the name of docs/data-model.md.
const (
	MaxSize  = 20 << 20
	MaxPages = 300
	MaxName  = 255
)

// significantChars is how many characters that are not whitespace a page needs for its
// text to count as content rather than as a title over a picture (ADR-0023).
const significantChars = 50

// pdfHeaderWindow is how far into the file the %PDF- header may start: readers accept a
// shifted header, so refusing one that is merely late would reject files that open.
const pdfHeaderWindow = 1024

// NormalizeName is the form a name is stored in: the uploaded filename trimmed at both
// ends, untouched inside (docs/data-model.md).
func NormalizeName(name string) string { return strings.TrimSpace(name) }

// ValidateName checks a normalised name: 1 to 255 characters, counted in code points.
func ValidateName(name string) error {
	switch n := utf8.RuneCountInString(name); {
	case n == 0, n > MaxName:
		return ErrBadName
	}
	return nil
}

// IsPDF reports whether these first bytes of the upload are a PDF's.
func IsPDF(head []byte) bool {
	if len(head) > pdfHeaderWindow {
		head = head[:pdfHeaderWindow]
	}
	return bytes.Contains(head, []byte("%PDF-"))
}

// IsSignificant reports whether a page's text is content: at least significantChars
// characters that are not whitespace (ADR-0023).
func IsSignificant(text string) bool {
	n := 0
	for _, r := range text {
		if !unicode.IsSpace(r) {
			n++
			if n == significantChars {
				return true
			}
		}
	}
	return false
}

// IsScanned reports whether extracted pages mean a PDF with no selectable text: fewer
// than half of its pages are significant. The slide decks of the sample of ADR-0023 keep
// 69% or more of their pages significant, and a scanned PDF none.
func IsScanned(pages []Page) bool {
	significant := 0
	for _, p := range pages {
		if IsSignificant(p.Text) {
			significant++
		}
	}
	return 2*significant < len(pages)
}
