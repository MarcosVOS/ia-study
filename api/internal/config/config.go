// Package config reads the process environment (ADR-0005). The executables never
// parse .env themselves; in DEV the shell loads it.
package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Storage locates the S3-compatible PDF storage (ADR-0007, ADR-0022).
type Storage struct {
	Endpoint        string
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
}

// API is the configuration of the api executable.
type API struct {
	HTTPAddr    string
	HealthAddr  string
	DatabaseURL string
	Storage     Storage
	// OTLPEndpoint is optional: empty disables OTLP export (ADR-0015).
	OTLPEndpoint string
	// DocsEnabled serves the contract and the Scalar page; only "true" enables it (DEV).
	DocsEnabled bool
	// InsecureCookie leaves Secure off the session cookie, for plain HTTP; only "true"
	// does it (DEV). Anything else keeps Secure, so a forgotten variable is safe.
	InsecureCookie bool
}

// Worker is the configuration of the worker executable.
type Worker struct {
	HealthAddr   string
	DatabaseURL  string
	Storage      Storage
	OTLPEndpoint string
	// Queues maps each job queue the worker serves to its slots, from WORKER_QUEUES
	// (`<queue>=<slots>`, comma-separated).
	Queues map[string]int
	// SMTPAddr and SMTPFrom are the mail server and the sender (Mailpit in DEV).
	SMTPAddr string
	SMTPFrom string
	// WebBaseURL is the front-end's origin, for the links in emails.
	WebBaseURL string
	// AI is the two providers of ADR-0024, read only by a worker that serves the
	// quiz_preparation queue: the worker of PDFs generates nothing and needs no key.
	AI AI
}

// AI is the configuration of the two providers that generate the questions (ADR-0024).
// The prices are configuration and not constants: the ADR recorded the primary's on the
// day it measured, the reserve's exact figure is not in it, and a price written into the
// binary goes stale without anybody noticing (ADR-0005).
type AI struct {
	PrimaryAPIKey  string
	PrimaryModel   string
	PrimaryPrices  Prices
	FallbackAPIKey string
	FallbackModel  string
	FallbackPrices Prices
}

// Prices is what a provider charges per million tokens, in dollars.
type Prices struct {
	InputPerMillion  float64
	OutputPerMillion float64
}

// QuizPreparationQueue is the queue of the worker of questions (ADR-0008). A worker that
// serves it is the only one that needs the AI configuration.
const QuizPreparationQueue = "quiz_preparation"

// LoadAPI reads the api configuration with getenv, usually os.Getenv.
func LoadAPI(getenv func(string) string) (API, error) {
	r := reader{getenv: getenv}
	c := API{
		HTTPAddr:       r.get("API_HTTP_ADDR"),
		HealthAddr:     r.get("API_HEALTH_ADDR"),
		DatabaseURL:    r.get("DATABASE_URL"),
		Storage:        r.storage(),
		OTLPEndpoint:   r.optional("OTEL_EXPORTER_OTLP_ENDPOINT"),
		DocsEnabled:    r.optional("API_DOCS_ENABLED") == "true",
		InsecureCookie: r.optional("API_INSECURE_COOKIE") == "true",
	}
	return c, r.err()
}

// LoadWorker reads the worker configuration with getenv, usually os.Getenv.
func LoadWorker(getenv func(string) string) (Worker, error) {
	r := reader{getenv: getenv}
	c := Worker{
		HealthAddr:   r.get("WORKER_HEALTH_ADDR"),
		DatabaseURL:  r.get("DATABASE_URL"),
		Storage:      r.storage(),
		OTLPEndpoint: r.optional("OTEL_EXPORTER_OTLP_ENDPOINT"),
		SMTPAddr:     r.get("SMTP_ADDR"),
		SMTPFrom:     r.get("SMTP_FROM"),
		WebBaseURL:   r.get("WEB_BASE_URL"),
	}
	if err := r.err(); err != nil {
		return c, err
	}
	queues, err := parseQueues(r.get("WORKER_QUEUES"))
	if err != nil {
		return c, err
	}
	c.Queues = queues
	// Only the worker of questions calls a provider, so only it is refused without the
	// keys, the models and the prices: a process that cannot generate must not be the
	// one that takes the job and leaves a preparation running for ever (ADR-0008).
	if _, serves := queues[QuizPreparationQueue]; serves {
		c.AI = r.ai()
		if err := r.err(); err != nil {
			return c, err
		}
	}
	return c, nil
}

// parseQueues reads `<queue>=<slots>,...`; each queue once, with at least one slot.
func parseQueues(s string) (map[string]int, error) {
	if s == "" {
		return nil, errors.New("missing required environment variables: WORKER_QUEUES")
	}
	queues := map[string]int{}
	for item := range strings.SplitSeq(s, ",") {
		name, slots, ok := strings.Cut(strings.TrimSpace(item), "=")
		n, err := strconv.Atoi(slots)
		if !ok || name == "" || err != nil || n < 1 {
			return nil, fmt.Errorf("WORKER_QUEUES: %q is not <queue>=<slots> with at least 1 slot", item)
		}
		if _, dup := queues[name]; dup {
			return nil, fmt.Errorf("WORKER_QUEUES: queue %q appears twice", name)
		}
		queues[name] = n
	}
	return queues, nil
}

type reader struct {
	getenv  func(string) string
	missing []string
	// invalid are the variables that are there and cannot be read, which is a different
	// mistake from forgetting one and gets its own sentence.
	invalid []string
}

func (r *reader) get(name string) string {
	v := strings.TrimSpace(r.getenv(name))
	if v == "" {
		r.missing = append(r.missing, name)
	}
	return v
}

func (r *reader) optional(name string) string {
	return strings.TrimSpace(r.getenv(name))
}

func (r *reader) ai() AI {
	return AI{
		PrimaryAPIKey:  r.get("ANTHROPIC_API_KEY"),
		PrimaryModel:   r.get("AI_PRIMARY_MODEL"),
		PrimaryPrices:  r.prices("AI_PRIMARY"),
		FallbackAPIKey: r.get("OPENAI_API_KEY"),
		FallbackModel:  r.get("AI_FALLBACK_MODEL"),
		FallbackPrices: r.prices("AI_FALLBACK"),
	}
}

// prices reads the two dollars-per-million-tokens of one provider. A value that is not a
// number is as missing as one that is absent: a cost computed from zero would report the
// pilot as free (RNF-15).
func (r *reader) prices(prefix string) Prices {
	return Prices{
		InputPerMillion:  r.positiveFloat(prefix + "_INPUT_USD_PER_MILLION"),
		OutputPerMillion: r.positiveFloat(prefix + "_OUTPUT_USD_PER_MILLION"),
	}
}

func (r *reader) positiveFloat(name string) float64 {
	raw := r.get(name)
	if raw == "" {
		return 0
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v <= 0 {
		r.invalid = append(r.invalid, name)
		return 0
	}
	return v
}

func (r *reader) storage() Storage {
	return Storage{
		Endpoint:        r.get("S3_ENDPOINT"),
		Region:          r.get("S3_REGION"),
		AccessKeyID:     r.get("S3_ACCESS_KEY_ID"),
		SecretAccessKey: r.get("S3_SECRET_ACCESS_KEY"),
		Bucket:          r.get("S3_BUCKET"),
	}
}

func (r *reader) err() error {
	if len(r.missing) > 0 {
		return fmt.Errorf("missing required environment variables: %s", strings.Join(r.missing, ", "))
	}
	if len(r.invalid) > 0 {
		return fmt.Errorf("environment variables that are not a positive number: %s", strings.Join(r.invalid, ", "))
	}
	return nil
}
