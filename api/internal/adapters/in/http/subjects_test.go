package http

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

func subjectBody(name string) string {
	b, _ := json.Marshal(map[string]string{"name": name})
	return string(b)
}

// checkNameError requires a 422 whose errors are exactly one entry on name.
func checkNameError(t *testing.T, label string, r response, code FieldErrorCode) {
	t.Helper()
	checkProblem(t, label, r, 422, ValidationFailed)
	want := []FieldError{{Field: "name", Code: code}}
	if r.problem.Errors == nil || !slices.Equal(*r.problem.Errors, want) {
		t.Errorf("%s: errors %v, want %v", label, r.problem.Errors, want)
	}
}

// checkSubjectBody requires exactly the keys the contract declares on a Subject: id (a
// UUIDv7), name, the count item 0011 added, and the three session fields of item 0017.
func checkSubjectBody(t *testing.T, label string, r response, name string) string {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatalf("%s: body %q: %v", label, r.body, err)
	}
	keys := make([]string, 0, len(body))
	for k := range body {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	want := []string{"document_count", "id", "name", "quiz_count", "quiz_in_progress", "quiz_preparation"}
	if !slices.Equal(keys, want) {
		t.Fatalf("%s: body %v, want exactly %v", label, body, want)
	}
	if body["name"] != name {
		t.Errorf("%s: name %q, want %q", label, body["name"], name)
	}
	id, err := uuid.Parse(body["id"].(string))
	if err != nil || id[6]>>4 != 7 {
		t.Fatalf("%s: id %v is not a UUIDv7 (%v)", label, body["id"], err)
	}
	return id.String()
}

// createSubject creates one subject through the route and returns its id.
func (h accountHarness) createSubject(t *testing.T, token, name string) string {
	t.Helper()
	r := h.send(t, "POST", "/api/subjects", subjectBody(name), token, nil)
	if r.code != 201 {
		t.Fatalf("create %q: status %d body %s", name, r.code, r.body)
	}
	return checkSubjectBody(t, "create "+name, r, name)
}

// seedSubjects writes n subjects of the student straight to the database, for the list
// fixtures: the names are Materia 001.. so the alphabetical order is the numeric one.
func (h accountHarness) seedSubjects(t *testing.T, userID string, n int) {
	t.Helper()
	for i := 1; i <= n; i++ {
		h.exec(t, `INSERT INTO subjects (id, user_id, name) VALUES ($1::uuid, $2::uuid, $3)`,
			uuid.NewV7().String(), userID, fmt.Sprintf("Materia %03d", i))
	}
}

// subjectList is one answer of GET /api/subjects.
type subjectList struct {
	Items []struct {
		Id                string `json:"id"`
		Name              string `json:"name"`
		HasQuizInProgress bool   `json:"has_quiz_in_progress"`
	} `json:"items"`
	NextCursor *string `json:"next_cursor"`
}

func (h accountHarness) list(t *testing.T, token, query string) subjectList {
	t.Helper()
	r := h.send(t, "GET", "/api/subjects"+query, "", token, nil)
	if r.code != 200 {
		t.Fatalf("list %q: status %d body %s", query, r.code, r.body)
	}
	var out subjectList
	if err := json.Unmarshal(r.body, &out); err != nil {
		t.Fatalf("list %q: body %q: %v", query, r.body, err)
	}
	// Exactly items and next_cursor, and exactly the keys a SubjectSummary declares
	// inside an item: a field a later item adds to the answer by accident is a contract
	// change, not a detail.
	var raw struct {
		Items []map[string]json.RawMessage `json:"items"`
		Rest  map[string]json.RawMessage   `json:"-"`
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(r.body, &top); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(top))
	for k := range top {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"items", "next_cursor"}) {
		t.Fatalf("list %q: body keys %v, want exactly items and next_cursor", query, keys)
	}
	if err := json.Unmarshal(r.body, &raw); err != nil {
		t.Fatal(err)
	}
	for i, item := range raw.Items {
		itemKeys := make([]string, 0, len(item))
		for k := range item {
			itemKeys = append(itemKeys, k)
		}
		slices.Sort(itemKeys)
		if !slices.Equal(itemKeys, []string{"has_quiz_in_progress", "id", "name", "ready_document_count"}) {
			t.Fatalf("list %q: item %d keys %v, want exactly has_quiz_in_progress, id, name and ready_document_count",
				query, i, itemKeys)
		}
	}
	return out
}

func (l subjectList) names() []string {
	out := make([]string, len(l.Items))
	for i, it := range l.Items {
		out[i] = it.Name
	}
	return out
}

const subjectPassword = "12345678"

// TestCreateSubject covers POST /api/subjects at the boundary (US-06).
func TestCreateSubject(t *testing.T) {
	t.Run("created", func(t *testing.T) {
		h := newAccountHarness(t, false)
		id, token := h.signUp(t, "ana@x.com", subjectPassword)
		r := h.send(t, "POST", "/api/subjects", subjectBody("  Gestão e Qualidade de Software  "), token, nil)
		if r.code != 201 {
			t.Fatalf("status %d body %s", r.code, r.body)
		}
		// The name is stored trimmed, and name_key is the database's.
		created := checkSubjectBody(t, "created", r, "Gestão e Qualidade de Software")
		var name, nameKey string
		if err := h.pool.QueryRow(t.Context(),
			`SELECT name, name_key FROM subjects WHERE id = $1::uuid AND user_id = $2::uuid`,
			created, id).Scan(&name, &nameKey); err != nil {
			t.Fatal(err)
		}
		if name != "Gestão e Qualidade de Software" {
			t.Errorf("stored name %q", name)
		}
		if nameKey != "gestao e qualidade de software" {
			t.Errorf("stored name_key %q, want %q", nameKey, "gestao e qualidade de software")
		}
	})

	t.Run("name_required", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		for _, body := range []string{"{}", `{"name":""}`, `{"name":"   "}`, `{"name":"\t\n"}`} {
			checkNameError(t, body, h.send(t, "POST", "/api/subjects", body, token, nil), Required)
		}
		if n := h.count(t, `SELECT count(*) FROM subjects`); n != 0 {
			t.Errorf("subjects rows: %d, want 0", n)
		}
	})

	t.Run("name_too_long", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		long := strings.Repeat("a", 101)
		checkNameError(t, "101 characters", h.send(t, "POST", "/api/subjects", subjectBody(long), token, nil), TooLong)
		if n := h.count(t, `SELECT count(*) FROM subjects`); n != 0 {
			t.Errorf("subjects rows: %d, want 0", n)
		}
		// 100 accented characters are 100 characters, not 200 bytes.
		accented := strings.Repeat("ç", 100)
		if r := h.send(t, "POST", "/api/subjects", subjectBody(accented), token, nil); r.code != 201 {
			t.Fatalf("100 accented characters: status %d body %s", r.code, r.body)
		}
	})

	t.Run("name_taken", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		h.createSubject(t, token, "Gestão e Qualidade de Software")
		// The same name without accents, in another case, and decomposed (NFD).
		for _, name := range []string{
			"Gestão e Qualidade de Software",
			"gestao e qualidade de software",
			"GESTÃO E QUALIDADE DE SOFTWARE",
			"Gesta\u0303o e Qualidade de Software",
		} {
			r := h.send(t, "POST", "/api/subjects", subjectBody(name), token, nil)
			checkProblem(t, name, r, 409, SubjectNameTaken)
		}
		if n := h.count(t, `SELECT count(*) FROM subjects`); n != 1 {
			t.Errorf("subjects rows: %d, want 1", n)
		}
	})

	t.Run("per_student", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, ana := h.signUp(t, "ana@x.com", subjectPassword)
		_, bob := h.signUp(t, "bob@x.com", subjectPassword)
		h.createSubject(t, ana, "Gestão e Qualidade de Software")
		h.createSubject(t, bob, "Gestão e Qualidade de Software")
		for label, token := range map[string]string{"ana": ana, "bob": bob} {
			if got := h.list(t, token, "").names(); !slices.Equal(got, []string{"Gestão e Qualidade de Software"}) {
				t.Errorf("%s sees %v, want only their own subject", label, got)
			}
		}
	})

	t.Run("unauthenticated", func(t *testing.T) {
		h := newAccountHarness(t, false)
		h.signUp(t, "ana@x.com", subjectPassword)
		for label, token := range map[string]string{"no cookie": "", "unknown cookie": "not-a-session"} {
			r := h.send(t, "POST", "/api/subjects", subjectBody("Redes"), token, nil)
			checkProblem(t, label, r, 401, Unauthenticated)
		}
		if n := h.count(t, `SELECT count(*) FROM subjects`); n != 0 {
			t.Errorf("subjects rows: %d, want 0", n)
		}
	})

	t.Run("malformed", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		for _, body := range []string{"{not json", `{"name":42}`} {
			checkProblem(t, body, h.send(t, "POST", "/api/subjects", body, token, nil), 400, MalformedRequest)
		}
		if n := h.count(t, `SELECT count(*) FROM subjects`); n != 0 {
			t.Errorf("subjects rows: %d, want 0", n)
		}
	})
}

// TestListSubjects covers GET /api/subjects at the boundary (US-07, RF-18, RF-19).
func TestListSubjects(t *testing.T) {
	t.Run("ordered", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		// Created out of order, and two that differ only by accents.
		for _, name := range []string{"Redes de Computadores", "Álgebra", "Banco de Dados", "Algebra Linear"} {
			h.createSubject(t, token, name)
		}
		got := h.list(t, token, "").names()
		want := []string{"Álgebra", "Algebra Linear", "Banco de Dados", "Redes de Computadores"}
		if !slices.Equal(got, want) {
			t.Errorf("order:\n got %v\nwant %v", got, want)
		}
		if l := h.list(t, token, ""); l.NextCursor != nil {
			t.Errorf("next_cursor %v on the last page, want null", *l.NextCursor)
		}
	})

	t.Run("empty", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		r := h.send(t, "GET", "/api/subjects", "", token, nil)
		if r.code != 200 {
			t.Fatalf("status %d body %s", r.code, r.body)
		}
		// An empty array, never null, so the screen can read items.length.
		if got := string(r.body); !strings.Contains(got, `"items":[]`) {
			t.Errorf("body %s, want items []", got)
		}
		if l := h.list(t, token, ""); l.NextCursor != nil {
			t.Errorf("next_cursor %v, want null", *l.NextCursor)
		}
	})

	t.Run("limit", func(t *testing.T) {
		h := newAccountHarness(t, false)
		id, token := h.signUp(t, "ana@x.com", subjectPassword)
		h.seedSubjects(t, id, 3)
		two := h.list(t, token, "?limit=2")
		if len(two.Items) != 2 || two.NextCursor == nil {
			t.Errorf("limit=2: %d items, next_cursor %v, want 2 items and a cursor", len(two.Items), two.NextCursor)
		}
		three := h.list(t, token, "?limit=3")
		if len(three.Items) != 3 || three.NextCursor != nil {
			t.Errorf("limit=3: %d items, next_cursor %v, want 3 items and no cursor", len(three.Items), three.NextCursor)
		}
	})

	t.Run("limit_bounds", func(t *testing.T) {
		h := newAccountHarness(t, false)
		id, token := h.signUp(t, "ana@x.com", subjectPassword)
		h.seedSubjects(t, id, 101)
		if got := len(h.list(t, token, "").Items); got != 50 {
			t.Errorf("no limit: %d items, want the default 50", got)
		}
		for _, q := range []string{"?limit=0", "?limit=-1"} {
			if got := len(h.list(t, token, q).Items); got != 1 {
				t.Errorf("%s: %d items, want 1, the nearest bound", q, got)
			}
		}
		if got := len(h.list(t, token, "?limit=101").Items); got != 100 {
			t.Errorf("limit=101: %d items, want 100, the nearest bound", got)
		}
	})

	t.Run("pages", func(t *testing.T) {
		h := newAccountHarness(t, false)
		id, token := h.signUp(t, "ana@x.com", subjectPassword)
		h.seedSubjects(t, id, 51)
		// Two names sharing a prefix, and two differing only after the 50th character.
		long := strings.Repeat("z", 50)
		for _, name := range []string{"Materia 001 extra", long + "a", long + "b"} {
			h.createSubject(t, token, name)
		}

		seen := []string{}
		query, pages := "?limit=10", 0
		for {
			page := h.list(t, token, query)
			seen = append(seen, page.names()...)
			pages++
			if page.NextCursor == nil {
				break
			}
			if pages > 20 {
				t.Fatal("the walk did not end")
			}
			query = "?limit=10&cursor=" + *page.NextCursor
		}
		if pages != 6 {
			t.Errorf("%d pages over 54 subjects with limit=10, want 6", pages)
		}
		if len(seen) != 54 {
			t.Errorf("%d items over the walk, want 54", len(seen))
		}
		sorted := slices.Clone(seen)
		slices.Sort(sorted)
		if slices.Compact(slices.Clone(sorted)) == nil || len(slices.Compact(sorted)) != 54 {
			t.Errorf("the walk repeated an item: %v", seen)
		}
		whole := h.list(t, token, "?limit=100")
		if !slices.Equal(seen, whole.names()) {
			t.Errorf("the pages and the single page disagree:\n got %v\nwant %v", seen, whole.names())
		}
	})

	// The count of T-05: only the PDFs a session can use, which is the ready ones.
	t.Run("ready_document_count", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")

		if n := readyCount(t, h, token, id); n != 0 {
			t.Errorf("ready_document_count with no PDF = %d, want 0", n)
		}
		for _, name := range []string{"a.pdf", "b.pdf", "c.pdf"} {
			if r := h.upload(t, token, id, name, pdf(1)); r.code != 201 {
				t.Fatalf("upload %s: status %d body %s", name, r.code, r.body)
			}
		}
		h.exec(t, `UPDATE documents SET status = 'ready', page_count = 1 WHERE name IN ('a.pdf', 'b.pdf')`)
		h.exec(t, `UPDATE documents SET status = 'rejected', rejection_reason = 'corrupted' WHERE name = 'c.pdf'`)

		if n := readyCount(t, h, token, id); n != 2 {
			t.Errorf("ready_document_count = %d, want 2: only the ready ones", n)
		}
	})

	// The flag T-05 reads so "Nova sessão" opens M-04 instead of T-07 (RF-25). True for
	// both states that occupy the subject, and false for the two notices, which occupy
	// nothing.
	t.Run("has_quiz_in_progress", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		withSession := h.createSubject(t, token, "A com sessão")
		withPreparation := h.createSubject(t, token, "B com preparação")
		withFailed := h.createSubject(t, token, "C com falha")
		withExhausted := h.createSubject(t, token, "D esgotada")
		withNeither := h.createSubject(t, token, "E sem nada")
		h.insertQuizInProgress(t, withSession)
		h.insertQuizPreparation(t, withPreparation, "running", 10)
		h.insertQuizPreparation(t, withFailed, "failed", 10)
		h.insertQuizPreparation(t, withExhausted, "exhausted", 10)

		flags := map[string]bool{}
		for _, item := range h.list(t, token, "").Items {
			flags[item.Id] = item.HasQuizInProgress
		}
		for _, c := range []struct {
			name string
			id   string
			want bool
		}{
			{"a session in progress", withSession, true},
			{"a preparation running", withPreparation, true},
			{"a failed notice", withFailed, false},
			{"an exhausted notice", withExhausted, false},
			{"neither", withNeither, false},
		} {
			if got, ok := flags[c.id]; !ok {
				t.Errorf("%s: the subject is not in the list", c.name)
			} else if got != c.want {
				t.Errorf("%s: has_quiz_in_progress = %v, want %v", c.name, got, c.want)
			}
		}
	})

	t.Run("invalid_cursor", func(t *testing.T) {
		h := newAccountHarness(t, false)
		id, token := h.signUp(t, "ana@x.com", subjectPassword)
		h.seedSubjects(t, id, 3)
		bad := map[string]string{
			"not base64url":       "not-base64url!",
			"not the object":      base64.RawURLEncoding.EncodeToString([]byte(`{"x":1}`)),
			"id is not a uuid":    base64.RawURLEncoding.EncodeToString([]byte(`{"k":"materia 001","i":"abc","q":""}`)),
			"name_key is missing": base64.RawURLEncoding.EncodeToString([]byte(`{"k":"","i":"` + uuid.NewV7().String() + `","q":""}`)),
		}
		for label, cursor := range bad {
			r := h.send(t, "GET", "/api/subjects?cursor="+cursor, "", token, nil)
			checkProblem(t, label, r, 400, InvalidCursor)
		}
	})

	t.Run("cursor_bound_to_q", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		for _, name := range []string{"Gestão e Qualidade de Software", "Gestão de Projetos", "Redes"} {
			h.createSubject(t, token, name)
		}
		page := h.list(t, token, "?q=gestao&limit=1")
		if page.NextCursor == nil {
			t.Fatal("q=gestao with limit=1 gave no next_cursor")
		}
		cursor := *page.NextCursor
		for label, query := range map[string]string{
			"without q":      "?limit=1&cursor=" + cursor,
			"with another q": "?q=redes&limit=1&cursor=" + cursor,
		} {
			r := h.send(t, "GET", "/api/subjects"+query, "", token, nil)
			checkProblem(t, label, r, 400, InvalidCursor)
		}
		if r := h.send(t, "GET", "/api/subjects?q=gestao&limit=1&cursor="+cursor, "", token, nil); r.code != 200 {
			t.Errorf("replayed with the same q: status %d body %s", r.code, r.body)
		}
	})

	t.Run("search", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		for _, name := range []string{"Gestão e Qualidade de Software", "Banco de Dados", "Redes de Computadores"} {
			h.createSubject(t, token, name)
		}
		cases := map[string][]string{
			"?q=gestao+qualidade": {"Gestão e Qualidade de Software"},
			"?q=qualidade":        {"Gestão e Qualidade de Software"},
			"?q=QUALIDADE+gestao": {"Gestão e Qualidade de Software"},
			"?q=dados":            {"Banco de Dados"},
			"?q=gestao+redes":     {},
			"?q=de":               {"Banco de Dados", "Gestão e Qualidade de Software", "Redes de Computadores"},
		}
		for query, want := range cases {
			got := h.list(t, token, query).names()
			if len(got) == 0 && len(want) == 0 {
				continue
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s:\n got %v\nwant %v", query, got, want)
			}
		}
	})

	t.Run("search_edges", func(t *testing.T) {
		h := newAccountHarness(t, false)
		id, token := h.signUp(t, "ana@x.com", subjectPassword)
		h.createSubject(t, token, "Redes de Computadores")
		// Past one page, so "the same next_cursor" compares two cursors and not two nulls.
		h.seedSubjects(t, id, 51)
		if got := h.list(t, token, "?q=zzz").names(); len(got) != 0 {
			t.Errorf("q=zzz: %v, want nothing", got)
		}
		if l := h.list(t, token, "?q=zzz"); l.NextCursor != nil {
			t.Errorf("q=zzz: next_cursor %v, want null", *l.NextCursor)
		}
		// Only whitespace is not a search.
		blank := h.list(t, token, "?q=%20%20")
		none := h.list(t, token, "")
		if !slices.Equal(blank.names(), none.names()) {
			t.Errorf("q of spaces: %v, want the whole list %v", blank.names(), none.names())
		}
		if none.NextCursor == nil {
			t.Fatal("the fixture fits in one page, so the next_cursor comparison would prove nothing")
		}
		if blank.NextCursor == nil || *blank.NextCursor != *none.NextCursor {
			t.Errorf("q of spaces: next_cursor %v, want the same as no q %q", blank.NextCursor, *none.NextCursor)
		}
		// A term with the wildcards of LIKE matches them literally, not as wildcards.
		if got := h.list(t, token, "?q=%25").names(); len(got) != 0 {
			t.Errorf("q=%%: %v, want nothing", got)
		}
		// Longer than any name can be: accepted and matching nothing, which is what the
		// contract describes now that it declares no length for q.
		if got := h.list(t, token, "?q="+strings.Repeat("a", 250)).names(); len(got) != 0 {
			t.Errorf("a 250-character q: %v, want nothing", got)
		}
	})

	t.Run("per_student", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, ana := h.signUp(t, "ana@x.com", subjectPassword)
		_, bob := h.signUp(t, "bob@x.com", subjectPassword)
		h.createSubject(t, ana, "Gestão e Qualidade de Software")
		h.createSubject(t, ana, "Banco de Dados")
		h.createSubject(t, bob, "Redes de Computadores")
		h.createSubject(t, bob, "Gestão de Projetos")
		if got := h.list(t, ana, "").names(); len(got) != 2 {
			t.Errorf("ana sees %v, want her 2 subjects", got)
		}
		if n := h.count(t, `SELECT count(*) FROM subjects`); n != 4 {
			t.Errorf("subjects rows: %d, want 4", n)
		}
		// A search that matches the other student's subject finds nothing.
		if got := h.list(t, ana, "?q=projetos").names(); len(got) != 0 {
			t.Errorf("ana searching for bob's subject: %v, want nothing", got)
		}
	})

	t.Run("unauthenticated", func(t *testing.T) {
		h := newAccountHarness(t, false)
		for label, token := range map[string]string{"no cookie": "", "unknown cookie": "not-a-session"} {
			checkProblem(t, label, h.send(t, "GET", "/api/subjects", "", token, nil), 401, Unauthenticated)
		}
	})
}

// TestGetSubject covers GET /api/subjects/{subject_id} at the boundary (US-08).
func TestGetSubject(t *testing.T) {
	t.Run("own", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		r := h.send(t, "GET", "/api/subjects/"+id, "", token, nil)
		if r.code != 200 {
			t.Fatalf("status %d body %s", r.code, r.body)
		}
		if got := checkSubjectBody(t, "own", r, "Gestão e Qualidade de Software"); got != id {
			t.Errorf("id %s, want %s", got, id)
		}
	})

	// The count of docs/api-map.md#recursos: every PDF of the subject, in any status.
	t.Run("document_count", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")

		if n := documentCount(t, h.send(t, "GET", "/api/subjects/"+id, "", token, nil)); n != 0 {
			t.Errorf("document_count of a subject with no PDF = %d, want 0", n)
		}
		for _, name := range []string{"a.pdf", "b.pdf", "c.pdf"} {
			if r := h.upload(t, token, id, name, pdf(1)); r.code != 201 {
				t.Fatalf("upload %s: status %d body %s", name, r.code, r.body)
			}
		}
		h.exec(t, `UPDATE documents SET status = 'ready', page_count = 1 WHERE name IN ('a.pdf', 'b.pdf')`)
		h.exec(t, `UPDATE documents SET status = 'rejected', rejection_reason = 'corrupted' WHERE name = 'c.pdf'`)

		if n := documentCount(t, h.send(t, "GET", "/api/subjects/"+id, "", token, nil)); n != 3 {
			t.Errorf("document_count = %d, want 3: it counts every status", n)
		}
		// The rename answers the same count as reading the subject does.
		renamed := h.send(t, "PATCH", "/api/subjects/"+id, subjectBody("Qualidade de Software"), token, nil)
		if n := documentCount(t, renamed); n != 3 {
			t.Errorf("document_count after the rename = %d, want 3", n)
		}
	})

	t.Run("not_found", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, ana := h.signUp(t, "ana@x.com", subjectPassword)
		_, bob := h.signUp(t, "bob@x.com", subjectPassword)
		other := h.createSubject(t, bob, "Redes de Computadores")
		unknown := uuid.NewV7().String()
		ofOther := h.send(t, "GET", "/api/subjects/"+other, "", ana, nil)
		checkProblem(t, "another student's subject", ofOther, 404, NotFound)
		nobodys := h.send(t, "GET", "/api/subjects/"+unknown, "", ana, nil)
		checkProblem(t, "an id nobody has", nobodys, 404, NotFound)
		// The same answer, so the body does not say the subject exists.
		a, b := ofOther.problem, nobodys.problem
		a.RequestId, b.RequestId = "", ""
		if a != b {
			t.Errorf("another student's subject answers %+v, an unknown id %+v", a, b)
		}
	})

	t.Run("bad_id", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		r := h.send(t, "GET", "/api/subjects/not-a-uuid", "", token, nil)
		checkProblem(t, "not a uuid", r, 400, MalformedRequest)
	})

	// The three session fields of item 0017, which T-06 reads to know what it draws
	// (docs/api-map.md#estados-das-telas).
	t.Run("with_neither", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		got := h.getSubject(t, token, id)
		if got.QuizInProgress != nil || got.QuizPreparation != nil {
			t.Errorf("quiz_in_progress %v and quiz_preparation %v, want both null",
				got.QuizInProgress, got.QuizPreparation)
		}
		if got.QuizCount != 0 {
			t.Errorf("quiz_count = %d, want 0", got.QuizCount)
		}
		// Null, not absent: the two keys are there (checkSubjectBody requires them).
		if !strings.Contains(string(h.send(t, "GET", "/api/subjects/"+id, "", token, nil).body),
			`"quiz_in_progress":null`) {
			t.Error("quiz_in_progress is absent from the body instead of null")
		}
	})

	t.Run("with_a_preparation", func(t *testing.T) {
		// Each state a preparation can be in while the subject is read (RF-22, RF-23).
		for _, status := range []string{"running", "failed", "exhausted"} {
			t.Run(status, func(t *testing.T) {
				h := newAccountHarness(t, false)
				_, token := h.signUp(t, "ana@x.com", subjectPassword)
				id, doc := h.readySubject(t, token, "Gestão e Qualidade de Software")
				prep := h.insertQuizPreparation(t, id, status, 20)
				h.exec(t, `INSERT INTO quiz_preparation_documents (quiz_preparation_id, document_id)
					VALUES ($1::uuid, $2::uuid)`, prep, doc)

				got := h.getSubject(t, token, id)
				if got.QuizPreparation == nil {
					t.Fatal("quiz_preparation is null, want the preparation of the subject")
				}
				p := *got.QuizPreparation
				if p.Id.String() != prep || string(p.Status) != status || int(p.RequestedCount) != 20 {
					t.Errorf("preparation %+v, want %s as %s with 20 questions", p, prep, status)
				}
				if len(p.DocumentIds) != 1 || p.DocumentIds[0].String() != doc {
					t.Errorf("document_ids %v, want the chosen PDF %s", p.DocumentIds, doc)
				}
				if got.QuizInProgress != nil {
					t.Errorf("quiz_in_progress %v, want null: the preparation has no session yet", got.QuizInProgress)
				}
			})
		}
	})

	t.Run("with_a_session", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id, doc := h.readySubject(t, token, "Gestão e Qualidade de Software")
		quizID := h.insertQuizInProgress(t, id)
		// Three questions of that PDF presented by the session.
		h.exec(t, `INSERT INTO questions (id, document_id, statement, explanation, cited_page_number)
			SELECT uuidv7(), $1::uuid, 'enunciado ' || g, 'explicação', 1 FROM generate_series(1, 3) AS g`, doc)
		h.exec(t, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
			SELECT uuidv7(), $1::uuid, q.id, row_number() OVER (ORDER BY q.id)
			FROM questions q WHERE q.document_id = $2::uuid`, quizID, doc)

		got := h.getSubject(t, token, id)
		if got.QuizInProgress == nil {
			t.Fatal("quiz_in_progress is null, want the session in progress")
		}
		p := *got.QuizInProgress
		if p.Id.String() != quizID || p.Kind != "new" {
			t.Errorf("session %+v, want %s of kind new", p, quizID)
		}
		// With nothing answered yet, every question of the session is still to answer.
		if p.QuestionCount != 3 || p.AnsweredCount != 0 || p.RemainingCount != 3 {
			t.Errorf("counts %d/%d/%d, want 3 questions, 0 answered and 3 left",
				p.QuestionCount, p.AnsweredCount, p.RemainingCount)
		}

		// Answered, the counts follow the rows: what is left is what has no answer
		// (item 0018), and neither number is the question count any more.
		h.exec(t, `INSERT INTO options (id, question_id, label, text, is_answer_key)
			SELECT uuidv7(), q.id, 'A', 'alternativa', true
			FROM questions q WHERE q.document_id = $1::uuid`, doc)
		h.exec(t, `INSERT INTO answers (id, quiz_question_id, question_id, option_id, is_correct, answered_at)
			SELECT uuidv7(), qq.id, qq.question_id, o.id, true, now()
			FROM quiz_questions qq JOIN options o ON o.question_id = qq.question_id
			WHERE qq.quiz_id = $1::uuid AND qq.position <= 2`, quizID)

		p = *h.getSubject(t, token, id).QuizInProgress
		if p.QuestionCount != 3 || p.AnsweredCount != 2 || p.RemainingCount != 1 {
			t.Errorf("counts %d/%d/%d after two answers, want 3 questions, 2 answered and 1 left",
				p.QuestionCount, p.AnsweredCount, p.RemainingCount)
		}
		if got.QuizCount != 1 {
			t.Errorf("quiz_count = %d, want 1", got.QuizCount)
		}
	})
}

// getSubject reads one subject through the route and answers it as the contract declares
// it, failing unless the answer is 200.
func (h accountHarness) getSubject(t *testing.T, token, id string) Subject {
	t.Helper()
	r := h.send(t, "GET", "/api/subjects/"+id, "", token, nil)
	if r.code != 200 {
		t.Fatalf("read the subject: status %d body %s", r.code, r.body)
	}
	var got Subject
	if err := json.Unmarshal(r.body, &got); err != nil {
		t.Fatalf("read the subject: body %s: %v", r.body, err)
	}
	return got
}

// TestUpdateSubject covers PATCH /api/subjects/{subject_id} at the boundary (US-08).
func TestUpdateSubject(t *testing.T) {
	t.Run("renamed", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestao")
		var createdAt string
		if err := h.pool.QueryRow(t.Context(),
			`SELECT created_at::text FROM subjects WHERE id = $1::uuid`, id).Scan(&createdAt); err != nil {
			t.Fatal(err)
		}
		r := h.send(t, "PATCH", "/api/subjects/"+id, subjectBody("  Qualidade de Software  "), token, nil)
		if r.code != 200 {
			t.Fatalf("status %d body %s", r.code, r.body)
		}
		if got := checkSubjectBody(t, "renamed", r, "Qualidade de Software"); got != id {
			t.Errorf("id %s, want %s", got, id)
		}
		var name, nameKey, after string
		if err := h.pool.QueryRow(t.Context(),
			`SELECT name, name_key, created_at::text FROM subjects WHERE id = $1::uuid`, id).
			Scan(&name, &nameKey, &after); err != nil {
			t.Fatal(err)
		}
		if name != "Qualidade de Software" || nameKey != "qualidade de software" {
			t.Errorf("stored %q / %q", name, nameKey)
		}
		if after != createdAt {
			t.Errorf("created_at changed: %s, want %s", after, createdAt)
		}
	})

	t.Run("own_name_key", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "gestao")
		r := h.send(t, "PATCH", "/api/subjects/"+id, subjectBody("Gestão"), token, nil)
		if r.code != 200 {
			t.Fatalf("correcting the accents: status %d body %s", r.code, r.body)
		}
		checkSubjectBody(t, "own name_key", r, "Gestão")
		// The very same text is a rename too.
		if r := h.send(t, "PATCH", "/api/subjects/"+id, subjectBody("Gestão"), token, nil); r.code != 200 {
			t.Fatalf("the same name: status %d body %s", r.code, r.body)
		}
	})

	t.Run("name_taken", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		first := h.createSubject(t, token, "Gestão e Qualidade de Software")
		h.createSubject(t, token, "Banco de Dados")
		r := h.send(t, "PATCH", "/api/subjects/"+first, subjectBody("banco de dados"), token, nil)
		checkProblem(t, "the other subject's name", r, 409, SubjectNameTaken)
		if got := h.list(t, token, "").names(); !slices.Equal(got, []string{"Banco de Dados", "Gestão e Qualidade de Software"}) {
			t.Errorf("after the refusal: %v, want both names unchanged", got)
		}
	})

	t.Run("validation", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão")
		for _, body := range []string{"{}", `{"name":"   "}`} {
			checkNameError(t, body, h.send(t, "PATCH", "/api/subjects/"+id, body, token, nil), Required)
		}
		long := subjectBody(strings.Repeat("a", 101))
		checkNameError(t, "101 characters", h.send(t, "PATCH", "/api/subjects/"+id, long, token, nil), TooLong)

		// The 400 of the Surface: a path id that is not a uuid, and a body that is not
		// the shape the contract declares. Both are malformed requests, not field errors.
		checkProblem(t, "not a uuid",
			h.send(t, "PATCH", "/api/subjects/not-a-uuid", subjectBody("Qualidade"), token, nil), 400, MalformedRequest)
		for _, body := range []string{"{", `{"name":42}`} {
			checkProblem(t, "malformed "+body,
				h.send(t, "PATCH", "/api/subjects/"+id, body, token, nil), 400, MalformedRequest)
		}

		if got := h.list(t, token, "").names(); !slices.Equal(got, []string{"Gestão"}) {
			t.Errorf("after the refusals: %v, want the name unchanged", got)
		}
	})

	t.Run("other_student", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, ana := h.signUp(t, "ana@x.com", subjectPassword)
		_, bob := h.signUp(t, "bob@x.com", subjectPassword)
		other := h.createSubject(t, bob, "Redes de Computadores")
		// Ownership is decided before the name rules, whatever the body carries.
		for label, body := range map[string]string{
			"a valid body":    subjectBody("Minha"),
			"an empty name":   `{"name":""}`,
			"a name too long": subjectBody(strings.Repeat("a", 101)),
		} {
			r := h.send(t, "PATCH", "/api/subjects/"+other, body, ana, nil)
			checkProblem(t, label, r, 404, NotFound)
		}
		if got := h.list(t, bob, "").names(); !slices.Equal(got, []string{"Redes de Computadores"}) {
			t.Errorf("bob's subject after ana's attempts: %v", got)
		}
	})
}

// TestContractIsolation is the isolation test of RNF-18: every operation of the contract
// that takes an id answers 404 not_found for an id of another student. The list comes
// from the contract, so a route added by a later item joins the test by itself; an
// operation this test does not know how to build a request for fails it by name, which
// is the cue for the item that added it to register it here.
func TestContractIsolation(t *testing.T) {
	h := newAccountHarness(t, false)
	_, ana := h.signUp(t, "ana@x.com", subjectPassword)
	_, bob := h.signUp(t, "bob@x.com", subjectPassword)

	// One row of every kind the student owns, created by bob, each keyed by the path
	// parameter it answers. Items 0011 onwards add their own.
	hisSubject := h.createSubject(t, bob, "Redes de Computadores")
	hisDocument := checkDocumentBody(t, "bob's PDF", h.upload(t, bob, hisSubject, "aula-01.pdf", pdf(1)))
	hisPreparation := h.insertQuizPreparation(t, hisSubject, "failed", 10)
	h.markReady(t, hisDocument.ID, 1)
	hisQuiz, hisQuizQuestions := h.insertQuizWithQuestions(t, hisSubject, hisDocument.ID, 1)
	owned := map[string]string{
		"subject_id":          hisSubject,
		"document_id":         hisDocument.ID,
		"quiz_preparation_id": hisPreparation,
		"quiz_id":             hisQuiz,
		"quiz_question_id":    hisQuizQuestions[0],
	}
	// The body each writing operation needs; a read needs none.
	bodies := map[string]string{
		"PATCH /subjects/{subject_id}":                  subjectBody("Minha disciplina"),
		"POST /subjects/{subject_id}/quiz_preparations": preparationBody(10, hisDocument.ID),
		// An option of his own question: the answer is refused for being his, never for
		// the option being unknown.
		"POST /quiz_questions/{quiz_question_id}/answer": answerBody(h.optionID(t, hisQuizQuestions[0], "A")),
		// Ending his session: refused for being his, never for the status being one the
		// route does not implement.
		"PATCH /quizzes/{quiz_id}": quizUpdateBody("completed"),
		// A motive of the three: the report is refused for being his question, never
		// for the motive being unknown.
		"POST /quiz_questions/{quiz_question_id}/report": reportBody("confusing"),
	}
	// An operation whose body is not JSON says how to send it, because the body of a
	// JSON string cannot stand for a multipart upload.
	senders := map[string]func(t *testing.T, path string) response{
		"POST /subjects/{subject_id}/documents": func(t *testing.T, path string) response {
			body, contentType := testsupport.Multipart(t, "file", "aula-02.pdf", pdf(1))
			return h.sendRaw(t, "POST", "/api"+path, body, contentType, ana)
		},
	}

	found := 0
	for _, op := range operations(t) {
		params := pathParam.FindAllString(op.path, -1)
		if len(params) == 0 {
			continue
		}
		found++
		path := op.path
		for _, param := range params {
			name := strings.Trim(param, "{}")
			id, ok := owned[name]
			if !ok {
				t.Errorf("%s %s takes %s and this test has no row of another student for it: create one in owned", op.method, op.path, param)
				continue
			}
			path = strings.Replace(path, param, id, 1)
		}
		key := op.method + " " + op.path
		if send, ok := senders[key]; ok {
			checkProblem(t, key+" with another student's id", send(t, path), 404, NotFound)
			continue
		}
		body, ok := bodies[key]
		if !ok && (op.method == "POST" || op.method == "PATCH" || op.method == "PUT") {
			t.Errorf("%s needs a body and this test has none: add one in bodies or a sender in senders", key)
			continue
		}
		r := h.send(t, op.method, "/api"+path, body, ana, nil)
		checkProblem(t, key+" with another student's id", r, 404, NotFound)
	}
	if found < 10 {
		t.Fatalf("the contract walk found %d operations with an id, want at least the two of item 0009, the three of 0011, the two of 0017, the two of 0018 and the one of 0020", found)
	}
}
