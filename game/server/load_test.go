package server

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/sundaram2021/tilewars/game/internal/testdb"
)

func TestLiveLoad(t *testing.T) {
	if os.Getenv("LOAD_TEST") != "1" {
		t.Skip("set LOAD_TEST=1 for the local load test")
	}
	for _, n := range []int{50, 100} {
		t.Run(fmt.Sprintf("%d-clients", n), func(t *testing.T) { runLoad(t, n) })
	}
}

type delivery struct {
	id, client, owner int
	at                time.Time
	err               error
}

func runLoad(t *testing.T, n int) {
	const total = 300
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	s := Server{Store: testdb.New(t)}
	server := httptest.NewServer(s.Handler(false))
	t.Cleanup(server.Close)
	clients := make([]*websocket.Conn, n)
	owners := make([]int, n)
	events := make(chan delivery, total*n+n)
	for i := range n {
		c := connect(t, ctx, server.URL)
		clients[i] = c
		var snap Snapshot
		if err := wsjson.Read(ctx, c, &snap); err != nil || snap.Type != "snapshot" {
			t.Fatal(err, snap.Type)
		}
		owners[i] = snap.Player.ID
		go func() {
			received := 0
			for received < total {
				var e Event
				err := wsjson.Read(ctx, c, &e)
				if err != nil {
					events <- delivery{err: err}
					return
				}
				if e.Type == "presence" {
					continue
				}
				if e.Type != "claimed" || e.Tile == nil {
					events <- delivery{err: fmt.Errorf("unexpected %s", e.Type)}
					return
				}
				events <- delivery{e.Tile.ID, i, e.Tile.Owner.ID, time.Now(), nil}
				received++
			}
		}()
	}
	interval := time.NewTicker(50 * time.Millisecond)
	defer interval.Stop()
	starts := make([]time.Time, total)
	for i := range total {
		<-interval.C
		version := 0
		starts[i] = time.Now()
		cmd := Command{Type: "claim", ID: &i, Version: &version, Request: i + 1}
		if err := wsjson.Write(ctx, clients[i%n], cmd); err != nil {
			t.Fatal(err)
		}
	}
	var ack, remote []time.Duration
	seen := make(map[[2]int]bool)
	for range total * n {
		select {
		case <-ctx.Done():
			t.Fatal("incomplete delivery")
		case e := <-events:
			if e.err != nil {
				t.Fatal(e.err)
			}
			key := [2]int{e.id, e.client}
			if seen[key] || e.owner != owners[e.id%n] {
				t.Fatal("duplicate or wrong owner", e)
			}
			seen[key] = true
			latency := e.at.Sub(starts[e.id])
			if e.id%n == e.client {
				ack = append(ack, latency)
			} else {
				remote = append(remote, latency)
			}
		}
	}
	tiles, err := s.Store.Snapshot(ctx)
	if err != nil || len(tiles) != total {
		t.Fatal("wrong persisted count", len(tiles), err)
	}
	for _, tile := range tiles {
		if tile.Owner.ID != owners[tile.ID%n] || tile.Version != 1 {
			t.Fatal(tile)
		}
	}
	for name, data := range map[string][]time.Duration{"ack": ack, "remote": remote} {
		slices.Sort(data)
		t.Logf("%s n=%d p50=%v p95=%v p99=%v", name, len(data), data[len(data)/2], data[len(data)*95/100], data[len(data)*99/100])
	}
}
