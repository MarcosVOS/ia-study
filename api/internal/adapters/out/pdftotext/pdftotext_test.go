package pdftotext_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/pdftotext"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The Poppler tools are a runtime dependency of the worker's image (ADR-0023), so these
// tests run the real binaries, as ADR-0017 requires of every adapter.

func write(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPageCount(t *testing.T) {
	ctx := context.Background()
	var e pdftotext.Extractor

	got, err := e.PageCount(ctx, write(t, "three.pdf", testsupport.PDF("um", "dois", "três")))
	if err != nil || got != 3 {
		t.Errorf("PageCount of a 3-page PDF = %d, %v, want 3 and no error", got, err)
	}
	if got, err := e.PageCount(ctx, write(t, "many.pdf", testsupport.PDF(pages(301)...))); err != nil || got != 301 {
		t.Errorf("PageCount of a 301-page PDF = %d, %v, want 301 and no error", got, err)
	}
}

// Pages answers one text per page: the form feed pdftotext writes after the last page
// must not become a page of its own.
func TestExtractSplitsPages(t *testing.T) {
	ctx := context.Background()
	var e pdftotext.Extractor

	got, err := e.Pages(ctx, write(t, "two.pdf", testsupport.PDF("Qualidade de Software", "Teste de caixa branca")))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("%d pages, want 2: %q", len(got), got)
	}
	if !strings.Contains(got[0], "Qualidade de Software") || !strings.Contains(got[1], "Teste de caixa branca") {
		t.Errorf("pages %q, want each page's own text, in order", got)
	}

	// 15 pages of a scanned PDF are 15 entries with no text, and not 14 or 16.
	scanned, err := e.Pages(ctx, write(t, "scan.pdf", testsupport.ScannedPDF(15)))
	if err != nil {
		t.Fatal(err)
	}
	if len(scanned) != 15 {
		t.Errorf("%d pages of a 15-page scanned PDF, want 15", len(scanned))
	}
	for i, text := range scanned {
		if strings.TrimSpace(text) != "" {
			t.Errorf("page %d of a scanned PDF carries %q, want no text", i+1, text)
		}
	}
	// Accents survive the encoding (ADR-0023).
	accented, err := e.Pages(ctx, write(t, "accents.pdf", testsupport.PDF("Gestão e Qualidade — avaliação")))
	if err != nil {
		t.Fatal(err)
	}
	if len(accented) != 1 || !strings.Contains(accented[0], "Gestão e Qualidade — avaliação") {
		t.Errorf("pages %q, want the accented text as it was written", accented)
	}
}

// A PDF that opens only with a password is told apart from one that cannot be read at
// all, because the student sees a different reason for each (RF-14).
func TestPasswordAndUnreadable(t *testing.T) {
	ctx := context.Background()
	var e pdftotext.Extractor

	protected := encrypt(t, testsupport.PDF("Qualidade de Software"))
	if _, err := e.PageCount(ctx, protected); !errors.Is(err, app.ErrPDFPassword) {
		t.Errorf("PageCount of a password-protected PDF = %v, want ErrPDFPassword", err)
	}
	if _, err := e.Pages(ctx, protected); !errors.Is(err, app.ErrPDFPassword) {
		t.Errorf("Pages of a password-protected PDF = %v, want ErrPDFPassword", err)
	}

	whole := testsupport.PDF("Qualidade de Software", "Teste de caixa branca")
	truncated := write(t, "cut.pdf", whole[:len(whole)/2])
	if _, err := e.PageCount(ctx, truncated); !errors.Is(err, app.ErrPDFUnreadable) {
		t.Errorf("PageCount of a truncated PDF = %v, want ErrPDFUnreadable", err)
	}
	if _, err := e.Pages(ctx, truncated); !errors.Is(err, app.ErrPDFUnreadable) {
		t.Errorf("Pages of a truncated PDF = %v, want ErrPDFUnreadable", err)
	}
	if _, err := e.Pages(ctx, write(t, "not.pdf", []byte("isto não é um PDF"))); !errors.Is(err, app.ErrPDFUnreadable) {
		t.Errorf("Pages of a file that is not a PDF = %v, want ErrPDFUnreadable", err)
	}
}

// A run that hangs is killed by the timeout, and its failure is not the PDF's: a
// deadline exceeded earns a new attempt instead of refusing the file (ADR-0008, rule 5).
func TestExtractTimeout(t *testing.T) {
	// The value of ADR-0023: 30 s, which a run reaches only when it is stuck.
	if pdftotext.DefaultTimeout != 30*time.Second {
		t.Errorf("DefaultTimeout is %v, want 30s (ADR-0023)", pdftotext.DefaultTimeout)
	}

	e := pdftotext.Extractor{Timeout: time.Millisecond}
	// A PDF large enough that the extraction cannot finish within a millisecond.
	path := write(t, "big.pdf", testsupport.PDF(pages(300)...))
	_, err := e.Pages(context.Background(), path)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Pages with a 1 ms timeout = %v, want a deadline exceeded", err)
	}
	if errors.Is(err, app.ErrPDFUnreadable) || errors.Is(err, app.ErrPDFPassword) {
		t.Errorf("a timeout was reported as the PDF's fault: %v", err)
	}
}

func TestMissingBinary(t *testing.T) {
	// An empty PATH is the image without poppler-utils: the failure is the worker's to
	// retry, never a refusal of the PDF.
	t.Setenv("PATH", "")
	_, err := pdftotext.Extractor{}.PageCount(context.Background(), write(t, "x.pdf", testsupport.PDF("x")))
	if err == nil {
		t.Fatal("PageCount without pdfinfo in PATH succeeded, want an error")
	}
	if errors.Is(err, app.ErrPDFUnreadable) || errors.Is(err, app.ErrPDFPassword) {
		t.Errorf("a missing binary was reported as the PDF's fault: %v", err)
	}
}

// encrypt writes data as a PDF that needs a password to open, with qpdf. The tool is not
// a dependency of the project, so the test skips where it is missing instead of claiming
// a refusal nobody checked.
func encrypt(t *testing.T, data []byte) string {
	t.Helper()
	if _, err := exec.LookPath("qpdf"); err != nil {
		t.Skip("qpdf is not installed: the password-protected PDF cannot be built here")
	}
	in := write(t, "plain.pdf", data)
	out := filepath.Join(filepath.Dir(in), "protected.pdf")
	cmd := exec.Command("qpdf", "--encrypt", "senha", "senha", "256", "--", in, out)
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("qpdf: %v\n%s", err, msg)
	}
	return out
}

// pages is n pages each holding a line of text, for the counts and the timeout.
func pages(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "Qualidade de software, criterios de aceite e metricas da aula"
	}
	return out
}
