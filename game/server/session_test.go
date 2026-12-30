package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/sundaram2021/tilewars/game/internal/testdb"
)

func TestSessionBoundaries(t *testing.T) {
	server := Server{Store: testdb.New(t)}
	handler := server.Handler(true)
	call := func(cookie *http.Cookie, header bool) *http.Response {
		r := httptest.NewRequest("POST", "https://game.test/session", nil)
		if header {
			r.Header.Set("X-Tilewars", "play")
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		return rec.Result()
	}
	if resp := call(nil, false); resp.StatusCode != 403 {
		t.Fatal("session created without header")
	}
	resp := call(nil, true)
	if resp.StatusCode != 204 || len(resp.Cookies()) != 1 {
		t.Fatal("expected one guest")
	}
	cookie := resp.Cookies()[0]
	if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatal("insecure cookie")
	}
	if resp = call(cookie, true); resp.StatusCode != 204 || len(resp.Cookies()) != 0 {
		t.Fatal("identity lost")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "https://game.test/ws", nil))
	if rec.Code != 401 {
		t.Fatal("anonymous socket accepted")
	}
	req := httptest.NewRequest("GET", "https://game.test/ws", nil)
	req.AddCookie(cookie)
	req.Header.Set("Origin", "https://another.test")
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Sec-WebSocket-Version", "13")
	req.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatal("unexpected origin response", rec.Code)
	}
}

func TestFailedWrite(t *testing.T) {
	s := Server{Store: testdb.New(t)}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	p := &peer{id: 404, queue: make(chan []byte, 2), cancel: cancel}
	s.hub.join(p)
	defer s.hub.leave(p)
	id, version := 2, 0
	s.apply(ctx, p, Command{Type: "claim", ID: &id, Version: &version, Request: 1})
	select {
	case msg := <-p.queue:
		if string(msg) != `{"type":"resync"}` {
			t.Fatalf("unexpected broadcast %s", msg)
		}
	default:
		t.Fatal("clients did not resync")
	}
	tiles, err := s.Store.Snapshot(ctx)
	if err != nil || len(tiles) != 0 {
		t.Fatal(tiles, err)
	}
}

func TestReleaseCache(t *testing.T) {
	files := assets(http.FS(fstest.MapFS{
		"index.html":        {Data: []byte("board")},
		"assets/app-abc.js": {Data: []byte("script")},
	}))
	for path, policy := range map[string]string{
		"/":                  "no-store",
		"/assets/app-abc.js": "public, max-age=31536000, immutable",
	} {
		r := httptest.NewRequest("GET", path, nil)
		rec := httptest.NewRecorder()
		files.ServeHTTP(rec, r)
		if rec.Code != 200 || rec.Header().Get("Cache-Control") != policy {
			t.Error(path, rec.Code, rec.Header())
		}
	}
}
