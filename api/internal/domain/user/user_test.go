package user

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail(" Ana@X.COM "); got != "ana@x.com" {
		t.Fatalf("NormalizeEmail(%q) = %q, want %q", " Ana@X.COM ", got, "ana@x.com")
	}
}

func TestValidateEmail(t *testing.T) {
	// 254 characters: a 250-character local part and "@x.co" would be 255, so 249 + 5.
	at254 := strings.Repeat("a", 249) + "@x.co"
	at255 := strings.Repeat("a", 250) + "@x.co"
	if len(at254) != 254 || len(at255) != 255 {
		t.Fatalf("fixture lengths %d and %d", len(at254), len(at255))
	}
	cases := []struct {
		email string
		want  error
	}{
		{"", ErrRequired},
		{"a@b", ErrInvalidFormat},
		{"@x.com", ErrInvalidFormat},
		{"a@@x.com", ErrInvalidFormat},
		{"a b@x.com", ErrInvalidFormat},
		{"ab.x.com", ErrInvalidFormat},
		{at255, ErrTooLong},
		{at254, nil},
		{"a@x.co", nil},
	}
	for _, c := range cases {
		if got := ValidateEmail(c.email); !errors.Is(got, c.want) || (c.want == nil && got != nil) {
			t.Errorf("ValidateEmail(%.20q… len %d) = %v, want %v", c.email, len(c.email), got, c.want)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	cases := []struct {
		name     string
		password string
		want     error
	}{
		{"empty", "", ErrRequired},
		{"7 code points", strings.Repeat("a", 7), ErrTooShort},
		{"8 code points", strings.Repeat("a", 8), nil},
		{"128 code points", strings.Repeat("a", 128), nil},
		{"129 code points", strings.Repeat("a", 129), ErrTooLong},
		{"8 two-byte code points", "éééééééé", nil},
	}
	for _, c := range cases {
		if got := ValidatePassword(c.password); !errors.Is(got, c.want) || (c.want == nil && got != nil) {
			t.Errorf("%s: ValidatePassword = %v, want %v", c.name, got, c.want)
		}
	}
}
