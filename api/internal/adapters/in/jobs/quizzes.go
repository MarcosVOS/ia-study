package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/MarcosVOS/ia-study/api/internal/app/quiz"
)

// The metrics RNF-03 and RNF-12 are read from (ADR-0015): how long a preparation takes,
// by how many questions were asked for, and how it ended.
const (
	PreparationDurationMetric = "quiz.preparation.duration"
	PreparationResultMetric   = "quiz.preparation.result"
)

// prepareQuiz generates the questions of one preparation and makes its session (US-13).
type prepareQuiz struct {
	river.WorkerDefaults[quiz.Prepare]
	quizzes  *quiz.Service
	duration metric.Float64Histogram
	results  metric.Int64Counter
}

func newPrepareQuiz(quizzes *quiz.Service) (*prepareQuiz, error) {
	duration, err := otel.Meter("jobs").Float64Histogram(PreparationDurationMetric,
		metric.WithUnit("s"),
		metric.WithDescription("Seconds from the student confirming the session to its questions existing (RNF-03)."))
	if err != nil {
		return nil, err
	}
	results, err := otel.Meter("jobs").Int64Counter(PreparationResultMetric,
		metric.WithDescription("Preparations by how they ended: a session, failed, or exhausted material (RNF-12)."))
	if err != nil {
		return nil, err
	}
	return &prepareQuiz{quizzes: quizzes, duration: duration, results: results}, nil
}

func (w *prepareQuiz) Work(ctx context.Context, job *river.Job[quiz.Prepare]) error {
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute.String("quiz_preparation.id", job.Args.QuizPreparationID.String()))
	// The last attempt turns a provider failure into a notice the student can read and
	// retry, instead of a preparation that never ends (ADR-0008 rule 5, RF-24).
	out, err := w.quizzes.Run(ctx, job.Args.QuizPreparationID, job.Attempt >= job.MaxAttempts)
	if err != nil {
		return err
	}
	// No result means the preparation was gone or had already ended when the job ran:
	// nothing was written, and nothing is measured.
	if out.Result == "" {
		return nil
	}
	by := metric.WithAttributes(
		attribute.String("result", string(out.Result)),
		attribute.Int("requested_count", out.RequestedCount),
	)
	span.SetAttributes(
		attribute.String("quiz_preparation.result", string(out.Result)),
		attribute.Int("quiz_preparation.requested_count", out.RequestedCount),
	)
	w.results.Add(ctx, 1, by)
	w.duration.Record(ctx, time.Since(out.Since).Seconds(), by)
	if out.Usage.Spent() {
		// What the generation spent, beside the duration, is what RNF-14 and RNF-15 are
		// read from. The text of the pages and of the call never reaches a span
		// (ADR-0015).
		span.SetAttributes(
			attribute.String("ai.model", out.Usage.Model),
			attribute.Int("ai.input_tokens", out.Usage.InputTokens),
			attribute.Int("ai.output_tokens", out.Usage.OutputTokens),
			attribute.Float64("ai.cost_usd", out.Usage.CostUSD),
		)
	}
	return nil
}
