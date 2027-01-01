// SPDX-License-Identifier: GPL-3.0-or-later

package weigh

import (
	"errors"
	"sync"
	"testing"
	"time"

	"judoshiaigo/internal/serial"
	"judoshiaigo/internal/wire"
)

// What JudoWeight 4.4.2 showed on its button after each line, 2027-01-01. The lines came one after the other,
// so what is left of one is there when the next one comes.
func TestScaleReaderAsJudoWeight(t *testing.T) {
	type line struct{ say, shows string }
	for kind, lines := range map[int][]line{
		ScaleNormal: {{"65.35\r", "65.35"}, {"72,4 kg\r", "72.40"}, {"4.99\r", "72.40"}, {"5.00\r", "72.40"}, {"5.01\r", "5.01"}, {"299.99\r", "299.99"}, {"300\r", "299.99"},
			{"66.1k", "299.99"}, {"\r", "66.10"}, {"12 65.5\r", "66.10"}, {"ST,GS,+ 54.25 kg\r\n", "66.10"}, {"7.1239\r", "7.12"}, {"\x06", "7.12"}},
		ScaleStathmos: {{"65350\x1e", "65.35"}, {"72400\r", "65.35"}, {"\x1e", "72.40"}, {"5000\x1e", "72.40"}, {"5001\x1e", "5.00"}, {"299999\x1e", "299.99"}, {"300000\x1e", "299.99"},
			{"\x0271.5\x1e", "299.99"}, {"\x0261200\x03\x1e", "61.20"}, {"\x06", "61.20"}},
		ScaleAP1: {{"65,4k", "65.40"}, {"72.35\x04", "72.35"}, {"5.0k", "72.35"}, {"61.2\x03", "61.20"}, {"300k", "61.20"}, {"\x06", "61.20"}, {"\x06 58,3k", "58.30"}, {"5.01k", "5.01"},
			{"299.99k", "299.99"}, {"64.4\r", "299.99"}},
		ScaleMyWeight: {{"65.4kg", "65.40"}, {"72.35\r", "72.35"}, {"5.0kg", "72.35"}, {"61.2kg\r\n", "61.20"}, {"300kg", "61.20"}, {"\x06", "61.20"}, {"5.01k", "5.01"}, {"299.99\r", "299.99"},
			{"64,4kg", "64.40"}},
	} {
		r, shows := ScaleReader{Kind: kind}, "---"
		for _, l := range lines {
			for i := range len(l.say) {
				w, ok, reply := r.Read(l.say[i])
				if ok {
					shows = Text(w)
				}
				if (reply == 0x11) != (kind == ScaleAP1 && l.say[i] == 6) {
					t.Errorf("%d %q: replied %x", kind, l.say, reply)
				}
			}
			if shows != l.shows {
				t.Errorf("%d %q: %s, JudoWeight shows %s", kind, l.say, shows, l.shows)
			}
		}
		if want := map[int]byte{ScaleStathmos: 5, ScaleAP1: 5, ScaleMyWeight: 13}[kind]; r.Ask() != want {
			t.Errorf("%d asks with %x", kind, r.Ask())
		}
	}
}

// bench has scales that are plugged in and pulled out.
type bench struct {
	mu    sync.Mutex
	in    map[string]chan byte
	wrong error
	open  int
}

func (b *bench) plug(name string) chan byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	c := make(chan byte, 1000)
	b.in[name] = c
	return c
}

func (b *bench) pull(name string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	close(b.in[name])
	delete(b.in, name)
}

func (b *bench) Open(name string, baud int) (serial.Port, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.wrong != nil {
		return nil, b.wrong
	}
	if c := b.in[name]; c != nil && baud == 9600 {
		b.open++
		return &plug{b, c}, nil
	}
	return nil, serial.ErrMissing
}

type plug struct {
	b *bench
	c chan byte
}

func (p *plug) Read(b []byte) (int, error) {
	select {
	case c, ok := <-p.c:
		if !ok {
			return 0, errors.New("gone")
		}
		b[0] = c
		return 1, nil
	case <-time.After(5 * time.Millisecond):
		return 0, nil
	}
}
func (p *plug) Write(byte) error { return nil }
func (p *plug) Close()           { p.b.mu.Lock(); p.b.open--; p.b.mu.Unlock() }

func say(c chan byte, s string) {
	for i := range len(s) {
		c <- s[i]
	}
}

// Only a line with a number in it says that the scale is empty: not the end of a line that came in two parts, and no noise.
func TestScaleSaysEmpty(t *testing.T) {
	for _, l := range []struct {
		kind  int
		say   string
		empty bool
	}{{ScaleNormal, "0.00 kg\r", true}, {ScaleNormal, "  0.00 kg\r\n", true}, {ScaleNormal, "5.00\r", true}, {ScaleNormal, "5.01\r", false}, {ScaleNormal, "\r", false},
		{ScaleNormal, "400\r", false}, {ScaleStathmos, "\x020\x1e", true}, {ScaleStathmos, "\x1e", false}, {ScaleAP1, "\x01 0.00k", true}, {ScaleAP1, "\x06", false},
		{ScaleAP1, "65.4k\x04\x03", false}, {ScaleMyWeight, "0.00kg\r", true}, {ScaleMyWeight, "65.4kg\r", false}} {
		r, empty := ScaleReader{Kind: l.kind}, false
		for i := range len(l.say) {
			r.Read(l.say[i])
			empty = empty || r.Empty
		}
		if empty != l.empty {
			t.Errorf("%d %q: %v", l.kind, l.say, empty)
		}
	}
}

func TestEmptyScale(t *testing.T) {
	_, h, _ := setup(t)
	b := &bench{in: map[string]chan byte{}}
	one := station(t, h, "one")
	one.cable.open = b.Open
	if err := one.UseScale(true, Serial{"COM3", 1, ScaleNormal}); err != nil {
		t.Fatal(err)
	}
	c := b.plug("COM3")
	until(t, "found", func() bool { return one.View().Cable == "ok" })
	say(c, "65.35\r0.00\r70\r0.00\r")
	until(t, "as JudoWeight", func() bool { return one.View().Reading == 2 })
	time.Sleep(50 * time.Millisecond)
	if v := one.View(); v.Scale != "70.00" {
		t.Error("off: the last weight stays", v.Scale)
	}
	if err := h.Change(func(s *Settings) error { s.Empty = true; return nil }); err != nil {
		t.Fatal(err)
	}
	say(c, "0.00\r")
	until(t, "empty", func() bool { return one.View().Scale == "---" })
	if v := one.View(); v.Reading != 2 || v.Cable != "ok" {
		t.Error("nothing was weighed", v)
	}
	one.mu.Lock()
	kept := one.shown["70.00"]
	one.mu.Unlock()
	if !kept {
		t.Error("one may step off before OK, also with No manual edit")
	}
	say(c, "33.4\r")
	until(t, "the next one", func() bool { return one.View().Scale == "33.40" })
}

func TestCable(t *testing.T) {
	_, h, _ := setup(t)
	b := &bench{in: map[string]chan byte{}}
	one, two := station(t, h, "one"), station(t, h, "two")
	one.cable.open, two.cable.open, h.Desk.open = b.Open, b.Open, b.Open
	at := Serial{"COM3", 1, ScaleNormal}
	for _, wrong := range []Serial{{"/etc/passwd", 1, 0}, {"", 1, 0}, {"COM3", 5, 0}, {"COM3", 1, 4}, {"COM3", -1, 0}} {
		if one.UseScale(true, wrong) == nil {
			t.Error(wrong)
		}
	}
	if err := one.UseScale(true, at); err != nil {
		t.Fatal(err)
	}
	if h.Settings().Serial != at {
		t.Error("remembered for next time")
	}
	until(t, "missing", func() bool { return one.View().Cable == "missing" })
	c := b.plug("COM3")
	until(t, "found by itself", func() bool { return one.View().Cable == "ok" })
	say(c, "65.35\r")
	until(t, "the weight", func() bool { return one.View().Scale == "65.35" })
	n := one.View().Reading
	say(c, "65.35\r")
	until(t, "the same weight again", func() bool { return one.View().Reading == n+1 })
	if two.View().Scale != "---" || two.View().Cable != "" {
		t.Error("the other screen has no scale")
	}
	b.pull("COM3")
	until(t, "gone", func() bool { v := one.View(); return v.Cable == "missing" && v.Scale == "---" })
	c = b.plug("COM3")
	until(t, "back", func() bool { return one.View().Cable == "ok" })

	if err := two.UseScale(true, Serial{"com3", 1, ScaleNormal}); err != nil {
		t.Fatal(err)
	}
	until(t, "taken over", func() bool { return one.View().Cable == "taken" })
	b.plug("com3") // the same port to Windows
	until(t, "two has it", func() bool { return two.View().Cable == "ok" })
	if b.open != 1 {
		t.Error("open at the same time:", b.open)
	}
	_ = two.UseScale(false, at)
	if two.View().Cable != "" || b.open != 0 {
		t.Error("off is off")
	}
	_ = c
	if err := h.UseMain(true, at); err != nil || h.Settings().MainSerial != at {
		t.Fatal(err)
	}
	until(t, "the main program", func() bool { return h.Desk.View().State == "ok" })
	b.wrong = serial.ErrDenied
	_ = h.UseMain(true, at)
	until(t, "denied", func() bool { return h.Desk.View().State == "denied" })
	_ = h.UseMain(false, at)
}

func text(s string) *string { return &s }

func TestChange(t *testing.T) {
	d, h, _ := setup(t)
	s := station(t, h, "one")
	if _, err := s.Open("T-3", 0); err != errClosed {
		t.Fatal("off from the start", err)
	}
	_ = h.Change(func(x *Settings) error { x.Edit, x.Password = true, PasswordSum("secret"); return nil })
	if _, err := s.People("l"); err != errClosed {
		t.Fatal("the password first", err)
	}
	if s.Unlock("wrong") || !s.Unlock("secret") {
		t.Fatal("password")
	}
	hits, err := s.People("Låts")
	if err != nil || len(hits) == 0 {
		t.Fatal(hits, err)
	}
	f, err := s.Open("", hits[0].Index)
	if err != nil || *f.Is.Last != hits[0].Last {
		t.Fatal(f, err)
	}
	if _, err := s.Open("T-999", 0); err != errNobody {
		t.Error("nobody has that ID", err)
	}
	if f, err = s.Open("T-3", 0); err != nil || f.Index != 12 {
		t.Fatal(f, err)
	}
	was := d.Person(12) // someone else, meanwhile
	s.link.Send(wire.Message{Type: wire.TypeEditCompetitor, Edit: &wire.EditCompetitor{Operation: wire.OpSetWeight, Index: 12, Weight: 31000, Deleted: was.Deleted | 0x400 | wire.JudogiOK}})
	until(t, "weighed", func() bool { return d.Person(12).Weight == 31000 })
	if _, err := s.Save(11, Competitor{Last: text("Wrong")}); err != errNobody {
		t.Error("only the one in the form", err)
	}
	f, err = s.Save(12, Competitor{Club: text(" Nya klubben ")})
	if p := d.Person(12); err != nil || p.Club != "Nya klubben" || p.Weight != 31000 || p.Deleted != was.Deleted|0x400|wire.JudogiOK || p.Last != was.Last {
		t.Fatalf("%v %+v", err, p)
	}
	if _, err := s.Save(0, Competitor{First: text("Ada")}); err != errName {
		t.Error(err)
	}
	female := 2
	f, err = s.Save(0, Competitor{Last: text("Nykvist"), First: text("Ada"), Gender: &female, ID: text(`N"1`)})
	if err != nil || f.Index < 10 {
		t.Fatal(f, err)
	}
	if p := d.Person(f.Index); p.Last != "Nykvist" || p.Deleted != wire.Female || p.ID != "N1" || p.Visible != 1 {
		t.Errorf("%+v", p)
	}
	_ = h.Change(func(x *Settings) error { x.Password = PasswordSum("other"); return nil })
	if _, err := s.Open("T-3", 0); err != errClosed {
		t.Error("a new password", err)
	}
}

func TestPasswordIsNotGuessed(t *testing.T) {
	h, _ := NewHost("")
	sum := PasswordSum("secret")
	for range mostWrong {
		if h.Word("guess", sum) {
			t.Fatal()
		}
	}
	if h.Word("secret", sum) {
		t.Error("wait a minute")
	}
	if !h.Word("", 0) {
		t.Error("no password")
	}
}
