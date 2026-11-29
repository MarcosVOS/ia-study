package http

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"uuid"
)

// The two routes of answering (item 0018): what the session answers before an answer
// exists, and what writing one answers back. The key never leaves before the answer, and
// the explanation only with a wrong one (RF-29).

// insertQuizWithQuestions writes a session in progress of the subject holding n
// questions of its PDF, each with four options whose key is A, and answers the session's
// id and the ids of its questions in position order.
func (h accountHarness) insertQuizWithQuestions(t *testing.T, subjectID, documentID string, n int) (quizID string, quizQuestionIDs []string) {
	t.Helper()
	quizID = h.insertQuizInProgress(t, subjectID)
	for i := 1; i <= n; i++ {
		var questionID string
		err := h.pool.QueryRow(context.Background(), `INSERT INTO questions
			(id, document_id, statement, explanation, cited_page_number)
			VALUES (gen_random_uuid(), $1, $2, $3, 1) RETURNING id::text`,
			documentID, fmt.Sprintf("Pergunta %d?", i),
			fmt.Sprintf("Porque a alternativa A da pergunta %d diz isso.", i)).Scan(&questionID)
		if err != nil {
			t.Fatal(err)
		}
		for j, label := range []string{"A", "B", "C", "D"} {
			if _, err := h.pool.Exec(context.Background(), `INSERT INTO options
				(id, question_id, label, text, is_answer_key) VALUES (gen_random_uuid(), $1, $2, $3, $4)`,
				questionID, label, "alternativa "+label, j == 0); err != nil {
				t.Fatal(err)
			}
		}
		var quizQuestionID string
		err = h.pool.QueryRow(context.Background(), `INSERT INTO quiz_questions
			(id, quiz_id, question_id, position) VALUES (gen_random_uuid(), $1, $2, $3)
			RETURNING id::text`, quizID, questionID, i).Scan(&quizQuestionID)
		if err != nil {
			t.Fatal(err)
		}
		quizQuestionIDs = append(quizQuestionIDs, quizQuestionID)
	}
	return quizID, quizQuestionIDs
}

// optionID answers the id of one option of the question that quiz_question presents.
func (h accountHarness) optionID(t *testing.T, quizQuestionID, label string) string {
	t.Helper()
	var id string
	err := h.pool.QueryRow(context.Background(), `SELECT o.id::text FROM options o
		JOIN quiz_questions qq ON qq.question_id = o.question_id
		WHERE qq.id = $1 AND o.label = $2`, quizQuestionID, label).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func readQuiz(t *testing.T, label string, r response) Quiz {
	t.Helper()
	var got Quiz
	if err := json.Unmarshal(r.body, &got); err != nil {
		t.Fatalf("%s: body %s: %v", label, r.body, err)
	}
	return got
}

func readAnswerResult(t *testing.T, label string, r response) AnswerResult {
	t.Helper()
	var got AnswerResult
	if err := json.Unmarshal(r.body, &got); err != nil {
		t.Fatalf("%s: body %s: %v", label, r.body, err)
	}
	return got
}

func answerBody(optionID string) string { return `{"option_id":"` + optionID + `"}` }

func TestGetQuiz(t *testing.T) {
	h := newAccountHarness(t, false)
	_, ana := h.signUp(t, "ana@x.com", subjectPassword)

	t.Run("in position order", func(t *testing.T) {
		subjectID, documentID := h.readySubject(t, ana, "Gestão e Qualidade de Software")
		quizID, questions := h.insertQuizWithQuestions(t, subjectID, documentID, 3)

		r := h.send(t, "GET", "/api/quizzes/"+quizID, "", ana, nil)
		if r.code != 200 {
			t.Fatalf("status %d body %s, want 200", r.code, r.body)
		}
		got := readQuiz(t, "in position order", r)

		// Every question of the session comes at once, in position order: a session
		// holds at most 20 and the screen never pages (ADR-0014, invariant 10).
		if len(got.Questions) != 3 {
			t.Fatalf("questions %d, want 3", len(got.Questions))
		}
		for i, q := range got.Questions {
			if q.Position != i+1 {
				t.Errorf("question %d is at position %d, want %d", i, q.Position, i+1)
			}
			if q.Id.String() != questions[i] {
				t.Errorf("question at position %d is %s, want %s", i+1, q.Id, questions[i])
			}
			if len(q.Options) != 4 {
				t.Errorf("question %d has %d options, want 4", i+1, len(q.Options))
			}
		}
		if got.Subject.Name != "Gestão e Qualidade de Software" {
			t.Errorf("subject name %q, want the subject's", got.Subject.Name)
		}
		if got.AnsweredCount != 0 || got.CorrectCount != 0 {
			t.Errorf("answered %d correct %d, want 0 and 0 with nothing answered",
				got.AnsweredCount, got.CorrectCount)
		}
	})

	t.Run("hides the answer key", func(t *testing.T) {
		subjectID, documentID := h.readySubject(t, ana, "Engenharia de Requisitos")
		quizID, _ := h.insertQuizWithQuestions(t, subjectID, documentID, 2)

		r := h.send(t, "GET", "/api/quizzes/"+quizID, "", ana, nil)
		if r.code != 200 {
			t.Fatalf("status %d body %s, want 200", r.code, r.body)
		}
		// Door 4, asserted on the bytes rather than on the decoded struct: whoever reads
		// this answer before answering must not be able to tell which option is the key,
		// and a field the struct drops would still be in the payload.
		body := string(r.body)
		for _, forbidden := range []string{"is_answer_key", "answer_key_option_id", "explanation", "citation"} {
			if strings.Contains(body, forbidden) {
				t.Errorf("the answer of a session with nothing answered carries %q: %s", forbidden, body)
			}
		}
		got := readQuiz(t, "hides the answer key", r)
		for _, q := range got.Questions {
			if q.Answer != nil {
				t.Errorf("question %d carries an answer with nothing answered", q.Position)
			}
		}
	})

	t.Run("answered question carries the explanation", func(t *testing.T) {
		subjectID, documentID := h.readySubject(t, ana, "Arquitetura de Software")
		quizID, questions := h.insertQuizWithQuestions(t, subjectID, documentID, 2)

		// A correct answer: inside the session the explanation comes anyway, because
		// T-12 shows it for a correct answer too (door 5).
		key := h.optionID(t, questions[0], "A")
		if r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/answer", answerBody(key), ana, nil); r.code != 201 {
			t.Fatalf("answering: status %d body %s, want 201", r.code, r.body)
		}

		got := readQuiz(t, "answered", h.send(t, "GET", "/api/quizzes/"+quizID, "", ana, nil))
		answered := got.Questions[0]
		if answered.Answer == nil {
			t.Fatal("the answered question carries no answer")
		}
		if !answered.Answer.IsCorrect {
			t.Error("the answer to the key is not correct")
		}
		if answered.Answer.AnswerKeyOptionId.String() != key {
			t.Errorf("answer_key_option_id %s, want %s", answered.Answer.AnswerKeyOptionId, key)
		}
		if answered.Answer.Explanation == nil || *answered.Answer.Explanation == "" {
			t.Error("the answered question carries no explanation")
		}
		if answered.Answer.Citation == nil || answered.Answer.Citation.DocumentName != "aula-01.pdf" ||
			answered.Answer.Citation.PageNumber != 1 {
			t.Errorf("citation %+v, want aula-01.pdf page 1", answered.Answer.Citation)
		}
		// And the one still unanswered carries none of it.
		if got.Questions[1].Answer != nil {
			t.Error("the question still unanswered carries an answer")
		}
		if got.AnsweredCount != 1 || got.CorrectCount != 1 {
			t.Errorf("answered %d correct %d, want 1 and 1", got.AnsweredCount, got.CorrectCount)
		}
	})
}

func TestAnswerQuizQuestion(t *testing.T) {
	h := newAccountHarness(t, false)
	_, ana := h.signUp(t, "ana@x.com", subjectPassword)

	// answerable leaves a subject with a session of n questions and answers the ids.
	answerable := func(t *testing.T, name string, n int) (quizID string, questions []string) {
		t.Helper()
		subjectID, documentID := h.readySubject(t, ana, name)
		return h.insertQuizWithQuestions(t, subjectID, documentID, n)
	}

	t.Run("correct", func(t *testing.T) {
		_, questions := answerable(t, "Qualidade de Software", 2)
		key := h.optionID(t, questions[0], "A")

		r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/answer", answerBody(key), ana, nil)
		if r.code != 201 {
			t.Fatalf("status %d body %s, want 201", r.code, r.body)
		}
		got := readAnswerResult(t, "correct", r)
		if !got.IsCorrect {
			t.Error("is_correct is false for the option that is the key")
		}
		if got.OptionId.String() != key {
			t.Errorf("option_id %s, want the chosen %s", got.OptionId, key)
		}
		// RF-28: the correction is written with the answer, not derived on reading.
		if n := h.count(t, `SELECT count(*) FROM answers WHERE quiz_question_id = $1 AND is_correct`,
			questions[0]); n != 1 {
			t.Errorf("answers written as correct: %d, want 1", n)
		}
	})

	t.Run("wrong", func(t *testing.T) {
		_, questions := answerable(t, "Testes de Software", 2)
		other := h.optionID(t, questions[0], "C")

		r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/answer", answerBody(other), ana, nil)
		if r.code != 201 {
			t.Fatalf("status %d body %s, want 201", r.code, r.body)
		}
		got := readAnswerResult(t, "wrong", r)
		if got.IsCorrect {
			t.Error("is_correct is true for an option that is not the key")
		}
		if n := h.count(t, `SELECT count(*) FROM answers WHERE quiz_question_id = $1 AND NOT is_correct`,
			questions[0]); n != 1 {
			t.Errorf("answers written as wrong: %d, want 1", n)
		}
	})

	t.Run("correct carries no explanation", func(t *testing.T) {
		_, questions := answerable(t, "Processos de Software", 2)
		key := h.optionID(t, questions[0], "A")

		r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/answer", answerBody(key), ana, nil)
		got := readAnswerResult(t, "correct carries no explanation", r)
		// RF-29: the student who got it right is told the key and nothing else.
		if got.Explanation != nil {
			t.Errorf("explanation %q on a correct answer, want none", *got.Explanation)
		}
		if got.Citation != nil {
			t.Errorf("citation %+v on a correct answer, want none", got.Citation)
		}
		if got.AnswerKeyOptionId.String() != key {
			t.Errorf("answer_key_option_id %s, want %s", got.AnswerKeyOptionId, key)
		}
	})

	t.Run("wrong carries the citation", func(t *testing.T) {
		_, questions := answerable(t, "Gerência de Configuração", 2)
		key := h.optionID(t, questions[0], "A")
		other := h.optionID(t, questions[0], "B")

		r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/answer", answerBody(other), ana, nil)
		got := readAnswerResult(t, "wrong carries the citation", r)
		if got.AnswerKeyOptionId.String() != key {
			t.Errorf("answer_key_option_id %s, want the key %s", got.AnswerKeyOptionId, key)
		}
		if got.Explanation == nil || *got.Explanation == "" {
			t.Fatal("a wrong answer carries no explanation (US-15)")
		}
		if got.Citation == nil {
			t.Fatal("a wrong answer carries no citation (US-15)")
		}
		if got.Citation.DocumentName != "aula-01.pdf" || got.Citation.PageNumber != 1 {
			t.Errorf("citation %+v, want aula-01.pdf page 1", *got.Citation)
		}
	})

	t.Run("answer exists", func(t *testing.T) {
		_, questions := answerable(t, "Métricas de Software", 2)
		key := h.optionID(t, questions[0], "A")
		other := h.optionID(t, questions[0], "D")
		if r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/answer", answerBody(key), ana, nil); r.code != 201 {
			t.Fatalf("the first answer: status %d body %s, want 201", r.code, r.body)
		}

		r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/answer", answerBody(other), ana, nil)
		if r.code != 409 || r.problem.Code != AnswerExists {
			t.Fatalf("status %d code %q, want 409 answer_exists", r.code, r.problem.Code)
		}
		// RF-27: the answer does not change, so the second request leaves the first one.
		if n := h.count(t, `SELECT count(*) FROM answers WHERE quiz_question_id = $1`, questions[0]); n != 1 {
			t.Errorf("answers of the question: %d, want the first one alone", n)
		}
		if n := h.count(t, `SELECT count(*) FROM answers WHERE quiz_question_id = $1 AND option_id = $2`,
			questions[0], key); n != 1 {
			t.Error("the answer stored is no longer the first one")
		}
	})

	t.Run("question out of order", func(t *testing.T) {
		_, questions := answerable(t, "Qualidade de Produto", 3)
		key := h.optionID(t, questions[2], "A")

		// RF-26: the third question is not the first without an answer.
		r := h.send(t, "POST", "/api/quiz_questions/"+questions[2]+"/answer", answerBody(key), ana, nil)
		if r.code != 409 || r.problem.Code != QuestionOutOfOrder {
			t.Fatalf("status %d code %q, want 409 question_out_of_order", r.code, r.problem.Code)
		}
		if n := h.count(t, `SELECT count(*) FROM answers WHERE quiz_question_id = $1`, questions[2]); n != 0 {
			t.Errorf("answers written out of order: %d, want none", n)
		}
	})

	t.Run("quiz not in progress", func(t *testing.T) {
		quizID, questions := answerable(t, "Verificação e Validação", 2)
		if _, err := h.pool.Exec(context.Background(),
			`UPDATE quizzes SET status = 'completed', completed_at = now() WHERE id = $1`, quizID); err != nil {
			t.Fatal(err)
		}
		key := h.optionID(t, questions[0], "A")

		r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/answer", answerBody(key), ana, nil)
		if r.code != 409 || r.problem.Code != QuizNotInProgress {
			t.Fatalf("status %d code %q, want 409 quiz_not_in_progress", r.code, r.problem.Code)
		}
	})

	t.Run("invalid option", func(t *testing.T) {
		_, questions := answerable(t, "Manutenção de Software", 2)
		// An option of the next question is a real option, and not one of this
		// question's own (invariant 15).
		other := h.optionID(t, questions[1], "A")

		r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/answer", answerBody(other), ana, nil)
		if r.code != 422 {
			t.Fatalf("status %d body %s, want 422", r.code, r.body)
		}
		checkPreparationFields(t, "invalid option", r, FieldError{Field: "option_id", Code: InvalidOption})
		if n := h.count(t, `SELECT count(*) FROM answers WHERE quiz_question_id = $1`, questions[0]); n != 0 {
			t.Errorf("answers written with an option of another question: %d, want none", n)
		}
	})

	// The 400 the contract declares on both routes: an id that is not a uuid, and a body
	// that is not what the route asks for.
	t.Run("malformed", func(t *testing.T) {
		_, questions := answerable(t, "Engenharia de Usabilidade", 1)
		checkProblem(t, "a quiz id that is not a uuid",
			h.send(t, "GET", "/api/quizzes/not-a-uuid", "", ana, nil), 400, MalformedRequest)
		checkProblem(t, "a quiz_question id that is not a uuid",
			h.send(t, "POST", "/api/quiz_questions/not-a-uuid/answer", answerBody(uuid.NewV7().String()), ana, nil),
			400, MalformedRequest)
		checkProblem(t, "a body that is not json",
			h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/answer", "{", ana, nil),
			400, MalformedRequest)
		// A body that is valid JSON but carries no option is answered by the contract's
		// own validation, before the handler runs. Which is why the handler's
		// `req.Body == nil` guard - the convention items 0011 and 0017 also follow - is
		// unreachable over HTTP and is not claimed by any check.
		checkProblem(t, "a body that decodes to null",
			h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/answer", "null", ana, nil),
			422, ValidationFailed)
	})

	t.Run("carries the quiz status", func(t *testing.T) {
		quizID, questions := answerable(t, "Usabilidade", 2)

		first := readAnswerResult(t, "first", h.send(t, "POST",
			"/api/quiz_questions/"+questions[0]+"/answer", answerBody(h.optionID(t, questions[0], "A")), ana, nil))
		if string(first.QuizStatus) != "in_progress" {
			t.Errorf("quiz_status %q after the first of two, want in_progress", first.QuizStatus)
		}

		// RF-30: the answer that leaves no question without one concludes the session.
		last := readAnswerResult(t, "last", h.send(t, "POST",
			"/api/quiz_questions/"+questions[1]+"/answer", answerBody(h.optionID(t, questions[1], "B")), ana, nil))
		if string(last.QuizStatus) != "completed" {
			t.Errorf("quiz_status %q after the last one, want completed", last.QuizStatus)
		}
		if n := h.count(t, `SELECT count(*) FROM quizzes WHERE id = $1 AND status = 'completed'
			AND completed_at IS NOT NULL`, quizID); n != 1 {
			t.Error("the session was not left completed with the moment it ended")
		}
	})
}
