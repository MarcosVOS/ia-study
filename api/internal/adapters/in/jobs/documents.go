package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/MarcosVOS/ia-study/api/internal/app/document"
)

// DurationMetric is the processing time of a PDF, from the end of the upload to the PDF
// being ready or rejected, which is what RNF-05 bounds (ADR-0015).
const DurationMetric = "document.processing.duration"

// processDocument runs the extraction of one uploaded PDF (RF-13).
type processDocument struct {
	river.WorkerDefaults[document.Process]
	documents *document.Service
	duration  metric.Float64Histogram
}

func newProcessDocument(documents *document.Service) (*processDocument, error) {
	duration, err := otel.Meter("jobs").Float64Histogram(DurationMetric,
		metric.WithUnit("s"),
		metric.WithDescription("Seconds from the end of the upload to the PDF being ready or rejected (RNF-05)."))
	if err != nil {
		return nil, err
	}
	return &processDocument{documents: documents, duration: duration}, nil
}

// deleteObject removes the object of a PDF whose rows are already gone (US-12, RNF-23).
type deleteObject struct {
	river.WorkerDefaults[document.DeleteObject]
	documents *document.Service
}

func (w *deleteObject) Work(ctx context.Context, job *river.Job[document.DeleteObject]) error {
	trace.SpanFromContext(ctx).SetAttributes(attribute.String("document.id", job.Args.DocumentID.String()))
	// An error here is a retry by the policy of ADR-0008: the rows are already gone, and
	// an object nobody deleted is what the periodic cleanup of item 0015 catches last.
	return w.documents.RemoveObject(ctx, job.Args.DocumentID)
}

func (w *processDocument) Work(ctx context.Context, job *river.Job[document.Process]) error {
	trace.SpanFromContext(ctx).SetAttributes(attribute.String("document.id", job.Args.DocumentID.String()))
	// The last attempt turns a failure that is not the PDF's into a refusal the student
	// can read, instead of a PDF stuck in processing (ADR-0008, rule 5).
	out, err := w.documents.Process(ctx, job.Args.DocumentID, job.Attempt >= job.MaxAttempts)
	if err != nil {
		return err
	}
	// No status means the PDF was deleted while the job waited: nothing was written, and
	// nothing is measured.
	if out.Status == "" {
		return nil
	}
	trace.SpanFromContext(ctx).SetAttributes(attribute.String("document.status", string(out.Status)))
	w.duration.Record(ctx, time.Since(out.Since).Seconds(),
		metric.WithAttributes(attribute.String("status", string(out.Status))))
	return nil
}
