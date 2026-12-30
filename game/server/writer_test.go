package server

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"
)

type stalledSocket struct {
	sent   chan string
	pinged chan struct{}
	closed chan struct{}
	done   chan struct{}
}

func startWriter(t *testing.T) (*stalledSocket, *peer, context.Context) {
	ctx, cancel := context.WithCancel(t.Context())
	p := &peer{queue: make(chan []byte), cancel: cancel}
	c := &stalledSocket{
		sent:   make(chan string),
		pinged: make(chan struct{}),
		closed: make(chan struct{}),
		done:   make(chan struct{}),
	}
	go func() {
		defer close(c.done)
		writeEvents(ctx, c, p)
	}()
	return c, p, ctx
}

func (s *stalledSocket) Write(ctx context.Context, _ websocket.MessageType, data []byte) error {
	select {
	case s.sent <- string(data):
		return nil
	case <-s.closed:
		return context.Canceled
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *stalledSocket) Ping(ctx context.Context) error {
	close(s.pinged)
	<-ctx.Done()
	return ctx.Err()
}

func (s *stalledSocket) CloseNow() error {
	close(s.closed)
	return nil
}

func TestWriteTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, p, ctx := startWriter(t)
		p.queue <- []byte("first")
		if <-c.sent != "first" {
			t.Fatal("missing first update")
		}
		time.Sleep(2 * writeTimeout)
		if ctx.Err() != nil {
			t.Fatal("expired while idle")
		}
		p.queue <- []byte("blocked")
		time.Sleep(writeTimeout - time.Millisecond)
		if ctx.Err() != nil {
			t.Fatal("expired early")
		}
		time.Sleep(time.Millisecond)
		synctest.Wait()
		if ctx.Err() == nil {
			t.Fatal("stuck write survived deadline")
		}
	})
}

func TestCancelBlockedWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, p, _ := startWriter(t)
		p.queue <- []byte("blocked")
		synctest.Wait()
		before := time.Now()
		p.cancel()
		<-c.done
		if time.Since(before) != 0 {
			t.Fatal("cancel waited for timeout")
		}
	})
}

func TestHeartbeatDoesNotBlockUpdates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, p, ctx := startWriter(t)
		<-c.pinged
		start := time.Now()
		p.queue <- []byte("tile")
		if <-c.sent != "tile" || time.Since(start) != 0 {
			t.Fatal("update delayed by ping")
		}
		time.Sleep(writeTimeout)
		synctest.Wait()
		if ctx.Err() == nil {
			t.Fatal("missing pong did not end connection")
		}
	})
}
