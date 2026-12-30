package server

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/sundaram2021/tilewars/game/internal/testdb"
	"github.com/sundaram2021/tilewars/game/postgres"
)

func TestJoinBurst(t *testing.T) {
	var h hub
	peers := make([]*peer, 200)
	for i := range peers {
		p := &peer{id: i + 1, queue: make(chan []byte, 1), cancel: func() { t.Error("presence overflow") }}
		h.join(p)
		peers[i] = p
	}
	h.publish(Event{Type: "claimed", Tile: &postgres.Tile{ID: 7, Version: 1}})
	for _, p := range peers[1:] {
		h.leave(p)
	}
	p := peers[0]
	if len(p.queue) != 1 || len(p.presence) != 1 {
		t.Fatal("missing update")
	}
	var count, claim Event
	if json.Unmarshal(<-p.presence, &count) != nil || count.Online != 1 {
		t.Fatal("stale presence", count)
	}
	if json.Unmarshal(<-p.queue, &claim) != nil || claim.Type != "claimed" || claim.Tile.ID != 7 {
		t.Fatal("lost claim", claim)
	}
}

func TestEmptyTileConflictStaysPrivate(t *testing.T) {
	s := Server{Store: testdb.New(t)}
	player, err := s.Store.Guest(t.Context(), "visitor", true)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	a := &peer{id: player.ID, queue: make(chan []byte, 2), cancel: cancel}
	b := &peer{id: player.ID + 1, queue: make(chan []byte, 2), cancel: cancel}
	s.hub.join(a)
	s.hub.join(b)
	id, version := 9, 1
	s.apply(ctx, a, Command{Type: "claim", ID: &id, Version: &version, Request: 3})
	if len(b.queue) != 0 || len(a.queue) != 1 {
		t.Fatal("conflict interrupted other players")
	}
	var e Event
	if json.Unmarshal(<-a.queue, &e) != nil || e.Type != "rejected" || e.Request != 3 || e.Tile != nil {
		t.Fatal(e)
	}
}
