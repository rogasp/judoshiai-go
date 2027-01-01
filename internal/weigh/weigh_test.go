// SPDX-License-Identifier: GPL-3.0-or-later

package weigh

import (
	"net"
	"testing"
	"time"

	"judoshiaigo/internal/demo"
	"judoshiaigo/internal/wire"
)

func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for i := 0; i < 600; i++ {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("never: %s", what)
}

func setup(t *testing.T) (*demo.Shiai, *Host, net.Listener) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	d := demo.New()
	go d.Serve(l)
	h, _ := NewHost(t.TempDir())
	h.settings.Node = l.Addr().String()
	t.Cleanup(func() {
		l.Close()
		for _, s := range h.stations {
			s.stop()
		}
	})
	return d, h, l
}

func station(t *testing.T, h *Host, name string) *Station {
	s := h.Station(name)
	until(t, "green", func() bool { return s.View().Light == Green })
	return s
}

func TestWeighs(t *testing.T) {
	d, h, _ := setup(t)
	s := station(t, h, "one")
	s.Enter("T-3")
	until(t, "the name", func() bool { return s.View().Name == "Låtsasholm Milo, SWE/Judoklubben Mallen (4.kyu): U11-30" })
	if v := s.View(); v.Weight != "29.26" || v.Real != "29.26" || v.Busy {
		t.Fatalf("%+v", v)
	}
	if !s.OK("32,5", 2) || s.OK("32,5", 2) {
		t.Fatal("one OK, one weight")
	}
	until(t, "the answer", func() bool { return s.View().Answer != nil })
	if a := *s.View().Answer; a != (Seen{"Milo Låtsasholm", "Judoklubben Mallen/SWE", "32.50", "U11-34", true, 2, Label{"Milo", "Låtsasholm", "Judoklubben Mallen", "SWE"}}) {
		t.Fatalf("%+v", a)
	}
	if p := d.Person(12); p.Weight != 32500 || p.Deleted != 128|wire.JudogiNOK {
		t.Fatalf("%+v", p)
	}
}

func TestUnknownIDs(t *testing.T) {
	d, h, _ := setup(t)
	s := station(t, h, "one")
	s.Enter("T-1")
	until(t, "a name", func() bool { return s.View().Name != "?" })
	s.Enter("9999")
	if s.OK("40", 1) {
		t.Fatal("the athlete before must be forgotten")
	}
	until(t, "the answer", func() bool { return !s.View().Busy })
	if s.View().Name != "?" || s.OK("40", 1) {
		t.Fatal("a number that does not exist")
	}
	s.Enter("T-999")
	until(t, "the empty name", func() bool { return s.View().Name == " , / (): " })
	if s.OK("40", 1) || d.Person(10).Weight != 30000 {
		t.Fatal("nobody to weigh")
	}
}

// JudoShiai sends every answer to every scale.
func TestTwoStationsDoNotMix(t *testing.T) {
	d, h, _ := setup(t)
	a, b := station(t, h, "one"), station(t, h, "two")
	a.Enter("T-1")
	until(t, "a name", func() bool { return a.View().Name != "?" })
	before := a.View()
	b.Enter("T-999")
	until(t, "empty", func() bool { return b.View().Name == " , / (): " })
	b.Enter("T-1")
	until(t, "the same athlete", func() bool { return b.View().Serial == 4 })
	b.OK("31", 1)
	until(t, "the answer", func() bool { return b.View().Answer != nil })
	time.Sleep(50 * time.Millisecond)
	if a.View() != before {
		t.Fatalf("%+v", a.View())
	}
	if !a.OK("30.5", 0) {
		t.Fatal("still there")
	}
	until(t, "saved", func() bool { return d.Person(10).Weight == 30500 })
}

func TestWeightWaitsWhileJudoShiaiIsGone(t *testing.T) {
	d, h, l := setup(t)
	s := station(t, h, "one")
	s.Enter("T-2")
	until(t, "a name", func() bool { return s.View().Name != "?" })
	l.Close()
	until(t, "red", func() bool { return s.View().Light == Red })
	if !s.OK("29.9", 1) || s.View().Waiting != 1 {
		t.Fatal("must wait in line")
	}
	again, err := net.Listen("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	go d.Serve(again)
	until(t, "sent when it is back", func() bool { return d.Person(11).Weight == 29900 && s.View().Waiting == 0 && s.View().Answer != nil })
}

func TestLateAnswerIsYellow(t *testing.T) {
	d, h, _ := setup(t)
	s := station(t, h, "one")
	d.Silent = true
	s.Enter("T-1")
	if s.View().Light != Green {
		t.Fatal("too early")
	}
	until(t, "yellow", func() bool { return s.View().Light == Yellow })
}

func TestNotFoundYetIsYellow(t *testing.T) {
	h, _ := NewHost("")
	s := h.Station("one")
	defer s.stop()
	time.Sleep(30 * time.Millisecond)
	if s.View().Light != Yellow {
		t.Fatal(s.View().Light)
	}
}

func TestNoManual(t *testing.T) {
	d, h, _ := setup(t)
	s := station(t, h, "one")
	_ = h.Change(func(x *Settings) error { x.NoManual = true; return nil })
	s.Enter("T-1")
	until(t, "a name", func() bool { return s.View().Name != "?" })
	s.SetScale("31.20")
	s.SetScale("31.30") // it has moved on when OK is pressed
	if s.OK("28", 0) || !s.OK("31.20", 0) {
		t.Fatal("only what the scale says")
	}
	until(t, "saved", func() bool { return d.Person(10).Weight == 31200 })
}

func TestStationLimit(t *testing.T) {
	h, _ := NewHost("")
	for i := range MaxStations {
		defer h.Station(string(rune('a' + i))).stop()
	}
	if h.Station("one more") != nil {
		t.Fatal("too many")
	}
}

func TestScaleReader(t *testing.T) {
	for _, c := range []struct {
		kind int
		in   string
		want int
	}{{ScaleNormal, " 65.35 kg\r", 65350}, {ScaleNormal, "4.9\r", 0}, {ScaleNormal, "301\r", 0}, {ScaleStathmos, "\x0265350\x1e", 65350},
		{ScaleAP1, "\x01 65,4k", 65400}, {ScaleMyWeight, "65.4kg", 65400}, {ScaleNormal, "65.35k", 0}} {
		r, got := ScaleReader{Kind: c.kind}, 0
		for i := range len(c.in) {
			if w, ok, _ := r.Read(c.in[i]); ok {
				got = w
			}
		}
		if got != c.want {
			t.Errorf("%d %q: %d, want %d", c.kind, c.in, got, c.want)
		}
	}
	r := ScaleReader{Kind: ScaleAP1}
	if _, _, reply := r.Read(0x06); reply != 0x11 {
		t.Error("AP-1 waits for a sign to go on")
	}
}

func TestSearchByLastName(t *testing.T) {
	d, h, _ := setup(t)
	a, b := station(t, h, "one"), station(t, h, "two")
	if a.Search("mall") || a.Pick(14) {
		t.Fatal("off until the organiser turns it on")
	}
	_ = h.Change(func(x *Settings) error { x.Search = true; return nil })
	if a.Search("m") || !a.Search("mall") {
		t.Fatal("two letters")
	}
	until(t, "three", func() bool { f := a.View().Found; return f != nil && len(f.Hits) == 3 })
	if got := a.View().Found.Hits[0]; got != (Match{14, "Mallström", "Björn", "Dojo Påhittet/SWE", "U11-30"}) {
		t.Fatalf("%+v", got)
	}
	time.Sleep(30 * time.Millisecond)
	if b.View().Found != nil {
		t.Fatal("the other scale did not ask")
	}
	if !a.Pick(14) {
		t.Fatal("pick")
	}
	until(t, "Björn", func() bool { return a.View().Name == "Mallström Björn, SWE/Dojo Påhittet (6.kyu): U11-30" })
	if a.View().Found != nil || !a.OK("28.4", 1) {
		t.Fatal("as with an ID")
	}
	until(t, "saved", func() bool { return d.Person(14).Weight == 28400 && a.View().Answer != nil })
}

func TestPickedIsNeverSomeoneElse(t *testing.T) {
	_, h, _ := setup(t)
	s := station(t, h, "one")
	s.mu.Lock()
	s.savedID, s.picked, s.asked = "+14", 14, time.Now()
	s.mu.Unlock()
	s.got(wire.Message{Type: wire.TypeEditCompetitor, Edit: &wire.EditCompetitor{Index: 77, ID: "+14", Last: "Wrong"}})
	if s.View().Name != "?" || s.OK("40", 0) {
		t.Fatal(s.View().Name)
	}
}

func TestNoQuotationMarks(t *testing.T) {
	_, h, _ := setup(t)
	s := station(t, h, "one")
	s.Enter(`"`)
	if s.View().Serial != 0 {
		t.Fatal("nothing to ask for")
	}
	s.Enter(`T"-1`)
	until(t, "T-1", func() bool { return s.View().Name != "?" })
}

func TestOpenPagesHearOfNewSettings(t *testing.T) {
	_, h, _ := setup(t)
	s := station(t, h, "one")
	before := s.View().Rev
	_ = h.Change(func(x *Settings) error { x.Search = true; return nil })
	if s.View().Rev == before {
		t.Fatal("the same number")
	}
}

// A screen decides about the one it has just weighed, once, and only for a competition in this program.
func TestDecide(t *testing.T) {
	_, h, l := setup(t)
	type question struct{ about int32 }
	in, chosen := "U11-30", []any{}
	h.Placed = func(i int32) (string, bool, any, bool) {
		if in == "U11-34" {
			return in, true, nil, true
		}
		return in, true, question{i}, true
	}
	h.Decide = func(_ int32, q any, to string) error { chosen = append(chosen, q, to); in = to; return nil }
	weigh := func(s *Station, id string) {
		s.Enter(id)
		until(t, "the name", func() bool { return s.View().Name != "?" })
		if !s.OK("32,5", 0) {
			t.Fatal("OK")
		}
		until(t, "the answer", func() bool { return s.View().Answer != nil })
	}
	s := station(t, h, "one")
	weigh(s, "T-3")
	if s.View().Ask != nil || s.Decide("U11-34") == nil {
		t.Error("the competition is in another program")
	}
	h.Own = func() string { return l.Addr().String() }
	other := station(t, h, "two")
	weigh(s, "T-3")
	if v := s.View(); v.Ask != (question{12}) || v.Answer.Category != "U11-30" || !v.Answer.Moved {
		t.Errorf("%+v %+v", v, v.Answer)
	}
	if other.View().Ask != nil || other.Decide("U11-34") == nil {
		t.Error("a screen that has weighed nobody")
	}
	if err := s.Decide("U11-34"); err != nil || len(chosen) != 2 || chosen[0] != (question{12}) || s.View().Answer.Category != "U11-34" {
		t.Error(err, chosen)
	}
	if s.View().Ask != nil || s.Decide("U11-30") == nil {
		t.Error("twice")
	}
	in = "U11-30"
	weigh(s, "T-3")
	s.Enter("T-1")
	if s.View().Ask != nil || s.Decide("U11-34") == nil {
		t.Error("the one before")
	}
}
