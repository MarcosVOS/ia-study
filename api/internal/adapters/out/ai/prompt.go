package ai

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// The same prompt and the same schema go to both providers. ADR-0024 makes that a
// requirement and not a convenience: a prompt written per provider measures the wording
// and not the model, and the numbers that chose the primary were taken with one shape
// for all the candidates. That is why both providers live in this package and share this
// file.
//
// The field names are the ones the spike measured, in Portuguese, and they stay as they
// were measured: renaming them changes the request whose cost and quality decided the
// provider. They are mapped onto the domain's English names in answer below, so nothing
// outside this package sees them.

// systemPrompt says what the model is doing and what it must not do. The spike's own
// prompt was not recorded - its harness lived in tmp/ and was discarded (ADR-0024) - so
// this is the product's, written to the shape the ADR describes.
const systemPrompt = `Você escreve questões de múltipla escolha para um aluno estudar, a partir do texto de um PDF de uma disciplina.

Regras:
- Cada questão tem exatamente 4 alternativas, rotuladas a, b, c e d, e exatamente uma correta.
- O gabarito é o rótulo da alternativa correta.
- A explicação diz por que a correta está correta, em uma ou duas frases.
- A página citada é o número da página do PDF que sustenta a questão, e tem de estar entre as páginas que você recebeu.
- Escreva apenas sobre o que está no texto recebido. Não use conhecimento de fora dele.
- Não repita, nem reformule, nenhuma das questões que já existem e que você recebe na lista.
- As alternativas erradas têm de ser plausíveis para quem não estudou, e nenhuma delas pode também estar correta.`

// questionSchema is the shape of the answer, imposed by JSON Schema and never by reading
// text (ADR-0024).
func questionSchema(count int) map[string]any {
	label := map[string]any{"type": "string", "enum": []string{"a", "b", "c", "d"}}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"questoes"},
		"properties": map[string]any{
			"questoes": map[string]any{
				"type":     "array",
				"minItems": 1,
				"maxItems": count,
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"enunciado", "alternativas", "gabarito", "explicacao", "pagina_citada"},
					"properties": map[string]any{
						"enunciado": map[string]any{"type": "string"},
						"alternativas": map[string]any{
							"type":     "array",
							"minItems": 4,
							"maxItems": 4,
							"items": map[string]any{
								"type":                 "object",
								"additionalProperties": false,
								"required":             []string{"rotulo", "texto"},
								"properties": map[string]any{
									"rotulo": label,
									"texto":  map[string]any{"type": "string"},
								},
							},
						},
						"gabarito":      label,
						"explicacao":    map[string]any{"type": "string"},
						"pagina_citada": map[string]any{"type": "integer", "minimum": 1},
					},
				},
			},
		},
	}
}

// userPrompt is the material of one call: how many questions are wanted, the pages of one
// PDF, and the statements that PDF already has.
func userPrompt(req app.GenerationRequest) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Escreva %d questões a partir do PDF %q.\n\n", req.Count, req.Material.Name)
	if len(req.ExistingStatements) > 0 {
		b.WriteString("Questões que já existem e não podem ser repetidas nem reformuladas:\n")
		for _, statement := range req.ExistingStatements {
			fmt.Fprintf(&b, "- %s\n", statement)
		}
		b.WriteString("\n")
	}
	b.WriteString("Páginas do PDF:\n")
	for _, page := range req.Material.Pages {
		fmt.Fprintf(&b, "\n--- página %d ---\n%s\n", page.Number, page.Text)
	}
	return b.String()
}

// answered is the shape the schema imposes, as the providers return it.
type answered struct {
	Questions []struct {
		Statement string `json:"enunciado"`
		Options   []struct {
			Label string `json:"rotulo"`
			Text  string `json:"texto"`
		} `json:"alternativas"`
		AnswerKey   string `json:"gabarito"`
		Explanation string `json:"explicacao"`
		CitedPage   int    `json:"pagina_citada"`
	} `json:"questoes"`
}

// decode reads one provider's answer onto the domain's questions. It maps and never
// repairs: a question the schema let through and the domain refuses is discarded by the
// caller, because a question nobody wrote is worse than one fewer (invariants 5 and 6).
//
// The labels come back as the schema's lowercase letters and go to the domain as the
// uppercase ones the database stores.
func decode(raw string) ([]domain.Question, error) {
	var out answered
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, fmt.Errorf("read the provider's answer: %w", err)
	}
	questions := make([]domain.Question, 0, len(out.Questions))
	for _, q := range out.Questions {
		question := domain.Question{
			Statement:       q.Statement,
			Explanation:     q.Explanation,
			CitedPageNumber: q.CitedPage,
		}
		for _, option := range q.Options {
			question.Options = append(question.Options, domain.Option{
				Label:       strings.ToUpper(option.Label),
				Text:        option.Text,
				IsAnswerKey: option.Label == q.AnswerKey,
			})
		}
		questions = append(questions, question)
	}
	return questions, nil
}

// Prices is what one provider charges per million tokens, in dollars. It comes from
// configuration and not from a constant: ADR-0024 recorded the price of the primary on
// the day it measured, the exact figure of the reserve is not in the ADR, and a price
// written into the binary goes stale without anybody noticing (ADR-0005).
type Prices struct {
	InputPerMillion  float64
	OutputPerMillion float64
}

// cost is what one call cost, in dollars, from the tokens the provider itself reported.
func (p Prices) cost(inputTokens, outputTokens int64) float64 {
	const million = 1_000_000
	return float64(inputTokens)/million*p.InputPerMillion +
		float64(outputTokens)/million*p.OutputPerMillion
}
