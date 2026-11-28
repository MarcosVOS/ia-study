// Package quiz is the Quiz aggregate (ADR-0021): the preparation of a session, the
// questions generated from a PDF with their options, and the session with its questions
// in order. It holds as pure rules what a key or a CHECK cannot reach - the counts a
// student may ask for and what makes a generated question usable (invariants 5 and 6).
// Invariant 8, the one session in progress or one preparation per subject, is the
// database's: two indexes, in two tables, plus the lock the use case takes on the
// subject's row, because the "or" between them crosses both.
package quiz

import (
	"errors"
	"strings"
	"time"
	"uuid"
)

// PreparationStatus is where a preparation is between the request and its end
// (docs/domain-model.md). A preparation that produced a session no longer exists.
type PreparationStatus string

const (
	// Running is the session being prepared: the questions are being generated.
	Running PreparationStatus = "running"
	// Failed is the generation that failed with the attempts spent (RF-24). The notice
	// stays on the subject until the student closes it.
	Failed PreparationStatus = "failed"
	// Exhausted is the material that yielded no unseen question (RF-23).
	Exhausted PreparationStatus = "exhausted"
)

// Kind tells a session of unseen questions from one that redoes what the student got
// wrong (RF-20, RF-38).
type Kind string

const (
	New   Kind = "new"
	Retry Kind = "retry"
)

// Status is where a session is: it holds questions to answer, or it does not any more.
type Status string

const (
	InProgress Status = "in_progress"
	Completed  Status = "completed"
)

// OptionLabels are the four labels of a question, in order. A question has one option
// per label, which is what keeps it at four (invariant 5).
var OptionLabels = [4]string{"A", "B", "C", "D"}

// RequestedCounts are the amounts a student may ask for (RF-20).
var RequestedCounts = [3]int{5, 10, 20}

// Preparation is the generation of the questions of one session of kind New, from the
// request until the session exists or the generation ends without one.
type Preparation struct {
	ID             uuid.UUID
	SubjectID      uuid.UUID
	Status         PreparationStatus
	RequestedCount int
	CreatedAt      time.Time
	// DocumentIDs are the PDFs the student chose, which "Tentar de novo" sends again. A
	// PDF deleted while the preparation ran is no longer among them (US-12).
	DocumentIDs []uuid.UUID
}

// Quiz is one session of a subject.
type Quiz struct {
	ID             uuid.UUID
	SubjectID      uuid.UUID
	Kind           Kind
	Status         Status
	RequestedCount int
	CreatedAt      time.Time
	CompletedAt    time.Time
	// Usage is what the generation of this session cost, empty on a Retry and on a New
	// built out of questions the PDFs already had (ADR-0015, ADR-0024).
	Usage Usage
}

// Usage is what one preparation spent at the provider that answered it (ADR-0015). The
// model names the provider, because the two have different prices (ADR-0024).
type Usage struct {
	Model        string
	InputTokens  int
	OutputTokens int
	// CostUSD is what the provider charges, in dollars; the conversion of RNF-14 and
	// RNF-15 is the report's.
	CostUSD float64
}

// Spent reports whether a provider was called, which is what makes the four columns of
// the session carry a value instead of staying null.
func (u Usage) Spent() bool { return u.Model != "" }

// Add sums what another call spent into this usage. One preparation makes one call per
// chosen PDF (item 0017 door 7), and what the session records is the whole of it. The
// model of the sum is the one that answered; two providers answering the same
// preparation would be two models, and the last one named wins, which is the same rule
// the single-call case follows.
func (u Usage) Add(other Usage) Usage {
	if !other.Spent() {
		return u
	}
	return Usage{
		Model:        other.Model,
		InputTokens:  u.InputTokens + other.InputTokens,
		OutputTokens: u.OutputTokens + other.OutputTokens,
		CostUSD:      u.CostUSD + other.CostUSD,
	}
}

// Question is one multiple-choice question generated from a PDF. It never changes after
// it is written (invariant 7).
type Question struct {
	ID          uuid.UUID
	DocumentID  uuid.UUID
	Statement   string
	Explanation string
	// CitedPageNumber is the page of its own PDF the question points at (invariant 6).
	CitedPageNumber int
	CreatedAt       time.Time
	Options         []Option
}

// Option is one of the four items a student chooses between; exactly one is the answer
// key (invariant 5).
type Option struct {
	ID          uuid.UUID
	Label       string
	Text        string
	IsAnswerKey bool
}

// Rule violations of the request, one per field the contract refuses with 422.
var (
	// ErrNoDocuments means no PDF was chosen, so there is nothing to generate from.
	ErrNoDocuments = errors.New("no document chosen")
	// ErrDocumentNotUsable means a chosen id is not a ready PDF of this subject: it is
	// processing, refused, of another subject, or nobody's (invariant 2).
	ErrDocumentNotUsable = errors.New("document not usable")
	// ErrInvalidRequestedCount means the amount asked for is not 5, 10 or 20 (RF-20).
	ErrInvalidRequestedCount = errors.New("invalid requested count")
)

// Refusals of a second session, which is invariant 8 seen from the use case. Both come
// from the indexes of migration 00007 as well, so a race answers the same as a read
// (ADR-0021, rule 4).
var (
	// ErrQuizInProgress means the subject already has a session to finish or end first.
	ErrQuizInProgress = errors.New("quiz in progress")
	// ErrPreparationRunning means the subject already has a session being prepared.
	ErrPreparationRunning = errors.New("quiz preparation running")
)

// ErrPreparationNotFound means the student has no preparation with this id. One of
// another student is the same answer, and never a different one (RF-39).
var ErrPreparationNotFound = errors.New("quiz preparation not found")

// MaxQuestions is how many questions a session may hold (invariant 10).
const MaxQuestions = 20

// ValidateRequestedCount checks the amount a student asked for (RF-20).
func ValidateRequestedCount(n int) error {
	for _, valid := range RequestedCounts {
		if n == valid {
			return nil
		}
	}
	return ErrInvalidRequestedCount
}

// Usable reports whether a generated question can be written, which is the validation
// ADR-0017 keeps as a pure rule: exactly four options with the four labels, exactly one
// answer key, no blank text, and a citation inside the PDF it came from (invariants 5
// and 6). pageCount is how many pages that PDF has.
//
// A question that fails any of these is discarded, never repaired: the provider is not
// deterministic, and a repaired question is one nobody wrote (ADR-0024).
func Usable(q Question, pageCount int) bool {
	if blank(q.Statement) || blank(q.Explanation) {
		return false
	}
	if q.CitedPageNumber < 1 || q.CitedPageNumber > pageCount {
		return false
	}
	if len(q.Options) != len(OptionLabels) {
		return false
	}
	keys := 0
	seen := make(map[string]bool, len(OptionLabels))
	for _, o := range q.Options {
		if blank(o.Text) {
			return false
		}
		if o.IsAnswerKey {
			keys++
		}
		seen[o.Label] = true
	}
	if keys != 1 {
		return false
	}
	for _, label := range OptionLabels {
		if !seen[label] {
			return false
		}
	}
	return true
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }
