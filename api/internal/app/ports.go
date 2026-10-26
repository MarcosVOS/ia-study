package app

import "context"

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
}

// Jobs enqueues jobs in the transaction, so a job exists only if its data does
// (ADR-0008, rule 1).
type Jobs interface {
	Enqueue(ctx context.Context, job Job) error
}

// Job is the arguments of a job; Kind names the worker that runs it. Its fields are
// stored as JSON.
type Job interface {
	Kind() string
}
