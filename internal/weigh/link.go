// SPDX-License-Identifier: GPL-3.0-or-later
// Follows JudoShiai, Copyright 2006-2023 Hannu Jokinen.

package weigh

import (
	"context"
	"net"
	"sync"
	"time"

	"judoshiaigo/internal/wire"
)

// Light is the status lamp.
type Light string

const (
	Green  Light = "ok"
	Yellow Light = "wait" // looking for JudoShiai, or an answer is late
	Red    Light = "down"
)

const (
	helloEvery = 4 * time.Second // JudoWeight's own rhythm
	retryAfter = time.Second
	dialLimit  = 3 * time.Second
	queueLimit = 2000
)

// link is one connection to JudoShiai. What is sent while it is down waits and goes out in order.
type link struct {
	sender  int32
	address func() string // empty until JudoShiai is found
	got     func(wire.Message)
	changed func(Light)

	mu    sync.Mutex
	queue [][]byte
	kick  chan struct{}
}

func (l *link) send(m wire.Message) bool {
	m.Sender = l.sender
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.queue) >= queueLimit {
		return false
	}
	l.queue = append(l.queue, wire.Encode(m))
	select {
	case l.kick <- struct{}{}:
	default:
	}
	return true
}

func (l *link) waiting() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.queue)
}

func (l *link) run(ctx context.Context) {
	light := Yellow
	set := func(n Light) {
		if n != light {
			light = n
			l.changed(n)
		}
	}
	for ctx.Err() == nil {
		if addr := l.address(); addr == "" {
			set(Yellow)
		} else if conn, err := (&net.Dialer{Timeout: dialLimit}).DialContext(ctx, "tcp", addr); err != nil {
			set(Red)
		} else {
			l.talk(ctx, conn, addr, func() { set(Green) })
			set(Red)
		}
		select {
		case <-ctx.Done():
		case <-time.After(retryAfter):
		}
	}
}

// talk runs until the connection breaks or the address is changed.
func (l *link) talk(ctx context.Context, conn net.Conn, addr string, up func()) {
	defer conn.Close()
	write := func(b []byte) bool {
		_ = conn.SetWriteDeadline(time.Now().Add(dialLimit))
		_, err := conn.Write(b)
		return err == nil
	}
	hello := wire.Encode(wire.Message{Type: wire.TypeDummy, Sender: l.sender, App: wire.AppWeight})
	if !write(hello) { // first, so that JudoShiai knows what to send here
		return
	}
	up()
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		var d wire.Decoder
		buf := make([]byte, 4096)
		for {
			n, err := conn.Read(buf)
			d.Feed(buf[:n], func(m wire.Message, err error) {
				if err == nil && m.Sender != l.sender {
					l.got(m)
				}
			})
			if err != nil {
				return
			}
		}
	}()
	tick := time.NewTicker(helloEvery)
	defer tick.Stop()
	look := time.NewTicker(200 * time.Millisecond)
	defer look.Stop()
	for {
		for {
			l.mu.Lock()
			var next []byte
			if len(l.queue) > 0 {
				next = l.queue[0]
			}
			l.mu.Unlock()
			if next == nil {
				break
			}
			if !write(next) { // it stays first in the queue
				return
			}
			l.mu.Lock()
			l.queue = l.queue[1:]
			l.mu.Unlock()
		}
		select {
		case <-ctx.Done():
			return
		case <-closed:
			return
		case <-l.kick:
		case <-look.C:
			if l.address() != addr {
				return
			}
		case <-tick.C:
			if !write(hello) {
				return
			}
		}
	}
}
