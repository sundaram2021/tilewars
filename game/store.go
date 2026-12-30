package game

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"math/rand/v2"
	"strconv"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

type Store struct{ DB *pgxpool.Pool }

type Player struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Revision int    `json:"revision"`
}

type Tile struct {
	ID      int    `json:"id"`
	Version int    `json:"version"`
	Owner   Player `json:"owner"`
	Unlock  int64  `json:"unlock"`
}

func (s Store) Init(ctx context.Context) error {
	_, err := s.DB.Exec(ctx, schema)
	return err
}

func (s Store) Guest(ctx context.Context, token string, create bool) (Player, error) {
	hash := sha256.Sum256([]byte(token))
	var p Player
	var row pgx.Row
	if create {
		names := []string{"Otter", "Finch", "Koala", "Panda", "Gecko", "Robin", "Fox", "Lynx", "Moth", "Badger", "Orca", "Puffin"}
		name := names[rand.IntN(len(names))] + " " + strconv.Itoa(100+rand.IntN(900))
		row = s.DB.QueryRow(ctx, `INSERT INTO players(token_hash,name) VALUES($1,$2)
 RETURNING id,name,revision`, hash[:], name)
	} else {
		row = s.DB.QueryRow(ctx, "SELECT id,name,revision FROM players WHERE token_hash=$1", hash[:])
	}
	err := row.Scan(&p.ID, &p.Name, &p.Revision)
	return p, err
}

var errName = errors.New("Use 1–18 letters, numbers, spaces or hyphens")

func (s Store) Rename(ctx context.Context, id int, name string) (Player, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 18 {
		return Player{}, errName
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) && r != ' ' && r != '-' {
			return Player{}, errName
		}
	}
	var p Player
	err := s.DB.QueryRow(ctx, `UPDATE players SET name=$2, revision=revision+1
 WHERE id=$1 RETURNING id,name,revision`, id, name).Scan(&p.ID, &p.Name, &p.Revision)
	return p, err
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
