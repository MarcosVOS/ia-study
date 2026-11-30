package quiz_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	appquiz "github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/telemetry"
)

// Reporting a question against a real PostgreSQL (ADR-0017). What the route already
// asserts at the boundary is not repeated here; what is asserted here is what only this
// layer decides: the motive checked before anything is read, the lock that serialises
// two reports of the same question, the conclusion written in the transaction that wrote
// the report, and the metric the early signal of the PRD is read from.

func TestReport(t *testing.T) {
	// RF-30: the report that leaves no question of the session to answer concludes it,
	// and the one before it leaves the session as it was.
	t.Run("completes the quiz", func(t *testing.T) {
		e := newEnv(t)
		quizID, questions := e.session(t, 2)
		ctx := context.Background()

		if _, err := e.svc.Answer(ctx, e.userID, questions[0], e.option(t, questions[0], "A")); err != nil {
			t.Fatalf("the answer: %v", err)
		}
		status, err := e.svc.Report(ctx, e.userID, questions[1], domain.Confusing)
		if err != nil {
			t.Fatalf("the report of the last one: %v", err)
		}
		if status != domain.Completed {
			t.Errorf("quiz_status %q after reporting the last one, want %q", status, domain.Completed)
		}
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE id = $1 AND status = 'completed'
			AND completed_at IS NOT NULL`, quizID); n != 1 {
			t.Error("the session was not left completed with the moment it ended")
		}
	})

	t.Run("keeps the quiz in progress", func(t *testing.T) {
		e := newEnv(t)
		quizID, questions := e.session(t, 3)

		status, err := e.svc.Report(context.Background(), e.userID, questions[0], domain.OutOfMaterial)
		if err != nil {
			t.Fatalf("report: %v", err)
		}
		if status != domain.InProgress {
			t.Errorf("quiz_status %q with two questions still open, want %q", status, domain.InProgress)
		}
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE id = $1 AND status = 'in_progress'
			AND completed_at IS NULL`, quizID); n != 1 {
			t.Error("the session was concluded with questions still open")
		}
	})

	// Invariant 17 at its own layer: the report does not come undone, so a question that
	// carries one is refused rather than reported again.
	t.Run("refuses a second report", func(t *testing.T) {
		e := newEnv(t)
		_, questions := e.session(t, 2)
		ctx := context.Background()

		if _, err := e.svc.Report(ctx, e.userID, questions[0], domain.WrongAnswerKey); err != nil {
			t.Fatalf("the first report: %v", err)
		}
		_, err := e.svc.Report(ctx, e.userID, questions[0], domain.Confusing)
		if !errors.Is(err, domain.ErrReportExists) {
			t.Fatalf("the second report: %v, want ErrReportExists", err)
		}
		if n := e.count(t, `SELECT count(*) FROM reports WHERE reason = 'wrong_answer_key'`); n != 1 {
			t.Error("the report stored is no longer the first one")
		}
		if n := e.count(t, `SELECT count(*) FROM reports`); n != 1 {
			t.Errorf("reports of the question: %d, want 1 (invariant 17)", n)
		}
	})

	// Invariant 16: a session that is no longer in progress takes no report, and the
	// status it is refused against is the one the lock holds.
	t.Run("refuses a quiz that is not in progress", func(t *testing.T) {
		e := newEnv(t)
		quizID, questions := e.session(t, 2)
		e.exec(t, `UPDATE quizzes SET status = 'completed', completed_at = now() WHERE id = $1`, quizID)

		_, err := e.svc.Report(context.Background(), e.userID, questions[0], domain.Confusing)
		if !errors.Is(err, domain.ErrQuizNotInProgress) {
			t.Fatalf("report: %v, want ErrQuizNotInProgress", err)
		}
		if n := e.count(t, `SELECT count(*) FROM reports`); n != 0 {
			t.Errorf("%d report(s) written into a session no longer in progress, want none", n)
		}
	})

	// RF-33: the motive is one of three, and it is checked before the session is read -
	// what the request carried, not when it arrived.
	t.Run("refuses a reason out of the list", func(t *testing.T) {
		e := newEnv(t)
		_, questions := e.session(t, 2)

		_, err := e.svc.Report(context.Background(), e.userID, questions[0], domain.Reason("too_hard"))
		if !errors.Is(err, domain.ErrInvalidReason) {
			t.Fatalf("report with a motive out of the list: %v, want ErrInvalidReason", err)
		}
		if n := e.count(t, `SELECT count(*) FROM reports`); n != 0 {
			t.Errorf("%d report(s) written with a motive out of the list, want none", n)
		}
		// And a question of nobody is not even reached: the motive is refused first.
		_, err = e.svc.Report(context.Background(), e.userID, uuid.NewV7(), domain.Reason("too_hard"))
		if !errors.Is(err, domain.ErrInvalidReason) {
			t.Fatalf("report of an unknown question with a bad motive: %v, want ErrInvalidReason", err)
		}
	})

	// Invariant 16: the status the write is refused against is the one the lock holds. A
	// session completed by somebody else between the read and the write would otherwise
	// take a report.
	t.Run("locks the quiz before checking", func(t *testing.T) {
		e := newEnv(t)
		quizID, questions := e.session(t, 2)
		ctx := context.Background()

		tx, err := e.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `SELECT 1 FROM quizzes WHERE id = $1 FOR UPDATE`, quizID); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := e.svc.Report(ctx, e.userID, questions[0], domain.Confusing)
			done <- err
		}()

		// While the row is held the report has not landed.
		time.Sleep(300 * time.Millisecond)
		if n := e.count(t, `SELECT count(*) FROM reports`); n != 0 {
			t.Fatalf("%d report(s) written while the session's row was held, want none", n)
		}
		if _, err := tx.Exec(ctx, `UPDATE quizzes SET status = 'completed', completed_at = now() WHERE id = $1`, quizID); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}

		// Released, the report reads the status this transaction left and refuses.
		if err := <-done; !errors.Is(err, domain.ErrQuizNotInProgress) {
			t.Fatalf("report: %v, want ErrQuizNotInProgress", err)
		}
		if n := e.count(t, `SELECT count(*) FROM reports`); n != 0 {
			t.Errorf("reports written into a session no longer in progress: %d, want none", n)
		}
	})

	// ADR-0015: the early signal of the PRD on the panel is this counter, by reason, so
	// one motive never lands on another's point.
	t.Run("counts the report by reason", func(t *testing.T) {
		reader := sdkmetric.NewManualReader()
		tel, err := telemetry.New(context.Background(), telemetry.Options{
			Service: "api", Stdout: &bytes.Buffer{}, MetricReader: reader,
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = tel.Shutdown() })

		e := newEnv(t)
		_, questions := e.session(t, 3)
		ctx := context.Background()
		if _, err := e.svc.Report(ctx, e.userID, questions[0], domain.WrongAnswerKey); err != nil {
			t.Fatalf("the first report: %v", err)
		}
		if _, err := e.svc.Report(ctx, e.userID, questions[1], domain.Confusing); err != nil {
			t.Fatalf("the second report: %v", err)
		}

		got := counter(t, reader, appquiz.ReportMetric, "reason")
		if got["wrong_answer_key"] != 1 || got["confusing"] != 1 {
			t.Errorf("reports by reason: %v, want one wrong_answer_key and one confusing", got)
		}
		if got["out_of_material"] != 0 {
			t.Errorf("a motive nobody chose was counted: %v", got)
		}
	})
}

// TestReportRaces is door 1 from the use case: the unique column is what decides, so two
// reports arriving together leave one report whichever of them gets there first.
func TestReportRaces(t *testing.T) {
	t.Run("same question twice", func(t *testing.T) {
		e := newEnv(t)
		_, questions := e.session(t, 2)
		ctx := context.Background()

		start := make(chan struct{})
		errs := make(chan error, 2)
		for _, reason := range []domain.Reason{domain.WrongAnswerKey, domain.Confusing} {
			go func() {
				<-start
				_, err := e.svc.Report(ctx, e.userID, questions[0], reason)
				errs <- err
			}()
		}
		close(start)

		accepted, refused := 0, 0
		for i := 0; i < 2; i++ {
			switch err := <-errs; {
			case err == nil:
				accepted++
			case errors.Is(err, domain.ErrReportExists):
				refused++
			default:
				t.Fatalf("report: %v, want nil or ErrReportExists", err)
			}
		}
		if accepted != 1 || refused != 1 {
			t.Errorf("%d accepted and %d refused, want exactly one of each", accepted, refused)
		}
		if n := e.count(t, `SELECT count(*) FROM reports`); n != 1 {
			t.Errorf("reports of the question: %d, want 1 (invariant 17)", n)
		}
	})
}

// counter answers the sum of one integer counter, by the value of attr.
func counter(t *testing.T, reader sdkmetric.Reader, name, attr string) map[string]int64 {
	t.Helper()
	var data metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &data); err != nil {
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
