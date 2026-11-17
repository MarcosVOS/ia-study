package document_test

import (
	"strings"
	"testing"

	"github.com/MarcosVOS/ia-study/api/internal/domain/document"
)

func TestNormalizeName(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"  aula-01.pdf  ", "aula-01.pdf"},
		{"\taula 01.pdf\n", "aula 01.pdf"},
		{"aula  01.pdf", "aula  01.pdf"},
	} {
		if got := document.NormalizeName(c.in); got != c.want {
			t.Errorf("NormalizeName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestValidateName(t *testing.T) {
	for _, c := range []struct {
		name string
		in   string
		ok   bool
	}{
		{"empty", "", false},
		{"one character", "a", true},
		{"255 characters", strings.Repeat("a", 255), true},
		{"256 characters", strings.Repeat("a", 256), false},
		// Counted in code points: 255 accented characters are 255, not 510 bytes.
		{"255 accented characters", strings.Repeat("ç", 255), true},
		{"256 accented characters", strings.Repeat("ç", 256), false},
	} {
		err := document.ValidateName(c.in)
		if c.ok && err != nil {
			t.Errorf("%s: %v, want accepted", c.name, err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: accepted, want refused", c.name)
		}
	}
}

func TestIsPDF(t *testing.T) {
	for _, c := range []struct {
		name string
		head []byte
		want bool
	}{
		{"a PDF", []byte("%PDF-1.7\n1 0 obj"), true},
		{"a header 900 bytes in", append(make([]byte, 900), []byte("%PDF-1.4")...), true},
		{"a header past the window", append(make([]byte, 1100), []byte("%PDF-1.4")...), false},
		{"plain text", []byte("Isto não é um PDF, é um texto qualquer."), false},
		{"empty", nil, false},
		{"a PNG", []byte("\x89PNG\r\n\x1a\n"), false},
	} {
		if got := document.IsPDF(c.head); got != c.want {
			t.Errorf("%s: IsPDF = %v, want %v", c.name, got, c.want)
		}
	}
}

// The rule of ADR-0023: a page is significant at 50 characters that are not whitespace,
// and a document is scanned when fewer than half of its pages are.
func TestScannedRule(t *testing.T) {
	page := func(chars int) document.Page {
		return document.Page{Text: strings.Repeat("a ", chars)}
	}
	pages := func(significant, blank int) []document.Page {
		var out []document.Page
		for range significant {
			out = append(out, page(80))
		}
		for range blank {
			out = append(out, page(20))
		}
		return out
	}

	t.Run("significance threshold", func(t *testing.T) {
		for _, c := range []struct {
			chars int
			want  bool
		}{{0, false}, {49, false}, {50, true}, {51, true}} {
			if got := document.IsSignificant(strings.Repeat("a ", c.chars)); got != c.want {
				t.Errorf("%d characters: IsSignificant = %v, want %v", c.chars, got, c.want)
			}
		}
		// Whitespace does not count, however much of it there is.
		if document.IsSignificant(strings.Repeat(" \n\t", 400)) {
			t.Error("1200 whitespace characters are significant, want not")
		}
	})

	t.Run("mixed_is_accepted", func(t *testing.T) {
		// The deck with 5 image-only pages in 15 of the ADR-0023 sample: 10 of 15.
		if document.IsScanned(pages(10, 5)) {
			t.Error("10 of 15 significant pages is scanned, want accepted")
		}
		// The worst real deck of the sample: 37 of 54.
		if document.IsScanned(pages(37, 17)) {
			t.Error("37 of 54 significant pages is scanned, want accepted")
		}
	})

	t.Run("boundary at half", func(t *testing.T) {
		if document.IsScanned(pages(1, 1)) {
			t.Error("exactly half the pages significant is scanned, want accepted")
		}
		if !document.IsScanned(pages(1, 2)) {
			t.Error("1 of 3 significant pages is accepted, want scanned")
		}
	})

	t.Run("scanned", func(t *testing.T) {
		if !document.IsScanned(pages(0, 15)) {
			t.Error("15 pages without text are accepted, want scanned")
		}
		if !document.IsScanned([]document.Page{{Number: 1, Text: "Testes de Software"}}) {
			t.Error("a single page holding only a title is accepted, want scanned")
		}
	})
}
