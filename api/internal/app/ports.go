package app

import (
	"context"
	"errors"
	"io"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/domain/document"
	"github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
	"github.com/MarcosVOS/ia-study/api/internal/domain/user"
)

// UnitOfWork runs a use case's writes in one transaction (ADR-0021, rule 2). Do commits
// when fn returns nil and rolls back when fn returns an error or panics; the panic is
// raised again after the rollback.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

// Tx hands out what is bound to the transaction. Each aggregate's repository joins as
// a method.
type Tx interface {
	Jobs() Jobs
	Users() Users
	Subjects() Subjects
	Documents() Documents
	Quizzes() Quizzes
}

// Jobs enqueues jobs in the transaction, so a job exists only if its data does
// (ADR-0008, rule 1).
type Jobs interface {
	Enqueue(ctx context.Context, job Job) error
}

// Job is the arguments of a job; Kind names the worker that runs it and Queue the queue
// it waits in. Its fields are stored as JSON.
type Job interface {
	Kind() string
	Queue() string
}

// Users is the repository of the User aggregate: users, sessions, login_attempts and
// password_resets.
type Users interface {
	Create(ctx context.Context, u user.User, passwordHash string) error
	Get(ctx context.Context, id uuid.UUID) (user.User, error)
	// FindByEmail finds the account of a normalised email; found is false when none has it.
	FindByEmail(ctx context.Context, email string) (u user.User, passwordHash string, found bool, err error)
	// FindByID finds the account of an id; found is false when it no longer exists.
	FindByID(ctx context.Context, id uuid.UUID) (u user.User, passwordHash string, found bool, err error)
	// Delete deletes the account; everything of the student goes with it, through the
	// ON DELETE CASCADE of the ownership foreign keys (docs/data-model.md).
	Delete(ctx context.Context, id uuid.UUID) error

	CreateSession(ctx context.Context, s user.Session) error
	// FindSession finds the session of a token hash; found is false when none has it.
	FindSession(ctx context.Context, tokenHash []byte) (s user.Session, found bool, err error)
	TouchSession(ctx context.Context, id uuid.UUID, at time.Time) error
	DeleteSession(ctx context.Context, id uuid.UUID) error

	// RecentFailures returns the failed logins of email after since, newest first, at
	// most limit of them.
	RecentFailures(ctx context.Context, email string, since time.Time, limit int) ([]time.Time, error)
	RecordFailure(ctx context.Context, email string, at time.Time) error
	ClearFailures(ctx context.Context, email string) error

	// LockByEmail finds the account of a normalised email and locks its row until the
	// transaction ends; found is false when none has it.
	LockByEmail(ctx context.Context, email string) (u user.User, found bool, err error)
	SetPassword(ctx context.Context, id uuid.UUID, passwordHash string) error
	// DeleteSessions deletes every login session of the user.
	DeleteSessions(ctx context.Context, userID uuid.UUID) error

	// CountPasswordResets counts the user's links created after since.
	CountPasswordResets(ctx context.Context, userID uuid.UUID, since time.Time) (int, error)
	CreatePasswordReset(ctx context.Context, r user.PasswordReset) error
	// PasswordResetEmail returns the address of the link's user; found is false when the
	// link no longer exists.
	PasswordResetEmail(ctx context.Context, id uuid.UUID) (email string, found bool, err error)
	SetPasswordResetToken(ctx context.Context, id uuid.UUID, tokenHash []byte, expiresAt time.Time) error
	// FindPasswordReset finds the link of a token hash; with lock, its row stays locked
	// until the transaction ends. found is false when none has it.
	FindPasswordReset(ctx context.Context, tokenHash []byte, lock bool) (r user.PasswordReset, found bool, err error)
	// UsePasswordResets marks every unused link of the user as used at at.
	UsePasswordResets(ctx context.Context, userID uuid.UUID, at time.Time) error

	// The three sweeps of the periodic cleanup (item 0015). Each is one statement
	// scoped by its own time column, and each answers how many rows it took, which is
	// what the job reports (ADR-0015).

	// DeleteIdleSessions deletes every session last used before at, which is how a
	// session that expired by RNF-22 stops holding a row and a token hash.
	DeleteIdleSessions(ctx context.Context, before time.Time) (int64, error)
	// DeleteFinishedPasswordResets deletes every link already used and every link that
	// expired before now, both of which can no longer be redeemed (RNF-21).
	DeleteFinishedPasswordResets(ctx context.Context, now time.Time) (int64, error)
	// DeleteOldLoginAttempts deletes every attempt older than before, which is outside
	// the window the counter of RNF-19 ever reads.
	DeleteOldLoginAttempts(ctx context.Context, before time.Time) (int64, error)
}

// Subjects is the repository of the Subject aggregate: subjects.
type Subjects interface {
	Create(ctx context.Context, s subject.Subject) error
	// FindByID finds the student's subject with the counts its screen shows; found is
	// false when the student has no subject with that id, which is also the answer for
	// another student's (RF-39).
	FindByID(ctx context.Context, userID, id uuid.UUID) (s SubjectDetailRow, found bool, err error)
	// Rename changes only the name and answers the subject with its counts; found is
	// false as in FindByID.
	Rename(ctx context.Context, userID, id uuid.UUID, name string) (s SubjectDetailRow, found bool, err error)
	// List returns one page of the student's subjects, in the order of RF-19.
	List(ctx context.Context, p SubjectPage) ([]SubjectRow, error)
	// Delete removes the student's subject and, through the cascades, its PDFs and
	// their pages, in one statement scoped to the owner; deleted reports whether a row
	// was there to take. False is every way there is not one: another student's id, an
	// id nobody has, and one a request that got there first already removed (RF-39).
	// The objects go with the jobs the same transaction enqueues (US-09, RNF-23).
	Delete(ctx context.Context, userID, id uuid.UUID) (deleted bool, err error)
}

// SubjectPage asks for one page of a student's subjects (ADR-0014).
type SubjectPage struct {
	UserID uuid.UUID
	// Terms all have to appear in the name, ignoring case and accents (RF-18); empty
	// means no search.
	Terms []string
	// AfterNameKey and AfterID are the keyset position of the last item of the previous
	// page: the empty string and the zero uuid on the first page, which no row carries.
	AfterNameKey string
	AfterID      uuid.UUID
	Limit        int
}

// SubjectRow is a subject with the name_key the database computed, which the cursor of
// the next page is built from, and the count the list shows.
type SubjectRow struct {
	Subject            subject.Subject
	NameKey            string
	ReadyDocumentCount int
	// HasQuizInProgress is true for both states that make "Nova sessão" open M-04: a
	// session to finish and a session being prepared (RF-25).
	HasQuizInProgress bool
}

// SubjectDetailRow is a subject with the counts of its own screen. The counts are read
// from the tables that hold the data, never stored.
type SubjectDetailRow struct {
	Subject       subject.Subject
	DocumentCount int
	// QuizCount is the subject's sessions in every status, for the sentence of M-02.
	QuizCount int
}

// QuizInProgressRow is the session in progress of a subject with the count of its own
// questions, which T-06, M-04 and M-05 show.
type QuizInProgressRow struct {
	Quiz          quiz.Quiz
	QuestionCount int
	// AnsweredCount is how many of them already have an answer, the reported ones left
	// out: the answer to a reported question counts for nothing (RF-36).
	AnsweredCount int
	// RemainingCount is how many are still to answer: without an answer and without a
	// report. It is counted and not subtracted, because a reported question is neither
	// answered nor left (invariant 18).
	RemainingCount int
}

// Documents is the repository of the Document aggregate: documents and pages.
type Documents interface {
	// Create inserts the PDF as processing. A name another processing or ready PDF of
	// the subject already holds is document.ErrNameTaken, which the partial unique index
	// decides (invariant 4).
	Create(ctx context.Context, d document.Document) error
	// FindByID finds the student's PDF; found is false when the student has none with
	// that id, which is also the answer for another student's (RF-39).
	FindByID(ctx context.Context, userID, id uuid.UUID) (d document.Document, found bool, err error)
	// LockByID finds the PDF by its id alone and locks its row until the transaction
	// ends. The worker runs for no student, and the row may have been deleted while the
	// job waited.
	LockByID(ctx context.Context, id uuid.UUID) (d document.Document, found bool, err error)
	// NameTaken reports whether a processing or ready PDF of the subject already holds
	// this name, ignoring case and accents. The index decides a race; this read is what
	// keeps an upload refused for a repeated name from leaving an object behind
	// (invariant 4, ADR-0007).
	NameTaken(ctx context.Context, subjectID uuid.UUID, name string) (bool, error)
	// List returns one page of a subject's PDFs, in the order of RF-19.
	List(ctx context.Context, p DocumentPage) ([]DocumentRow, error)
	// SetReady stores the text of every page and leaves the PDF ready with its page
	// count. It replaces the pages it finds, so running the same job twice leaves one
	// set of pages (invariant 19).
	SetReady(ctx context.Context, id uuid.UUID, pages []document.Page) error
	// SetRejected leaves the PDF rejected with the reason of RF-14.
	SetRejected(ctx context.Context, id uuid.UUID, reason document.Reason) error
	// NotifyUpdated tells the open tabs of the PDF's owner that it changed. It runs in
	// the transaction that wrote the change, so a transaction that does not commit
	// notifies nobody, and it reads the status from the row (ADR-0018).
	NotifyUpdated(ctx context.Context, id uuid.UUID) error
	// Delete removes the student's PDF and, through the cascade, its pages, in one
	// statement scoped to the owner; deleted reports whether a row was there to take.
	// False is every way there is not one: another student's id, an id nobody has, and
	// one a request that got there first already removed (RF-39). The object goes with
	// the job the same transaction enqueues (US-12, RNF-23).
	Delete(ctx context.Context, userID, id uuid.UUID) (deleted bool, err error)
	// IDsOfUser lists every PDF of one student, for the object removals the deletion of
	// an account enqueues (US-05, RNF-23).
	IDsOfUser(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
	// IDsOfSubject lists every PDF of one subject of the student, for the object
	// removals the deletion of a subject enqueues (US-09, RNF-23).
	IDsOfSubject(ctx context.Context, userID, subjectID uuid.UUID) ([]uuid.UUID, error)
	// ExistingIDs answers which of ids still have a row, for the periodic cleanup to
	// tell an object its PDF owns from one nobody can reach (ADR-0007, item 0015). It
	// is the only read of this repository that belongs to no student: the sweep runs
	// for the system.
	ExistingIDs(ctx context.Context, ids []uuid.UUID) ([]uuid.UUID, error)
}

// Quizzes is the repository of the Quiz aggregate: quiz_preparations,
// quiz_preparation_documents, quizzes, quiz_questions, questions and options.
type Quizzes interface {
	// LockSubject locks the row of the student's subject until the transaction ends,
	// which is what serialises invariant 8: its "or" crosses quizzes and
	// quiz_preparations, and no index reaches both. found is false when the student has
	// no subject with that id, which is also the answer for another student's (RF-39).
	LockSubject(ctx context.Context, userID, subjectID uuid.UUID) (found bool, err error)
	// QuizInProgress answers the subject's session in progress; found is false when the
	// subject has none.
	QuizInProgress(ctx context.Context, subjectID uuid.UUID) (q QuizInProgressRow, found bool, err error)
	// FindPreparation answers the subject's preparation in any state, without its chosen
	// PDFs; found is false when the subject has none.
	FindPreparation(ctx context.Context, subjectID uuid.UUID) (p quiz.Preparation, found bool, err error)
	// PreparationDocumentIDs answers the PDFs a preparation chose, which is what "Tentar
	// de novo" sends again.
	PreparationDocumentIDs(ctx context.Context, preparationID uuid.UUID) ([]uuid.UUID, error)
	// DeleteFinishedPreparations removes the preparation of the subject that is no longer
	// running, which is the notice a student closes and the one a new preparation
	// replaces (RF-22, invariant 8).
	DeleteFinishedPreparations(ctx context.Context, subjectID uuid.UUID) (int64, error)
	// CreatePreparation writes the preparation as running together with the PDFs it
	// chose. A second one for the same subject is quiz.ErrPreparationRunning, which the
	// unique index decides (invariant 8).
	CreatePreparation(ctx context.Context, p quiz.Preparation) error
	// UsableDocumentIDs answers which of ids are ready PDFs of the subject. What it
	// leaves out is every way a chosen PDF cannot be used: processing, refused, of
	// another subject, or of nobody (invariant 2).
	UsableDocumentIDs(ctx context.Context, subjectID uuid.UUID, ids []uuid.UUID) ([]uuid.UUID, error)
	// LockPreparationByID finds the student's preparation and locks its row until the
	// transaction ends, so the status read is the one the close refuses or removes.
	// found is false as in FindPreparation (RF-39).
	LockPreparationByID(ctx context.Context, userID, id uuid.UUID) (p quiz.Preparation, found bool, err error)
	// DeletePreparation removes the preparation; deleted reports whether a row was there
	// to take, which is how two closes racing each other are told apart.
	DeletePreparation(ctx context.Context, id uuid.UUID) (deleted bool, err error)

	// The reads and writes of the worker of questions. It runs for no student: the job
	// carries a preparation id, and the row may have been deleted while the job waited.

	// LockPreparation finds the preparation by its id alone and locks its row until the
	// transaction ends; found is false when it no longer exists.
	LockPreparation(ctx context.Context, id uuid.UUID) (p quiz.Preparation, found bool, err error)
	// SetPreparationStatus leaves the preparation in status, which is how a generation
	// that failed or found nothing becomes the notice the student reads (RF-22, RF-23).
	SetPreparationStatus(ctx context.Context, id uuid.UUID, status quiz.PreparationStatus) error
	// UnseenQuestions answers the questions of those PDFs that no session in progress
	// holds, oldest first, at most limit of them. They are what a preparation reuses
	// before paying a provider for new ones (derived concept "questão inédita"). The
	// answered and the reported ones join the exclusion in items 0018 and 0020, which
	// create those tables.
	UnseenQuestions(ctx context.Context, documentIDs []uuid.UUID, limit int) ([]quiz.Question, error)
	// ExistingStatements answers the statements those PDFs already have, which go in the
	// call so the provider does not write a question the student has seen (RF-21).
	ExistingStatements(ctx context.Context, documentIDs []uuid.UUID) ([]string, error)
	// Material answers the name and the pages of each PDF, in page order, for the calls
	// to the provider.
	Material(ctx context.Context, documentIDs []uuid.UUID) ([]DocumentMaterial, error)
	// CreateQuiz writes the session whole: the generated questions with their options,
	// the session with what the generation spent, and one quiz_questions row per id of
	// order, at positions 1 to n. The caller runs it in the transaction that also
	// deletes the preparation, so a session never exists half-written (invariant 9).
	CreateQuiz(ctx context.Context, q quiz.Quiz, generated []quiz.Question, order []uuid.UUID) error
	// NotifyPreparationUpdated tells the open tabs of the subject's owner that the
	// preparation ended. It runs in the transaction that wrote the state, so one that
	// does not commit notifies nobody (ADR-0018).
	NotifyPreparationUpdated(ctx context.Context, subjectID uuid.UUID) error

	// The reads and writes of answering (item 0018).

	// QuizDetail answers the student's session with every one of its questions in
	// position order, their options without the key, and the answer of each question
	// that has one. found is false for a session of another student (RF-39).
	QuizDetail(ctx context.Context, userID, quizID uuid.UUID) (d QuizDetailRow, found bool, err error)
	// LockQuizOfQuestion finds the student's question of a session and locks the row of
	// its session until the transaction ends, which is what serialises invariant 16:
	// the status read is the one the write is refused or accepted against. found is
	// false for a question of another student's session (RF-39).
	LockQuizOfQuestion(ctx context.Context, userID, quizQuestionID uuid.UUID) (t AnswerTargetRow, found bool, err error)
	// AnswerExists says whether that question of the session already has an answer,
	// which is what tells quiz.ErrAnswerExists from quiz.ErrQuestionOutOfOrder.
	AnswerExists(ctx context.Context, quizQuestionID uuid.UUID) (bool, error)
	// FirstUnansweredQuizQuestion answers the first question of the session without an
	// answer, by position, which is the only one that may be answered (RF-26). found is
	// false when every question already has one.
	FirstUnansweredQuizQuestion(ctx context.Context, quizID uuid.UUID) (id uuid.UUID, found bool, err error)
	// FindOption answers whether the option is the key of that question; found is false
	// when the option is not one of the question's own (invariant 15).
	FindOption(ctx context.Context, questionID, optionID uuid.UUID) (isAnswerKey bool, found bool, err error)
	// CreateAnswer writes the answer. A second one for the same question of the session
	// is quiz.ErrAnswerExists, which the unique column decides, so two confirmations
	// racing each other answer the same as a second request (invariant 14, door 1).
	CreateAnswer(ctx context.Context, a quiz.Answer) error
	// CompleteQuizIfAnswered leaves the session completed when no question of it is
	// without an answer, and answers whether it did (RF-30). It runs in the transaction
	// that wrote the answer, so the session never ends half-way.
	CompleteQuizIfAnswered(ctx context.Context, quizID uuid.UUID) (completed bool, err error)
	// Correction answers the key of the question, its explanation and the PDF and page
	// the explanation came from, which is what a wrong answer is shown (RF-29, US-15).
	Correction(ctx context.Context, questionID uuid.UUID) (quiz.Correction, error)

	// The reads and writes of ending a session (item 0019).

	// LockQuiz finds the student's session and locks its row until the transaction
	// ends, which is invariant 16 seen from the end: the status read is the one the end
	// is refused or accepted against. found is false for a session of another student,
	// which is the same answer as one that does not exist (RF-39).
	LockQuiz(ctx context.Context, userID, quizID uuid.UUID) (status quiz.Status, found bool, err error)
	// QuizHasAnswers says whether any question of the session carries an answer, which
	// is what tells a session that is completed from one that is deleted (RF-32).
	QuizHasAnswers(ctx context.Context, quizID uuid.UUID) (bool, error)
	// DeleteUnansweredQuizQuestions takes the questions with no answer out of the
	// session, which is what makes them unseen again: nothing holds them any more and
	// they carry no answer (RF-32, door 2).
	DeleteUnansweredQuizQuestions(ctx context.Context, quizID uuid.UUID) (int64, error)
	// CompleteQuiz leaves the session completed, with the moment it ended. The caller
	// has the row locked and has already read the status.
	CompleteQuiz(ctx context.Context, quizID uuid.UUID) error
	// DeleteQuiz removes the session, and its questions go with it in cascade. It is
	// what ending a session nobody answered does (RF-32, door 2).
	DeleteQuiz(ctx context.Context, quizID uuid.UUID) error
	// ReportExists says whether the question already carries a report, which is what
	// tells a first report from quiz.ErrReportExists (invariant 17).
	ReportExists(ctx context.Context, questionID uuid.UUID) (bool, error)
	// CreateReport writes the report. A second one for the same question is
	// quiz.ErrReportExists, which the unique column decides, so two reports racing each
	// other answer the same as a second request (invariant 17, door 1).
	CreateReport(ctx context.Context, r quiz.Report) error

	// What apagar PDF needs of the sessions that held its questions (item 0021).

	// QuizzesOfDocument answers the sessions that present a question of that PDF. It is
	// read before the delete, because the cascade is what takes the rows that join them
	// (US-12).
	QuizzesOfDocument(ctx context.Context, documentID uuid.UUID) ([]uuid.UUID, error)
	// LockQuizzes locks those sessions until the transaction ends, which is invariant 16
	// seen from apagar PDF: an answer or a report arriving at the same time waits, so
	// the counts the outcome is decided on never read a write half way.
	LockQuizzes(ctx context.Context, quizIDs []uuid.UUID) error
	// QuizAftermath answers what the session still holds after the cascade, which is
	// what quiz.AfterDocumentDeleted decides the outcome on.
	QuizAftermath(ctx context.Context, quizID uuid.UUID) (QuizAftermathRow, error)
	// RenumberQuizQuestions makes the positions that remain 1 to n, in the order they
	// had, and answers how many rows moved. It leans on the position index being
	// deferred, so it can pass through a position another row still holds
	// (invariant 11, item 0021 door 3).
	RenumberQuizQuestions(ctx context.Context, quizID uuid.UUID) (int64, error)

	// The read of the history (item 0022).

	// ListQuizzes answers one page of a subject's sessions, newest first, as T-11
	// lists them. The page is scoped to the owner, so a subject of another student
	// answers no row (RF-39).
	ListQuizzes(ctx context.Context, p QuizPage) ([]QuizSummaryRow, error)
}

// QuizAftermathRow is what a session still holds after a deleted PDF took its questions:
// the three counts of US-12's outcomes, counted and never stored.
type QuizAftermathRow struct {
	// Remaining is its questions, the reported ones included.
	Remaining int
	// Left is how many of them are still to answer: without an answer and without a
	// report, the "questões que faltam" of the glossary.
	Left int
	// Answered is how many carry an answer, which is what the history has to show.
	Answered int
}

// QuizPage asks for one page of a subject's sessions (ADR-0014).
type QuizPage struct {
	UserID    uuid.UUID
	SubjectID uuid.UUID
	// AfterCreatedAt and AfterID are the keyset position of the last session of the
	// previous page. The zero time means the first page, which the repository reads as
	// a position after every row.
	AfterCreatedAt time.Time
	AfterID        uuid.UUID
	Limit          int
}

// QuizSummaryRow is one session of the history: what T-11 shows of it, and never its
// questions. The two counts leave the reported questions out, and the answers to them
// with them (RF-36).
type QuizSummaryRow struct {
	Quiz          quiz.Quiz
	AnsweredCount int
	CorrectCount  int
}

// QuizDetailRow is one session as T-09, T-10 and T-12 read it.
type QuizDetailRow struct {
	Quiz quiz.Quiz
	// SubjectName is the name T-09 puts on the way back.
	SubjectName string
	Questions   []QuizQuestionRow
}

// QuizQuestionRow is one question of a session, with the answer it has or none.
type QuizQuestionRow struct {
	ID       uuid.UUID
	Position int
	Question quiz.Question
	// Reported is the question that left the session and never comes back: it is out of
	// the counts and out of the result, and so is the answer to it (invariant 18, RF-36).
	Reported bool
	// Answer is nil while the question has none; with one, Correction carries the key
	// and the explanation, which only an answered question is shown (door 4).
	Answer     *quiz.Answer
	Correction quiz.Correction
}

// AnswerTargetRow is the question of a session an answer is being written for, with the
// state of the session it belongs to.
type AnswerTargetRow struct {
	QuizID     uuid.UUID
	QuestionID uuid.UUID
	QuizStatus quiz.Status
}

// DocumentMaterial is the text of one chosen PDF, which one call to the provider carries
// (door 7: one call per PDF, so the page a question cites belongs to a known PDF).
type DocumentMaterial struct {
	DocumentID uuid.UUID
	Name       string
	// Pages are the pages of the PDF in order, each with the text ADR-0023 extracted.
	Pages []document.Page
}

// QuestionGenerator asks the AI provider for the questions a preparation still needs
// (ADR-0024). It is never called in a test: the tests use a fake that answers fixed
// questions, invalid ones and failures (ADR-0017).
type QuestionGenerator interface {
	// Generate asks for req.Count questions from one PDF's material and answers what the
	// provider returned, with what the call spent. An error is the provider failing, the
	// answer being unreadable, or the deadline passing - the caller decides what follows.
	Generate(ctx context.Context, req GenerationRequest) (GenerationResult, error)
}

// GenerationRequest is one call to a provider, for one PDF.
type GenerationRequest struct {
	// Count is how many questions this call asks for.
	Count int
	// Material is the PDF the questions come from, already cut to its share of the
	// budget of AC 12.
	Material DocumentMaterial
	// ExistingStatements are the statements the PDF already has, so the provider writes
	// no question the student has already seen.
	ExistingStatements []string
	// Deadline is how long this provider may take before the caller gives up on it and
	// asks the next one (door 6). The composite applies it to each provider separately.
	Deadline time.Duration
}

// GenerationResult is what one provider answered to one call.
type GenerationResult struct {
	// Questions are as the provider returned them, before validation: the caller
	// discards the ones quiz.Usable refuses (invariants 5 and 6).
	Questions []quiz.Question
	Usage     quiz.Usage
}

// DocumentPage asks for one page of a subject's PDFs (ADR-0014).
type DocumentPage struct {
	UserID    uuid.UUID
	SubjectID uuid.UUID
	// Terms all have to appear in the name, ignoring case and accents (RF-18); empty
	// means no search.
	Terms []string
	// AfterNameKey and AfterID are the keyset position of the last item of the previous
	// page: the empty string and the zero uuid on the first page, which no row carries.
	AfterNameKey string
	AfterID      uuid.UUID
	Limit        int
}

// DocumentRow is a PDF with the name_key the database computed, which the cursor of the
// next page is built from.
type DocumentRow struct {
	Document document.Document
	NameKey  string
}

// ObjectStore holds the uploaded PDFs outside the database (ADR-0007). The key is
// derived from the PDF's id, never from the name the student uploaded.
type ObjectStore interface {
	// Put stores size bytes read from body under key.
	Put(ctx context.Context, key string, body io.Reader, size int64) error
	// Get opens what key holds; the caller closes it.
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	// Delete removes what key holds. A key that is not there answers no error, which is
	// what makes the object removal of US-12 safe to retry (ADR-0007).
	Delete(ctx context.Context, key string) error
	// List answers every object whose key starts with prefix, walking every page of the
	// storage's listing, with the instant the storage holds for each one. It is what
	// the periodic cleanup sweeps to find an object no PDF owns (item 0015).
	List(ctx context.Context, prefix string) ([]Object, error)
}

// Object is one entry of a storage listing: where it is and when it was last written.
type Object struct {
	Key        string
	ModifiedAt time.Time
}

// TextExtractor reads the text of a PDF held in a local file (ADR-0023): pdftotext runs
// as a separate process, which reads a file and not a stream.
type TextExtractor interface {
	// PageCount reports how many pages the PDF at path has, extracting no text, so a
	// PDF over the limit of RNF-07 is refused without reading it whole.
	PageCount(ctx context.Context, path string) (int, error)
	// Pages returns the text of each page of the PDF at path, in order, one entry per
	// page.
	Pages(ctx context.Context, path string) ([]string, error)
}

// What a TextExtractor reports about the PDF itself, which the worker turns into a
// refusal reason (RF-14). Any other error is the extraction failing, not the PDF.
var (
	ErrPDFPassword   = errors.New("pdf is password protected")
	ErrPDFUnreadable = errors.New("pdf could not be read")
)

// Mailer sends an email.
type Mailer interface {
	Send(ctx context.Context, m Message) error
}

// Message is a plain-text email to one recipient.
type Message struct {
	To      string
	Subject string
	Text    string
}

// Passwords hashes and verifies passwords (ADR-0006).
type Passwords interface {
	Hash(password string) (string, error)
	Verify(hash, password string) (bool, error)
}
