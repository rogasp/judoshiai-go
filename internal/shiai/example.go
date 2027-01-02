// SPDX-License-Identifier: GPL-3.0-or-later
// Follows custom-category-svg-template.c in JudoShiai, see NOTICE.

package shiai

import (
	"fmt"
	"math"
	"strings"
)

// The measures of a sheet that we make for a system that has none.
const (
	exampleLeft, exampleTop             = 20.0, 80.0
	exampleNumber, exampleName          = 30.0, 120.0
	exampleClub, exampleResult          = 90.0, 50.0
	exampleRow, exampleRing             = 16.0, 8.05
	exampleFirst, exampleNext           = 200.0, 100.0 // how long the lines are
	exampleHigh                         = 80.0         // for a match
	exampleHead                         = 630.0        // as wide as the heading needs
	exampleStyle                        = "font-size:10px;font-family:Arial;fill:#000000"
	exampleMiddle                       = ";text-anchor:middle;text-align:center"
	exampleFull, exampleShort, exampleB = "hm1-first-s-last-s-club", "hm1-last", ";font-weight:bold"
)

type drafter struct {
	strings.Builder
	s     *ownSystem
	drawn map[int32]bool
	wide  float64
}

func (d *drafter) text(x, y float64, more, text string) {
	fmt.Fprintf(d, "<text x=\"%.2f\" y=\"%.2f\" style=\"%s%s\">%s</text>\n", x, y, exampleStyle, more, text)
}

func (d *drafter) line(x, y, dx, dy float64) {
	fmt.Fprintf(d, "<path d=\"M %.2f,%.2f l %.2f,%.2f\" style=\"fill:none;stroke:black;stroke-width:1\"/>\n", x, y, dx, dy)
}

// grid is a table: rows lines below its head, and a line before each column but the first.
func (d *drafter) grid(x, y float64, rows int, columns []float64, heads []string) {
	wide, high := 0.0, float64(rows+1)*exampleRow
	for _, c := range columns {
		wide += c
	}
	fmt.Fprintf(d, "<path d=\"M %.2f,%.2f l %.2f,0 l 0,%.2f l -%.2f,0 z\" style=\"fill:none;stroke:black;stroke-width:2\"/>\n", x, y, wide, high, wide)
	for i := range rows {
		d.line(x, y+float64(i+1)*exampleRow, wide, 0)
	}
	at := x
	for i, c := range columns {
		if i > 0 {
			d.line(at, y+exampleRow, 0, float64(rows)*exampleRow)
		}
		if heads[i] != "" {
			d.text(at+c/2, y+exampleRow-4, exampleB+exampleMiddle, heads[i])
		}
		at += c
	}
	d.wide = max(d.wide, at)
}

// example is a sheet with everything in the system on it.
func (s *ownSystem) example() string {
	d := &drafter{s: s, drawn: map[int32]bool{}, wide: exampleHead}
	y := exampleTop
	table := func(name string, members []ownSide, cells func(i, j int) string, heads []string, fights []int32) {
		rows := len(members)
		columns := []float64{exampleNumber, exampleName, exampleClub}
		titles := []string{"#", "%t6", "%t8"}
		for _, h := range heads {
			columns, titles = append(columns, exampleNumber), append(titles, h)
		}
		who := func(i int) string {
			if members[i].kind == fromPlace {
				return fmt.Sprintf("%%c%d", members[i].number)
			}
			return fmt.Sprintf("%%c-%s-%d", inXML.Replace(name), i+1)
		}
		number := func(i int) string {
			if members[i].kind == fromPlace {
				return fmt.Sprint(members[i].number)
			}
			return fmt.Sprint(i + 1)
		}
		top := y + exampleRow
		x := exampleLeft + exampleNumber + exampleName + exampleClub
		wide := x - exampleLeft + float64(len(heads))*exampleNumber
		d.text(exampleLeft+wide/2, top-4, exampleB+exampleMiddle, "%t0")
		d.grid(exampleLeft, top, rows, columns, titles)
		d.grid(exampleLeft+wide, top, rows, []float64{exampleNumber, exampleNumber, exampleNumber}, []string{"%t20", "%t21", "%t22"})
		for i := range members {
			at := top + float64(i+2)*exampleRow - 4
			d.text(exampleLeft+exampleNumber/2, at, exampleMiddle, number(i))
			d.text(exampleLeft+exampleNumber+6, at, "", who(i)+"first-s-last")
			d.text(exampleLeft+exampleNumber+exampleName+6, at, "", who(i)+"club")
			for j := range heads {
				if t := cells(i, j); t != "" {
					d.text(x+(float64(j)+0.5)*exampleNumber, at, exampleMiddle, t)
				}
			}
			for j, c := range []string{"w", "p", "r"} {
				d.text(exampleLeft+wide+(float64(j)+0.5)*exampleNumber, at, exampleMiddle, who(i)+c)
			}
		}
		top += float64(rows+1)*exampleRow + exampleRow*1.25
		columns = []float64{exampleNumber, exampleName, exampleNumber, exampleNumber, exampleName, exampleResult, exampleResult}
		d.grid(exampleLeft, top, len(fights), columns, []string{"%t14", "%t16", "", "", "%t15", "%t17", "%t19"})
		for i, n := range fights {
			at := top + float64(i+2)*exampleRow - 4
			x := exampleLeft
			for c, w := range columns {
				middle, t := exampleMiddle, ""
				switch c {
				case 0:
					t = fmt.Sprint(n)
				case 1:
					middle, t = "", fmt.Sprintf("%%m%d-1-first-s-last", n)
				case 2, 3:
					for m := range members {
						if members[m] == s.fights[n-1][c-2] {
							t = number(m)
						}
					}
				case 4:
					middle, t = "", fmt.Sprintf("%%m%d-2-first-s-last", n)
				case 5:
					t = fmt.Sprintf("%%m%dp1-1 - %%m%dp2-1", n, n)
				case 6:
					t = fmt.Sprintf("%%m%dtime", n)
				}
				if middle == "" {
					d.text(x+6, at, "", t)
				} else {
					d.text(x+w/2, at, middle, t)
				}
				x += w
			}
		}
		y = top + float64(len(fights)+1)*exampleRow + 20
	}
	for _, p := range s.pairs {
		sides := s.fights[p.fights[0]-1]
		table(p.name, sides[:], func(i, j int) string {
			if j%2 == i {
				return ""
			}
			return fmt.Sprintf("%%m%dp%d-1", p.fights[j/2], i+1)
		}, []string{"1", "2", "1", "2", "1", "2"}, p.fights[:])
	}
	for _, p := range s.pools {
		heads := make([]string, len(p.members))
		for i := range heads {
			heads[i] = fmt.Sprint(i + 1)
		}
		table(p.name, p.members, func(i, j int) string {
			for _, n := range p.fights {
				switch f := s.fights[n-1]; {
				case f[0] == p.members[i] && f[1] == p.members[j]:
					return fmt.Sprintf("%%m%dp1-1", n)
				case f[1] == p.members[i] && f[0] == p.members[j]:
					return fmt.Sprintf("%%m%dp2-1", n)
				}
			}
			return ""
		}, heads, p.fights)
	}
	for _, p := range s.places {
		if p.kind != fromMatch || d.drawn[p.number] {
			continue
		}
		outX, outY, next := d.fight(p.number, exampleLeft, y)
		d.line(outX, outY, exampleNext, 0)
		d.text(outX+4, outY-2, "", fmt.Sprintf("%%m%d-winner-%s", p.number, exampleShort))
		d.wide = max(d.wide, outX+exampleNext)
		y = next
	}
	rows := len(s.places)
	y += exampleRow
	d.text(exampleLeft+100, y-4, exampleB+exampleMiddle, "%t18")
	d.grid(exampleLeft, y, rows, []float64{30, 220}, []string{"%t22", "%t6"})
	for i, p := range s.places {
		at, place := y+float64(i+2)*exampleRow-4, int(p.counts)
		if place == 0 {
			place = i + 1
		}
		d.text(exampleLeft+15, at, exampleMiddle, fmt.Sprint(place))
		d.text(exampleLeft+34, at, "", fmt.Sprintf("%%r%dhm2-first-s-last-s-club", i+1))
	}
	y += float64(rows+1)*exampleRow + 20
	wide := d.wide + 20
	high := max(y, math.Ceil(wide*math.Sqrt2)) // stands up, as paper
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="no"?>
<svg xmlns="http://www.w3.org/2000/svg" version="1.1" width="%.0fpx" height="%.0fpx" viewBox="0 0 %.0f %.0f">
<rect x="0" y="0" width="%.0f" height="%.0f" style="fill:white;stroke:none"/>
<text x="%.2f" y="44.55" style="font-size:21.38px;font-weight:bold;font-family:Arial;fill:#000000;text-anchor:middle;text-align:center">%%i-competition  %%i-date  %%i-place   %%i-catname</text>
%s</svg>
`, wide, high, wide, high, wide, high, wide/2, d.String())
}

// fight draws a match, and those before it. It gives where its line goes on, and how far down it came.
func (d *drafter) fight(n int32, x, y float64) (outX, outY, next float64) {
	d.drawn[n] = true
	sides := d.s.fights[n-1]
	var lineX, lineY [2]float64
	next = y
	for i, c := range sides {
		if c.kind == fromMatch && c.pos == 1 && !d.drawn[c.number] {
			lineX[i], lineY[i], next = d.fight(c.number, x, next)
		}
	}
	switch {
	case lineX[0] == 0 && lineX[1] == 0:
		lineX, lineY = [2]float64{x, x}, [2]float64{y, y + exampleHigh/2}
	case lineX[0] == 0:
		lineX[0], lineY[0] = lineX[1], lineY[1]-exampleHigh/2
	case lineX[1] == 0:
		lineX[1], lineY[1] = lineX[0], lineY[0]+exampleHigh/2
	}
	next = max(next, lineY[1]+exampleHigh/2)
	long, name := exampleNext, exampleShort
	if sides[0].kind == fromPlace {
		long, name = exampleFirst, exampleFull
	}
	const r, h = exampleRing, exampleRing / 2
	cx, cy := max(lineX[0], lineX[1])+long, (lineY[0]+lineY[1])/2
	fmt.Fprintf(d, "<circle cx=\"%.2f\" cy=\"%.2f\" r=\"%.2f\" stroke=\"black\" stroke-width=\"1\" fill=\"white\"/>\n", cx, cy, r)
	d.text(cx, cy+4, exampleMiddle, fmt.Sprint(n))
	for i := range 2 {
		d.text(lineX[i]+4, lineY[i]-2, "", fmt.Sprintf("%%m%d-%d-%s", n, i+1, name))
	}
	fmt.Fprintf(d, "<path d=\"M %.2f,%.2f L %.2f,%.2f a%.2f,%.2f 0 0,1 %.2f,%.2f L %.2f,%.2f M %.2f,%.2f L %.2f,%.2f a%.2f,%.2f 0 0,0 %.2f,-%.2f L %.2f,%.2f\" style=\"fill:none;stroke:black;stroke-width:1\"/>\n",
		lineX[0], lineY[0], cx-h, lineY[0], h, h, h, h, cx, cy-r, lineX[1], lineY[1], cx-h, lineY[1], h, h, h, h, cx, cy+r)
	d.text(cx+2, lineY[0]+4, "", fmt.Sprintf("%%m%dp1-1", n))
	d.text(cx+2, lineY[1], "", fmt.Sprintf("%%m%dp2-1", n))
	return cx + r, cy, next
}
