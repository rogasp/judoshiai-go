// SPDX-License-Identifier: GPL-3.0-or-later

package judogi

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"

	"judoshiaigo/internal/demo"
	"judoshiaigo/internal/link"
	"judoshiaigo/internal/wire"
)

func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("never: " + what)
}

var all = []int{1, 2, 3}

func setup(t *testing.T, touch bool, screens ...string) (*demo.Shiai, *Host) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	d := demo.New()
	go d.Serve(l)
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(func() { stop(); l.Close() })
	h := New(func() string { return l.Addr().String() })
	h.Allowed = func() Extras { return Extras{Touch: touch} }
	go h.Run(ctx)
	time.Sleep(50 * time.Millisecond)
	if light, _ := h.board.Light(); light == link.Green {
		t.Error("connected before a page is open")
	}
	for _, s := range screens {
		_, leave, err := h.Watch(s)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(leave)
	}
	until(t, "names", func() bool {
		v := h.View("a")
		for _, m := range v.Mats[:3] {
			if len(m) != 3 || m[0].Blue == nil || m[0].Blue.Last == "" || m[0].White == nil || m[0].White.Last == "" {
				return false
			}
		}
		return v.Light == link.Green
	})
	return d, h
}

func do(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestTwoScreens(t *testing.T) {
	t.Parallel()
	d, h := setup(t, false, "a", "b")
	m := h.View("a").Mats[0][0]
	id := d.ID(m.Blue.Index)
	do(t, h.Enter("a", id, all))
	until(t, "the name", func() bool { return h.View("a").What == Known })
	v := h.View("a")
	if v.Index != m.Blue.Index || v.Name != m.Blue.Last+" "+m.Blue.First || v.Judogi != 0 {
		t.Errorf("%+v", v)
	}
	if b := h.View("b"); b.Index != 0 || b.What != Nobody {
		t.Errorf("the other screen: %+v", b)
	}
	if sent, _ := h.Set("b", m.Blue.Index, true); sent {
		t.Error("the other screen has chosen nobody")
	}
	if sent, err := h.Set("a", m.Blue.Index, true); !sent || err != nil {
		t.Error(sent, err)
	}
	until(t, "green on both", func() bool { return h.View("b").Mats[0][0].Blue.Judogi == 1 })
	if v := h.View("a"); v.Index != 0 || v.What != Nobody {
		t.Errorf("%+v", v)
	}
	do(t, h.Enter("b", id, all))
	until(t, "a green name", func() bool { return h.View("b").Judogi == 1 })
	if _, err := h.Set("b", m.Blue.Index, false); err != nil {
		t.Error(err)
	}
	until(t, "red", func() bool { return h.View("a").Mats[0][0].Blue.Judogi == 2 })
	if d.Finish(1); h.board.Again() {
		until(t, "the next match", func() bool { return h.View("a").Mats[0][0].Label != m.Label })
	}
}

func TestNotSoonAndUnknown(t *testing.T) {
	t.Parallel()
	_, h := setup(t, false, "a")
	do(t, h.Enter("a", "T-1", all))
	until(t, "not soon", func() bool { return h.View("a").What == NotSoon })
	m := h.View("a").Mats[1][0].Blue
	do(t, h.Enter("a", wireID(m.Index), []int{1, 3})) // on a mat that this screen does not show
	until(t, "answered", func() bool { return h.View("a").What == NotSoon })
	for _, id := range []string{"999", "T-999", "nobody"} {
		was := h.View("a").Serial
		do(t, h.Enter("a", id, all))
		until(t, "answered", func() bool { return h.View("a").Serial == was+2 })
		if v := h.View("a"); v.What != Nobody || v.Index != 0 {
			t.Errorf("%s: %+v", id, v)
		}
	}
	// An empty answer to somebody else first, and then ours.
	h.mu.Lock()
	h.screens["a"].id, h.screens["a"].asked = "T-500", time.Now()
	h.mu.Unlock()
	h.got(wire.EditCompetitor{})
	h.got(wire.EditCompetitor{Index: m.Index, ID: "T-500", Last: "X"})
	if v := h.View("a"); v.Index != m.Index {
		t.Errorf("%+v", v)
	}
	// Nobody is left from before when the next one is asked for.
	do(t, h.Enter("a", "999", all))
	if sent, _ := h.Set("a", m.Index, true); sent {
		t.Error("marked the one before")
	}
}

func wireID(index int32) string { return "+" + strconv.Itoa(int(index)) }

func TestTouch(t *testing.T) {
	t.Parallel()
	_, off := setup(t, false, "a")
	p := off.View("a").Mats[2][0].White
	if off.Pick("a", p.Index, all) == nil {
		t.Error("it is off")
	}
	_, h := setup(t, true, "a")
	p = h.View("a").Mats[2][0].White
	do(t, h.Pick("a", p.Index, all))
	if v := h.View("a"); v.Index != p.Index || v.What != Known {
		t.Errorf("%+v", v)
	}
	do(t, h.Pick("a", p.Index, []int{1}))
	if v := h.View("a"); v.Index != 0 || v.What != NotSoon {
		t.Errorf("%+v", v)
	}
	do(t, h.Enter("a", p.Last+" "+p.First, all))
	if v := h.View("a"); v.Index != p.Index {
		t.Errorf("%+v", v)
	}
	if _, err := h.Set("a", p.Index, true); err != nil {
		t.Error(err)
	}
	until(t, "green", func() bool { return h.View("a").Mats[2][0].White.Judogi == 1 })
	do(t, h.Enter("a", "nobody", all))
	until(t, "unknown", func() bool { return h.View("a").What == Unknown })
	until(t, "several", func() bool {
		_ = h.Enter("a", "al", all)
		return h.View("a").What == Several && len(h.View("a").Hits) > 1
	})
}
