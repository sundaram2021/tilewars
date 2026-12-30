package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/sundaram2021/tilewars/game/internal/testdb"
)

func connect(t *testing.T, ctx context.Context, url string) *websocket.Conn {
	t.Helper()
	r, err := http.NewRequestWithContext(ctx, "POST", url+"/session", nil)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("X-Tilewars", "play")
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 204 || len(resp.Cookies()) != 1 {
		t.Fatal(resp.Status)
	}
	headers := http.Header{}
	headers.Set("Cookie", "tw="+resp.Cookies()[0].Value)
	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(url, "http")+"/ws", &websocket.DialOptions{HTTPHeader: headers})
	if err != nil {
		t.Fatal(err)
	}
	c.SetReadLimit(512 * 1024)
	t.Cleanup(func() { c.CloseNow() })
	return c
}

func readEvent(t *testing.T, ctx context.Context, c *websocket.Conn) Event {
	t.Helper()
	for {
		var e Event
		if err := wsjson.Read(ctx, c, &e); err != nil {
			t.Fatal(err)
		}
		if e.Type != "presence" {
			return e
		}
	}
}

func TestSnapshotRace(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	paused, resume := make(chan struct{}), make(chan struct{})
	var pausedOnce atomic.Bool
	s := Server{Store: testdb.New(t), afterSnapshot: func() {
		if pausedOnce.CompareAndSwap(false, true) {
			close(paused)
			select {
			case <-resume:
			case <-ctx.Done():
			}
		}
	}}
	server := httptest.NewServer(s.Handler(false))
	t.Cleanup(server.Close)
	a := connect(t, ctx, server.URL)
	select {
	case <-paused:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	b := connect(t, ctx, server.URL)
	if e := readEvent(t, ctx, b); e.Type != "snapshot" {
		t.Fatal(e)
	}
	id, version := 1, 0
	cmd := Command{Type: "claim", ID: &id, Version: &version, Request: 1}
	if err := wsjson.Write(ctx, b, cmd); err != nil {
		t.Fatal(err)
	}
	if e := readEvent(t, ctx, b); e.Type != "claimed" {
		t.Fatal(e)
	}
	close(resume)
	var initial Snapshot
	if err := wsjson.Read(ctx, a, &initial); err != nil || initial.Type != "snapshot" || len(initial.Tiles) != 0 {
		t.Fatal(initial, err)
	}
	if e := readEvent(t, ctx, a); e.Type != "claimed" || e.Tile.ID != id || e.Tile.Version != 1 {
		t.Fatal(e)
	}
	if err := wsjson.Write(ctx, a, cmd); err != nil {
		t.Fatal(err)
	}
	if e := readEvent(t, ctx, a); e.Type != "rejected" || e.Tile.Version != 1 {
		t.Fatal(e)
	}
	id = -1
	if err := wsjson.Write(ctx, a, cmd); err != nil {
		t.Fatal(err)
	}
	if e := readEvent(t, ctx, a); e.Type != "rejected" || e.Tile != nil {
		t.Fatal(e)
	}
}

func TestSlowPeer(t *testing.T) {
	var h hub
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	slow := &peer{id: 1, queue: make(chan []byte, 1), cancel: cancel}
	fast := &peer{id: 1, queue: make(chan []byte, 5), cancel: func() { t.Error("fast peer dropped") }}
	h.join(slow)
	h.join(fast)
	if slow.limiter != fast.limiter || len(slow.queue) != 0 || len(fast.queue) != 0 {
		t.Fatal("duplicate tab did not share limits or polluted the event queue")
	}
	h.publish(Event{Type: "claimed"})
	h.publish(Event{Type: "renamed"})
	if ctx.Err() == nil || len(h.online) != 1 {
		t.Fatal("backpressure or presence")
	}
	h.leave(slow)
	h.publish(Event{Type: "claimed"})
	if len(fast.queue) != 3 {
		t.Fatal("missed event")
	}
}
