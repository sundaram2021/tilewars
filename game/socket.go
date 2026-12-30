package game

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"net/http"
	"time"
)

type Server struct {
	Store         Store
	hub           hub
	afterSnapshot func()
}

type Snapshot struct {
	Type   string `json:"type"`
	Tiles  []Tile `json:"tiles"`
	Player Player `json:"player"`
	Now    int64  `json:"now"`
}

type Command struct {
	Type    string `json:"type"`
	ID      *int   `json:"id"`
	Version *int   `json:"version"`
	Name    string `json:"name"`
	Request int    `json:"request"`
}

func (s *Server) socket(w http.ResponseWriter, r *http.Request) {
	token, player, err := s.authenticate(r)
	if err != nil {
		http.Error(w, "Start a session first", http.StatusUnauthorized)
		return
	}
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(512)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	p := &peer{id: player.ID, queue: make(chan []byte, 128), cancel: cancel}
	s.hub.join(p)
	defer s.hub.leave(p)
	if err = s.initialize(ctx, c, token); err != nil {
		return
	}
	go writeEvents(ctx, c, p)
	for {
		kind, data, err := c.Read(ctx)
		if err != nil || kind != websocket.MessageText {
			return
		}
		var cmd Command
		if json.Unmarshal(data, &cmd) != nil || cmd.Request < 1 {
			return
		}
		if !p.limiter.Allow() {
			p.reject(cmd.Request, "Slow down a little", nil)
			continue
		}
		s.apply(ctx, p, cmd)
	}
}

func (s *Server) initialize(ctx context.Context, c *websocket.Conn, token string) error {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	player, err := s.Store.Guest(ctx, token, false)
	if err != nil {
		return err
	}
	tiles, err := s.Store.Snapshot(ctx)
	if err != nil {
		return err
	}
	if s.afterSnapshot != nil {
		s.afterSnapshot()
	}
	return wsjson.Write(ctx, c, Snapshot{"snapshot", tiles, player, time.Now().UnixMilli()})
}

func writeEvents(ctx context.Context, c *websocket.Conn, p *peer) {
	defer p.cancel()
	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()
	for {
		var data []byte
		select {
		case <-ctx.Done():
			return
		case data = <-p.queue:
		case <-heartbeat.C:
		}
		deadline, cancel := context.WithTimeout(ctx, 5*time.Second)
		var err error
		if data == nil {
			err = c.Ping(deadline)
		} else {
			err = c.Write(deadline, websocket.MessageText, data)
		}
		cancel()
		if err != nil {
			return
		}
	}
}

func (s *Server) apply(ctx context.Context, p *peer, cmd Command) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if cmd.Type == "rename" {
		player, err := s.Store.Rename(ctx, p.id, cmd.Name)
		if errors.Is(err, errName) {
			p.reject(cmd.Request, errName.Error(), nil)
		} else if err != nil {
			p.reject(cmd.Request, "Could not save your name", nil)
		} else {
			s.hub.publish(Event{Type: "renamed", Player: &player})
		}
		return
	}
	if cmd.Type != "claim" || cmd.ID == nil || *cmd.ID < 0 || *cmd.ID >= 1024 || cmd.Version == nil || *cmd.Version < 0 || *cmd.Version > 2147483647 {
		p.reject(cmd.Request, "Invalid tile or version", nil)
		return
	}
	tile, ok, err := s.Store.Claim(ctx, p.id, *cmd.ID, *cmd.Version)
	if err != nil {
		// An interrupted query can leave the commit outcome unknown. Resync all peers.
		s.hub.publish(Event{Type: "resync"})
		return
	}
	if !ok {
		reason := tile.Owner.Name + " got there first"
		if tile.Owner.ID == p.id {
			reason = "Already yours"
		} else if tile.Version == *cmd.Version {
			reason = "Still protected"
		}
		p.reject(cmd.Request, reason, &tile)
		return
	}
	s.hub.publish(Event{Type: "claimed", Tile: &tile})
}
