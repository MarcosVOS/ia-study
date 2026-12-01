package quiz_test

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app/listing"
	appquiz "github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
)

// The history of a subject at its own layer (item 0022). What the route already asserts
// at the boundary is not repeated here; what is asserted here is what only this layer
// decides: the cursor refused before anything is read, and the subject checked before
// the page is.

// insertQuiz writes one completed session of the subject, so a read that should not
// happen has something to find.
func (e *env) insertQuiz(t *testing.T, subjectID uuid.UUID) {
	t.Helper()
	e.exec(t, `INSERT INTO quizzes (id, subject_id, kind, status, requested_count, created_at, completed_at)
		VALUES (gen_random_uuid(), $1, 'new', 'completed', 10, now(), now())`, subjectID)
}

func TestHistory(t *testing.T) {
	t.Run("refuses_a_cursor_from_another_list", func(t *testing.T) {
		e := newEnv(t)
		e.insertQuiz(t, e.subjectID)
		// O cursor da lista de PDFs decodifica, e a sua chave é um nome e não um
		// instante; o segundo nem decodifica.
		fromDocuments := listing.Encode("aula-01.pdf", uuid.NewV7(), nil)
		for _, cursor := range []string{fromDocuments, "não-é-um-cursor"} {
			if _, err := e.svc.History(context.Background(), e.userID, e.subjectID, cursor, 50); !errors.Is(err, appquiz.ErrInvalidCursor) {
				t.Errorf("cursor %q: %v, want ErrInvalidCursor", cursor, err)
			}
		}

		// A recusa vem antes de qualquer leitura: com a disciplina de outro aluno e um
		// cursor que não é desta lista, quem responde é o cursor.
		other := uuid.NewV7()
		e.exec(t, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'bia@x.com', 'h')`, other)
		if _, err := e.svc.History(context.Background(), other, e.subjectID, fromDocuments, 50); !errors.Is(err, appquiz.ErrInvalidCursor) {
			t.Errorf("%v, want ErrInvalidCursor antes de olhar a disciplina", err)
		}
	})

	t.Run("checks_the_subject_before_reading", func(t *testing.T) {
		e := newEnv(t)
		e.insertQuiz(t, e.subjectID)
		other := uuid.NewV7()
		e.exec(t, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'bia@x.com', 'h')`, other)

		for _, c := range []struct {
			label   string
			userID  uuid.UUID
			subject uuid.UUID
		}{
			{"a disciplina de outro aluno", other, e.subjectID},
			{"um id que ninguém tem", e.userID, uuid.NewV7()},
		} {
			page, err := e.svc.History(context.Background(), c.userID, c.subject, "", 50)
			if !errors.Is(err, subject.ErrNotFound) {
				t.Errorf("%s: %v, want subject.ErrNotFound", c.label, err)
			}
			if len(page.Items) != 0 {
				t.Errorf("%s: %d sessões, want nenhuma", c.label, len(page.Items))
			}
		}

		// O dono lê a mesma disciplina e recebe a sessão.
		page, err := e.svc.History(context.Background(), e.userID, e.subjectID, "", 50)
		if err != nil || len(page.Items) != 1 {
			t.Errorf("o dono leu %d sessões, erro %v, want 1 e nenhum erro", len(page.Items), err)
		}
	})
}
