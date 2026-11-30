package http

import (
	"context"
	"encoding/json"
	"testing"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

// The route of reporting a question (item 0020): what it writes, how the session is left
// and the refusals the student reads. What a reported question stops counting for is
// asserted where it is read, in quizzes_test.go.

func reportBody(reason string) string { return `{"reason":"` + reason + `"}` }

func readReportResult(t *testing.T, label string, r response) ReportResult {
	t.Helper()
	var got ReportResult
	if err := json.Unmarshal(r.body, &got); err != nil {
		t.Fatalf("%s: body %s: %v", label, r.body, err)
	}
	return got
}

func TestReportQuizQuestion(t *testing.T) {
	h := newAccountHarness(t, false)
	_, ana := h.signUp(t, "ana@x.com", subjectPassword)

	// reportable leaves a subject with a session of n questions and answers the ids.
	reportable := func(t *testing.T, name string, n int) (quizID string, questions []string) {
		t.Helper()
		subjectID, documentID := h.readySubject(t, ana, name)
		return h.insertQuizWithQuestions(t, subjectID, documentID, n)
	}

	// RF-33: the three motives are written as the student chose them, and each is read
	// back by reason, which is what the early signal of the PRD groups by.
	t.Run("writes the report", func(t *testing.T) {
		for _, reason := range []string{"wrong_answer_key", "out_of_material", "confusing"} {
			_, questions := reportable(t, "Qualidade "+reason, 2)

			r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/report", reportBody(reason), ana, nil)
			if r.code != 201 {
				t.Fatalf("%s: status %d body %s, want 201", reason, r.code, r.body)
			}
			got := readReportResult(t, reason, r)
			if string(got.QuizStatus) != "in_progress" {
				t.Errorf("%s: quiz_status %q with a question left, want in_progress", reason, got.QuizStatus)
			}
			// The report is of the question, not of the row of the session that
			// presented it (invariant 18, door 2).
			if n := h.count(t, `SELECT count(*) FROM reports r
				JOIN quiz_questions qq ON qq.question_id = r.question_id
				WHERE qq.id = $1 AND r.reason = $2`, questions[0], reason); n != 1 {
				t.Errorf("%s: reports written: %d, want 1", reason, n)
			}
		}
	})

	// RF-30: the report that leaves no question to answer concludes the session, which
	// is what takes T-09 to T-10.
	t.Run("completes the session", func(t *testing.T) {
		quizID, questions := reportable(t, "Verificação de Software", 2)
		key := h.optionID(t, questions[0], "A")
		if r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/answer", answerBody(key), ana, nil); r.code != 201 {
			t.Fatalf("the answer: status %d body %s, want 201", r.code, r.body)
		}

		r := h.send(t, "POST", "/api/quiz_questions/"+questions[1]+"/report", reportBody("confusing"), ana, nil)
		if r.code != 201 {
			t.Fatalf("status %d body %s, want 201", r.code, r.body)
		}
		if got := readReportResult(t, "completes the session", r); string(got.QuizStatus) != "completed" {
			t.Errorf("quiz_status %q after reporting the last one, want completed", got.QuizStatus)
		}
		if n := h.count(t, `SELECT count(*) FROM quizzes WHERE id = $1 AND status = 'completed'
			AND completed_at IS NOT NULL`, quizID); n != 1 {
			t.Error("the session was not left completed with the moment it ended")
		}
	})

	t.Run("invalid reason", func(t *testing.T) {
		_, questions := reportable(t, "Métricas e Reportes", 2)

		r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/report", reportBody("too_hard"), ana, nil)
		if r.code != 422 {
			t.Fatalf("status %d body %s, want 422", r.code, r.body)
		}
		checkPreparationFields(t, "invalid reason", r, FieldError{Field: "reason", Code: InvalidFormat})
		if n := h.count(t, `SELECT count(*) FROM reports r
			JOIN quiz_questions qq ON qq.question_id = r.question_id WHERE qq.id = $1`,
			questions[0]); n != 0 {
			t.Errorf("reports written with a reason out of the list: %d, want none", n)
		}
	})

	// Invariant 17 and RF-33: the report does not come undone, so the second one is
	// refused and the first stays as it was, with its own motive.
	t.Run("report exists", func(t *testing.T) {
		_, questions := reportable(t, "Processos e Reportes", 2)
		if r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/report",
			reportBody("wrong_answer_key"), ana, nil); r.code != 201 {
			t.Fatalf("the first report: status %d body %s, want 201", r.code, r.body)
		}

		r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/report", reportBody("confusing"), ana, nil)
		if r.code != 409 || r.problem.Code != ReportExists {
			t.Fatalf("status %d code %q, want 409 report_exists", r.code, r.problem.Code)
		}
		if n := h.count(t, `SELECT count(*) FROM reports r
			JOIN quiz_questions qq ON qq.question_id = r.question_id
			WHERE qq.id = $1 AND r.reason = 'wrong_answer_key'`, questions[0]); n != 1 {
			t.Error("the report stored is no longer the first one")
		}
	})

	t.Run("quiz not in progress", func(t *testing.T) {
		quizID, questions := reportable(t, "Qualidade Encerrada", 2)
		if _, err := h.pool.Exec(context.Background(),
			`UPDATE quizzes SET status = 'completed', completed_at = now() WHERE id = $1`, quizID); err != nil {
			t.Fatal(err)
		}

		r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/report", reportBody("confusing"), ana, nil)
		if r.code != 409 || r.problem.Code != QuizNotInProgress {
			t.Fatalf("status %d code %q, want 409 quiz_not_in_progress", r.code, r.problem.Code)
		}
		if n := h.count(t, `SELECT count(*) FROM reports r
			JOIN quiz_questions qq ON qq.question_id = r.question_id WHERE qq.id = $1`,
			questions[0]); n != 0 {
			t.Errorf("reports written on a session that ended: %d, want none", n)
		}
	})

	// ADR-0015: the early signal of the PRD on the panel is this counter, by reason, so
	// one motive never lands on another's point, and a refused report lands on none.
	t.Run("counts the report by reason", func(t *testing.T) {
		_, questions := reportable(t, "Sinal Precoce", 3)
		before := h.counter(t, ReportMetric, "reason")

		for i, reason := range []string{"wrong_answer_key", "confusing"} {
			if r := h.send(t, "POST", "/api/quiz_questions/"+questions[i]+"/report",
				reportBody(reason), ana, nil); r.code != 201 {
				t.Fatalf("%s: status %d body %s, want 201", reason, r.code, r.body)
			}
		}
		// Refused: it is not a report, so it is not counted.
		if r := h.send(t, "POST", "/api/quiz_questions/"+questions[2]+"/report",
			reportBody("too_hard"), ana, nil); r.code != 422 {
			t.Fatalf("the refused one: status %d body %s, want 422", r.code, r.body)
		}

		got := h.counter(t, ReportMetric, "reason")
		if got["wrong_answer_key"]-before["wrong_answer_key"] != 1 {
			t.Errorf("wrong_answer_key counted %d time(s), want 1 (%v)",
				got["wrong_answer_key"]-before["wrong_answer_key"], got)
		}
		if got["confusing"]-before["confusing"] != 1 {
			t.Errorf("confusing counted %d time(s), want 1 (%v)",
				got["confusing"]-before["confusing"], got)
		}
		if got["out_of_material"] != before["out_of_material"] {
			t.Errorf("a motive nobody chose was counted: %v", got)
		}
		if got["too_hard"] != 0 {
			t.Errorf("a refused report was counted: %v", got)
		}
	})

	// The 400 the contract declares on the route, and the 422 its own validation answers
	// before the handler runs - the same shape as the route of answering.
	t.Run("malformed", func(t *testing.T) {
		_, questions := reportable(t, "Reportes Malformados", 1)
		checkProblem(t, "a quiz_question id that is not a uuid",
			h.send(t, "POST", "/api/quiz_questions/not-a-uuid/report", reportBody("confusing"), ana, nil),
			400, MalformedRequest)
		checkProblem(t, "a body that is not json",
			h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/report", "{", ana, nil),
			400, MalformedRequest)
		checkProblem(t, "a body with no reason",
			h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/report", "{}", ana, nil),
			422, ValidationFailed)
		checkProblem(t, "a question nobody has",
			h.send(t, "POST", "/api/quiz_questions/"+uuid.NewV7().String()+"/report", reportBody("confusing"), ana, nil),
			404, NotFound)
	})
}

// counter answers the sum of one integer counter of the harness's reader, by the value
// of attr.
func (h accountHarness) counter(t *testing.T, name, attr string) map[string]int64 {
	t.Helper()
	var data metricdata.ResourceMetrics
	if err := h.metrics.Collect(context.Background(), &data); err != nil {
		t.Fatal(err)
	}
	out := map[string]int64{}
	for _, scope := range data.ScopeMetrics {
		for _, m := range scope.Metrics {
			if m.Name != name {
				continue
			}
			sum, ok := m.Data.(metricdata.Sum[int64])
			if !ok {
				t.Fatalf("%s is %T, want an integer counter", name, m.Data)
			}
			for _, point := range sum.DataPoints {
				v, ok := point.Attributes.Value(attribute.Key(attr))
				if !ok {
					t.Errorf("a data point of %s carries no %s attribute", name, attr)
					continue
				}
				out[v.String()] += point.Value
			}
		}
	}
	return out
}
