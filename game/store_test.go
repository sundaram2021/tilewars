package game

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"testing"
	"time"
)

func testStore(t testing.TB) Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL tests")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	schemaName := fmt.Sprintf("test_%d", time.Now().UnixNano())
	cfg.MaxConns = 10
	cfg.ConnConfig.RuntimeParams["search_path"] = schemaName
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err = pool.Exec(ctx, "CREATE SCHEMA "+schemaName); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DROP SCHEMA "+schemaName+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	s := Store{pool}
	if err = s.Init(ctx); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestContention(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	start := make(chan struct{})
	results := make(chan bool, 100)
	for i := range 100 {
		p, err := s.Guest(ctx, fmt.Sprint(i), true)
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			<-start
			tile, ok, err := s.Claim(ctx, p.ID, 42, 0)
			if err != nil || tile.Version != 1 {
				t.Errorf("claim: %+v %v", tile, err)
			}
			results <- ok
		}()
	}
	close(start)
	winners := 0
	for range 100 {
		if <-results {
			winners++
		}
	}
	if winners != 1 {
		t.Fatalf("got %d winners", winners)
	}
}

func TestOwnership(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	a, err := s.Guest(ctx, "one", true)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Guest(ctx, "two", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Rename(ctx, b.ID, "<script>"); err != errName {
		t.Fatal("invalid name accepted")
	}
	if _, ok, err := s.Claim(ctx, a.ID, 0, 0); err != nil || !ok {
		t.Fatal(err)
	}
	if _, ok, err := s.Claim(ctx, b.ID, 0, 1); err != nil || ok {
		t.Fatal("lock failed", err)
	}
	if _, err = s.DB.Exec(ctx, "UPDATE tiles SET unlock_at=now() WHERE id=0"); err != nil {
		t.Fatal(err)
	}
	for _, claim := range [][2]int{{a.ID, 1}, {b.ID, 0}} {
		if _, ok, err := s.Claim(ctx, claim[0], 0, claim[1]); err != nil || ok {
			t.Fatal("repeat or stale claim", err)
		}
	}
	if _, ok, err := s.Claim(ctx, b.ID, 0, 1); err != nil || !ok {
		t.Fatal(err)
	}
	if _, err = s.Rename(ctx, b.ID, "Luna"); err != nil {
		t.Fatal(err)
	}
	if err = s.Init(ctx); err != nil {
		t.Fatal(err)
	}
	tiles, err := s.Snapshot(ctx)
	if err != nil || len(tiles) != 1 || tiles[0].Owner.Name != "Luna" || tiles[0].Version != 2 {
		t.Fatal(tiles, err)
	}
}
