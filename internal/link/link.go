// SPDX-License-Identifier: GPL-3.0-or-later
// Follows JudoShiai, Copyright 2006-2023 Hannu Jokinen.

// Package link is the connection to JudoShiai that all the parts share.
package link

import (
	"context"
	"net"
	"strconv"
	"sync"
	"time"

	"judoshiaigo/internal/wire"
)

// WithPort adds JudoShiai's port to an address without one.
func WithPort(node string) string {
	if node == "" {
		return ""
	}
	if _, _, err := net.SplitHostPort(node); err == nil {
		return node
	}
	return net.JoinHostPort(node, strconv.Itoa(wire.Port))
}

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

// Link is one connection to JudoShiai. What is sent while it is down waits and goes out in order.
type Link struct {
	Sender  int32
	App     int32         // which of the programs we are
	Mat     int32         // a timer says which mat it is on
	Address func() string // empty until JudoShiai is found
	Got     func(wire.Message)
	Changed func(Light)
	// Up is what to send each time the connection is made, before what waits. May be nil.
	Up []wire.Message

	mu    sync.Mutex
	queue [][]byte
	kick  chan struct{}
}

// New makes a link. Run starts it.
func New(sender, app int32, address func() string, got func(wire.Message), changed func(Light), up ...wire.Message) *Link {
	return &Link{Sender: sender, App: app, Address: address, Got: got, Changed: changed, Up: up, kick: make(chan struct{}, 1)}
}

func (l *Link) Send(m wire.Message) bool {
	m.Sender = l.Sender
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

func (l *Link) Waiting() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.queue)
}

func (l *Link) Run(ctx context.Context) {
	light := Yellow
	set := func(n Light) {
		if n != light {
			light = n
			l.Changed(n)
		}
	}
	for ctx.Err() == nil {
		if addr := l.Address(); addr == "" {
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
func (l *Link) talk(ctx context.Context, conn net.Conn, addr string, up func()) {
	defer conn.Close()
	write := func(b []byte) bool {
		_ = conn.SetWriteDeadline(time.Now().Add(dialLimit))
		_, err := conn.Write(b)
		return err == nil
	}
	hello := wire.Encode(wire.Message{Type: wire.TypeDummy, Sender: l.Sender, App: l.App, Mat: l.Mat})
	if !write(hello) { // first, so that JudoShiai knows what to send here
		return
	}
	for _, m := range l.Up {
		m.Sender = l.Sender
		if !write(wire.Encode(m)) {
			return
		}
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
				if err == nil && m.Sender != l.Sender {
					l.Got(m)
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
			if l.Address() != addr {
				return
			}
		case <-tick.C:
			if !write(hello) {
				return
			}
		}
	}
}
