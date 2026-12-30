// SPDX-License-Identifier: GPL-3.0-or-later

package info

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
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

func setup(t *testing.T, allowed Extras) (*demo.Shiai, *Board) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	d := demo.New()
	go d.Serve(l)
	web := httptest.NewServer(d.Web())
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(func() { stop(); l.Close(); web.Close() })
	b := New(func() string { return l.Addr().String() })
	b.Allowed, b.Web = func() Extras { return allowed }, func() string { return web.URL }
	go b.Run(ctx)
	return d, b
}

func known(b *Board) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	for t := range b.mats[:3] {
		for _, s := range b.mats[t] {
			if !s.have {
				return false
			}
			for _, n := range []int32{category(s.Match), s.Blue, s.White} {
				if _, ok := b.names[n]; !ok && s.Number < noMatch {
					return false
				}
			}
		}
	}
	return true
}

func TestBoardAsInJudoInfo(t *testing.T) {
	d, b := setup(t, Extras{})
	until(t, "all the names", func() bool { return known(b) })
	v := b.View()
	if v.Light != link.Green || len(v.Mats) != 3 || len(v.Mats[0].Rows) != 10 || !v.Mats[0].Live {
		t.Fatalf("%+v", v)
	}
	r := v.Mats[0].Rows
	if r[0].Label != "U11F-32 #2" || r[0].Blue.Last != "Låtsasdahl" || r[0].White != nil {
		t.Errorf("%+v", r[0])
	}
	if r[1].Label != "U13-42 #1" || !r[1].First || r[1].Blue.Last != "Provholm" || r[1].White.Club != "JC Musterstadt" || r[1].Rest != 0 {
		t.Errorf("%+v", r[1])
	}
	if r[3].Rest < 100 || r[3].Rest > 171 {
		t.Error("rest", r[3].Rest)
	}
	if r[1].Blue.Flag != "" || r[2].Start != 0 {
		t.Error("nothing extra until it is allowed")
	}
	if lines := strings.Split(b.Text(1, 10), "\r\n"); len(lines) != 10 || lines[0] != "U13-42;Provholm;Åke;Testilän Judo;Mallberg;Kalle;JC Musterstadt" {
		t.Errorf("%q", lines)
	}
	d.Finish(1)
	until(t, "moved up", func() bool { return b.View().Mats[0].Rows[0].Label == "U13-42 #1" })
	if got := b.View().Mats[0].Rows[1].Label; got != "U13-42 #3" {
		t.Error(got)
	}
	d.Drop()
	until(t, "red", func() bool { return b.View().Light == link.Red })
	if len(b.View().Mats[0].Rows) < 5 {
		t.Error("the matches stay on the screen without a connection")
	}
	until(t, "green again", func() bool { return b.View().Light == link.Green && known(b) })
}

func TestExtrasWhenAllowed(t *testing.T) {
	d, b := setup(t, Extras{Flags: true, Time: true})
	until(t, "flags", func() bool {
		v := b.View()
		return len(v.Mats) > 0 && len(v.Mats[0].Rows) > 1 && v.Mats[0].Rows[1].Blue != nil && v.Mats[0].Rows[1].Blue.Flag == "fi"
	})
	d.Finish(1)
	until(t, "times", func() bool {
		r := b.View().Mats[0].Rows
		return r[1].Start == 0 && r[2].Start > time.Now().Unix()+200 && r[3].Start == r[2].Start+240
	})
}

func TestSheetIsFetchedOnce(t *testing.T) {
	d, b := setup(t, Extras{})
	until(t, "matches", func() bool { return len(b.View().Mats) == 3 })
	asked := 0
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		d.Web().ServeHTTP(w, r)
	}))
	defer web.Close()
	b.Web = func() string { return web.URL }
	for _, mat := range []int{1, 2, 3, 1, 1} {
		if body, kind, err := b.Sheet(context.Background(), mat); err != nil || kind != "image/png" || len(body) < 1000 {
			t.Fatal(mat, kind, err)
		}
	}
	if asked != 3 {
		t.Error("asked", asked)
	}
	b.Web = func() string { return "http://127.0.0.1:1" }
	if _, _, err := b.Sheet(context.Background(), 2); err == nil {
		t.Error("no picture, no answer")
	}
}

func TestPace(t *testing.T) {
	var p pace
	at := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	p.ended(at, false, true) // the first we hear is no match that has ended now
	if p.start(2, at) != 0 {
		t.Fatal("we know nothing yet")
	}
	for _, minutes := range []int{0, 3, 3, 14, 3} {
		at = at.Add(time.Duration(minutes) * time.Minute)
		p.ended(at, true, true)
	}
	p.ended(at, true, false) // the same again
	in := func(row int, now time.Time) int64 { return (p.start(row, now) - now.Unix()) / 60 }
	if len(p.took) != 4 || p.start(1, at) != 0 || in(2, at) != 3 || in(4, at) != 9 {
		t.Error(p.took, in(2, at), in(4, at))
	}
	if late := at.Add(5 * time.Minute); in(2, late) != 0 || in(3, late) != 3 {
		t.Error("a long match pushes the others")
	}
	if p.start(2, at.Add(time.Hour)) != 0 {
		t.Error("a long break: better to say nothing")
	}
}

func TestTeamEvent(t *testing.T) {
	b := New(func() string { return "" })
	b.match(wire.Match{Tatami: 2})
	b.match(wire.Match{Tatami: 2, Position: 1, Category: 10005 | 3<<16, Number: 2, Blue: 50, White: 60})
	if got := b.missing(); len(got) != 3 || got[0] != 10005|2<<24 {
		t.Fatal(got)
	}
	b.got(wire.Message{Type: wire.TypeNameInfo, Name: &wire.Name{Index: 10005 | 2<<24, Last: "Team (-66)"}})
	b.got(wire.Message{Type: wire.TypeSettings, Alpha: true})
	if m := b.View().Mats[0]; !b.View().Alpha || m.Number != 2 || m.Rows[1].Label != "Team (-66) #3" {
		t.Errorf("%+v", m)
	}
}

func TestFlag(t *testing.T) {
	for in, want := range map[string]string{"SWE": "se", "swe ": "se", "SE": "se", "GER": "de", "DEU": "de", "SCO": "gb-sct", "XYZ": "", "": ""} {
		if got := Flag(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
