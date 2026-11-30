package testsupport

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// OwnedTables walks the foreign keys from users and returns every table that reaches it,
// in a stable order. The list comes from the catalogue, never from a list kept by hand:
// a table added with its ON DELETE CASCADE (docs/data-model.md, "Posse") joins the
// deletion tests by itself, and one added without a cascade fails them.
//
// A table with no foreign key into that chain is not here. Today that is login_attempts,
// which the deletion deletes by email, and River's own tables, which are not the
// student's. Each test names those explicitly.
func OwnedTables(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `
		WITH RECURSIVE fk AS (
			SELECT tc.table_name AS child, ccu.table_name AS parent
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage kcu
				ON kcu.constraint_name = tc.constraint_name AND kcu.table_schema = tc.table_schema
			JOIN information_schema.constraint_column_usage ccu
				ON ccu.constraint_name = tc.constraint_name AND ccu.table_schema = tc.table_schema
			WHERE tc.constraint_type = 'FOREIGN KEY' AND tc.table_schema = 'public'
		), owned AS (
			SELECT child FROM fk WHERE parent = 'users'
			UNION
			SELECT fk.child FROM fk JOIN owned ON fk.parent = owned.child
		)
		SELECT child FROM owned ORDER BY child`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		out = append(out, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// OwnershipPath is how a row of each owned table names its student, as an SQL predicate
// over $1. A table the walk finds and this map does not hold fails the deletion tests,
// which is the cue for the item that created it to join it here and to fill it in the
// tests' fixture.
var OwnershipPath = map[string]string{
	"sessions":        "user_id = $1::uuid",
	"password_resets": "user_id = $1::uuid",
	"subjects":        "user_id = $1::uuid",
	"documents":       "subject_id IN (SELECT id FROM subjects WHERE user_id = $1::uuid)",
	"pages": "document_id IN (SELECT d.id FROM documents d JOIN subjects s ON s.id = d.subject_id " +
		"WHERE s.user_id = $1::uuid)",
	// The six tables of item 0017. A question and an option belong to the student
	// through the PDF they were generated from; a preparation and a session, through
	// the subject (docs/data-model.md).
	"questions": "document_id IN (SELECT d.id FROM documents d JOIN subjects s ON s.id = d.subject_id " +
		"WHERE s.user_id = $1::uuid)",
	"options": "question_id IN (SELECT q.id FROM questions q JOIN documents d ON d.id = q.document_id " +
		"JOIN subjects s ON s.id = d.subject_id WHERE s.user_id = $1::uuid)",
	"quiz_preparations": "subject_id IN (SELECT id FROM subjects WHERE user_id = $1::uuid)",
	"quiz_preparation_documents": "quiz_preparation_id IN (SELECT p.id FROM quiz_preparations p " +
		"JOIN subjects s ON s.id = p.subject_id WHERE s.user_id = $1::uuid)",
	"quizzes": "subject_id IN (SELECT id FROM subjects WHERE user_id = $1::uuid)",
	"quiz_questions": "quiz_id IN (SELECT q.id FROM quizzes q JOIN subjects s ON s.id = q.subject_id " +
		"WHERE s.user_id = $1::uuid)",
	"answers": "quiz_question_id IN (SELECT qq.id FROM quiz_questions qq " +
		"JOIN quizzes q ON q.id = qq.quiz_id JOIN subjects s ON s.id = q.subject_id " +
		"WHERE s.user_id = $1::uuid)",
	// A report belongs to the question, so its student is the one of the PDF the
	// question was generated from (item 0020).
	"reports": "question_id IN (SELECT q.id FROM questions q " +
		"JOIN documents d ON d.id = q.document_id JOIN subjects s ON s.id = d.subject_id " +
		"WHERE s.user_id = $1::uuid)",
}

// CountOwned counts the rows of table that belong to the student of userID.
func CountOwned(t *testing.T, pool *pgxpool.Pool, table, userID string) int {
	t.Helper()
	path, ok := OwnershipPath[table]
	if !ok {
		t.Fatalf("table %q reaches users but OwnershipPath does not say how to count one student's rows: add it there and fill it in the deletion fixtures", table)
	}
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM `+table+` WHERE `+path, userID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
