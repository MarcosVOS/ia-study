// Command migrate applies (up) or undoes the last (down) of the embedded migrations
// on DATABASE_URL (ADR-0003). It is the image's way to reach the current schema;
// make migrate does the same from a checkout.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib" // database/sql driver "pgx"
	"github.com/pressly/goose/v3"

	"github.com/MarcosVOS/ia-study/api/migrations"
)

const usage = "usage: migrate up|down (DATABASE_URL must be set)"

func main() {
	os.Exit(run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

// run returns the exit code: 0 on success, 1 when the migration fails, 2 on bad usage.
func run(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	url := getenv("DATABASE_URL")
	if len(args) != 1 || (args[0] != "up" && args[0] != "down") || url == "" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if err := migrate(context.Background(), args[0], url, stdout); err != nil {
		fmt.Fprintln(stderr, "migrate:", err)
		return 1
	}
	return 0
}

func migrate(ctx context.Context, direction, url string, stdout io.Writer) error {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer db.Close()
	p, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		return err
	}
	var results []*goose.MigrationResult
	if direction == "up" {
		results, err = p.Up(ctx)
	} else {
		var r *goose.MigrationResult
		if r, err = p.Down(ctx); r != nil {
			results = append(results, r)
		}
	}
	for _, r := range results {
		fmt.Fprintln(stdout, r)
	}
	return err
}
