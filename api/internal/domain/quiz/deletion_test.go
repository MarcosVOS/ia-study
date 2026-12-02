package quiz_test

import (
	"testing"

	"github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// C7: one asserted case per row of the decision table of US-12, plus the counts around
// each row's edge, because the rows are decided by comparisons and not by a value.
func TestAfterDocumentDeleted(t *testing.T) {
	for _, c := range []struct {
		name                      string
		remaining, left, answered int
		want                      quiz.Aftermath
	}{
		// Row 1: nothing left of the session at all.
		{"no question left", 0, 0, 0, quiz.QuizDeleted},
		// Row 2: something is still to answer, so the session carries on.
		{"one left to answer", 3, 1, 2, quiz.QuizKept},
		{"nothing answered yet", 3, 3, 0, quiz.QuizKept},
		// Row 3: nothing left to answer, and something answered to show.
		{"nothing left to answer", 3, 0, 3, quiz.QuizCompleted},
		{"one answered among reported", 3, 0, 1, quiz.QuizCompleted},
		// Row 4: nothing left to answer and nothing answered - only reported questions
		// remain, which is a session the history has nothing to show for (door 1).
		{"only reported left", 2, 0, 0, quiz.QuizDeleted},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := quiz.AfterDocumentDeleted(c.remaining, c.left, c.answered)
			if got != c.want {
				t.Errorf("AfterDocumentDeleted(%d, %d, %d) = %q, want %q",
					c.remaining, c.left, c.answered, got, c.want)
			}
		})
	}
}
