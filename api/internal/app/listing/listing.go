// Package listing holds what every paginated list of the API shares: the opaque cursor
// of ADR-0014 and the page size. One codec means one cursor shape across the lists of
// T-05, T-06 and T-11.
package listing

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

// Page sizes of every list (ADR-0014): a limit outside the range is clamped, because the
// contract has no field-error code for a range.
const (
	DefaultLimit = 50
	MaxLimit     = 100
)

// Clamp holds the limit inside 1..MaxLimit. An absent limit is DefaultLimit, resolved by
// the caller, because only it can tell an absent parameter from a limit of zero.
func Clamp(limit int) int {
	switch {
	case limit < 1:
		return 1
	case limit > MaxLimit:
		return MaxLimit
	}
	return limit
}

// cursor is the opaque position of the next page: the ordering key of the last item of
// the page, its id as the tie-breaker (ADR-0012), and the search it belongs to. It
// carries nothing the student cannot already see, and every query is scoped to their own
// user_id, so it is encoded and not signed (door 2).
type cursor struct {
	K string `json:"k"`
	I string `json:"i"`
	Q string `json:"q"`
}

// Position is the keyset position a cursor carries: the ordering key of the last item
// of the page and its id as the tie-breaker.
type Position struct {
	Key string
	ID  uuid.UUID
}

// searchKey is the canonical form of a search: the terms separated by one space. A term
// list and the whitespace around it answer the same, so a cursor survives a retyped
// space and no search is the empty string.
func SearchKey(terms []string) string { return strings.Join(terms, " ") }

// Encode builds the cursor of the next page after the item with this key and id.
func Encode(key string, id uuid.UUID, terms []string) string {
	b, err := json.Marshal(cursor{K: key, I: id.String(), Q: SearchKey(terms)})
	if err != nil {
		// cursor has three strings; marshalling it cannot fail.
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// Decode reads the cursor of this search, or ErrInvalidCursor.
func Decode(s string, terms []string) (Position, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return Position{}, ErrInvalidCursor
	}
	var c cursor
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil || c.K == "" || c.I == "" {
		return Position{}, ErrInvalidCursor
	}
	id, err := uuid.Parse(c.I)
	if err != nil {
		return Position{}, ErrInvalidCursor
	}
	if c.Q != SearchKey(terms) {
		return Position{}, ErrInvalidCursor
	}
	return Position{Key: c.K, ID: id}, nil
}
