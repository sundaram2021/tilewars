package postgres_test

import (
	"fmt"
	"testing"

	"github.com/sundaram2021/tilewars/game/internal/testdb"
	"github.com/sundaram2021/tilewars/game/postgres"
)

func TestContention(t *testing.T) {
	s := testdb.New(t)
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
	s := testdb.New(t)
	ctx := t.Context()
	a, err := s.Guest(ctx, "one", true)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Guest(ctx, "two", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Rename(ctx, b.ID, "<script>"); err != postgres.ErrInvalidName {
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
