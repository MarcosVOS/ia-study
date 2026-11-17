package document_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/s3"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	appdocument "github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/domain/document"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The order of the writes of an upload (ADR-0007), against the real storage and the real
// database: there is never a PDF in the database without its object, and a refused
// upload leaves neither.

func newEnv(t *testing.T) (*appdocument.Service, s3.Store, uuid.UUID, uuid.UUID) {
	t.Helper()
	pool := testsupport.Postgres(t)
	cfg := testsupport.Storage(t)
	store := s3.NewStore(s3.NewClient(cfg), cfg.Bucket)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	userID, subjectID := uuid.NewV7(), uuid.NewV7()
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'ana@x.com', 'h')`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão e Qualidade de Software')`,
		subjectID, userID); err != nil {
		t.Fatal(err)
	}
	return appdocument.New(uow, store, nil), store, userID, subjectID
}

func TestUploadWritesObjectBeforeRow(t *testing.T) {
	svc, store, userID, subjectID := newEnv(t)
	ctx := context.Background()
	data := testsupport.PDF("Qualidade de Software")

	doc, err := svc.Upload(ctx, userID, subjectID, "aula-01.pdf", strings.NewReader(string(data)), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	// The object is under the key derived from the id, and holds the bytes that were
	// sent (door 3).
	body, err := store.Get(ctx, appdocument.ObjectKey(doc.ID))
	if err != nil {
		t.Fatalf("the object of the PDF is not in the storage: %v", err)
	}
	defer body.Close()
	stored, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if string(stored) != string(data) {
		t.Errorf("the stored object is %d bytes, want the %d that were uploaded", len(stored), len(data))
	}
	if doc.Status != document.Processing || doc.Name != "aula-01.pdf" {
		t.Errorf("upload answered %+v, want the PDF processing", doc)
	}
	if doc.CreatedAt.IsZero() {
		t.Error("created_at is zero: the metric of RNF-05 is measured from it")
	}

	// A refused upload stores neither the object nor the row: the name is read before
	// the object is written.
	_, err = svc.Upload(ctx, userID, subjectID, "AULA-01.PDF", strings.NewReader(string(data)), int64(len(data)))
	if !errors.Is(err, document.ErrNameTaken) {
		t.Fatalf("a repeated name = %v, want ErrNameTaken", err)
	}
	// Another student's subject is refused before anything is written, too.
	_, err = svc.Upload(ctx, uuid.NewV7(), subjectID, "outra.pdf", strings.NewReader(string(data)), int64(len(data)))
	if !errors.Is(err, subject.ErrNotFound) {
		t.Fatalf("another student's subject = %v, want ErrNotFound", err)
	}
	page, err := svc.List(ctx, userID, subjectID, "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 {
		t.Errorf("%d PDFs in the subject, want only the accepted one", len(page.Items))
	}
}

// A size over the limit of RNF-07 is refused before the object is written, so the
// storage never holds a file the product would not accept.
func TestUploadRefusesOverTheLimit(t *testing.T) {
	svc, _, userID, subjectID := newEnv(t)
	data := testsupport.PDF("Qualidade de Software")
	_, err := svc.Upload(context.Background(), userID, subjectID, "grande.pdf",
		strings.NewReader(string(data)), document.MaxSize+1)
	if !errors.Is(err, document.ErrTooLarge) {
		t.Fatalf("a size over 20 MB = %v, want ErrTooLarge", err)
	}
}

// jobFailure is the real unit of work with the queue broken: everything else about the
// transaction is the real thing, and the enqueue is the one step that fails.
type jobFailure struct{ app.UnitOfWork }

func (u jobFailure) Do(ctx context.Context, fn func(context.Context, app.Tx) error) error {
	return u.UnitOfWork.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		return fn(ctx, brokenQueue{tx})
	})
}

type brokenQueue struct{ app.Tx }

func (t brokenQueue) Jobs() app.Jobs { return t }

var errQueue = errors.New("the queue is down")

func (t brokenQueue) Enqueue(context.Context, app.Job) error { return errQueue }

// The PDF and the job of its extraction are one write: a PDF in the database with no job
// would stay processing for ever, which is what ADR-0008 rule 1 forbids.
func TestUploadRowAndJobAreOneTransaction(t *testing.T) {
	pool := testsupport.Postgres(t)
	cfg := testsupport.Storage(t)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	userID, subjectID := uuid.NewV7(), uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'ana@x.com', 'h')`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão')`, subjectID, userID); err != nil {
		t.Fatal(err)
	}
	svc := appdocument.New(jobFailure{uow}, s3.NewStore(s3.NewClient(cfg), cfg.Bucket), nil)

	data := testsupport.PDF("Qualidade de Software")
	if _, err := svc.Upload(ctx, userID, subjectID, "aula-01.pdf", strings.NewReader(string(data)), int64(len(data))); !errors.Is(err, errQueue) {
		t.Fatalf("upload with the queue down = %v, want the queue's error", err)
	}
	var rows int
	if err := pool.QueryRow(ctx, `SELECT count(*)::int FROM documents`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 0 {
		t.Errorf("%d documents rows after the enqueue failed, want 0", rows)
	}
	var jobs int
	if err := pool.QueryRow(ctx, `SELECT count(*)::int FROM river_job WHERE kind = 'document.process'`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 0 {
		t.Errorf("%d jobs after the enqueue failed, want 0", jobs)
	}
}

// fakeExtractor answers what the test says the PDF has, so the rows of the refusal
// dispatch that no real PDF reaches - a page count the extraction then disagrees with,
// and a PDF with no page at all - get an asserted case of their own (Test policy: the
// dispatch decides, and it owes one case per row at its own layer).
type fakeExtractor struct {
	count int
	texts []string
	err   error
	calls int
}

func (f *fakeExtractor) PageCount(context.Context, string) (int, error) {
	return f.count, f.err
}

func (f *fakeExtractor) Pages(context.Context, string) ([]string, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.texts, nil
}

// TestProcessRefusalDispatch is the own-layer test of Process: one asserted case per row
// of the dispatch, over a PDF that is really stored and a database that really writes.
func TestProcessRefusalDispatch(t *testing.T) {
	pool := testsupport.Postgres(t)
	cfg := testsupport.Storage(t)
	store := s3.NewStore(s3.NewClient(cfg), cfg.Bucket)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	userID, subjectID := uuid.NewV7(), uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'ana@x.com', 'h')`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão')`, subjectID, userID); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		name       string
		extractor  *fakeExtractor
		lastTry    bool
		wantStatus document.Status
		wantReason document.Reason
		wantPages  int
		extracts   int
	}{
		{
			name:       "no page at all",
			extractor:  &fakeExtractor{count: 0},
			wantStatus: document.Rejected, wantReason: document.Corrupted,
		},
		{
			name:       "fewer texts than pages",
			extractor:  &fakeExtractor{count: 3, texts: []string{"uma", "duas"}},
			wantStatus: document.Rejected, wantReason: document.Corrupted, extracts: 1,
		},
		{
			name:       "over the page limit",
			extractor:  &fakeExtractor{count: 301},
			wantStatus: document.Rejected, wantReason: document.TooManyPages,
		},
		{
			name: "pages with text",
			extractor: &fakeExtractor{count: 2, texts: []string{
				strings.Repeat("qualidade ", 20), strings.Repeat("software ", 20),
			}},
			wantStatus: document.Ready, wantPages: 2, extracts: 1,
		},
		{
			name:       "the extraction keeps failing on the last attempt",
			extractor:  &fakeExtractor{err: errors.New("the storage is unreachable")},
			lastTry:    true,
			wantStatus: document.Rejected, wantReason: document.ProcessingFailed,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			svc := appdocument.New(uow, store, c.extractor)
			data := testsupport.PDF("Qualidade de Software")
			doc, err := svc.Upload(ctx, userID, subjectID, c.name+".pdf", strings.NewReader(string(data)), int64(len(data)))
			if err != nil {
				t.Fatal(err)
			}
			out, err := svc.Process(ctx, doc.ID, c.lastTry)
			if err != nil {
				t.Fatalf("Process: %v", err)
			}
			if out.Status != c.wantStatus || out.Reason != c.wantReason {
				t.Errorf("Process answered %s/%s, want %s/%s", out.Status, out.Reason, c.wantStatus, c.wantReason)
			}
			if out.Since.IsZero() {
				t.Error("the outcome carries no instant to measure RNF-05 from")
			}
			var status, reason string
			var pages int
			if err := pool.QueryRow(ctx, `SELECT d.status, coalesce(d.rejection_reason, ''),
				(SELECT count(*)::int FROM pages p WHERE p.document_id = d.id)
				FROM documents d WHERE d.id = $1`, doc.ID).Scan(&status, &reason, &pages); err != nil {
				t.Fatal(err)
			}
			if status != string(c.wantStatus) || reason != string(c.wantReason) {
				t.Errorf("the row is %s/%s, want %s/%s", status, reason, c.wantStatus, c.wantReason)
			}
			if pages != c.wantPages {
				t.Errorf("%d pages rows, want %d", pages, c.wantPages)
			}
			// A PDF over the page limit, and one with no page, are refused without the
			// text ever being extracted.
			if c.extractor.calls != c.extracts {
				t.Errorf("the extraction ran %d times, want %d", c.extractor.calls, c.extracts)
			}
		})
	}
}
