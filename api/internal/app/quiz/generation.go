package quiz

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// MaterialBudget is how much page text one preparation sends to the provider, in
// characters, across all of its calls. At the ~3,5 characters per token ADR-0024
// measured it is about 115k input tokens, which fits both providers' context beside the
// 32.000-token output reserve that ADR needs, and stays an order of magnitude under the
// cost ceiling of RNF-14 at the price it measured.
const MaterialBudget = 400_000

// deadlines is door 6: how long one provider may take before the worker gives up on it
// and asks the next one. The number is the ceiling RNF-03 gives that requested count -
// the only one already in the requirements, 1,6 to 2,6 times the worst case ADR-0024
// measured, and past it the requirement is missed whatever the provider does.
var deadlines = map[int]time.Duration{
	5:  30 * time.Second,
	10: 60 * time.Second,
	20: 120 * time.Second,
}

// Deadline answers how long one provider may take for this requested count. A count with
// no deadline is refused instead of falling back to a default, because a default would
// silently decide a requirement nobody arbitrated.
func Deadline(requestedCount int) (time.Duration, error) {
	d, ok := deadlines[requestedCount]
	if !ok {
		return 0, fmt.Errorf("no provider deadline for %d questions", requestedCount)
	}
	return d, nil
}

// Result is how a preparation ended, which is what the worker reports as the metric of
// RNF-12 (ADR-0015).
type Result string

const (
	// Created is the session the preparation produced.
	Created Result = "created"
	// Failed is the generation that failed with the attempts spent (RF-24).
	Failed Result = "failed"
	// Exhausted is the material that yielded no unseen question (RF-23).
	Exhausted Result = "exhausted"
)

// Outcome is where the job left the preparation, for the metrics of RNF-03, RNF-12 and
// RNF-14. Result is empty when there was nothing to do, because the preparation was gone
// or no longer running by the time the job ran.
type Outcome struct {
	Result         Result
	RequestedCount int
	// Since is when the preparation started, which is what the duration of RNF-03 is
	// measured from.
	Since time.Time
	Usage domain.Usage
}

// Run generates the questions of one preparation and makes its session, or leaves the
// preparation as the notice the student reads (US-13). lastAttempt says the job has no
// retry left, so a provider failure becomes `failed` instead of another attempt
// (ADR-0008 rule 5).
//
// Nothing is held in a transaction while a provider is called (ADR-0008 rule 2): the
// preparation is read first to skip one that was deleted while the job waited, and
// locked again only for the write that ends it. Between those two reads a PDF may have
// left the choice and the preparation may have been replaced, and both are decided under
// the second lock.
func (s *Service) Run(ctx context.Context, preparationID uuid.UUID, lastAttempt bool) (Outcome, error) {
	prep, chosen, found, err := s.readPreparation(ctx, preparationID)
	if err != nil || !found {
		return Outcome{}, err
	}
	out := Outcome{RequestedCount: prep.RequestedCount, Since: prep.CreatedAt}

	reused, err := s.reusable(ctx, chosen, prep.RequestedCount)
	if err != nil {
		return Outcome{}, err
	}

	var generated []domain.Question
	if missing := prep.RequestedCount - len(reused); missing > 0 {
		generated, out.Usage, err = s.generate(ctx, prep, chosen, missing)
		if err != nil {
			if !lastAttempt {
				return Outcome{}, err
			}
			// The attempts of ADR-0008 are spent: the student sees a generation that
			// failed, with "Tentar de novo", instead of a preparation that never ends.
			out.Result = Failed
			return out, s.endWithout(ctx, prep, domain.Failed)
		}
	}

	created, err := s.writeSession(ctx, prep, reused, generated, out.Usage)
	if err != nil {
		return Outcome{}, err
	}
	out.Result = Exhausted
	if created {
		out.Result = Created
	}
	if !created {
		out.Usage = domain.Usage{}
	}
	return out, nil
}

// readPreparation answers the preparation and the PDFs it chose, or found false when the
// job has nothing to do. Its lock is released by the commit that follows at once: the
// decision that matters is the second one, taken in the transaction that writes.
func (s *Service) readPreparation(ctx context.Context, id uuid.UUID) (domain.Preparation, []uuid.UUID, bool, error) {
	var prep domain.Preparation
	var chosen []uuid.UUID
	var found bool
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		var err error
		prep, found, err = tx.Quizzes().LockPreparation(ctx, id)
		if err != nil || !found {
			return err
		}
		if prep.Status != domain.Running {
			found = false
			return nil
		}
		chosen, err = tx.Quizzes().PreparationDocumentIDs(ctx, id)
		return err
	})
	return prep, chosen, found, err
}

// reusable answers the unseen questions the chosen PDFs already have, at most as many as
// the student asked for. They cost nothing: a preparation only pays a provider for what
// is missing after these.
func (s *Service) reusable(ctx context.Context, chosen []uuid.UUID, requested int) ([]domain.Question, error) {
	var out []domain.Question
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		var err error
		out, err = tx.Quizzes().UnseenQuestions(ctx, chosen, requested)
		return err
	})
	return out, err
}

// generate asks the provider for the questions that are missing, one call per chosen PDF
// (door 7), and answers the ones that survive validation. An error means every call
// failed; a call that answers nothing usable is not an error, because the material may
// simply be spent.
func (s *Service) generate(ctx context.Context, prep domain.Preparation, chosen []uuid.UUID, missing int) ([]domain.Question, domain.Usage, error) {
	if s.generator == nil {
		return nil, domain.Usage{}, errNoGenerator
	}
	deadline, err := Deadline(prep.RequestedCount)
	if err != nil {
		return nil, domain.Usage{}, err
	}
	var material []app.DocumentMaterial
	var statements []string
	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		var err error
		if material, err = tx.Quizzes().Material(ctx, chosen); err != nil {
			return err
		}
		statements, err = tx.Quizzes().ExistingStatements(ctx, chosen)
		return err
	}); err != nil {
		return nil, domain.Usage{}, err
	}
	if len(material) == 0 {
		// Every chosen PDF is gone, or none of them has a page: there is nothing to
		// generate from, and that is exhausted material and not a failure.
		return nil, domain.Usage{}, nil
	}

	material = cutToBudget(material, MaterialBudget)
	counts := share(missing, len(material))

	type answer struct {
		questions []domain.Question
		usage     domain.Usage
		err       error
	}
	answers := make([]answer, len(material))
	done := make(chan int, len(material))
	for i, m := range material {
		if counts[i] == 0 {
			done <- i
			continue
		}
		go func(i int, m app.DocumentMaterial) {
			res, err := s.generator.Generate(ctx, app.GenerationRequest{
				Count:              counts[i],
				Material:           m,
				ExistingStatements: statements,
				Deadline:           deadline,
			})
			answers[i] = answer{questions: res.Questions, usage: res.Usage, err: err}
			done <- i
		}(i, m)
	}
	for range material {
		<-done
	}

	var questions []domain.Question
	var usage domain.Usage
	failures := 0
	for i, a := range answers {
		if a.err != nil {
			failures++
			continue
		}
		usage = usage.Add(a.usage)
		pages := len(material[i].Pages)
		for _, q := range a.questions {
			// The page a question cites is checked against the PDF of its own call,
			// which is what door 7 buys (invariants 5 and 6).
			q.DocumentID = material[i].DocumentID
			if !domain.Usable(q, pages) {
				continue
			}
			// The ids are this side's: a provider never names a row of this database.
			q.ID = uuid.NewV7()
			options := make([]domain.Option, len(q.Options))
			for j, option := range q.Options {
				option.ID = uuid.NewV7()
				options[j] = option
			}
			q.Options = options
			questions = append(questions, q)
		}
	}
	// Every call failed: the provider is down for this preparation, and the job retries.
	if failures == len(material) {
		return nil, domain.Usage{}, fmt.Errorf("every provider call failed for %d PDFs", len(material))
	}
	if len(questions) > missing {
		questions = questions[:missing]
	}
	return questions, usage, nil
}

// writeSession makes the session out of what was reused and what was generated, in one
// transaction, or leaves the preparation exhausted when there is nothing to make it of
// (RF-23, invariant 9). created is false when no session was written.
func (s *Service) writeSession(ctx context.Context, prep domain.Preparation, reused, generated []domain.Question, usage domain.Usage) (bool, error) {
	created := false
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		created = false
		quizzes := tx.Quizzes()
		// Deleted, or already ended, while the provider was answering: what was
		// generated is discarded, and the job is done.
		current, found, err := quizzes.LockPreparation(ctx, prep.ID)
		if err != nil || !found {
			return err
		}
		if current.Status != domain.Running {
			return nil
		}
		// A PDF deleted during the generation is no longer in the choice, and the
		// questions of a PDF that left it go with it (US-12).
		chosen, err := quizzes.PreparationDocumentIDs(ctx, prep.ID)
		if err != nil {
			return err
		}
		order := make([]uuid.UUID, 0, len(reused)+len(generated))
		for _, q := range keepChosen(reused, chosen) {
			order = append(order, q.ID)
		}
		kept := keepChosen(generated, chosen)
		for _, q := range kept {
			order = append(order, q.ID)
		}
		if len(order) == 0 {
			return quizzes.SetPreparationStatus(ctx, prep.ID, domain.Exhausted)
		}
		if len(order) > domain.MaxQuestions {
			order, kept = order[:domain.MaxQuestions], kept[:min(len(kept), domain.MaxQuestions)]
		}
		session := domain.Quiz{
			ID: uuid.NewV7(), SubjectID: prep.SubjectID, Kind: domain.New,
			Status: domain.InProgress, RequestedCount: prep.RequestedCount,
		}
		// Only what a provider answered is paid for: a session made of reused questions
		// alone called nobody and carries no usage (door 4).
		if len(kept) > 0 {
			session.Usage = usage
		}
		if err := quizzes.CreateQuiz(ctx, session, kept, order); err != nil {
			return err
		}
		if _, err := quizzes.DeletePreparation(ctx, prep.ID); err != nil {
			return err
		}
		created = true
		return nil
	})
	if err != nil {
		return false, err
	}
	// Last, and in its own transaction after the one that wrote the state: the tabs of
	// the student hear what was committed (ADR-0018).
	return created, s.notify(ctx, prep.SubjectID)
}

// endWithout leaves the preparation as the notice the student reads, and tells the open
// tabs (RF-22, RF-24).
func (s *Service) endWithout(ctx context.Context, prep domain.Preparation, status domain.PreparationStatus) error {
	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		current, found, err := tx.Quizzes().LockPreparation(ctx, prep.ID)
		if err != nil || !found {
			return err
		}
		if current.Status != domain.Running {
			return nil
		}
		return tx.Quizzes().SetPreparationStatus(ctx, prep.ID, status)
	}); err != nil {
		return err
	}
	return s.notify(ctx, prep.SubjectID)
}

func (s *Service) notify(ctx context.Context, subjectID uuid.UUID) error {
	return s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		return tx.Quizzes().NotifyPreparationUpdated(ctx, subjectID)
	})
}

// keepChosen drops the questions of a PDF that is no longer among the chosen ones.
func keepChosen(questions []domain.Question, chosen []uuid.UUID) []domain.Question {
	in := make(map[uuid.UUID]bool, len(chosen))
	for _, id := range chosen {
		in[id] = true
	}
	out := make([]domain.Question, 0, len(questions))
	for _, q := range questions {
		if in[q.DocumentID] {
			out = append(out, q)
		}
	}
	return out
}

// cutToBudget keeps at most budget characters of page text, taking one page at a time
// from each PDF in turn, so every chosen PDF contributes instead of the first one
// filling the call (AC 12).
func cutToBudget(material []app.DocumentMaterial, budget int) []app.DocumentMaterial {
	out := make([]app.DocumentMaterial, len(material))
	for i, m := range material {
		out[i] = app.DocumentMaterial{DocumentID: m.DocumentID, Name: m.Name}
	}
	left := budget
	for page := 0; ; page++ {
		taken := false
		for i, m := range material {
			if page >= len(m.Pages) {
				continue
			}
			taken = true
			if size := len(m.Pages[page].Text); size <= left {
				out[i].Pages = append(out[i].Pages, m.Pages[page])
				left -= size
			}
		}
		if !taken {
			break
		}
	}
	// A PDF whose pages did not fit contributes nothing, and a call with no page asks
	// nothing: drop it instead of sending an empty document.
	kept := make([]app.DocumentMaterial, 0, len(out))
	for _, m := range out {
		if len(m.Pages) > 0 {
			kept = append(kept, m)
		}
	}
	return kept
}

// share splits the missing questions between the calls, one at a time in turn, so a
// remainder lands on the first PDFs instead of on none.
func share(missing, calls int) []int {
	out := make([]int, calls)
	if calls == 0 {
		return out
	}
	for i := 0; i < missing; i++ {
		out[i%calls]++
	}
	return out
}

// errNoGenerator is what a service built without a generator answers, so an assembly
// that forgot it fails where the job runs instead of leaving a preparation running for
// ever.
var errNoGenerator = errors.New("the quiz service carries no question generator")
