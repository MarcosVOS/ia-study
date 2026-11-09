package subject

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"uuid"
)

// ErrInvalidCursor means the cursor is not one this list issued, or was issued for
// another search; the contract answers 400 invalid_cursor (ADR-0014).
var ErrInvalidCursor = errors.New("invalid cursor")

// cursor is the opaque position of the next page: the ordering key of the last item of
// the page, its id as the tie-breaker (ADR-0012), and the search it belongs to. It
// carries nothing the student cannot already see, and every query is scoped to their own
// user_id, so it is encoded and not signed (door 2).
type cursor struct {
	K string `json:"k"`
	I string `json:"i"`
	Q string `json:"q"`
}

type position struct {
	nameKey string
	id      uuid.UUID
}

// searchKey is the canonical form of a search: the terms separated by one space. A term
// list and the whitespace around it answer the same, so a cursor survives a retyped
// space and no search is the empty string.
func searchKey(terms []string) string { return strings.Join(terms, " ") }

func encodeCursor(nameKey string, id uuid.UUID, terms []string) string {
	b, err := json.Marshal(cursor{K: nameKey, I: id.String(), Q: searchKey(terms)})
	if err != nil {
		// cursor has three strings; marshalling it cannot fail.
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// decodeCursor reads the cursor of this search, or ErrInvalidCursor.
func decodeCursor(s string, terms []string) (position, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return position{}, ErrInvalidCursor
	}
	var c cursor
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil || c.K == "" || c.I == "" {
		return position{}, ErrInvalidCursor
	}
	id, err := uuid.Parse(c.I)
	if err != nil {
		return position{}, ErrInvalidCursor
	}
	if c.Q != searchKey(terms) {
		return position{}, ErrInvalidCursor
	}
	return position{nameKey: c.K, id: id}, nil
}
