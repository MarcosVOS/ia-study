package argon2

import (
	"regexp"
	"testing"
)

var phc = regexp.MustCompile(`^\$argon2id\$v=19\$m=19456,t=2,p=1\$[A-Za-z0-9+/]{22}\$[A-Za-z0-9+/]{43}$`)

func TestPasswordHash(t *testing.T) {
	var p Passwords
	h1, err := p.Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !phc.MatchString(h1) {
		t.Fatalf("hash %q does not match %s", h1, phc)
	}
	if ok, err := p.Verify(h1, "correct horse"); err != nil || !ok {
		t.Errorf("Verify(original) = %v, %v; want true, nil", ok, err)
	}
	if ok, err := p.Verify(h1, "correct horsf"); err != nil || ok {
		t.Errorf("Verify(another) = %v, %v; want false, nil", ok, err)
	}
	h2, err := p.Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if h1 == h2 {
		t.Errorf("two hashes of the same password are equal: %q", h1)
	}
}

func TestVerifyRejectsMalformedHash(t *testing.T) {
	var p Passwords
	for _, h := range []string{"", "plain", "$argon2i$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$a2V5", "$argon2id$v=18$m=19456,t=2,p=1$c2FsdA$a2V5"} {
		if ok, err := p.Verify(h, "x"); err == nil || ok {
			t.Errorf("Verify(%q) = %v, %v; want false and an error", h, ok, err)
		}
	}
}
