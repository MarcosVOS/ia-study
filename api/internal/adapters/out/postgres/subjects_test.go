package postgres_test

import (
	"context"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// TestSubjectListUsesIndex is C30: the order of T-05 and the search both have to be
// served by an index, because the list is the screen every student opens first. The
// assertion runs EXPLAIN on the statement sqlc generates - not a copy of it - with
// enable_seqscan off, so a statement no index can serve shows up as the sequential scan
// the planner was left with.
func TestSubjectListUsesIndex(t *testing.T) {
	ctx := context.Background()
	pool := testsupport.Postgres(t)

	owner := uuid.NewV7()
	if _, err := pool.Exec(ctx,
		`INSERT INTO users (id, email, password_hash) VALUES ($1::uuid, 'plan@x.com', 'hash')`,
		owner.String()); err != nil {
		t.Fatal(err)
	}
	// Enough rows, and current statistics, for a plan that is not a one-page special case.
	if _, err := pool.Exec(ctx,
		`INSERT INTO subjects (id, user_id, name)
		 SELECT uuidv7(), $1::uuid, 'Disciplina ' || g FROM generate_series(1, 500) AS g`,
		owner.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `ANALYZE subjects`); err != nil {
		t.Fatal(err)
	}

	indexes := []string{"subjects_user_id_name_key_id_idx", "subjects_user_id_name_key_key"}
	for _, c := range []struct {
		name  string
		terms []string
	}{
		{"the list", []string{}},
		{"the search", []string{"disciplina"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			plan := explain(t, pool, owner, c.terms)
			if strings.Contains(plan, "Seq Scan on subjects") {
				t.Errorf("%s falls back to a sequential scan of subjects:\n%s", c.name, plan)
			}
			used := false
			for _, idx := range indexes {
				if strings.Contains(plan, idx) {
					used = true
				}
			}
			if !used {
				t.Errorf("%s uses none of %v:\n%s", c.name, indexes, plan)
			}
		})
	}
}

// explain returns the plan of the generated list statement, with the sequential-scan
// fallback disabled on that one connection, so a plan that still scans the table is a
// plan no index could serve.
func explain(t *testing.T, pool *pgxpool.Pool, owner uuid.UUID, terms []string) string {
	t.Helper()
	ctx := context.Background()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SET enable_seqscan = off`); err != nil {
		t.Fatal(err)
	}
	rows, err := conn.Query(ctx, "EXPLAIN "+db.ListSubjectsSQL,
		owner.String(), "", uuid.UUID{}.String(), terms, 51)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(lines) == 0 {
		t.Fatal("EXPLAIN returned no plan")
	}
	return strings.Join(lines, "\n")
}
