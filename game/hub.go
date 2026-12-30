package game

import (
	"context"
	"encoding/json"
	"golang.org/x/time/rate"
	"sync"
)

type Event struct {
	Type    string  `json:"type"`
	Tile    *Tile   `json:"tile,omitempty"`
	Player  *Player `json:"player,omitempty"`
	Online  int     `json:"online,omitempty"`
	Reason  string  `json:"reason,omitempty"`
	Request int     `json:"request,omitempty"`
}

type peer struct {
	id      int
	queue   chan []byte
	cancel  context.CancelFunc
	limiter *rate.Limiter
}

type hub struct {
	mu      sync.Mutex
	clients map[*peer]struct{}
	online  map[int]int
}

func (h *hub) join(p *peer) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients == nil {
		h.clients = make(map[*peer]struct{})
		h.online = make(map[int]int)
	}
	p.limiter = rate.NewLimiter(6, 10)
	for other := range h.clients {
		if other.id == p.id {
			p.limiter = other.limiter
			break
		}
	}
	h.clients[p] = struct{}{}
	h.online[p.id]++
	h.send(Event{Type: "presence", Online: len(h.online)})
}

func (h *hub) leave(p *peer) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, p)
	h.online[p.id]--
	if h.online[p.id] == 0 {
		delete(h.online, p.id)
		h.send(Event{Type: "presence", Online: len(h.online)})
	}
}

func (p *peer) enqueue(data []byte) {
	select {
	case p.queue <- data:
	default:
		p.cancel()
	}
}

func (p *peer) reject(request int, reason string, t *Tile) {
	data, _ := json.Marshal(Event{Type: "rejected", Reason: reason, Request: request, Tile: t})
	p.enqueue(data)
}

func (h *hub) publish(event Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.send(event)
}

func (h *hub) send(event Event) {
	data, _ := json.Marshal(event)
	for p := range h.clients {
		p.enqueue(data)
	}
}
