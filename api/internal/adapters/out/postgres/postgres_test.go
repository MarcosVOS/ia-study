package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

func TestPingReal(t *testing.T) {
	ctx := context.Background()
	ctr, err := tcpostgres.Run(ctx, testsupport.ComposeImage(t, "postgres"),
		tcpostgres.WithDatabase("iastudy"), tcpostgres.WithUsername("iastudy"), tcpostgres.WithPassword("iastudy"),
		tcpostgres.BasicWaitStrategies())
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatal(err)
	}
	url, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	pool, err := postgres.NewPool(url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping a running PostgreSQL: %v", err)
	}
}

func TestPingUnreachable(t *testing.T) {
	pool, err := postgres.NewPool("postgres://iastudy:iastudy@127.0.0.1:1/iastudy?sslmode=disable")
	if err != nil {
		t.Fatalf("creating the pool must not need the server: %v", err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err == nil {
		t.Fatal("ping where nothing listens succeeded, want an error")
	}
}
