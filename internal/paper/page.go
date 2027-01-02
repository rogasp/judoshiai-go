// SPDX-License-Identifier: GPL-3.0-or-later

// Package paper draws pages once and gives them as PDF, PNG or SVG, with nothing but the standard library.
package paper

import (
	"crypto/sha256"
	"fmt"
	"strconv"
	"strings"
)

// Color is red, green and blue.
type Color [3]uint8

// The colours that are used most.
var (
	Black = Color{}
	White = Color{255, 255, 255}
)

// Page is what is drawn on a sheet. Y is from the top.
type Page struct {
	W, H  float64
	Turn  bool // lies down: it is turned when it comes on a paper that stands
	Areas []Area
	items []item
}

// Area is where an athlete stands, for the maps of the web pages.
type Area struct {
	X1, Y1, X2, Y2 float64
	Who            int32
}

type item struct {
	path   []step
	width  float64 // of the line. 0 fills it.
	color  Color
	text   string
	x, y   float64
	size   float64
	bold   bool
	anchor string // middle or end, for SVG, whose letters may be wider. x is always where it begins.
	turn   turn   // when the text does not stand upright
}

// turn is which way the letters go, and which way is down.
type turn [4]float64

// step is M, L, Q, C or Z.
type step struct {
	op               byte
	x, y, a, b, c, d float64 // the end, and for Q the point it is pulled to, for C the two
}

// Line draws from one point to another.
func (p *Page) Line(x1, y1, x2, y2, width float64) {
	p.items = append(p.items, item{path: []step{{op: 'M', x: x1, y: y1}, {op: 'L', x: x2, y: y2}}, width: width})
}

func box(x, y, w, h float64) []step {
	return []step{{op: 'M', x: x, y: y}, {op: 'L', x: x + w, y: y}, {op: 'L', x: x + w, y: y + h}, {op: 'L', x: x, y: y + h}, {op: 'Z', x: x, y: y}}
}

// Box draws the lines around.
func (p *Page) Box(x, y, w, h, width float64) {
	p.items = append(p.items, item{path: box(x, y, w, h), width: width})
}

// Fill is a box without lines.
func (p *Page) Fill(x, y, w, h float64, c Color) {
	p.items = append(p.items, item{path: box(x, y, w, h), color: c})
}

// Ring is a white circle with a line around.
func (p *Page) Ring(x, y, r, width float64) {
	const t, s = 0.41421356, 0.70710678
	dots := [...][4]float64{{s, s, 1, t}, {0, 1, t, 1}, {-s, s, -t, 1}, {-1, 0, -1, t}, {-s, -s, -1, -t}, {0, -1, -t, -1}, {s, -s, t, -1}, {1, 0, 1, -t}}
	path := []step{{op: 'M', x: x + r, y: y}}
	for _, d := range dots {
		path = append(path, step{op: 'Q', x: x + r*d[0], y: y + r*d[1], a: x + r*d[2], b: y + r*d[3]})
	}
	path = append(path, step{op: 'Z', x: x + r, y: y})
	p.items = append(p.items, item{path: path, color: White}, item{path: path, width: width})
}

// Path draws what is written as in SVG with M, L, l, H, h, V, v, q and z.
func (p *Page) Path(d string, width float64) {
	var path []step
	var x, y, x0, y0 float64
	for i := 0; i < len(d); {
		op := d[i]
		end := i + 1
		for end < len(d) && strings.IndexByte("MLlHhVvqz", d[end]) < 0 {
			end++
		}
		var n [4]float64
		for j, f := range strings.Fields(d[i+1 : end]) {
			if j < len(n) {
				n[j], _ = strconv.ParseFloat(f, 64)
			}
		}
		i = end
		s := step{op: 'L'}
		switch op {
		case 'M':
			s.op, x, y = 'M', n[0], n[1]
			x0, y0 = x, y
		case 'L':
			x, y = n[0], n[1]
		case 'l':
			x, y = x+n[0], y+n[1]
		case 'H':
			x = n[0]
		case 'h':
			x += n[0]
		case 'V':
			y = n[0]
		case 'v':
			y += n[0]
		case 'q':
			s.op, s.a, s.b = 'Q', x+n[0], y+n[1]
			x, y = x+n[2], y+n[3]
		case 'z':
			s.op, x, y = 'Z', x0, y0
		}
		s.x, s.y = x, y
		path = append(path, s)
	}
	if len(path) > 0 {
		p.items = append(p.items, item{path: path, width: width})
	}
}

// Text is written from x, on the line y.
func (p *Page) Text(x, y, size float64, bold bool, text string) {
	p.write(item{text: text, x: x, y: y, size: size, bold: bold})
}

// Colored is Text in a colour.
func (p *Page) Colored(x, y, size float64, bold bool, text string, c Color) {
	p.write(item{text: text, x: x, y: y, size: size, bold: bold, color: c})
}

// Middle is written around x.
func (p *Page) Middle(x, y, size float64, bold bool, text string) {
	p.write(item{text: text, x: x - Width(text, size, bold)/2, y: y, size: size, bold: bold, anchor: "middle"})
}

// Right ends at x.
func (p *Page) Right(x, y, size float64, bold bool, text string) {
	p.write(item{text: text, x: x - Width(text, size, bold), y: y, size: size, bold: bold, anchor: "end"})
}

func (p *Page) write(i item) {
	if strings.TrimSpace(i.text) != "" {
		p.items = append(p.items, i)
	}
}

// Texts is everything that is written on the page.
func (p *Page) Texts() (list []string) {
	for _, i := range p.items {
		if i.text != "" {
			list = append(list, i.text)
		}
	}
	return list
}

// Fit cuts what there is no room for: the end of rest first and then of name. Tail is always there.
func Fit(name, rest, tail string, room, size float64, bold bool) string {
	fits := func(s string) bool { return Width(s, size, bold) <= room }
	if fits(name + rest + tail) {
		return name + rest + tail
	}
	for r := []rune(rest); len(r) > 3; r = r[:len(r)-1] {
		if s := name + strings.TrimRight(string(r), " ") + "…" + tail; fits(s) {
			return s
		}
	}
	r := []rune(name)
	for len(r) > 1 && !fits(strings.TrimRight(string(r), " ")+"…"+tail) {
		r = r[:len(r)-1]
	}
	return strings.TrimRight(string(r), " ") + "…" + tail
}

// Sum is a fingerprint: pages that look the same have the same.
func (p *Page) Sum() [sha256.Size]byte {
	h := sha256.New()
	fmt.Fprintf(h, "%v %v %v %v", p.W, p.H, p.Turn, p.items)
	return [sha256.Size]byte(h.Sum(nil))
}
