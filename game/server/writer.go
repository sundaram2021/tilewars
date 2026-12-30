package server

import (
	"context"
	"time"

	"github.com/coder/websocket"
)

type eventSocket interface {
	Write(context.Context, websocket.MessageType, []byte) error
	Ping(context.Context) error
	CloseNow() error
}

const writeTimeout = 5 * time.Second

func writeEvents(ctx context.Context, c eventSocket, p *peer) {
	defer p.cancel()
	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()

	// Closing the socket interrupts a blocked write. Register cancellation once per connection.
	stop := context.AfterFunc(ctx, func() { _ = c.CloseNow() })
	defer stop()
	writeCtx := context.WithoutCancel(ctx)
	var timer *time.Timer
	for {
		var data []byte
		select {
		case <-ctx.Done():
			return
		case data = <-p.queue:
		case data = <-p.presence:
		case <-heartbeat.C:
			go ping(ctx, c, p)
			continue
		}
		if ctx.Err() != nil {
			return
		}
		if timer == nil {
			timer = time.AfterFunc(writeTimeout, p.cancel)
		} else {
			timer.Reset(writeTimeout)
		}
		err := c.Write(writeCtx, websocket.MessageText, data)
		if !timer.Stop() || err != nil {
			return
		}
	}
}

func ping(ctx context.Context, c eventSocket, p *peer) {
	deadline, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	if c.Ping(deadline) != nil {
		p.cancel()
	}
}
