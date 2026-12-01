// Package document holds the use cases of a PDF: send it, list and search, read one, and
// process the one the worker picked up (US-10, US-11).
package document

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/listing"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/document"
	"github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
)

// The page size and the cursor are the ones every list shares (ADR-0014).
const (
	DefaultLimit = listing.DefaultLimit
	MaxLimit     = listing.MaxLimit
)

// ErrInvalidCursor is listing's, re-exported so a caller of this service handles one
// error value (ADR-0014).
var ErrInvalidCursor = listing.ErrInvalidCursor

// Process asks the worker to extract the text of a PDF's pages. It is the only job of
// the documents queue in this item (ADR-0008).
type Process struct {
	DocumentID uuid.UUID `json:"document_id"`
}

func (Process) Kind() string  { return "document.process" }
func (Process) Queue() string { return "documents" }

// DeleteObject asks the worker to remove the object of a PDF whose rows are already gone
// (US-12, RNF-23). It carries the PDF's id and not the key, so how a key is built stays
// where ObjectKey decides it, even for a job already queued across a deploy (item 0013
// door 1).
type DeleteObject struct {
	DocumentID uuid.UUID `json:"document_id"`
}

func (DeleteObject) Kind() string  { return "document.delete_object" }
func (DeleteObject) Queue() string { return "documents" }

// Service runs the PDF use cases.
type Service struct {
	uow       app.UnitOfWork
	store     app.ObjectStore
	extractor app.TextExtractor
}

// New builds the service.
func New(uow app.UnitOfWork, store app.ObjectStore, extractor app.TextExtractor) *Service {
	return &Service{uow: uow, store: store, extractor: extractor}
}

// ObjectKey is where the PDF's file lives in the storage: derived from the id and never
// from the name the student uploaded (ADR-0007, door 3).
func ObjectKey(id uuid.UUID) string { return "documents/" + id.String() + ".pdf" }

// Upload stores the file and queues its processing (US-10). The order is the one of
// ADR-0007: the object first, then the row and its job in one transaction, so there is
// never a PDF in the database without its file. The two reads before the object - the
// subject's owner and the repeated name - are what keep a refused upload from leaving an
// object behind.
func (s *Service) Upload(ctx context.Context, userID, subjectID uuid.UUID, name string, file io.Reader, size int64) (domain.Document, error) {
	name = domain.NormalizeName(name)
	if err := domain.ValidateName(name); err != nil {
		return domain.Document{}, err
	}
	if size > domain.MaxSize {
		return domain.Document{}, domain.ErrTooLarge
	}
	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		if _, found, err := tx.Subjects().FindByID(ctx, userID, subjectID); err != nil {
			return err
		} else if !found {
			return subject.ErrNotFound
		}
		taken, err := tx.Documents().NameTaken(ctx, subjectID, name)
		if err != nil {
			return err
		}
		if taken {
			return domain.ErrNameTaken
		}
		return nil
	}); err != nil {
		return domain.Document{}, err
	}

	doc := domain.Document{
		ID:        uuid.NewV7(),
		SubjectID: subjectID,
		Name:      name,
		Status:    domain.Processing,
	}
	if err := s.store.Put(ctx, ObjectKey(doc.ID), file, size); err != nil {
		return domain.Document{}, fmt.Errorf("store the object of %s: %w", doc.ID, err)
	}
	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		if err := tx.Documents().Create(ctx, doc); err != nil {
			return err
		}
		return tx.Jobs().Enqueue(ctx, Process{DocumentID: doc.ID})
	}); err != nil {
		// The object stays until the hourly cleanup of item 0015 removes it; a PDF in
		// the database without its object is what ADR-0007 forbids, and this is not it.
		return domain.Document{}, err
	}
	// created_at is the database's, and only the row carries it; the answer is built
	// from the read that follows, so T-06 shows the same instant the metric measures.
	var out domain.Document
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		stored, found, err := tx.Documents().FindByID(ctx, userID, doc.ID)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrNotFound
		}
		out = stored
		return nil
	})
	return out, err
}

// Get reads one PDF of the student; another student's id is ErrNotFound, the same as an
// id nobody has (RF-39).
func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (domain.Document, error) {
	var out domain.Document
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		doc, found, err := tx.Documents().FindByID(ctx, userID, id)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrNotFound
		}
		out = doc
		return nil
	})
	return out, err
}

// Delete removes the student's PDF and, through the cascade, its pages, the questions
// generated from it with their options and reports, the questions of a session that
// presented them and the answers to those, leaves every session and preparation that
// used it coherent, and enqueues the removal of its object - all in one transaction
// (US-12, RF-17, RNF-23, ADR-0007). Another student's id is ErrNotFound, the same as an
// id nobody has, and so is one already deleted (RF-39).
//
// The order is the one of docs/sequence-diagrams.md#apagar-pdf-us-12, and it is the order
// because of what each lock serialises. The subject's row goes first, which is the lock
// quiz.Service.Prepare takes before it chooses PDFs: without it, a preparation being
// created at the same time would insert a choice pointing at the row this deletes and
// fail on the foreign key, answering 500 to a student who did nothing wrong (door 2).
// Then the sessions that hold a question of this PDF, because answering, reporting and
// ending lock only the session's row: under that lock the counts the outcome is decided
// on cannot read a write half way.
func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		quizzes := tx.Quizzes()
		// The read is for the subject, which is what the first lock needs; it does not
		// decide the answer. The delete below still does, so a PDF that goes away
		// between the two is the same ErrNotFound as one that was never there.
		doc, found, err := tx.Documents().FindByID(ctx, userID, id)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrNotFound
		}
		if _, err := quizzes.LockSubject(ctx, userID, doc.SubjectID); err != nil {
			return err
		}
		affected, err := quizzes.QuizzesOfDocument(ctx, id)
		if err != nil {
			return err
		}
		if err := quizzes.LockQuizzes(ctx, affected); err != nil {
			return err
		}
		// The preparation's row last of the three and still before the delete, because
		// the worker of questions walks these two in the opposite order (door 5).
		prep, preparing, err := lockPreparation(ctx, quizzes, doc.SubjectID)
		if err != nil {
			return err
		}

		// Whoever removes the row is the one that succeeds, and every way there is no
		// row to remove - another student's, nobody's, or one a request that got there
		// first already took - is the same answer.
		deleted, err := tx.Documents().Delete(ctx, userID, id)
		if err != nil {
			return err
		}
		if !deleted {
			return domain.ErrNotFound
		}

		// The cascade has taken the questions of this PDF out of those sessions; what is
		// left of each one decides what it becomes (US-12).
		for _, quizID := range affected {
			if err := adjustQuiz(ctx, quizzes, quizID); err != nil {
				return err
			}
		}
		if preparing {
			if err := failPreparation(ctx, quizzes, prep); err != nil {
				return err
			}
		}
		// Last, and inside this transaction: an object is only ever removed when its
		// rows are gone for good, which is the order ADR-0007 fixed.
		return tx.Jobs().Enqueue(ctx, DeleteObject{DocumentID: id})
	})
}

// adjustQuiz leaves one session in the state the deleted PDF left it, which is the three
// "PDF apagado" transitions of docs/domain-model.md, decided by the domain's rule over
// what the session still holds.
//
// A session that carries on, and one that the deletion concludes, are renumbered: the
// questions that left came from the middle of it, and the positions have to start at 1
// with no gap (invariant 11).
func adjustQuiz(ctx context.Context, quizzes app.Quizzes, quizID uuid.UUID) error {
	held, err := quizzes.QuizAftermath(ctx, quizID)
	if err != nil {
		return err
	}
	switch quiz.AfterDocumentDeleted(held.Remaining, held.Left, held.Answered) {
	case quiz.QuizDeleted:
		return quizzes.DeleteQuiz(ctx, quizID)
	case quiz.QuizCompleted:
		// The same write answering and reporting use, and for the reason it is the one
		// to use here: its condition is this branch's, and it only touches a session
		// that is in progress, so one that was already completed keeps the instant it
		// ended rather than being stamped with the instant a PDF was deleted.
		if _, err := quizzes.CompleteQuizIfAnswered(ctx, quizID); err != nil {
			return err
		}
	}
	_, err = quizzes.RenumberQuizQuestions(ctx, quizID)
	return err
}

// lockPreparation takes the row of the subject's preparation, before anything of the
// PDF is deleted, and answers it with the status that row holds.
//
// The position is door 5, and it is the order the worker of questions walks: that worker
// locks this same row and then writes a session whose quiz_questions point at questions
// of the PDFs still chosen, which takes a key share of each of those question rows.
// Reaching this row only after the cascade would leave this transaction holding exactly
// those question rows while it waits for the row the worker holds, and PostgreSQL ends
// that as `deadlock detected` - a 500 for a student who did nothing wrong. Taken first,
// whichever transaction gets the row makes the other wait and then read what it left.
//
// The read before the lock is only for the id, which is what the lock needs; the status
// that decides comes from the locked row.
func lockPreparation(ctx context.Context, quizzes app.Quizzes, subjectID uuid.UUID) (quiz.Preparation, bool, error) {
	prep, found, err := quizzes.FindPreparation(ctx, subjectID)
	if err != nil || !found {
		return quiz.Preparation{}, false, err
	}
	return quizzes.LockPreparation(ctx, prep.ID)
}

// failPreparation leaves the preparation failed when the deletion took the last PDF it
// had chosen, and tells the open tabs. A preparation with no material left cannot
// produce a session, and saying so is what stops a student waiting on T-08 for a
// generation that has nothing to generate from (US-12, RF-22). prep carries the status
// of the row lockPreparation already holds, so the worker writes no session over it.
func failPreparation(ctx context.Context, quizzes app.Quizzes, prep quiz.Preparation) error {
	if prep.Status != quiz.Running {
		return nil
	}
	chosen, err := quizzes.PreparationDocumentIDs(ctx, prep.ID)
	if err != nil || len(chosen) > 0 {
		return err
	}
	if err := quizzes.SetPreparationStatus(ctx, prep.ID, quiz.Failed); err != nil {
		return err
	}
	// In this transaction, so a deletion that rolls back notifies nobody (ADR-0018).
	return quizzes.NotifyPreparationUpdated(ctx, prep.SubjectID)
}

// RemoveObject deletes the object of a PDF whose rows are already gone. A key that is
// not there is a success, so the job can be retried (item 0013 door 3).
func (s *Service) RemoveObject(ctx context.Context, id uuid.UUID) error {
	return s.store.Delete(ctx, ObjectKey(id))
}

// Page is one page of the list, with the cursor of the next one (ADR-0014). NextCursor
// is empty on the last page.
type Page struct {
	Items      []domain.Document
	NextCursor string
}

// List answers one page of a subject's PDFs, in every status, filtered by the search
// term (RF-18) and ordered by the name without case and accents, with the id as the
// tie-breaker (RF-19). A subject that is not the student's is subject.ErrNotFound.
func (s *Service) List(ctx context.Context, userID, subjectID uuid.UUID, q, cursor string, limit int) (Page, error) {
	terms := strings.Fields(q)
	page := app.DocumentPage{
		UserID: userID, SubjectID: subjectID, Terms: terms, Limit: listing.Clamp(limit),
	}
	if cursor != "" {
		after, err := listing.Decode(cursor, terms)
		if err != nil {
			return Page{}, err
		}
		page.AfterNameKey, page.AfterID = after.Key, after.ID
	}
	// One row more than the page, so the next cursor exists exactly when an item follows.
	page.Limit++
	var rows []app.DocumentRow
	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		if _, found, err := tx.Subjects().FindByID(ctx, userID, subjectID); err != nil {
			return err
		} else if !found {
			return subject.ErrNotFound
		}
		var err error
		rows, err = tx.Documents().List(ctx, page)
		return err
	}); err != nil {
		return Page{}, err
	}
	out := Page{Items: make([]domain.Document, 0, len(rows))}
	if len(rows) == page.Limit {
		last := rows[len(rows)-2]
		out.NextCursor = listing.Encode(last.NameKey, last.Document.ID, terms)
		rows = rows[:len(rows)-1]
	}
	for _, row := range rows {
		out.Items = append(out.Items, row.Document)
	}
	return out, nil
}

// Outcome is where processing left the PDF, for the metric of RNF-05. Reason is empty
// when the PDF became ready, and Since is the instant the upload stored it.
type Outcome struct {
	Status domain.Status
	Reason domain.Reason
	Since  time.Time
}

// Process extracts the text of every page of the PDF and leaves it ready, or rejected
// with the reason the PDF itself gave (RF-13, RF-14). lastAttempt says the job has no
// retry left, so a failure that is not the PDF's becomes processing_failed instead of
// another attempt (ADR-0008, rule 5).
//
// Nothing is held in a transaction while the object is read and the text extracted
// (ADR-0008, rule 2): the row is read first to skip a PDF that was deleted while the job
// waited, and locked again only for the write that ends it.
func (s *Service) Process(ctx context.Context, id uuid.UUID, lastAttempt bool) (Outcome, error) {
	doc, found, err := s.read(ctx, id)
	if err != nil {
		return Outcome{}, err
	}
	if !found {
		return Outcome{}, nil
	}

	pages, reason, err := s.extract(ctx, doc)
	if err != nil {
		if !lastAttempt {
			return Outcome{}, err
		}
		// The attempts of ADR-0008 are spent: the student sees a PDF that could not be
		// processed instead of one stuck in processing.
		reason = domain.ProcessingFailed
	}

	out := Outcome{Status: domain.Rejected, Reason: reason, Since: doc.CreatedAt}
	if reason == "" {
		out.Status = domain.Ready
	}
	return out, s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		// Deleted while the text was being extracted: nothing to write, and the job is
		// done (US-12 deletes the row, item 0013 the object).
		if _, found, err := tx.Documents().LockByID(ctx, id); err != nil {
			return err
		} else if !found {
			out = Outcome{}
			return nil
		}
		if reason != "" {
			if err := tx.Documents().SetRejected(ctx, id, reason); err != nil {
				return err
			}
		} else if err := tx.Documents().SetReady(ctx, id, pages); err != nil {
			return err
		}
		// Last, and inside this transaction: the tabs of the student hear the new state
		// only if it was written, and never a state the commit rolled back (ADR-0018).
		return tx.Documents().NotifyUpdated(ctx, id)
	})
}

// read answers whether the job still has work. Its lock is released by the commit that
// follows at once: the decision that matters is the second one, taken in the transaction
// that writes the result.
func (s *Service) read(ctx context.Context, id uuid.UUID) (domain.Document, bool, error) {
	var doc domain.Document
	var found bool
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		var err error
		doc, found, err = tx.Documents().LockByID(ctx, id)
		return err
	})
	return doc, found, err
}

// extract reads the object into a file of its own and runs the extraction over it. It
// answers the pages of a PDF that can be used, or the reason it cannot (RF-14); an error
// is the extraction failing rather than the PDF, which is what earns a new attempt.
func (s *Service) extract(ctx context.Context, doc domain.Document) ([]domain.Page, domain.Reason, error) {
	body, err := s.store.Get(ctx, ObjectKey(doc.ID))
	if err != nil {
		return nil, "", fmt.Errorf("read the object of %s: %w", doc.ID, err)
	}
	defer body.Close()

	file, err := os.CreateTemp("", "ia-study-*.pdf")
	if err != nil {
		return nil, "", err
	}
	defer func() {
		file.Close()
		os.Remove(file.Name())
	}()
	if _, err := io.Copy(file, body); err != nil {
		return nil, "", fmt.Errorf("write the object of %s to a file: %w", doc.ID, err)
	}
	if err := file.Close(); err != nil {
		return nil, "", err
	}

	// The page count first: a PDF over the limit is refused without its text being
	// extracted (RNF-07).
	count, err := s.extractor.PageCount(ctx, file.Name())
	if reason, ok := refusal(err); ok {
		return nil, reason, nil
	}
	if err != nil {
		return nil, "", err
	}
	if count > domain.MaxPages {
		return nil, domain.TooManyPages, nil
	}
	if count < 1 {
		// No page is no material, and no reader can show it either.
		return nil, domain.Corrupted, nil
	}

	texts, err := s.extractor.Pages(ctx, file.Name())
	if reason, ok := refusal(err); ok {
		return nil, reason, nil
	}
	if err != nil {
		return nil, "", err
	}
	if len(texts) != count {
		return nil, domain.Corrupted, nil
	}
	pages := make([]domain.Page, len(texts))
	for i, text := range texts {
		pages[i] = domain.Page{Number: i + 1, Text: strings.TrimSpace(text)}
	}
	if domain.IsScanned(pages) {
		return nil, domain.Scanned, nil
	}
	return pages, "", nil
}

// refusal turns what the extractor says about the PDF into the reason of RF-14, and
// reports false for anything else, including no error at all.
func refusal(err error) (domain.Reason, bool) {
	switch {
	case err == nil:
		return "", false
	case errors.Is(err, app.ErrPDFPassword):
		return domain.PasswordProtected, true
	case errors.Is(err, app.ErrPDFUnreadable):
		return domain.Corrupted, true
	}
	return "", false
}
