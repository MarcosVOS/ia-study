// Package pdftotext reads the text of a PDF's pages with the Poppler tools, each run as
// a separate process (ADR-0023): pdfinfo for the page count, pdftotext for the text. A
// process that hangs is killed by the timeout without taking the worker with it.
package pdftotext

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/MarcosVOS/ia-study/api/internal/app"
)

// DefaultTimeout bounds one run. ADR-0023 measured 0,45 s for 300 pages, the largest a
// PDF may have (RNF-07), so a run that reaches this is stuck rather than slow.
const DefaultTimeout = 30 * time.Second

// passwordError is the only message compared, because it is the one that did not change
// between the Poppler versions tested in ADR-0023.
const passwordError = "Incorrect password"

// Extractor implements app.TextExtractor.
type Extractor struct {
	// Timeout of one run; zero means DefaultTimeout.
	Timeout time.Duration
}

var _ app.TextExtractor = Extractor{}

// PageCount reads the page count from pdfinfo, which parses the PDF's structure and
// extracts no text.
func (e Extractor) PageCount(ctx context.Context, path string) (int, error) {
	out, err := e.run(ctx, "pdfinfo", path)
	if err != nil {
		return 0, err
	}
	for line := range strings.Lines(string(out)) {
		rest, ok := strings.CutPrefix(line, "Pages:")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(rest))
		if err != nil {
			return 0, fmt.Errorf("pdfinfo: page count %q: %w", strings.TrimSpace(rest), err)
		}
		return n, nil
	}
	// A PDF whose structure holds no page count is one pdftotext cannot read either.
	return 0, fmt.Errorf("pdfinfo: no page count in the output: %w", app.ErrPDFUnreadable)
}

// Pages returns the text of each page, in order. pdftotext writes a form feed after
// every page, including the last, so the piece after the final one is dropped.
func (e Extractor) Pages(ctx context.Context, path string) ([]string, error) {
	out, err := e.run(ctx, "pdftotext", "-enc", "UTF-8", "-eol", "unix", path, "-")
	if err != nil {
		return nil, err
	}
	pages := strings.Split(string(out), "\f")
	if len(pages) > 0 {
		pages = pages[:len(pages)-1]
	}
	return pages, nil
}

// run executes one Poppler tool and classifies its failure: the password message is the
// PDF refusing to open, any other non-zero exit is the PDF being unreadable, and a
// timeout or a missing binary is the extraction failing and not the PDF (RF-14).
func (e Extractor) run(ctx context.Context, name string, args ...string) ([]byte, error) {
	timeout := e.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.Bytes(), nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, fmt.Errorf("%s: killed after %s: %w", name, timeout, ctxErr)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		// Not an exit status: the binary is missing from the image, or could not start.
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if strings.Contains(stderr.String(), passwordError) {
		return nil, fmt.Errorf("%s: %w", name, app.ErrPDFPassword)
	}
	return nil, fmt.Errorf("%s: %s: %w", name, strings.TrimSpace(stderr.String()), app.ErrPDFUnreadable)
}
