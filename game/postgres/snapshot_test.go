package postgres_test

import (
	"fmt"
	"testing"

	"github.com/sundaram2021/tilewars/game/internal/testdb"
)

func BenchmarkSnapshot(b *testing.B) {
	for _, n := range []int{0, 16, 512, 1024} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s := testdb.New(b)
			ctx := b.Context()
			p, err := s.Guest(ctx, "player", true)
			if err != nil {
				b.Fatal(err)
			}
			_, err = s.DB.Exec(ctx, "UPDATE tiles SET owner_id=$1, version=1 WHERE id<$2", p.ID, n)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				tiles, err := s.Snapshot(ctx)
				if err != nil || len(tiles) != n {
					b.Fatal(len(tiles), err)
				}
			}
		})
	}
}
