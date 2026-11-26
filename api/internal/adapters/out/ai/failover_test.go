package ai_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/ai"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// The composite of ADR-0024: the primary answers, and the reserve is asked when it does
// not. The two providers here are doubles, because the branch that matters - a provider
// that errors, and one that goes quiet - is one a real provider does not produce on
// demand (ADR-0017).

// provider is a double: it answers after delay, with err, naming model in its usage.
type provider struct {
	model string
	delay time.Duration
	err   error
	// calls counts how many times it was asked, so a reserve that was asked when the
	// primary had answered fails the test.
	calls int
}

func (p *provider) Generate(ctx context.Context, req app.GenerationRequest) (app.GenerationResult, error) {
	p.calls++
	if p.delay > 0 {
		select {
		case <-time.After(p.delay):
		case <-ctx.Done():
			return app.GenerationResult{}, ctx.Err()
		}
	}
	if p.err != nil {
		return app.GenerationResult{}, p.err
	}
	return app.GenerationResult{
		Questions: []domain.Question{{Statement: "do " + p.model}},
		Usage:     domain.Usage{Model: p.model, InputTokens: 1, OutputTokens: 2, CostUSD: 0.003},
	}, nil
}

func request(deadline time.Duration) app.GenerationRequest {
	return app.GenerationRequest{Count: 5, Deadline: deadline}
}

func TestFailover(t *testing.T) {
	t.Run("primary_answers", func(t *testing.T) {
		primary := &provider{model: "claude-haiku-5-5"}
		fallback := &provider{model: "gpt-6.2-sol"}
		f, err := ai.NewFailover(primary, fallback)
		if err != nil {
			t.Fatal(err)
		}
		res, err := f.Generate(context.Background(), request(time.Second))
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		if res.Usage.Model != "claude-haiku-5-5" {
			t.Errorf("usage model %q, want the primary's", res.Usage.Model)
		}
		if fallback.calls != 0 {
			t.Errorf("the fallback was asked %d times, want none: the primary answered", fallback.calls)
		}
	})

	t.Run("primary_error", func(t *testing.T) {
		// A provider that errors is a branch a real provider does not produce on demand,
		// so it is proven against a double that returns it.
		refused := errors.New("503 high demand")
		primary := &provider{model: "claude-haiku-5-5", err: refused}
		fallback := &provider{model: "gpt-6.2-sol"}
		f, _ := ai.NewFailover(primary, fallback)

		res, err := f.Generate(context.Background(), request(time.Second))
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		// The questions written are the fallback's, and so is the model the session
		// records, because the two providers have different prices (ADR-0024).
		if res.Usage.Model != "gpt-6.2-sol" {
			t.Errorf("usage model %q, want the fallback's", res.Usage.Model)
		}
		if len(res.Questions) != 1 || res.Questions[0].Statement != "do gpt-6.2-sol" {
			t.Errorf("questions %v, want the fallback's", res.Questions)
		}
		if fallback.calls != 1 {
			t.Errorf("the fallback was asked %d times, want once", fallback.calls)
		}
	})

	t.Run("deadline", func(t *testing.T) {
		// The primary goes quiet: the deadline of door 6 ends its turn and the reserve
		// is asked, inside the same attempt.
		deadline := 50 * time.Millisecond
		primary := &provider{model: "claude-haiku-5-5", delay: 10 * time.Second}
		fallback := &provider{model: "gpt-6.2-sol"}
		f, _ := ai.NewFailover(primary, fallback)

		start := time.Now()
		res, err := f.Generate(context.Background(), request(deadline))
		elapsed := time.Since(start)
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		if res.Usage.Model != "gpt-6.2-sol" {
			t.Errorf("usage model %q, want the fallback's", res.Usage.Model)
		}
		// It gave up at the deadline instead of waiting for the primary's ten seconds.
		if elapsed > 2*time.Second {
			t.Errorf("the call took %v, want it abandoned at the %v deadline", elapsed, deadline)
		}
	})

	t.Run("deadline_applies_to_each_provider", func(t *testing.T) {
		// The deadline is per provider, not for the pair: a reserve that answers just
		// inside it still answers.
		deadline := 300 * time.Millisecond
		primary := &provider{model: "claude-haiku-5-5", delay: 10 * time.Second}
		fallback := &provider{model: "gpt-6.2-sol", delay: 100 * time.Millisecond}
		f, _ := ai.NewFailover(primary, fallback)

		res, err := f.Generate(context.Background(), request(deadline))
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		if res.Usage.Model != "gpt-6.2-sol" {
			t.Errorf("usage model %q, want the fallback's", res.Usage.Model)
		}
	})

	t.Run("both_fail", func(t *testing.T) {
		primaryErr := errors.New("503 high demand")
		fallbackErr := errors.New("429 rate limited")
		f, _ := ai.NewFailover(
			&provider{model: "claude-haiku-5-5", err: primaryErr},
			&provider{model: "gpt-6.2-sol", err: fallbackErr},
		)
		_, err := f.Generate(context.Background(), request(time.Second))
		if err == nil {
			t.Fatal("generate answered no error, want both failures")
		}
		// One error that carries the two, so the worker's log says what each did.
		if !errors.Is(err, primaryErr) || !errors.Is(err, fallbackErr) {
			t.Errorf("error %v, want it to carry both providers' failures", err)
		}
	})

	t.Run("needs_both_providers", func(t *testing.T) {
		if _, err := ai.NewFailover(&provider{}, nil); err == nil {
			t.Error("a composite with no fallback was built, want it refused")
		}
		if _, err := ai.NewFailover(nil, &provider{}); err == nil {
			t.Error("a composite with no primary was built, want it refused")
		}
	})
}
