package main

import (
	"bytes"
	"context"
	"io/fs"
	"strings"
	"testing"

	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
	"github.com/MarcosVOS/ia-study/api/migrations"
)

func env(url string) func(string) string {
	return func(name string) string {
		if name == "DATABASE_URL" {
			return url
		}
		return ""
	}
}

func dbVersion(t *testing.T, url string) int64 {
	t.Helper()
	v, err := testsupport.Migrations(t, url).GetDBVersion(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestMigrateUpDown(t *testing.T) {
	url := testsupport.EmptyPostgres(t)
	files, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("migration files: %v %v", files, err)
	}
	latest := int64(len(files))

	var out, errOut bytes.Buffer
	if code := run([]string{"up"}, env(url), &out, &errOut); code != 0 {
		t.Fatalf("migrate up = %d, want 0; stderr: %s", code, errOut.String())
	}
	if v := dbVersion(t, url); v != latest {
		t.Fatalf("version after up = %d, want %d", v, latest)
	}
	if code := run([]string{"down"}, env(url), &out, &errOut); code != 0 {
		t.Fatalf("migrate down = %d, want 0; stderr: %s", code, errOut.String())
	}
	if v := dbVersion(t, url); v != latest-1 {
		t.Fatalf("version after down = %d, want %d", v, latest-1)
	}
}

func TestMigrateUnreachable(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"up"}, env("postgres://iastudy:iastudy@127.0.0.1:1/iastudy?sslmode=disable"), &out, &errOut)
	if code != 1 {
		t.Fatalf("migrate up on an unreachable database = %d, want 1", code)
	}
}

func TestMigrateUsage(t *testing.T) {
	url := "postgres://iastudy:iastudy@127.0.0.1:1/iastudy?sslmode=disable"
	for _, tc := range []struct {
		name string
		args []string
		url  string
	}{
		{"no argument", nil, url},
		{"unknown argument", []string{"sideways"}, url},
		{"two arguments", []string{"up", "down"}, url},
		{"no DATABASE_URL", []string{"up"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := run(tc.args, env(tc.url), &out, &errOut); code != 2 {
				t.Fatalf("exit = %d, want 2", code)
			}
			if !strings.Contains(errOut.String(), "usage: migrate up|down") {
				t.Fatalf("stderr %q does not print the usage", errOut.String())
			}
		})
	}
}
