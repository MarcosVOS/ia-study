package migrations_test

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
)

// The reports migration (item 0020, doors 1, 2 and 3): one report per question, the
// report belonging to the question and not to the row of the session, and the reason
// being one of the three the student may choose.

// reportsFixture leaves the quizzes fixture and answers the connection and the id of its
// question, which is the one a report is written for.
func reportsFixture(t *testing.T, url string) (conn *pgx.Conn, questionID string) {
	t.Helper()
	return quizzesFixture(t, url)
}

// report writes one report of the question given.
func report(conn *pgx.Conn, questionID, reason string) error {
	return try(conn, `INSERT INTO reports (id, question_id, reason)
		VALUES (gen_random_uuid(), $1, $2)`, questionID, reason)
}

func TestReportsMigrationSchema(t *testing.T) {
	url := upAll(t)

	// table.column type nullable, as in docs/data-model.md#reports. created_at is NOT
	// NULL because the early signal of the PRD is read over time, and a report with no
	// moment is outside every window it asks for.
	want := []string{
		"reports.created_at timestamp with time zone NO",
		"reports.id uuid NO",
		"reports.question_id uuid NO",
		"reports.reason text NO",
	}
	got := query[string](t, url, `SELECT table_name || '.' || column_name || ' ' || data_type || ' ' || is_nullable
		FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'reports'
		ORDER BY 1`)
	if !slices.Equal(got, want) {
		t.Errorf("columns:\n got %v\nwant %v", got, want)
	}

	// A report with no moment would also be written by a service that forgot the column,
	// so the default is part of the shape and not a convenience.
	defaults := query[string](t, url, `SELECT column_default FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'reports' AND column_name = 'created_at'`)
	if !slices.Equal(defaults, []string{"now()"}) {
		t.Errorf("created_at default: %v, want now()", defaults)
	}

	// Invariant 18: the report is of the question itself, so the question coming back in
	// another session carries it. A key on quiz_questions would not.
	fks := query[string](t, url, `SELECT pg_get_constraintdef(oid)
		FROM pg_constraint WHERE conrelid = 'reports'::regclass AND contype = 'f' ORDER BY 1`)
	want = []string{"FOREIGN KEY (question_id) REFERENCES questions(id) ON DELETE CASCADE"}
	if !slices.Equal(fks, want) {
		t.Errorf("reports foreign keys:\n got %v\nwant %v", fks, want)
	}
}

func TestReportsMigrationIndexes(t *testing.T) {
	// Invariant 17 and RF-33: the second report of the same question is refused by the
	// database. A check the service runs before writing is passed by two simultaneous
	// reports, and both write (door 1).
	t.Run("one report per question", func(t *testing.T) {
		url := upAll(t)
		conn, questionID := reportsFixture(t, url)

		if err := report(conn, questionID, "wrong_answer_key"); err != nil {
			t.Fatalf("the first report was refused: %v", err)
		}
		refusedBy(t, "a second report of the same question",
			report(conn, questionID, "confusing"), "reports_question_id_key")
	})
}

func TestReportsMigrationConstraints(t *testing.T) {
	// RF-33: the reason is one of three, because the early signal of the PRD is read by
	// reason and free text does not group (door 3).
	t.Run("the three reasons", func(t *testing.T) {
		url := upAll(t)
		conn, _ := reportsFixture(t, url)

		for i, reason := range []string{"wrong_answer_key", "out_of_material", "confusing"} {
			questionID := newQuestion(t, conn, i+1)
			if err := report(conn, questionID, reason); err != nil {
				t.Errorf("reason %s was refused: %v", reason, err)
			}
		}
	})

	t.Run("reason out of the list", func(t *testing.T) {
		url := upAll(t)
		conn, questionID := reportsFixture(t, url)

		refusedBy(t, "a reason outside the three",
			report(conn, questionID, "too_hard"), "reports_reason")
	})

	// US-12: deleting the PDF takes the question and the report of it with it (RF-17).
	t.Run("cascade", func(t *testing.T) {
		url := upAll(t)
		conn, questionID := reportsFixture(t, url)
		if err := report(conn, questionID, "out_of_material"); err != nil {
			t.Fatal(err)
		}

		mustExec(t, conn, `DELETE FROM documents WHERE id = $1`, quizzesDocument)
		var left int
		if err := conn.QueryRow(context.Background(), `SELECT count(*) FROM reports`).Scan(&left); err != nil {
			t.Fatal(err)
		}
		if left != 0 {
			t.Errorf("%d report(s) left after the PDF was deleted, want none", left)
		}
	})
}
