package quiz

// Aftermath is what a session becomes when a deleted PDF takes questions out of it
// (US-12). It is the three "PDF apagado" transitions of the session's state machine
// (docs/domain-model.md), decided in one place over three counts, so no combination of
// them falls through to a state nobody chose.
type Aftermath string

const (
	// QuizKept is the session that carries on: something is still left to answer. Its
	// positions are renumbered, because questions left from the middle of it
	// (invariant 11).
	QuizKept Aftermath = "kept"
	// QuizCompleted is the session with nothing left to answer and something answered
	// to show for it.
	QuizCompleted Aftermath = "completed"
	// QuizDeleted is the session there is nothing left to read: no question at all, or
	// no question anybody answered, which is what leaves the history (US-12, RF-36).
	QuizDeleted Aftermath = "deleted"
)

// AfterDocumentDeleted answers what to do with a session once the deleted PDF has taken
// its questions, from what the session still holds: remaining is its questions, left is
// how many of them are still to answer - without an answer and without a report, the
// "questões que faltam" of the glossary - and answered is how many carry an answer.
//
// A session with nothing left to answer and nothing answered is deleted rather than
// concluded, which is US-12's second and third criteria read together: the report leaves
// it with nothing to answer, so it concludes, and a concluded session with no answered
// question leaves the history. Left as an empty completed session it would be a row of
// the history with no result it could ever gain (invariant 18, door 1).
func AfterDocumentDeleted(remaining, left, answered int) Aftermath {
	switch {
	case remaining <= 0:
		return QuizDeleted
	case left > 0:
		return QuizKept
	case answered > 0:
		return QuizCompleted
	default:
		return QuizDeleted
	}
}
