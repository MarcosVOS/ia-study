package quiz

import (
	"errors"
	"time"
	"uuid"
)

// Reason is what the student found wrong with a question (RF-33). The list is closed
// because the early signal of the PRD is read by reason, and free text does not group.
type Reason string

const (
	// WrongAnswerKey is the question whose key is not the right option.
	WrongAnswerKey Reason = "wrong_answer_key"
	// OutOfMaterial is the question about something the PDF does not teach.
	OutOfMaterial Reason = "out_of_material"
	// Confusing is the question the student cannot read as one question.
	Confusing Reason = "confusing"
)

// Reasons are the three a student may choose, in the order M-06 shows them.
var Reasons = [3]Reason{WrongAnswerKey, OutOfMaterial, Confusing}

// Report is the record that one question has a problem. It is of the question itself,
// not of the row that presented it in a session: a reported question never comes back,
// in this session or in a later one (invariant 18), and the record does not come undone
// (RF-33).
type Report struct {
	ID         uuid.UUID
	QuestionID uuid.UUID
	Reason     Reason
	CreatedAt  time.Time
}

// ValidateReason checks the motive the student chose (RF-33).
func ValidateReason(r Reason) error {
	for _, valid := range Reasons {
		if r == valid {
			return nil
		}
	}
	return ErrInvalidReason
}

// Refusals of a report. The first is a 422 of the contract, about what the request
// carried; the second a 409, about when it arrived. A session that is not in progress
// answers ErrQuizNotInProgress, which answering already uses (invariant 16).
var (
	// ErrInvalidReason means the motive is not one of the three (RF-33).
	ErrInvalidReason = errors.New("invalid reason")
	// ErrReportExists means the question already carries a report, and a report is not
	// written twice nor undone (invariant 17, RF-33).
	ErrReportExists = errors.New("report exists")
)
