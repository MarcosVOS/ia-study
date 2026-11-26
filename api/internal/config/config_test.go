package config

import (
	"maps"
	"strings"
	"testing"
)

var apiVars = []string{
	"API_HTTP_ADDR", "API_HEALTH_ADDR", "DATABASE_URL",
	"S3_ENDPOINT", "S3_REGION", "S3_ACCESS_KEY_ID", "S3_SECRET_ACCESS_KEY", "S3_BUCKET",
}

var workerVars = []string{
	"WORKER_HEALTH_ADDR", "DATABASE_URL",
	"S3_ENDPOINT", "S3_REGION", "S3_ACCESS_KEY_ID", "S3_SECRET_ACCESS_KEY", "S3_BUCKET",
	"WORKER_QUEUES", "SMTP_ADDR", "SMTP_FROM", "WEB_BASE_URL",
}

func env(vars []string, override map[string]string) func(string) string {
	m := map[string]string{}
	for _, v := range vars {
		m[v] = "value-of-" + v
	}
	if _, ok := m["WORKER_QUEUES"]; ok {
		m["WORKER_QUEUES"] = "email=4"
	}
	for k, v := range override {
		m[k] = v
	}
	return func(k string) string { return m[k] }
}

func TestLoadRequiresEachVariable(t *testing.T) {
	loaders := []struct {
		name string
		vars []string
		load func(func(string) string) error
	}{
		{"api", apiVars, func(g func(string) string) error { _, err := LoadAPI(g); return err }},
		{"worker", workerVars, func(g func(string) string) error { _, err := LoadWorker(g); return err }},
	}
	for _, l := range loaders {
		if err := l.load(env(l.vars, nil)); err != nil {
			t.Fatalf("%s: all variables set, got error %v", l.name, err)
		}
		for _, v := range l.vars {
			for _, value := range []string{"", "   "} {
				err := l.load(env(l.vars, map[string]string{v: value}))
				if err == nil {
					t.Errorf("%s: %s=%q, want an error", l.name, v, value)
					continue
				}
				if !strings.Contains(err.Error(), v) {
					t.Errorf("%s: %s=%q, error %q does not name the variable", l.name, v, value, err)
				}
			}
		}
	}
	if len(apiVars) != 8 || len(workerVars) != 11 {
		t.Fatalf("required sets changed: api %d, worker %d", len(apiVars), len(workerVars))
	}
}

func TestLoadAPIReadsValues(t *testing.T) {
	c, err := LoadAPI(env(apiVars, nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != "value-of-API_HTTP_ADDR" || c.HealthAddr != "value-of-API_HEALTH_ADDR" ||
		c.DatabaseURL != "value-of-DATABASE_URL" || c.Storage.Bucket != "value-of-S3_BUCKET" ||
		c.Storage.Endpoint != "value-of-S3_ENDPOINT" || c.Storage.Region != "value-of-S3_REGION" ||
		c.Storage.AccessKeyID != "value-of-S3_ACCESS_KEY_ID" ||
		c.Storage.SecretAccessKey != "value-of-S3_SECRET_ACCESS_KEY" {
		t.Fatalf("unexpected config %+v", c)
	}
}

func TestLoadOTLPEndpointIsOptional(t *testing.T) {
	a, err := LoadAPI(env(apiVars, nil))
	if err != nil || a.OTLPEndpoint != "" {
		t.Fatalf("api without the endpoint: %q, %v", a.OTLPEndpoint, err)
	}
	w, err := LoadWorker(env(workerVars, map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": " http://localhost:4318 "}))
	if err != nil || w.OTLPEndpoint != "http://localhost:4318" {
		t.Fatalf("worker with the endpoint: %q, %v", w.OTLPEndpoint, err)
	}
}

func TestLoadDocsEnabled(t *testing.T) {
	for value, want := range map[string]bool{"true": true, "": false, "false": false, "  true ": true, "1": false} {
		c, err := LoadAPI(env(apiVars, map[string]string{"API_DOCS_ENABLED": value}))
		if err != nil || c.DocsEnabled != want {
			t.Errorf("API_DOCS_ENABLED=%q: DocsEnabled %v, want %v (%v)", value, c.DocsEnabled, want, err)
		}
	}
	c, _ := LoadAPI(env(apiVars, nil))
	if c.DocsEnabled {
		t.Error("API_DOCS_ENABLED unset: docs enabled")
	}
}

func TestInsecureCookie(t *testing.T) {
	for value, want := range map[string]bool{"true": true, "": false, "false": false, "TRUE": false, "1": false, "yes": false} {
		c, err := LoadAPI(env(apiVars, map[string]string{"API_INSECURE_COOKIE": value}))
		if err != nil {
			t.Fatal(err)
		}
		if c.InsecureCookie != want {
			t.Errorf("API_INSECURE_COOKIE=%q: InsecureCookie %v, want %v", value, c.InsecureCookie, want)
		}
	}
	c, err := LoadAPI(env(apiVars, nil))
	if err != nil || c.InsecureCookie {
		t.Errorf("API_INSECURE_COOKIE unset: InsecureCookie %v, err %v; want false", c.InsecureCookie, err)
	}
}

// The worker's queues and mail settings (item 0007, doors 3 and 4).
func TestLoadWorker(t *testing.T) {
	c, err := LoadWorker(env(workerVars, map[string]string{
		"SMTP_ADDR": "localhost:1025", "SMTP_FROM": "nao-responda@iastudy.local",
		"WEB_BASE_URL": "http://localhost:5173",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(c.Queues, map[string]int{"email": 4}) || c.SMTPAddr != "localhost:1025" ||
		c.SMTPFrom != "nao-responda@iastudy.local" || c.WebBaseURL != "http://localhost:5173" {
		t.Fatalf("unexpected config %+v", c)
	}
	for _, v := range []string{"WORKER_QUEUES", "SMTP_ADDR", "SMTP_FROM", "WEB_BASE_URL"} {
		_, err := LoadWorker(env(workerVars, map[string]string{v: ""}))
		if err == nil || !strings.Contains(err.Error(), v) {
			t.Errorf("%s unset: error %v, want one naming it", v, err)
		}
	}

	// A worker that does not serve quiz_preparation generates nothing, so it reads no
	// provider configuration and starts without it (ADR-0008, item 0017).
	if c.AI != (AI{}) {
		t.Errorf("the worker of PDFs carries the AI configuration %+v, want none", c.AI)
	}

	t.Run("quiz_preparation_needs_a_provider_key", func(t *testing.T) {
		// The worker of questions is the only process that calls a provider, so it is
		// the only one refused without the keys, the models and the prices of ADR-0024:
		// a process that cannot generate must not take the job and leave a preparation
		// running for ever.
		ai := map[string]string{
			"WORKER_QUEUES":                      "quiz_preparation=10",
			"ANTHROPIC_API_KEY":                  "sk-ant-dev",
			"OPENAI_API_KEY":                     "sk-openai-dev",
			"AI_PRIMARY_MODEL":                   "claude-haiku-5-5",
			"AI_FALLBACK_MODEL":                  "gpt-6.2-sol",
			"AI_PRIMARY_INPUT_USD_PER_MILLION":   "0.10",
			"AI_PRIMARY_OUTPUT_USD_PER_MILLION":  "0.50",
			"AI_FALLBACK_INPUT_USD_PER_MILLION":  "2.00",
			"AI_FALLBACK_OUTPUT_USD_PER_MILLION": "10.00",
		}
		c, err := LoadWorker(env(workerVars, ai))
		if err != nil {
			t.Fatalf("the worker of questions with every variable set: %v, want nil", err)
		}
		want := AI{
			PrimaryAPIKey: "sk-ant-dev", PrimaryModel: "claude-haiku-5-5",
			PrimaryPrices:  Prices{InputPerMillion: 0.10, OutputPerMillion: 0.50},
			FallbackAPIKey: "sk-openai-dev", FallbackModel: "gpt-6.2-sol",
			FallbackPrices: Prices{InputPerMillion: 2.00, OutputPerMillion: 10.00},
		}
		if c.AI != want {
			t.Errorf("AI configuration %+v, want %+v", c.AI, want)
		}

		// Every one of them, missing on its own, is named in the refusal.
		for v := range ai {
			if v == "WORKER_QUEUES" {
				continue
			}
			override := maps.Clone(ai)
			override[v] = ""
			if _, err := LoadWorker(env(workerVars, override)); err == nil ||
				!strings.Contains(err.Error(), v) {
				t.Errorf("%s unset on the worker of questions: error %v, want one naming it", v, err)
			}
		}
		// A price that is there and is not a positive number is as unusable as one that
		// is absent: a cost computed from it would report the pilot as free (RNF-15).
		for _, bad := range []string{"", "0", "-1", "grátis"} {
			override := maps.Clone(ai)
			override["AI_PRIMARY_INPUT_USD_PER_MILLION"] = bad
			if _, err := LoadWorker(env(workerVars, override)); err == nil ||
				!strings.Contains(err.Error(), "AI_PRIMARY_INPUT_USD_PER_MILLION") {
				t.Errorf("a price of %q: error %v, want one naming the variable", bad, err)
			}
		}
	})
}

func TestWorkerQueues(t *testing.T) {
	valid := map[string]map[string]int{
		"email=4":             {"email": 4},
		"email=4,documents=2": {"email": 4, "documents": 2},
	}
	for in, want := range valid {
		c, err := LoadWorker(env(workerVars, map[string]string{"WORKER_QUEUES": in}))
		if err != nil || !maps.Equal(c.Queues, want) {
			t.Errorf("WORKER_QUEUES=%q: %v, %v; want %v", in, c.Queues, err, want)
		}
	}
	for _, in := range []string{"", "email", "email=0", "email=x", "email=4,email=2"} {
		_, err := LoadWorker(env(workerVars, map[string]string{"WORKER_QUEUES": in}))
		if err == nil || !strings.Contains(err.Error(), "WORKER_QUEUES") {
			t.Errorf("WORKER_QUEUES=%q: error %v, want one naming the variable", in, err)
		}
	}
}
