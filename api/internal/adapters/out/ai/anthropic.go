package ai

import (
	"context"
	"errors"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// AnthropicMaxTokens is the output reserve ADR-0024 found necessary: with 16.000, two
// runs of 20 questions over the dense PDF came back truncated and were counted as the
// model failing until the cause showed up, and the largest legitimate answer used 20.046
// output tokens.
const AnthropicMaxTokens = 32_000

// Anthropic is the primary provider of ADR-0024.
type Anthropic struct {
	client anthropic.Client
	model  string
	prices Prices
}

var _ app.QuestionGenerator = (*Anthropic)(nil)

// NewAnthropic builds the primary adapter. The key is the one the SDK reads from the
// environment on its own, passed here so the assembly fails where it is built rather
// than on the first preparation of a student.
func NewAnthropic(apiKey, model string, prices Prices) (*Anthropic, error) {
	if apiKey == "" || model == "" {
		return nil, errors.New("the anthropic adapter needs an api key and a model")
	}
	return &Anthropic{
		client: anthropic.NewClient(option.WithAPIKey(apiKey)),
		model:  model,
		prices: prices,
	}, nil
}

// Generate asks the provider for req.Count questions from one PDF. The shape of the
// answer is imposed by the schema and never by reading text (ADR-0024).
func (a *Anthropic) Generate(ctx context.Context, req app.GenerationRequest) (app.GenerationResult, error) {
	message, err := a.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(a.model),
		MaxTokens: AnthropicMaxTokens,
		System:    []anthropic.TextBlockParam{{Text: systemPrompt}},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(userPrompt(req))),
		},
		OutputConfig: anthropic.OutputConfigParam{
			Format: anthropic.JSONOutputFormatParam{Schema: questionSchema(req.Count)},
		},
	})
	if err != nil {
		return app.GenerationResult{}, fmt.Errorf("ask %s: %w", a.model, err)
	}
	questions, err := decode(answerText(message))
	if err != nil {
		return app.GenerationResult{}, err
	}
	return app.GenerationResult{
		Questions: questions,
		Usage: domain.Usage{
			Model:        a.model,
			InputTokens:  int(message.Usage.InputTokens),
			OutputTokens: int(message.Usage.OutputTokens),
			CostUSD:      a.prices.cost(message.Usage.InputTokens, message.Usage.OutputTokens),
		},
	}, nil
}

// answerText joins the text blocks of the answer. A thinking block carries no answer and
// is left out, so the schema's JSON is what reaches decode.
func answerText(message *anthropic.Message) string {
	var text string
	for _, block := range message.Content {
		if b, ok := block.AsAny().(anthropic.TextBlock); ok {
			text += b.Text
		}
	}
	return text
}
