package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"math/rand/v2"
	"strconv"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
)

type Player struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Revision int    `json:"revision"`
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

var ErrInvalidName = errors.New("Use 1–18 letters, numbers, spaces or hyphens")

func (s Store) Rename(ctx context.Context, id int, name string) (Player, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 18 {
		return Player{}, ErrInvalidName
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) && r != ' ' && r != '-' {
			return Player{}, ErrInvalidName
		}
	}
	var p Player
	err := s.DB.QueryRow(ctx, `UPDATE players SET name=$2, revision=revision+1
 WHERE id=$1 RETURNING id,name,revision`, id, name).Scan(&p.ID, &p.Name, &p.Revision)
	return p, err
}
