package quiz

import (
	"errors"
	"time"

	"uuid"
)

// Answer is what one question of a session was answered with, and the correction it was
// given. The correction is read when the answer is written and never recomputed: a key
// corrected afterwards would otherwise rewrite what the student was told (RF-28, door 3).
type Answer struct {
	ID uuid.UUID
	// QuizQuestionID is the question of the session, which holds the answer at most
	// once (invariant 14).
	QuizQuestionID uuid.UUID
	// QuestionID is the question itself, repeated so the composite keys can say the
	// chosen option is one of its own (invariant 15).
	QuestionID uuid.UUID
	OptionID   uuid.UUID
	IsCorrect  bool
	AnsweredAt time.Time
}

// Correction is what the student is shown about the key after answering: which option it
// was, why, and where in the material it came from (RF-29, US-15).
type Correction struct {
	AnswerKeyOptionID uuid.UUID
	Explanation       string
	DocumentName      string
	PageNumber        int
}

// Refusals of an answer, which are the states the session and the question can be in.
// Each one is a 409 of the contract except ErrInvalidOption, which is a 422: the first
// three are about when the request arrived, the last about what it carried.
var (
	// ErrQuizNotInProgress means the session is no longer receiving answers
	// (invariant 16).
	ErrQuizNotInProgress = errors.New("quiz not in progress")
	// ErrAnswerExists means the question was already answered, and an answer does not
	// change (invariant 14, RF-27).
	ErrAnswerExists = errors.New("answer exists")
	// ErrQuestionOutOfOrder means this is not the first question of the session without
	// an answer: they are answered in order, with no skipping (RF-26).
	ErrQuestionOutOfOrder = errors.New("question out of order")
	// ErrInvalidOption means the chosen option is not one of the answered question's
	// own (invariant 15).
	ErrInvalidOption = errors.New("invalid option")
)

// ErrQuizNotFound means the student has no session with this id. One of another student
// is the same answer, and never a different one (RF-39).
var ErrQuizNotFound = errors.New("quiz not found")

// ErrQuizQuestionNotFound means the student has no question of a session with this id.
var ErrQuizQuestionNotFound = errors.New("quiz question not found")
