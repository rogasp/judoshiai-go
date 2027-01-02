// SPDX-License-Identifier: GPL-3.0-or-later

package paper

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"testing"
)

func drawn(t *testing.T, svg string) (*Page, []string) {
	t.Helper()
	p := &Page{W: 200, H: 200}
	missed, err := p.Draw(svg)
	if err != nil {
		t.Fatal(err)
	}
	return p, missed
}

const head = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100">`

func TestPaths(t *testing.T) {
	for d, want := range map[string]string{
		"M1 2l3-4h5v6z":            "M1,2 L4,-2 L9,-2 L9,4 Z1,2",
		"m1,2 3,4 M0 0 5 5":        "M1,2 L4,6 M0,0 L5,5",
		"M0 0C1 1 2 2 3 3s2 2 3 3": "M0,0 C3,3 C6,6",
		"M0 0q1 1 2 0t2 0":         "M0,0 Q2,0 Q4,0",
		"M.5.5L1e1-1E0":            "M0.5,0.5 L10,-1",
		"M0 0 L5":                  "M0,0",
		"M0 0 X5 5":                "M0,0",
		"L5 5":                     "",
		"M0 0 a5 5 0 0110 0":       "M0,0 C5,-5 C10,0",
	} {
		var s []string
		for _, p := range path(d) {
			s = append(s, fmt.Sprintf("%c%v,%v", p.op, math.Round(p.x*100)/100, math.Round(p.y*100)/100))
		}
		if got := strings.Join(s, " "); got != want {
			t.Errorf("%s: %s, not %s", d, got, want)
		}
	}
}

// A point on an arc is as far from its middle as it should be, all the way.
func TestArcs(t *testing.T) {
	for _, flags := range []string{"0 0", "0 1", "1 0", "1 1"} {
		s := path("M30 50 A20 20 0 " + flags + " 50 30")
		middle := [2]float64{50, 50}
		if flags == "0 0" || flags == "1 1" {
			middle = [2]float64{30, 30}
		}
		x, y := s[0].x, s[0].y
		for _, p := range s[1:] {
			cubic(x, y, p.a, p.b, p.c, p.d, p.x, p.y, func(_, _, x, y float64) {
				if r := math.Hypot(x-middle[0], y-middle[1]); math.Abs(r-20) > 0.01 {
					t.Errorf("%s: %v away at %v,%v", flags, r, x, y)
				}
			})
			x, y = p.x, p.y
		}
	}
}

func TestTextInDrawings(t *testing.T) {
	p, _ := drawn(t, head+`<style>.red{fill:red} text{font-size:5px} #big{font-size:20px}</style>
<g transform="translate(10,10) scale(2)" style="font-weight:bold"><text x="5" y="5" class="red">  a
   b <tspan class="cmp12" style="font-weight:normal">Å&amp;c</tspan> </text></g>
<text id="big" x="50" y="50" style="text-anchor:middle">mm</text><text x="50" y="60" text-anchor="end">one<tspan>two</tspan></text>
<text x="1" y="1" visibility="hidden">no</text><text x="1" y="1" display="none">no</text><text x="10" y="20" transform="rotate(90 10 20)">up</text></svg>`)
	if got := strings.Join(p.Texts(), "|"); got != "a    b |Å&c|mm|one|two|up" && got != "a b |Å&c|mm|one|two|up" {
		t.Errorf("%q", got)
	}
	i := p.items
	if i[0].x != 40 || i[0].y != 40 || i[0].size != 20 || !i[0].bold || i[0].color != (Color{255, 0, 0}) || i[1].bold {
		t.Errorf("%+v %+v", i[0], i[1])
	}
	if len(p.Areas) != 1 || p.Areas[0].Who != 12 || p.Areas[0].X1 != i[1].x {
		t.Errorf("%+v", p.Areas)
	}
	if w := Width("mm", 40, false); i[2].anchor != "middle" || math.Abs(i[2].x+w/2-100) > 0.01 {
		t.Errorf("%+v", i[2])
	}
	if end := i[4].x + Width("two", i[4].size, false); math.Abs(end-100) > 0.01 {
		t.Errorf("ends at %v", end)
	}
	if u := i[5]; math.Abs(u.x-20) > 0.01 || math.Abs(u.y-40) > 0.01 || math.Abs(u.turn[1]-1) > 0.01 {
		t.Errorf("%+v", u)
	}
}

func TestShapesInDrawings(t *testing.T) {
	p, missed := drawn(t, head+`<rect width="10" height="10" fill="#f80" stroke="rgb(0,0,255)" stroke-width="2"/><circle cx="50" cy="50" r="5" fill="none" stroke="#000" opacity=".5"/>
<polygon points="0,0 5,5 0,5"/><line x1="0" y1="0" x2="50%" y2="9" stroke="black"/><defs><rect width="9" height="9"/></defs>
<image width="5" height="5"/><script>x</script><use href="#a"/><rect width="5" height="5" fill="url(#shade)"/><rect rx="2" width="5" height="5" style="fill:white"/></svg>`)
	if got := strings.Join(missed, " "); got != "copies pictures scripts shades" {
		t.Error(got)
	}
	if len(p.items) != 6 {
		t.Fatalf("%d things", len(p.items))
	}
	i := p.items
	if i[0].color != (Color{255, 136, 0}) || i[1].color != (Color{0, 0, 255}) || i[1].width != 4 || i[2].color != (Color{128, 128, 128}) || i[4].path[1].x != 100 || i[5].color != White {
		t.Errorf("%+v", i)
	}
	for name, write := range map[string]func() error{
		"pdf": func() error { return PDF(new(bytes.Buffer), "x", A4, p) }, "png": func() error { return p.PNG(new(bytes.Buffer), 1) }} {
		if err := write(); err != nil {
			t.Error(name, err)
		}
	}
	if s := p.SVG(); !strings.Contains(s, "#ff8800") && !strings.Contains(s, "rgb(255") && !strings.Contains(s, "#FF8800") {
		t.Error("no colour", s[:300])
	}
}

func TestSizesOfDrawings(t *testing.T) {
	for begin, want := range map[string][2]float64{
		`<svg width="630px" height="891px">`:                             {630, 891},
		`<svg width="210mm" height="297mm" viewBox="0 0 210 297">`:       {793.7, 1122.52},
		`<svg viewBox="0 0 100 50">`:                                     {100, 50},
		`<svg width="100%" height="100%" viewBox="0 0 30 40">`:           {30, 40},
		`<!DOCTYPE svg [<!ENTITY a "b">]><svg:svg width="5" height="6">`: {5, 6},
	} {
		w, h, err := Size(begin + "%not read < yet")
		if err != nil || math.Abs(w-want[0]) > 0.01 || math.Abs(h-want[1]) > 0.01 {
			t.Errorf("%s: %v %v %v", begin, w, h, err)
		}
	}
	for _, s := range []string{"", "x", "<html></html>"} {
		if _, _, err := Size(s); err == nil {
			t.Errorf("%q has a size", s)
		}
	}
	p, _ := drawn(t, `<svg width="50" height="50" viewBox="10 10 25 25"><line x1="10" y1="10" x2="35" y2="35" stroke="red"/></svg>`)
	if s := p.items[0].path; s[0].x != 0 || s[1].x != 200 || s[1].y != 200 {
		t.Errorf("%+v", s)
	}
}

func FuzzDrawing(f *testing.F) {
	f.Add(head + `<path d="M0 0a5 5 0 0110 0"/><text x="1">a<tspan dx="2em">b</tspan></text></svg>`)
	f.Add(head + `<g transform="matrix(1 2 3 4 5 6) rotate(9)"><rect rx="3" width="5" height="1e9" style="fill:#12"/></g></svg>`)
	f.Fuzz(func(t *testing.T, s string) {
		p := &Page{W: 60, H: 80}
		if _, err := p.Draw(s); err != nil || len(p.items) > 200 {
			return
		}
		_ = p.PNG(new(bytes.Buffer), 1)
		_ = p.SVG()
	})
}
