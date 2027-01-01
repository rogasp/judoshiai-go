// SPDX-License-Identifier: GPL-3.0-or-later

package timer

import (
	"encoding/json"
	"errors"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"judoshiaigo/internal/demo"
	"judoshiaigo/internal/wire"
)

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 400 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("never:", what)
}

func setup(t *testing.T) (*Host, *demo.Shiai, string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := demo.New()
	go s.Serve(l)
	t.Cleanup(func() { l.Close() })
	h := New(t.Context(), func() string { return l.Addr().String() })
	at := ""
	h.Open = func(int) (Listener, int, error) {
		out, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, 0, err
		}
		at = out.Addr().String()
		return out, out.Addr().(*net.TCPAddr).Port, nil
	}
	_, stop := h.Watch()
	t.Cleanup(stop)
	if _, err := h.Take(1, "one", "", false); err != nil {
		t.Fatal(err)
	}
	eventually(t, "a match", func() bool { v, _ := h.View(1, "one"); return v.Next != nil })
	return h, s, at
}

func report(h *Host, id string, epoch int, seq int64, change func(*State), said Said) error {
	v, _ := h.View(1, "nobody")
	s := State{Cur: *v.Next, Total: 120, Pins: [4]float64{0, 5, 10, 20}}
	if change != nil {
		change(&s)
	}
	raw, _ := json.Marshal(s)
	return h.Report(Report{Mat: 1, ID: id, Epoch: epoch, Seq: seq, State: raw, Said: said})
}

func TestOneRunsTheClock(t *testing.T) {
	h, _, _ := setup(t)
	if _, err := h.Take(1, "two", "", false); !errors.Is(err, ErrTaken) {
		t.Error(err)
	}
	if err := report(h, "one", 1, 5, func(s *State) { s.El = 7 }, Said{}); err != nil {
		t.Error(err)
	}
	if err := report(h, "one", 1, 4, func(s *State) { s.El = 3 }, Said{}); err != nil {
		t.Error("late, but no harm", err)
	}
	if v, _ := h.View(1, "two"); v.Seq != 5 || v.State == nil || v.Yours || !v.Owned {
		t.Error(v)
	}
	if v, _ := h.View(1, "one"); v.State != nil || !v.Yours {
		t.Error("the one that runs it knows best", v)
	}
	v, err := h.Take(1, "two", "", true)
	if err != nil || v.Epoch != 2 || v.State == nil {
		t.Error(v, err)
	}
	if err := report(h, "one", 1, 9, nil, Said{}); !errors.Is(err, ErrTaken) {
		t.Error(err)
	}
	// Loaded again: a new name, but the one before had it.
	if v, err = h.Take(1, "three", "two", false); err != nil || v.Epoch != 3 {
		t.Error(v, err)
	}
	if err := h.Leave(1, "two"); err != nil || !h.Owned(1) {
		t.Error("only the one that has it can leave it")
	}
	if h.Leave(1, "three"); h.Owned(1) {
		t.Error("left")
	}
	if _, err := h.Take(21, "one", "", false); !errors.Is(err, ErrMat) {
		t.Error(err)
	}
}

func TestResultOnce(t *testing.T) {
	h, s, _ := setup(t)
	v, _ := h.View(1, "one")
	r := wire.Result{Category: v.Next.Category, Number: v.Next.Number, Seconds: 61, WhiteScore: 0x10000}
	for range 3 {
		if err := h.Result(1, "one", "r1", false, r); err != nil {
			t.Error(err)
		}
	}
	eventually(t, "the next match", func() bool {
		n, _ := h.View(1, "one")
		return n.Next.Number != r.Number || n.Next.Category != r.Category
	})
	r.Tatami = 1
	if len(s.Results) != 1 || s.Results[0] != r {
		t.Error(s.Results)
	}
	if err := h.Result(1, "two", "r2", false, r); !errors.Is(err, ErrTaken) {
		t.Error(err)
	}
	if err := h.Result(1, "two", "r2", true, r); err != nil {
		t.Error(err)
	}
}

func TestResultAgainWhenLost(t *testing.T) {
	h, _, _ := setup(t)
	now := time.Now()
	h.mu.Lock()
	h.now = func() time.Time { return now }
	n := *h.mats[1].next
	h.mats[1].result, h.mats[1].sent = &wire.Result{Tatami: 1, Category: n.Category, Number: n.Number, BlueScore: 0x10000}, now
	h.mu.Unlock()
	h.got(wire.Message{Next: &n})
	if h.mats[1].result == nil || !h.mats[1].sent.Equal(now) {
		t.Error("too early")
	}
	later := now.Add(15 * time.Second)
	h.now = func() time.Time { return later }
	h.got(wire.Message{Next: &n})
	if !h.mats[1].sent.Equal(later) {
		t.Error("not sent again")
	}
	n2 := n
	n2.Number++
	h.got(wire.Message{Next: &n2})
	if h.mats[1].result != nil {
		t.Error("JudoShiai has it")
	}
}

type heard struct {
	labels chan wire.Label
	conn   net.Conn
}

func hear(t *testing.T, at string) heard {
	t.Helper()
	c, err := net.Dial("tcp", at)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	h := heard{make(chan wire.Label, 1000), c}
	go func() {
		defer close(h.labels)
		var d wire.Decoder
		buf := make([]byte, 4096)
		for {
			n, err := c.Read(buf)
			d.Feed(buf[:n], func(m wire.Message, err error) {
				if err == nil {
					h.labels <- *m.Label
				}
			})
			if err != nil {
				return
			}
		}
	}()
	return h
}

func (h heard) until(t *testing.T, num int32, ok func(wire.Label) bool) {
	t.Helper()
	for {
		select {
		case l, open := <-h.labels:
			if !open {
				t.Fatal("hung up, waiting for", num)
			}
			if l.Num == num && (ok == nil || ok(l)) {
				return
			}
		case <-time.After(3 * time.Second):
			t.Fatal("never heard", num)
		}
	}
}

func TestWhatOthersHear(t *testing.T) {
	h, _, at := setup(t)
	a := hear(t, at)
	n := h.mats[1].next
	_ = report(h, "one", 1, 1, nil, Said{})
	// It is let in when it has heard this. One who comes later does not hear what has begun.
	a.until(t, wire.LabelMessage, func(l wire.Label) bool { return l.Names[1] == wire.Cut(n.Blue1, 48) })
	_ = report(h, "one", 1, 2, func(s *State) { s.Screen = "show" }, Said{})
	a.until(t, wire.LabelStartCompetitors, func(l wire.Label) bool { return l.Text == wire.Cut(n.Blue1, 64) })
	_ = report(h, "one", 1, 3, func(s *State) { s.Run, s.El = true, 1.5; s.Pts[1] = [5]int32{0, 1, 0, 2, 0} }, Said{})
	a.until(t, wire.LabelPoints, func(l wire.Label) bool { return l.Numbers == [10]int32{0, 0, 0, 0, 0, 0, 1, 0, 2, 0} })
	a.until(t, wire.LabelTime, func(l wire.Label) bool { return l.Numbers[0] == 1 && l.Numbers[1] == 5 && l.Numbers[2] == 9 })
	a.until(t, wire.LabelTime, func(l wire.Label) bool { return l.Numbers[2] == 8 }) // runs on without a word from the page
	_ = report(h, "one", 1, 4, func(s *State) { s.Hold, s.Run, s.Hel, s.Who, s.Score = true, true, 6, 1, 2 }, Said{Text: "Points going to white"})
	a.until(t, wire.LabelHoldColour, func(l wire.Label) bool { return l.Numbers == [10]int32{holdFirst, 2, 1} })
	a.until(t, wire.LabelHoldColour, func(l wire.Label) bool { return l.Numbers == [10]int32{holdDark, 2, 1} })

	_ = report(h, "one", 1, 5, func(s *State) { s.Screen = "ask" }, Said{Winner: 2, Big: "IPPON"})
	a.until(t, wire.LabelStartWinner, func(l wire.Label) bool { return l.Winner == 2 })

	// Sides switched: the first on the board is the second in the match.
	_ = report(h, "one", 1, 6, func(s *State) { s.Screen, s.Switched = "ask", true }, Said{Winner: 1})
	a.until(t, wire.LabelStartWinner, func(l wire.Label) bool {
		return l.Winner == 1 && strings.Split(l.Text, "\t")[0] == strings.Split(n.White1, "\t")[0]
	})

	// One who comes later hears only how it is now.
	b := hear(t, at)
	var got []int32
	b.until(t, wire.LabelRunColour, func(l wire.Label) bool { got = append(got, l.Num); return true })
	if !slices.IsSorted(got) || slices.Contains(got, wire.LabelStartCompetitors) {
		t.Error(got)
	}
	_ = report(h, "one", 1, 7, nil, Said{})
	b.until(t, wire.LabelStopWinner, nil)
}

func TestNobodyIsWaitedFor(t *testing.T) {
	h, _, at := setup(t)
	deaf, err := net.Dial("tcp", at) // never reads
	if err != nil {
		t.Fatal(err)
	}
	defer deaf.Close()
	_ = deaf.(*net.TCPConn).SetReadBuffer(1024)
	all := []heard{hear(t, at), hear(t, at), hear(t, at)}
	_ = report(h, "one", 1, 1, nil, Said{})
	all[0].until(t, wire.LabelTime, nil)
	fifth := hear(t, at)
	if _, open := <-fifth.labels; open {
		t.Error("a JudoTimer takes four")
	}
	longest := time.Duration(0) // one that waits for the deaf one takes seconds, whatever the speed of the computer
	for i := range int64(3000) {
		start := time.Now()
		if err := report(h, "one", 1, 2+i, func(s *State) { s.Pts[0][3] = int32(i) % 90 }, Said{}); err != nil {
			t.Fatal(err)
		}
		longest = max(longest, time.Since(start))
	}
	if longest > time.Second {
		t.Error("the clock was held up", longest)
	}
	_ = report(h, "one", 1, 9000, func(s *State) { s.Pts[0][3] = 99 }, Said{})
	all[2].until(t, wire.LabelPoints, func(l wire.Label) bool { return l.Numbers[3] == 99 })
}

func TestSeconds(t *testing.T) {
	for _, c := range []struct {
		total, el float64
		want      int32
	}{{120, 0, 120}, {120, 0.05, 120}, {120, 1, 119}, {120, 119.95, 1}, {120, 120, 0}, {0, 0, 0}, {0, 61.2, 61}, {10000, 0, 10000}} {
		if got := seconds(c.total, c.el); got != c.want {
			t.Error(c, got)
		}
	}
}
