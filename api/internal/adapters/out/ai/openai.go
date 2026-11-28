package ai

import (
	"context"
	"errors"
	"fmt"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
	"github.com/openai/openai-go/v3/shared"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// OpenAIMaxOutputTokens is the same output reserve the primary needs: the answer is the
// same size whoever writes it, and a reserve that truncates it is counted as the model
// failing (ADR-0024).
const OpenAIMaxOutputTokens = 32_000

// OpenAI is the reserve provider of ADR-0024. It is asked only when the primary did not
// answer, which is why its time exceeding RNF-03 on a deck was accepted: a late session
// is better than a lost one.
type OpenAI struct {
	client openai.Client
	model  string
	prices Prices
}

var _ app.QuestionGenerator = (*OpenAI)(nil)

// NewOpenAI builds the reserve adapter.
func NewOpenAI(apiKey, model string, prices Prices) (*OpenAI, error) {
	if apiKey == "" || model == "" {
		return nil, errors.New("the openai adapter needs an api key and a model")
	}
	return &OpenAI{
		client: openai.NewClient(option.WithAPIKey(apiKey)),
		model:  model,
		prices: prices,
	}, nil
}

// Generate asks the reserve for req.Count questions from one PDF, with the same prompt
// and the same schema the primary receives.
func (o *OpenAI) Generate(ctx context.Context, req app.GenerationRequest) (app.GenerationResult, error) {
	response, err := o.client.Responses.New(ctx, responses.ResponseNewParams{
		Model:           shared.ResponsesModel(o.model),
		Instructions:    openai.String(systemPrompt),
		MaxOutputTokens: openai.Int(OpenAIMaxOutputTokens),
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String(userPrompt(req)),
		},
		Text: responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigUnionParam{
				OfJSONSchema: &responses.ResponseFormatTextJSONSchemaConfigParam{
					Name:   "questoes",
					Schema: questionSchema(req.Count),
					Strict: openai.Bool(true),
				},
			},
		},
	})
	if err != nil {
		return app.GenerationResult{}, fmt.Errorf("ask %s: %w", o.model, err)
	}
	questions, err := decode(response.OutputText())
	if err != nil {
		return app.GenerationResult{}, err
	}
	return app.GenerationResult{
		Questions: questions,
		Usage: domain.Usage{
			Model:        o.model,
			InputTokens:  int(response.Usage.InputTokens),
			OutputTokens: int(response.Usage.OutputTokens),
			CostUSD:      o.prices.cost(response.Usage.InputTokens, response.Usage.OutputTokens),
		},
	}, nil
}
