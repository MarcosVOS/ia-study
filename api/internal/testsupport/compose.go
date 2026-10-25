// Package testsupport helps integration tests start the same services as the DEV stack.
package testsupport

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
)

// ComposeImage returns the image of service in the repository's compose.yaml, so
// integration tests run the same versions as the DEV stack (ADR-0020).
func ComposeImage(t *testing.T, service string) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(file), "..", "..", "..", "compose.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read compose.yaml: %v", err)
	}
	re := regexp.MustCompile(`(?m)^  ` + regexp.QuoteMeta(service) + `:\n    image: (\S+)`)
	m := re.FindSubmatch(data)
	if m == nil {
		t.Fatalf("service %q has no image in compose.yaml", service)
	}
	return string(m[1])
}
