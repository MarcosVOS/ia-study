package app

import (
	"context"
	"time"
	"uuid"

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
}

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
