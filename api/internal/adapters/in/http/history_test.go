package http

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
)

// The history of a subject (item 0022): the sessions T-11 lists, newest first, each with
// the counts that leave the reported questions out (RF-36).

// quizSummary is one item of the answer, with the exact keys of QuizSummary.
type quizSummary struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
	AnsweredCount int    `json:"answered_count"`
	CorrectCount  int    `json:"correct_count"`
}

// quizList is the answer of the collection, with the exact keys of QuizList.
type quizList struct {
	Items      []quizSummary `json:"items"`
	NextCursor *string       `json:"next_cursor"`
}

func (l quizList) ids() []string {
	out := make([]string, len(l.Items))
	for i, it := range l.Items {
		out[i] = it.ID
	}
	return out
}

func (h accountHarness) listQuizzes(t *testing.T, token, subjectID, query string) quizList {
	t.Helper()
	r := h.send(t, "GET", "/api/subjects/"+subjectID+"/quizzes"+query, "", token, nil)
	if r.code != 200 {
		t.Fatalf("list %q: status %d body %s", query, r.code, r.body)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(r.body, &top); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(top))
	for k := range top {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"items", "next_cursor"}) {
		t.Fatalf("list %q: body keys %v, want exactly items and next_cursor", query, keys)
	}
	var out quizList
	if err := json.Unmarshal(r.body, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// insertQuizAt writes a session of the subject with a chosen kind, status and creation
// instant, which is what puts the history in a known order. Only the worker creates one
// in the real environment (item 0017 S2).
func (h accountHarness) insertQuizAt(t *testing.T, subjectID, kind, status, createdAt string) string {
	t.Helper()
	var id string
	// A sessão concluída carrega o instante em que terminou, e a em andamento não
	// carrega nenhum (quizzes_completed_at_with_status).
	err := h.pool.QueryRow(context.Background(),
		`INSERT INTO quizzes (id, subject_id, kind, status, requested_count, created_at, completed_at)
		 VALUES (gen_random_uuid(), $1, $2, $3, 10, $4,
		   CASE WHEN $3 = 'completed' THEN $4::timestamptz END) RETURNING id::text`,
		subjectID, kind, status, createdAt).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// addAnsweredQuestion writes one question of the session with its four options, the
// student's answer, and the report that takes it out of the counts when reported is
// true (RF-36). The key is always the option A, so a correct answer is A and a wrong
// one is B.
func (h accountHarness) addAnsweredQuestion(t *testing.T, quizID, documentID string, position int, correct, reported bool) {
	t.Helper()
	ctx := context.Background()
	var questionID string
	err := h.pool.QueryRow(ctx, `INSERT INTO questions
		(id, document_id, statement, explanation, cited_page_number)
		VALUES (gen_random_uuid(), $1, $2, $3, 1) RETURNING id::text`,
		documentID, fmt.Sprintf("Pergunta %d?", position),
		fmt.Sprintf("Porque a alternativa A da pergunta %d diz isso.", position)).Scan(&questionID)
	if err != nil {
		t.Fatal(err)
	}
	for j, label := range []string{"A", "B", "C", "D"} {
		if _, err := h.pool.Exec(ctx, `INSERT INTO options
			(id, question_id, label, text, is_answer_key) VALUES (gen_random_uuid(), $1, $2, $3, $4)`,
			questionID, label, "alternativa "+label, j == 0); err != nil {
			t.Fatal(err)
		}
	}
	var quizQuestionID string
	err = h.pool.QueryRow(ctx, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
		VALUES (gen_random_uuid(), $1, $2, $3) RETURNING id::text`,
		quizID, questionID, position).Scan(&quizQuestionID)
	if err != nil {
		t.Fatal(err)
	}
	chosen := "B"
	if correct {
		chosen = "A"
	}
	_, err = h.pool.Exec(ctx, `INSERT INTO answers
		(id, quiz_question_id, question_id, option_id, is_correct, answered_at)
		SELECT gen_random_uuid(), $1, $2, o.id, $3, now()
		FROM options o WHERE o.question_id = $2 AND o.label = $4`,
		quizQuestionID, questionID, correct, chosen)
	if err != nil {
		t.Fatal(err)
	}
	if reported {
		if _, err := h.pool.Exec(ctx, `INSERT INTO reports (id, question_id, reason)
			VALUES (gen_random_uuid(), $1, 'wrong_answer_key')`, questionID); err != nil {
			t.Fatal(err)
		}
	}
}

// addUnansweredQuestion writes one question of the session with no answer, which the
// counts never see.
func (h accountHarness) addUnansweredQuestion(t *testing.T, quizID, documentID string, position int) {
	t.Helper()
	ctx := context.Background()
	var questionID string
	err := h.pool.QueryRow(ctx, `INSERT INTO questions
		(id, document_id, statement, explanation, cited_page_number)
		VALUES (gen_random_uuid(), $1, $2, 'Porque sim.', 1) RETURNING id::text`,
		documentID, fmt.Sprintf("Pergunta %d?", position)).Scan(&questionID)
	if err != nil {
		t.Fatal(err)
	}
	for j, label := range []string{"A", "B", "C", "D"} {
		if _, err := h.pool.Exec(ctx, `INSERT INTO options
			(id, question_id, label, text, is_answer_key) VALUES (gen_random_uuid(), $1, $2, $3, $4)`,
			questionID, label, "alternativa "+label, j == 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.pool.Exec(ctx, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
		VALUES (gen_random_uuid(), $1, $2, $3)`, quizID, questionID, position); err != nil {
		t.Fatal(err)
	}
}

func TestListQuizzes(t *testing.T) {
	t.Run("order_and_fields", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		subjectID, documentID := h.readySubject(t, token, "Gestão e Qualidade de Software")

		// Inserted oldest first, so the order of the answer is not the order of writing.
		oldest := h.insertQuizAt(t, subjectID, "new", "completed", "2026-10-22T10:00:00Z")
		middle := h.insertQuizAt(t, subjectID, "retry", "completed", "2026-10-23T10:00:00Z")
		newest := h.insertQuizAt(t, subjectID, "new", "in_progress", "2026-10-24T10:00:00Z")
		h.addAnsweredQuestion(t, oldest, documentID, 1, true, false)
		h.addAnsweredQuestion(t, oldest, documentID, 2, false, false)

		page := h.listQuizzes(t, token, subjectID, "")
		if want := []string{newest, middle, oldest}; !slices.Equal(page.ids(), want) {
			t.Errorf("order %v, want the newest first %v", page.ids(), want)
		}
		if page.NextCursor != nil {
			t.Errorf("next_cursor %v on the only page, want null", *page.NextCursor)
		}

		// The six fields of QuizSummary, and no seventh: the questions stay in the
		// detail route.
		var items []map[string]json.RawMessage
		r := h.send(t, "GET", "/api/subjects/"+subjectID+"/quizzes", "", token, nil)
		var body struct {
			Items []map[string]json.RawMessage `json:"items"`
		}
		if err := json.Unmarshal(r.body, &body); err != nil {
			t.Fatal(err)
		}
		items = body.Items
		keys := make([]string, 0, len(items[0]))
		for k := range items[0] {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		want := []string{"answered_count", "correct_count", "created_at", "id", "kind", "status"}
		if !slices.Equal(keys, want) {
			t.Errorf("item keys %v, want exactly %v", keys, want)
		}

		// kind and status, both values of each.
		for _, c := range []struct {
			id, kind, status string
		}{
			{newest, "new", "in_progress"},
			{middle, "retry", "completed"},
			{oldest, "new", "completed"},
		} {
			i := slices.IndexFunc(page.Items, func(it quizSummary) bool { return it.ID == c.id })
			if i == -1 {
				t.Fatalf("session %s is not in the page", c.id)
			}
			if got := page.Items[i]; got.Kind != c.kind || got.Status != c.status {
				t.Errorf("session %s: kind %q status %q, want %q and %q", c.id, got.Kind, got.Status, c.kind, c.status)
			}
		}
		last := page.Items[2]
		if last.CreatedAt[:10] != "2026-10-22" {
			t.Errorf("created_at %q, want the day it was created", last.CreatedAt)
		}
		if last.AnsweredCount != 2 || last.CorrectCount != 1 {
			t.Errorf("counts %d of %d, want 1 of 2", last.CorrectCount, last.AnsweredCount)
		}
	})

	t.Run("limit_and_cursor", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		var all []string
		for _, day := range []string{"2026-10-24", "2026-10-23", "2026-10-22"} {
			all = append(all, h.insertQuizAt(t, id, "new", "completed", day+"T10:00:00Z"))
		}

		first := h.listQuizzes(t, token, id, "?limit=2")
		if len(first.Items) != 2 || first.NextCursor == nil {
			t.Fatalf("limit=2: %d items, next_cursor %v, want 2 and a cursor", len(first.Items), first.NextCursor)
		}
		if !slices.Equal(first.ids(), all[:2]) {
			t.Errorf("first page %v, want %v", first.ids(), all[:2])
		}
		second := h.listQuizzes(t, token, id, "?limit=2&cursor="+*first.NextCursor)
		if !slices.Equal(second.ids(), all[2:]) || second.NextCursor != nil {
			t.Errorf("second page %v cursor %v, want %v and null", second.ids(), second.NextCursor, all[2:])
		}
	})

	t.Run("limit_bounds", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		// 101 sessions: enough for the default page, for the ceiling, and for one more.
		_, err := h.pool.Exec(context.Background(),
			`INSERT INTO quizzes (id, subject_id, kind, status, requested_count, created_at, completed_at)
			 SELECT gen_random_uuid(), $1, 'new', 'completed', 10,
			   timestamptz '2026-10-01T10:00:00Z' + (n || ' minutes')::interval,
			   timestamptz '2026-10-01T10:00:00Z' + (n || ' minutes')::interval
			 FROM generate_series(1, 101) AS n`, id)
		if err != nil {
			t.Fatal(err)
		}

		for _, c := range []struct {
			query string
			want  int
		}{
			{"", 50},
			{"?limit=0", 1},
			{"?limit=101", 100},
		} {
			if got := h.listQuizzes(t, token, id, c.query); len(got.Items) != c.want {
				t.Errorf("list %q: %d items, want %d", c.query, len(got.Items), c.want)
			}
		}
	})

	t.Run("counts_leave_the_reported_out", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		subjectID, documentID := h.readySubject(t, token, "Gestão e Qualidade de Software")
		quizID := h.insertQuizAt(t, subjectID, "new", "completed", "2026-10-22T10:00:00Z")
		h.addAnsweredQuestion(t, quizID, documentID, 1, true, false)
		h.addAnsweredQuestion(t, quizID, documentID, 2, false, false)
		// Respondida e certa, mas reportada: não conta em nenhum dos dois (RF-36).
		h.addAnsweredQuestion(t, quizID, documentID, 3, true, true)
		h.addUnansweredQuestion(t, quizID, documentID, 4)

		page := h.listQuizzes(t, token, subjectID, "")
		if got := page.Items[0]; got.AnsweredCount != 2 || got.CorrectCount != 1 {
			t.Errorf("counts %d of %d, want 1 of 2: a reportada e a sem resposta ficam fora",
				got.CorrectCount, got.AnsweredCount)
		}
	})

	t.Run("same_created_at", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		a := h.insertQuizAt(t, id, "new", "completed", "2026-10-22T10:00:00Z")
		b := h.insertQuizAt(t, id, "new", "completed", "2026-10-22T10:00:00Z")
		want := []string{a, b}
		slices.Sort(want)
		slices.Reverse(want)

		first := h.listQuizzes(t, token, id, "?limit=1")
		if first.NextCursor == nil {
			t.Fatal("limit=1 com duas sessões: next_cursor nulo, want um cursor")
		}
		second := h.listQuizzes(t, token, id, "?limit=1&cursor="+*first.NextCursor)
		got := append(first.ids(), second.ids()...)
		if !slices.Equal(got, want) {
			t.Errorf("empate de created_at: %v, want o id decrescente %v", got, want)
		}

		// Reler as mesmas páginas com os mesmos cursores responde as mesmas sessões.
		again := h.listQuizzes(t, token, id, "?limit=1")
		againSecond := h.listQuizzes(t, token, id, "?limit=1&cursor="+*again.NextCursor)
		if !slices.Equal(append(again.ids(), againSecond.ids()...), want) {
			t.Error("a mesma página lida de novo respondeu outra coisa")
		}
	})

	t.Run("invalid_cursor", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		h.insertQuizAt(t, id, "new", "completed", "2026-10-22T10:00:00Z")
		// Dois PDFs, para que a lista deles emita um cursor na primeira página.
		for _, name := range []string{"aula-01.pdf", "aula-02.pdf"} {
			if r := h.upload(t, token, id, name, pdf(1)); r.code != 201 {
				t.Fatalf("upload %s: status %d body %s", name, r.code, r.body)
			}
		}
		// O cursor da lista de PDFs decodifica, e a sua chave é um nome e não um
		// instante: não foi esta lista que o emitiu.
		documents := h.listDocuments(t, token, id, "?limit=0")
		if documents.NextCursor == nil {
			t.Fatal("a lista de PDFs não emitiu cursor")
		}
		for _, cursor := range []string{"não-é-um-cursor", *documents.NextCursor} {
			r := h.send(t, "GET", "/api/subjects/"+id+"/quizzes?cursor="+cursor, "", token, nil)
			if r.code != 400 || r.problem.Code != InvalidCursor {
				t.Errorf("cursor %q: status %d code %q, want 400 invalid_cursor", cursor, r.code, r.problem.Code)
			}
		}
	})

	t.Run("other_student", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		h.insertQuizAt(t, id, "new", "completed", "2026-10-22T10:00:00Z")
		_, other := h.signUp(t, "bia@x.com", subjectPassword)

		for _, c := range []struct {
			label, subject, token string
		}{
			{"a disciplina de outro aluno", id, other},
			{"um id que ninguém tem", "0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01", token},
		} {
			r := h.send(t, "GET", "/api/subjects/"+c.subject+"/quizzes", "", c.token, nil)
			if r.code != 404 || r.problem.Code != NotFound {
				t.Errorf("%s: status %d code %q, want 404 not_found", c.label, r.code, r.problem.Code)
			}
		}
	})

	t.Run("no_quizzes", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		page := h.listQuizzes(t, token, id, "")
		if len(page.Items) != 0 || page.NextCursor != nil {
			t.Errorf("disciplina sem sessão: %d itens, cursor %v, want nenhum item e null",
				len(page.Items), page.NextCursor)
		}
	})

	// O item 0022 escreveu este caso quando apagar o PDF ainda deixava a sessão sem
	// nenhuma questão, e anotou que apagá-la era do item 0021. O item 0021 é este:
	// uma sessão concluída cujas questões respondidas eram todas do PDF apagado é
	// apagada e sai do histórico (US-12, door 1 de delete-document-session). A
	// asserção virou junto com a regra; o que o 0022 prova aqui é que a lista não
	// mostra a sessão que a deleção levou.
	t.Run("quiz_left_without_questions", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		subjectID, documentID := h.readySubject(t, token, "Gestão e Qualidade de Software")
		quizID := h.insertQuizAt(t, subjectID, "new", "completed", "2026-10-22T10:00:00Z")
		h.addAnsweredQuestion(t, quizID, documentID, 1, true, false)
		if r := h.send(t, "DELETE", "/api/documents/"+documentID, "", token, nil); r.code != 204 {
			t.Fatalf("apagar o PDF: status %d body %s", r.code, r.body)
		}

		page := h.listQuizzes(t, token, subjectID, "")
		if len(page.Items) != 0 || page.NextCursor != nil {
			t.Fatalf("%d sessões e cursor %v, want nenhuma: a sessão sem resposta respondida sai do histórico",
				len(page.Items), page.NextCursor)
		}
		if n := h.count(t, `SELECT count(*) FROM quizzes WHERE id = $1`, quizID); n != 0 {
			t.Errorf("a linha da sessão ficou: %d, want apagada com o PDF (US-12)", n)
		}
	})

	t.Run("a_quiz_created_between_pages", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		var all []string
		for _, day := range []string{"2026-10-24", "2026-10-23", "2026-10-22"} {
			all = append(all, h.insertQuizAt(t, id, "new", "completed", day+"T10:00:00Z"))
		}

		first := h.listQuizzes(t, token, id, "?limit=2")
		if first.NextCursor == nil {
			t.Fatal("primeira página sem cursor")
		}
		// Uma sessão mais recente nasce entre as duas leituras: a posição do keyset é a
		// última linha lida, e não um deslocamento (door 1).
		h.insertQuizAt(t, id, "new", "completed", "2026-10-25T10:00:00Z")

		second := h.listQuizzes(t, token, id, "?limit=2&cursor="+*first.NextCursor)
		if !slices.Equal(second.ids(), all[2:]) {
			t.Errorf("segunda página %v, want %v: nem repete nem pula", second.ids(), all[2:])
		}
	})
}
