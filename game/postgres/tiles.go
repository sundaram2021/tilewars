package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type Tile struct {
	ID      int    `json:"id"`
	Version int    `json:"version"`
	Owner   Player `json:"owner"`
	Unlock  int64  `json:"unlock"`
}

const columns = `t.id,t.version,(extract(epoch from t.unlock_at)*1000)::bigint,p.id,p.name,p.revision`

func (t *Tile) fields() []any {
	return []any{&t.ID, &t.Version, &t.Unlock, &t.Owner.ID, &t.Owner.Name, &t.Owner.Revision}
}

func readTile(row pgx.Row) (Tile, error) {
	var t Tile
	err := row.Scan(t.fields()...)
	return t, err
}

func (s Store) Snapshot(ctx context.Context) ([]Tile, error) {
	rows, err := s.DB.Query(ctx, "SELECT "+columns+" FROM tiles t JOIN players p ON p.id=t.owner_id")
	if err != nil {
		return nil, err
	}
	var tile Tile
	tiles := []Tile{}
	_, err = pgx.ForEachRow(rows, tile.fields(), func() error {
		tiles = append(tiles, tile)
		return nil
	})
	return tiles, err
}

func (s Store) Claim(ctx context.Context, player, id, version int) (Tile, bool, error) {
	t, err := readTile(s.DB.QueryRow(ctx, `WITH changed AS (
 UPDATE tiles SET owner_id=$1,version=version+1,unlock_at=clock_timestamp()+interval '3 seconds'
 WHERE id=$2 AND version=$3 AND owner_id IS DISTINCT FROM $1 AND unlock_at<=clock_timestamp()
 RETURNING *)
 SELECT `+columns+` FROM changed t JOIN players p ON p.id=t.owner_id`, player, id, version))
	if !errors.Is(err, pgx.ErrNoRows) {
		return t, err == nil, err
	}
	t, err = readTile(s.DB.QueryRow(ctx, "SELECT "+columns+" FROM tiles t JOIN players p ON p.id=t.owner_id WHERE t.id=$1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Tile{}, false, nil
	}
	return t, false, err
}
