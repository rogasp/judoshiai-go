// SPDX-License-Identifier: GPL-3.0-or-later
// Follows judotimer/main.c and common/ip.c in JudoShiai, Copyright 2006-2026 Hannu Jokinen.

package timer

import (
	"cmp"
	"fmt"
	"log"
	"math"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	"judoshiaigo/internal/wire"
)

const (
	listeners = 4 // as many as a JudoTimer takes
	behind    = 400
	look      = 100 * time.Millisecond
	blink     = 500 * time.Millisecond

	// The states of a hold, for LabelHoldColour.
	holdNo      = 0
	holdYes     = 1
	holdDark    = 2 // the dark half of the blinking
	holdFirst   = 3
	holdSecond  = 4
	holdUnknown = 5
)

// Listener is where other programs come in.
type Listener = net.Listener

// labels tells other programs what a clock shows, the way a JudoTimer tells its second displays.
type labels struct {
	port  int
	wake  chan struct{}
	joins chan net.Conn
	last  map[int32]wire.Label
	out   map[*outlet]struct{}
	gone  chan *outlet
}

type outlet struct {
	conn net.Conn
	send chan []byte
}

// open lets programs listen to a mat, from the first time a screen runs its clock. The caller holds
// the lock. That it cannot be done must never stop the clock.
func (h *Host) open(n int, t *mat) {
	if h.Open == nil || t.out != nil {
		return
	}
	l, port, err := h.Open(n)
	if err != nil {
		log.Printf("mat %d: other programs cannot listen to the clock: %v", n, err)
		return
	}
	t.out = &labels{port: port, wake: make(chan struct{}, 1), joins: make(chan net.Conn), last: map[int32]wire.Label{},
		out: map[*outlet]struct{}{}, gone: make(chan *outlet)}
	go func() {
		<-h.ctx.Done()
		l.Close()
	}()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			select {
			case t.out.joins <- c:
			case <-h.ctx.Done():
				c.Close()
				return
			}
		}
	}()
	go h.serve(n, t.out)
}

func (o *labels) kick() {
	select {
	case o.wake <- struct{}{}:
	default:
	}
}

func (h *Host) serve(n int, o *labels) {
	tick := time.NewTicker(look)
	defer tick.Stop()
	for {
		select {
		case <-h.ctx.Done():
			for c := range o.out {
				close(c.send)
			}
			return
		case c := <-o.joins:
			o.join(n, c, h.ctx.Done())
			continue
		case c := <-o.gone:
			o.drop(c)
			continue
		case <-o.wake:
		case <-tick.C:
		}
		h.mu.Lock()
		t := &h.mats[n]
		var now []wire.Label
		if t.raw != nil {
			now = show(t.state, t.said, h.now().Sub(t.at).Seconds(), h.now())
		}
		h.mu.Unlock()
		for _, l := range o.changed(now) {
			b := wire.Encode(wire.Message{Type: wire.TypeLabel, Sender: int32(n), Label: &l})
			for c := range o.out {
				select {
				case c.send <- b:
				default: // it does not listen: the clock waits for nobody
					o.drop(c)
				}
			}
		}
	}
}

// changed gives what is new since the last time, and remembers it.
func (o *labels) changed(now []wire.Label) []wire.Label {
	var out []wire.Label
	is := map[int32]bool{}
	for _, l := range now {
		is[l.Num] = true
		if was, ok := o.last[l.Num]; !ok || was != l {
			out = append(out, l)
		}
	}
	// Something shown for a while has ended. Then the start of it is forgotten, and the other way
	// round: one who comes later is told only how it is.
	for _, start := range []int32{wire.LabelStartBig, wire.LabelStartCompetitors, wire.LabelStartWinner} {
		_, was := o.last[start]
		if was && !is[start] {
			delete(o.last, start)
			out = append(out, wire.Label{Num: start + 1})
		}
		if is[start] {
			delete(o.last, start+1)
		}
	}
	for _, l := range out {
		o.last[l.Num] = l
	}
	return out
}

func (o *labels) join(n int, conn net.Conn, done <-chan struct{}) {
	if len(o.out) >= listeners {
		conn.Close()
		return
	}
	c := &outlet{conn: conn, send: make(chan []byte, behind)}
	o.out[c] = struct{}{}
	all := make([]wire.Label, 0, len(o.last))
	for _, l := range o.last {
		all = append(all, l)
	}
	slices.SortFunc(all, func(a, b wire.Label) int { return cmp.Compare(a.Num, b.Num) })
	for _, l := range all {
		c.send <- wire.Encode(wire.Message{Type: wire.TypeLabel, Sender: int32(n), Label: &l})
	}
	leave := func() {
		conn.Close()
		select {
		case o.gone <- c:
		case <-done:
		}
	}
	go func() { // what it says is of no interest, only that it is still there
		buf := make([]byte, 512)
		for {
			if _, err := conn.Read(buf); err != nil {
				leave()
				return
			}
		}
	}()
	go func() {
		defer conn.Close()
		for b := range c.send {
			_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, err := conn.Write(b); err != nil {
				return // the reader sees that it is closed
			}
		}
	}()
}

func (o *labels) drop(c *outlet) {
	if _, ok := o.out[c]; ok {
		delete(o.out, c)
		close(c.send)
	}
}

// show is everything a JudoTimer would have told about this state, age seconds later.
func show(s State, said Said, age float64, now time.Time) []wire.Label {
	el, hel := s.El, s.Hel
	if s.Run {
		if el += age; s.Total > 0 {
			el = min(el, s.Total)
		}
		if s.Hold {
			hel = min(hel+age, max(s.Pins[3], hel))
		}
	}
	bit := func(b bool) int32 {
		if b {
			return 1
		}
		return 0
	}
	t, o := seconds(s.Total, el), int32(hel+1e-6)
	who, pts := int32(holdNo), int32(0)
	if s.Hold {
		who, pts = holdYes, s.Score
		if s.Score >= 2 {
			who = holder(s.Who, now)
		}
	} else if len(s.Wait) > 0 {
		w := s.Wait[len(s.Wait)-1]
		who, pts = holder(w.Who, now), w.Score
	}
	var points [10]int32
	copy(points[:5], s.Pts[0][:])
	copy(points[5:], s.Pts[1][:])
	flags := int32(0)
	if s.Rest {
		flags = s.Flags
	}
	c := s.Cur
	out := []wire.Label{
		{Num: wire.LabelComment, Text: said.Text},
		{Num: wire.LabelRunColour, Numbers: [10]int32{bit(s.Run), bit(s.Rest)}},
		{Num: wire.LabelHoldColour, Numbers: [10]int32{who, pts, bit(s.Hold)}},
		{Num: wire.LabelHold, Numbers: [10]int32{o / 10, o % 10}},
		{Num: wire.LabelScore, XAlign: pts},
		{Num: wire.LabelPoints, Numbers: points},
		{Num: wire.LabelTime, Numbers: [10]int32{t / 60, t % 60 / 10, t % 10, bit(s.Rest), flags}},
	}
	last := func(name string) string { return strings.SplitN(name, "\t", 2)[0] }
	if c.Tatami != 0 {
		out = append(out,
			wire.Label{Num: wire.LabelMessage, XAlign: c.Flags, Round: c.Round, Names: [6]string{c.Cat1, c.Blue1, c.White1, c.Cat2, c.Blue2, c.White2}},
			wire.Label{Num: wire.LabelLastNames, Text: last(c.Blue1), Text2: last(c.White1), Text3: c.Cat1})
	}
	if said.Big != "" {
		out = append(out, wire.Label{Num: wire.LabelStartBig, Text: said.Big})
	}
	switch s.Screen {
	case "show":
		out = append(out, wire.Label{Num: wire.LabelStartCompetitors, Text: c.Blue1, Text2: c.White1, Text3: c.Cat1, Round: c.Round})
	case "ask":
		name := c.White1 // also when nobody has won
		if said.Winner == 1 && !s.Switched || said.Winner == 2 && s.Switched {
			name = c.Blue1
		}
		p := append(strings.Split(name, "\t"), "", "")
		text := p[0] + "\t" + p[1] + "\t\t"
		if said.Hikiwake != "" {
			text = said.Hikiwake + "\t\t\t"
		}
		out = append(out, wire.Label{Num: wire.LabelStartWinner, Text: text, Text2: c.Cat1, Winner: byte(said.Winner)})
	}
	return out
}

func holder(who int32, now time.Time) int32 {
	if now.UnixNano()/int64(blink)%2 == 1 {
		return holdDark
	}
	switch who {
	case 1:
		return holdFirst
	case 2:
		return holdSecond
	}
	return holdUnknown
}

// seconds is what the clock says: engine.js has the same.
func seconds(total, el float64) int32 {
	switch {
	case el == 0:
		return int32(total)
	case total == 0:
		return int32(el + 1e-6)
	}
	t := int32(math.Max(0, total-el+0.9+1e-6))
	if t == 0 && total > el+1e-6 {
		t = 1
	}
	return t
}

// Ports opens JudoTimer's own port for the first mat, and one of the next for each mat after that: a
// JudoTimer has one mat, we can have them all.
func Ports(ip string) func(int) (Listener, int, error) {
	return func(int) (Listener, int, error) {
		var err error
		for port := wire.LabelPort; port <= wire.LabelPort+Mats; port++ {
			var l net.Listener
			if l, err = net.Listen("tcp", net.JoinHostPort(ip, strconv.Itoa(port))); err == nil {
				return l, port, nil
			}
		}
		return nil, 0, err
	}
}

// Owned tells if a screen runs the clock of a mat.
func (h *Host) Owned(n int) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	t, err := h.mat(n)
	return err == nil && t.owner != ""
}

// Announce lists the clocks as a JudoTimer names itself on the network. Only the one on JudoTimer's
// own port may look like a JudoTimer: the others would be taken for that one by programs that do not
// know about more than one mat at an address.
func (h *Host) Announce() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for n := range h.mats {
		if t := &h.mats[n]; t.out == nil || t.raw == nil {
			continue
		} else if t.out.port == wire.LabelPort {
			out = append(out, fmt.Sprintf("JudoTimer tatami=%d master/4.4.2", n))
		} else {
			out = append(out, fmt.Sprintf("JudoTimer tatami=%d port=%d/4.4.2", n, t.out.port))
		}
	}
	return out
}
