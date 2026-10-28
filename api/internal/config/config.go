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
}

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
	if len(r.missing) == 0 {
		return nil
	}
	return fmt.Errorf("missing required environment variables: %s", strings.Join(r.missing, ", "))
}
