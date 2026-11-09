package subject_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
)

func TestValidateName(t *testing.T) {
	// The name as the student typed it, the name as it is stored, and the rule it breaks.
	cases := []struct {
		typed string
		want  string
		err   error
	}{
		{"", "", subject.ErrRequired},
		{"   ", "", subject.ErrRequired},
		{"\t\n", "", subject.ErrRequired},
		{"a", "a", nil},
		{"  Gestão e Qualidade de Software  ", "Gestão e Qualidade de Software", nil},
		{"Banco  de   Dados", "Banco  de   Dados", nil},
		{strings.Repeat("a", 100), strings.Repeat("a", 100), nil},
		{strings.Repeat("ç", 100), strings.Repeat("ç", 100), nil},
		{strings.Repeat("a", 101), strings.Repeat("a", 101), subject.ErrTooLong},
		{"  " + strings.Repeat("a", 100) + "  ", strings.Repeat("a", 100), nil},
	}
	for _, c := range cases {
		got := subject.NormalizeName(c.typed)
		if got != c.want {
			t.Errorf("NormalizeName(%q) = %q, want %q", c.typed, got, c.want)
		}
		if err := subject.ValidateName(got); !errors.Is(err, c.err) {
			t.Errorf("ValidateName(%q) = %v, want %v", got, err, c.err)
		}
	}
}
