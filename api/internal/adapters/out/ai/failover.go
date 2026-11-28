// Package ai composes the two providers ADR-0024 chose behind one port: the primary
// answers, and the reserve is asked when it does not. Two providers and not two accounts
// of one, because what RNF-12 asks to survive is a provider going down, and a retry
// inside the same account does not survive that.
package ai

import (
	"context"
	"errors"
	"fmt"

	"github.com/MarcosVOS/ia-study/api/internal/app"
)

// Failover tries the primary and falls back to the reserve, each inside the deadline the
// request carries (item 0017 door 6).
type Failover struct {
	primary  app.QuestionGenerator
	fallback app.QuestionGenerator
}

var _ app.QuestionGenerator = (*Failover)(nil)

// NewFailover composes the two providers. Both are required: a composite with one
// provider is the single point of failure RNF-12 asks to remove, so an assembly that has
// only one builds the adapter itself instead of pretending to have a reserve.
func NewFailover(primary, fallback app.QuestionGenerator) (*Failover, error) {
	if primary == nil || fallback == nil {
		return nil, errors.New("the ai failover needs a primary and a fallback provider")
	}
	return &Failover{primary: primary, fallback: fallback}, nil
}

// Generate asks the primary and, if it does not answer within the deadline or answers an
// error, asks the fallback in the same attempt. Both failing is one error that carries
// the two, so the worker's log says what each provider did (ADR-0015).
func (f *Failover) Generate(ctx context.Context, req app.GenerationRequest) (app.GenerationResult, error) {
	res, primaryErr := try(ctx, "primary", f.primary, req)
	if primaryErr == nil {
		return res, nil
	}
	res, fallbackErr := try(ctx, "fallback", f.fallback, req)
	if fallbackErr == nil {
		return res, nil
	}
	return app.GenerationResult{}, errors.Join(primaryErr, fallbackErr)
}

// try gives one provider the deadline of door 6 and answers what it did inside it. The
// call runs beside the deadline rather than only under a context, because a provider
// that ignores cancellation would otherwise hold the worker's slot past the ceiling
// RNF-03 gives the whole preparation.
func try(ctx context.Context, which string, g app.QuestionGenerator, req app.GenerationRequest) (app.GenerationResult, error) {
	ctx, cancel := context.WithTimeout(ctx, req.Deadline)
	defer cancel()

	type answer struct {
		res app.GenerationResult
		err error
	}
	done := make(chan answer, 1)
	go func() {
		res, err := g.Generate(ctx, req)
		done <- answer{res: res, err: err}
	}()
	select {
	case a := <-done:
		if a.err != nil {
			return app.GenerationResult{}, fmt.Errorf("the %s provider answered an error: %w", which, a.err)
		}
		return a.res, nil
	case <-ctx.Done():
		return app.GenerationResult{}, fmt.Errorf("the %s provider did not answer within %s: %w",
			which, req.Deadline, ctx.Err())
	}
}
