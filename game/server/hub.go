package server

import (
	"context"
	"encoding/json"
	"sync"

	"golang.org/x/time/rate"

	"github.com/sundaram2021/tilewars/game/postgres"
)

type Event struct {
	Type    string           `json:"type"`
	Tile    *postgres.Tile   `json:"tile,omitempty"`
	Player  *postgres.Player `json:"player,omitempty"`
	Online  int              `json:"online,omitempty"`
	Reason  string           `json:"reason,omitempty"`
	Request int              `json:"request,omitempty"`
}

type peer struct {
	id       int
	queue    chan []byte
	presence chan []byte
	cancel   context.CancelFunc
	limiter  *rate.Limiter
}

type guest struct {
	tabs    int
	limiter *rate.Limiter
}

type hub struct {
	mu      sync.Mutex
	clients map[*peer]struct{}
	online  map[int]guest
}

func (h *hub) join(p *peer) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients == nil {
		h.clients = make(map[*peer]struct{})
		h.online = make(map[int]guest)
	}
	g := h.online[p.id]
	if g.tabs == 0 {
		g.limiter = rate.NewLimiter(6, 10)
	}
	g.tabs++
	h.online[p.id] = g
	p.limiter = g.limiter
	p.presence = make(chan []byte, 1)
	h.clients[p] = struct{}{}
	if g.tabs == 1 {
		h.broadcastPresence()
	} else {
		p.presence <- h.presence()
	}
}

func (h *hub) leave(p *peer) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, p)
	g := h.online[p.id]
	g.tabs--
	if g.tabs == 0 {
		delete(h.online, p.id)
		if len(h.clients) > 0 {
			h.broadcastPresence()
		}
	} else {
		h.online[p.id] = g
	}
}

func (h *hub) presence() []byte {
	data, _ := json.Marshal(Event{Type: "presence", Online: len(h.online)})
	return data
}

// Only the latest count matters. Never use a tile update slot for presence.
func (h *hub) broadcastPresence() {
	data := h.presence()
	for p := range h.clients {
		select {
		case <-p.presence:
		default:
		}
		p.presence <- data
	}
}

func (p *peer) enqueue(data []byte) {
	select {
	case p.queue <- data:
	default:
		p.cancel()
	}
}

func (p *peer) reject(request int, reason string, t *postgres.Tile) {
	data, _ := json.Marshal(Event{Type: "rejected", Reason: reason, Request: request, Tile: t})
	p.enqueue(data)
}

func (h *hub) publish(event Event) {
	data, _ := json.Marshal(event)
	h.mu.Lock()
	defer h.mu.Unlock()
	for p := range h.clients {
		p.enqueue(data)
	}
}
