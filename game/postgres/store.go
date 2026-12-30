package postgres

import (
	"context"
	_ "embed"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

type Store struct{ DB *pgxpool.Pool }

func (s Store) Init(ctx context.Context) error {
	_, err := s.DB.Exec(ctx, schema)
	return err
}
