package subject

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"uuid"
)

// TestCursor is C23: the cursor codec is a pure rule, so it is proven here, at its own
// layer, with one case per rejection reason. It is an internal test because the codec is
// not part of the service's interface: what leaves is an opaque string (door 2).

func TestCursor(t *testing.T) {
	id := uuid.NewV7()

	t.Run("round_trip", func(t *testing.T) {
		for _, terms := range [][]string{nil, {}, {"gestao"}, {"gestao", "qualidade"}} {
			got, err := decodeCursor(encodeCursor("banco de dados", id, terms), terms)
			if err != nil {
				t.Fatalf("terms %v: %v", terms, err)
			}
			if got.nameKey != "banco de dados" || got.id != id {
				t.Errorf("terms %v: decoded %+v, want %q and %v", terms, got, "banco de dados", id)
			}
		}
	})

	t.Run("is_opaque", func(t *testing.T) {
		// base64url without padding, so it needs no escaping in a query string.
		s := encodeCursor("banco de dados", id, []string{"gestao"})
		if strings.ContainsAny(s, "=+/") {
			t.Errorf("cursor %q is not base64url without padding", s)
		}
	})

	b64 := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }

	for name, c := range map[string]string{
		"not base64url":          "not-base64url!",
		"not the cursor object":  b64(`{"x":1}`),
		"an id that is no uuid":  b64(`{"k":"banco","i":"abc","q":""}`),
		"the empty string":       "",
		"base64url of no object": b64(`[]`),
		"no ordering key":        b64(`{"k":"","i":"` + id.String() + `","q":""}`),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeCursor(c, nil); !errors.Is(err, ErrInvalidCursor) {
				t.Errorf("decodeCursor(%q) = %v, want ErrInvalidCursor", c, err)
			}
		})
	}

	// A cursor belongs to the search it was issued for, in both directions: it carries a
	// position in an ordering the search defines, so replaying it elsewhere would skip
	// or repeat items (door 2).
	t.Run("bound_to_the_search", func(t *testing.T) {
		withQ := encodeCursor("banco", id, []string{"gestao"})
		withoutQ := encodeCursor("banco", id, nil)

		if _, err := decodeCursor(withQ, nil); !errors.Is(err, ErrInvalidCursor) {
			t.Errorf("a cursor of a search replayed with no search = %v, want ErrInvalidCursor", err)
		}
		if _, err := decodeCursor(withQ, []string{"redes"}); !errors.Is(err, ErrInvalidCursor) {
			t.Errorf("a cursor of a search replayed with another = %v, want ErrInvalidCursor", err)
		}
		if _, err := decodeCursor(withoutQ, []string{"gestao"}); !errors.Is(err, ErrInvalidCursor) {
			t.Errorf("a cursor of no search replayed with one = %v, want ErrInvalidCursor", err)
		}
		// The same terms retyped with different spacing are the same search.
		if _, err := decodeCursor(withQ, strings.Fields("  gestao  ")); err != nil {
			t.Errorf("the same search with other spacing = %v, want nil", err)
		}
	})
}
