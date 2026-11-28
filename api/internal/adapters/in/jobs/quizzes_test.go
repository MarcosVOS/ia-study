package jobs_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/in/jobs"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	appquiz "github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/telemetry"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// What the worker of questions reports, measured through River and the real queue: the
// duration of RNF-03, the result of RNF-12, and the tokens and cost of RNF-14 on the
// job's own span. The provider is the fake of ADR-0017, so no test calls an AI.

// quizFake answers Count well-formed questions, the error it is given, or nothing at all
// when empty is set, which is the material that yielded no unseen question (RF-23).
type quizFake struct {
	err   error
	model string
	empty bool
}

func (f quizFake) Generate(_ context.Context, req app.GenerationRequest) (app.GenerationResult, error) {
	if f.err != nil {
		return app.GenerationResult{}, f.err
	}
	if f.empty {
		return app.GenerationResult{Usage: domain.Usage{Model: f.model}}, nil
	}
	questions := make([]domain.Question, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		q := domain.Question{
			Statement: fmt.Sprintf("gerada %d", i), Explanation: "porque sim.", CitedPageNumber: 1,
		}
		for j, label := range domain.OptionLabels {
			q.Options = append(q.Options, domain.Option{
				Label: label, Text: "alternativa", IsAnswerKey: j == 0,
			})
		}
		questions = append(questions, q)
	}
	return app.GenerationResult{
		Questions: questions,
		Usage: domain.Usage{
			Model: f.model, InputTokens: 1_200, OutputTokens: 3_400, CostUSD: 0.00042,
		},
	}, nil
}

// quizStack is the worker of questions over the real queue and a real database.
type quizStack struct {
	pool      *pgxpool.Pool
	client    *river.Client[pgx.Tx]
	completed <-chan *river.Event
	metrics   *sdkmetric.ManualReader
	spans     *tracetest.InMemoryExporter
	stdout    *bytes.Buffer
	service   *appquiz.Service
	subjectID uuid.UUID
	docID     uuid.UUID
}

func newQuizStack(t *testing.T, generator app.QuestionGenerator) quizStack {
	t.Helper()
	s := quizStack{
		pool: testsupport.Postgres(t), metrics: sdkmetric.NewManualReader(),
		spans: tracetest.NewInMemoryExporter(), stdout: &bytes.Buffer{},
	}
	tel, err := telemetry.New(context.Background(), telemetry.Options{
		Service: "worker", Stdout: s.stdout, SpanExporter: s.spans, MetricReader: s.metrics,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tel.Shutdown() })
	uow, err := postgres.NewUnitOfWork(s.pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	s.service = appquiz.NewWorker(uow, generator)
	client, err := jobs.NewClient(s.pool, jobs.Options{
		Queues:  map[string]int{"quiz_preparation": 2},
		Quizzes: s.service,
		Logger:  tel.Logger(),
	})
	if err != nil {
		t.Fatal(err)
	}
	s.client = client
	completed, unsubscribe := client.Subscribe(river.EventKindJobCompleted, river.EventKindJobFailed)
	t.Cleanup(unsubscribe)
	s.completed = completed
	ctx, cancel := context.WithCancel(context.Background())
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stop, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		_ = s.client.Stop(stop)
		cancel()
	})

	// One student with one ready PDF of two pages, which is the least a preparation
	// needs.
	userID := uuid.NewV7()
	s.subjectID, s.docID = uuid.NewV7(), uuid.NewV7()
	s.exec(t, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'metric@x.com', 'h')`, userID)
	s.exec(t, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão e Qualidade de Software')`,
		s.subjectID, userID)
	s.exec(t, `INSERT INTO documents (id, subject_id, name, status, page_count)
		VALUES ($1, $2, 'aula-01.pdf', 'ready', 2)`, s.docID, s.subjectID)
	for n := 1; n <= 2; n++ {
		s.exec(t, `INSERT INTO pages (id, document_id, number, text)
			VALUES (gen_random_uuid(), $1, $2, 'texto da página')`, s.docID, n)
	}
	return s
}

func (s quizStack) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := s.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// prepareAndWait starts a preparation through the use case, which enqueues the job, and
// waits for River to report it finished. The request runs inside a span of its own,
// because that is the span the job's own span continues (ADR-0015); it answers that
// span's context.
func (s quizStack) prepareAndWait(t *testing.T, userID uuid.UUID, requested int) trace.SpanContext {
	t.Helper()
	ctx, span := otel.Tracer("test").Start(context.Background(), "request")
	if _, err := s.service.Prepare(ctx, userID, s.subjectID,
		[]uuid.UUID{s.docID}, requested); err != nil {
		t.Fatalf("prepare: %v", err)
	}
	requestSpan := span.SpanContext()
	span.End()
	timeout := time.After(30 * time.Second)
	for {
		select {
		case ev := <-s.completed:
			if ev.Job.Kind == "quiz.prepare" {
				return requestSpan
			}
		case <-timeout:
			t.Fatal("the quiz.prepare job did not finish within 30 s")
		}
	}
}

// waitForResult waits until the result counter has an observation under result, which is
// what the last of the attempts of ADR-0008 produces: the failures before it go back to
// the queue and write nothing.
func (s quizStack) waitForResult(t *testing.T, result string) {
	t.Helper()
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		if s.counter(t, jobs.PreparationResultMetric, "result")[result] > 0 {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("no %s observation after 90 s: %v", result,
		s.counter(t, jobs.PreparationResultMetric, "result"))
}

func (s quizStack) owner(t *testing.T) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := s.pool.QueryRow(context.Background(),
		`SELECT user_id FROM subjects WHERE id = $1`, s.subjectID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// histogram answers the observations of one float histogram, by the value of attr.
func (s quizStack) histogram(t *testing.T, name, attr string) (map[string]uint64, map[string]float64, string) {
	t.Helper()
	var data metricdata.ResourceMetrics
	if err := s.metrics.Collect(context.Background(), &data); err != nil {
		t.Fatal(err)
	}
	counts, sums, unit := map[string]uint64{}, map[string]float64{}, ""
	for _, scope := range data.ScopeMetrics {
		for _, m := range scope.Metrics {
			if m.Name != name {
				continue
			}
			unit = m.Unit
			hist, ok := m.Data.(metricdata.Histogram[float64])
			if !ok {
				t.Fatalf("%s is %T, want a float histogram: a p95 cannot be read from anything else", name, m.Data)
			}
			for _, point := range hist.DataPoints {
				v, ok := point.Attributes.Value(attribute.Key(attr))
				if !ok {
					t.Errorf("a data point of %s carries no %s attribute", name, attr)
					continue
				}
				counts[v.String()] += point.Count
				sums[v.String()] += point.Sum
			}
		}
	}
	return counts, sums, unit
}

// counter answers the sum of one integer counter, by the value of attr.
func (s quizStack) counter(t *testing.T, name, attr string) map[string]int64 {
	t.Helper()
	var data metricdata.ResourceMetrics
	if err := s.metrics.Collect(context.Background(), &data); err != nil {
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

func TestMetrics(t *testing.T) {
	t.Run("duration", func(t *testing.T) {
		s := newQuizStack(t, quizFake{model: "claude-haiku-5-5"})
		s.prepareAndWait(t, s.owner(t), 5)

		counts, sums, unit := s.histogram(t, jobs.PreparationDurationMetric, "requested_count")
		if unit != "s" {
			t.Errorf("unit %q, want s: RNF-03 is stated in seconds", unit)
		}
		// Labelled by how many questions were asked for, because RNF-03 gives each
		// amount its own ceiling.
		if counts["5"] != 1 {
			t.Errorf("observations by requested_count %v, want one for 5", counts)
		}
		if sums["5"] <= 0 {
			t.Errorf("duration %v seconds, want a positive one measured from the request", sums["5"])
		}
	})

	t.Run("result", func(t *testing.T) {
		// Each ending is counted under its own value, and the value is asserted and not
		// only the label's presence (L-029).
		s := newQuizStack(t, quizFake{model: "claude-haiku-5-5"})
		owner := s.owner(t)
		s.prepareAndWait(t, owner, 5)
		if got := s.counter(t, jobs.PreparationResultMetric, "result"); got["created"] != 1 {
			t.Errorf("results %v, want one created", got)
		}

		// The same subject, now with a provider that refuses: the preparation ends failed
		// after the attempts of ADR-0008, and the counter says so.
		failing := newQuizStack(t, quizFake{err: errors.New("the provider refused")})
		if _, err := failing.service.Prepare(context.Background(), failing.owner(t),
			failing.subjectID, []uuid.UUID{failing.docID}, 5); err != nil {
			t.Fatalf("prepare: %v", err)
		}
		failing.waitForResult(t, "failed")
		got := failing.counter(t, jobs.PreparationResultMetric, "result")
		if got["failed"] != 1 || got["created"] != 0 {
			t.Errorf("results %v, want one failed and none created", got)
		}

		// And the third value of the set: material that yielded no unseen question ends
		// the preparation exhausted, which is neither a creation nor a failure.
		empty := newQuizStack(t, quizFake{model: "claude-haiku-5-5", empty: true})
		empty.prepareAndWait(t, empty.owner(t), 5)
		if got := empty.counter(t, jobs.PreparationResultMetric, "result"); got["exhausted"] != 1 {
			t.Errorf("results %v, want one exhausted", got)
		}
	})

	t.Run("tokens_and_cost", func(t *testing.T) {
		s := newQuizStack(t, quizFake{model: "claude-haiku-5-5"})
		s.prepareAndWait(t, s.owner(t), 5)

		// What the generation spent is on the job's span, which is what the cost of
		// RNF-14 and the month of RNF-15 are read from beside the database.
		want := map[string]string{
			"ai.model":         "claude-haiku-5-5",
			"ai.input_tokens":  "1200",
			"ai.output_tokens": "3400",
		}
		found := map[string]string{}
		var cost float64
		var seen bool
		for _, span := range s.spans.GetSpans() {
			if span.Name != "quiz.prepare" {
				continue
			}
			seen = true
			for _, attr := range span.Attributes {
				switch string(attr.Key) {
				case "ai.model":
					found["ai.model"] = attr.Value.AsString()
				case "ai.input_tokens":
					found["ai.input_tokens"] = fmt.Sprint(attr.Value.AsInt64())
				case "ai.output_tokens":
					found["ai.output_tokens"] = fmt.Sprint(attr.Value.AsInt64())
				case "ai.cost_usd":
					cost = attr.Value.AsFloat64()
				}
			}
		}
		if !seen {
			t.Fatal("no quiz.prepare span was exported")
		}
		for k, v := range want {
			if found[k] != v {
				t.Errorf("span attribute %s = %q, want %q", k, found[k], v)
			}
		}
		if cost != 0.00042 {
			t.Errorf("ai.cost_usd = %v, want the 0.00042 the provider's tokens cost", cost)
		}
	})

	t.Run("span_is_a_child_of_the_job", func(t *testing.T) {
		s := newQuizStack(t, quizFake{model: "claude-haiku-5-5"})
		request := s.prepareAndWait(t, s.owner(t), 5)
		// The job's span continues the trace of the request that enqueued it, which is
		// what lets one trace carry the whole preparation (ADR-0015).
		var job tracetest.SpanStub
		for _, span := range s.spans.GetSpans() {
			if span.Name == "quiz.prepare" {
				job = span
			}
		}
		if job.Name == "" {
			t.Fatal("no quiz.prepare span was exported")
		}
		if job.Parent.SpanID() != request.SpanID() {
			t.Errorf("the job's span has the parent %v, want the span of the request %v",
				job.Parent.SpanID(), request.SpanID())
		}
		if job.SpanContext.TraceID() != request.TraceID() {
			t.Errorf("the job runs in the trace %v, want the request's %v",
				job.SpanContext.TraceID(), request.TraceID())
		}
	})
}

// TestQuizPreparationJob is rule 5 of ADR-0008 over the real queue: a provider that
// always refuses sends the job back, and only the attempt the queue will not retry ends
// the preparation.
func TestQuizPreparationJob(t *testing.T) {
	t.Run("last attempt", func(t *testing.T) {
		s := newQuizStack(t, quizFake{err: errors.New("the provider refused")})
		if _, err := s.service.Prepare(context.Background(), s.owner(t),
			s.subjectID, []uuid.UUID{s.docID}, 5); err != nil {
			t.Fatalf("prepare: %v", err)
		}

		// While the queue still has an attempt left the preparation stays running: the
		// student watching T-08 sees a failure only once there is nothing left to try.
		runningWhileRetrying := 0
		var attempt, max int
		var status string
		deadline := time.Now().Add(120 * time.Second)
		for time.Now().Before(deadline) {
			attempt, max = s.attempts(t)
			status = s.preparationStatus(t)
			if status == string(domain.Failed) {
				break
			}
			if attempt > 0 && attempt < max && status == string(domain.Running) {
				runningWhileRetrying++
			}
			time.Sleep(200 * time.Millisecond)
		}

		if max != 3 {
			t.Errorf("the job allows %d attempts, want 3 (ADR-0008 rule 5)", max)
		}
		if runningWhileRetrying == 0 {
			t.Error("the preparation never stayed running while the queue still had an attempt left")
		}
		if status != string(domain.Failed) {
			t.Fatalf("the preparation is %q after the last attempt, want %q", status, domain.Failed)
		}
		if attempt != max {
			t.Errorf("it ended on attempt %d of %d, want the last one", attempt, max)
		}
		var sessions int
		if err := s.pool.QueryRow(context.Background(),
			`SELECT count(*) FROM quizzes WHERE subject_id = $1`, s.subjectID).Scan(&sessions); err != nil {
			t.Fatal(err)
		}
		if sessions != 0 {
			t.Errorf("%d session(s) were written by a generation that never answered", sessions)
		}
	})
}

// attempts answers how many runs the quiz.prepare job has had and how many it is allowed.
func (s quizStack) attempts(t *testing.T) (int, int) {
	t.Helper()
	var attempt, max int
	err := s.pool.QueryRow(context.Background(),
		`SELECT attempt, max_attempts FROM river_job WHERE kind = 'quiz.prepare'`).Scan(&attempt, &max)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return attempt, max
}

// preparationStatus answers the status of the subject's preparation, or "" once it is gone.
func (s quizStack) preparationStatus(t *testing.T) string {
	t.Helper()
	var status string
	err := s.pool.QueryRow(context.Background(),
		`SELECT status FROM quiz_preparations WHERE subject_id = $1`, s.subjectID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return status
}

func TestPreparationKeepsTheMaterialOutOfTelemetry(t *testing.T) {
	// The text of the pages and the content of the calls never reach a log line or a
	// span attribute (ADR-0015).
	const secret = "texto da página"
	s := newQuizStack(t, quizFake{model: "claude-haiku-5-5"})
	s.prepareAndWait(t, s.owner(t), 5)

	if strings.Contains(s.stdout.String(), secret) {
		t.Error("the text of a page reached the log")
	}
	for _, span := range s.spans.GetSpans() {
		for _, attr := range span.Attributes {
			if strings.Contains(attr.Value.String(), secret) {
				t.Errorf("the span %s carries the text of a page in %s", span.Name, attr.Key)
			}
		}
	}
}
