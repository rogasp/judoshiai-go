// SPDX-License-Identifier: GPL-3.0-or-later
// Follows print.c in JudoShiai, see NOTICE.

package shiai

import (
	"fmt"
	"strings"

	"judoshiaigo/internal/paper"
)

// Plan is how the schedule is to look.
type Plan struct {
	Start      string `json:"start"` // empty: as in the properties
	Step       int    `json:"step"`  // minutes
	Compressed bool   `json:"compressed"`
	Portrait   bool   `json:"portrait"`
}

const mostSlots = 48

// startTime reads "9:00", "0900" and "9.00" alike, in seconds.
func startTime(s string) int {
	h, m, nh, nm, hours := 0, 0, 0, 0, true
loop:
	for _, r := range s {
		switch d := int(r - '0'); {
		case d < 0 || d > 9:
			if nh > 0 {
				hours = false
			}
		case hours && nh < 2 && h <= 2:
			h = 10*h + d
			nh++
			hours = nh < 2
		case nm < 2 && m <= 5:
			m = 10*m + d
			nm++
		default:
			break loop
		}
	}
	if h > 23 {
		h = 0
	}
	if m > 59 {
		m = 0
	}
	return h*3600 + m*60
}

type planned struct {
	at    int
	names []string
}

// Schedule is when the groups are thought to start, on one page.
func (c *Contest) Schedule(plan Plan, l Look) *paper.Page {
	p, day := c.printer(l), c.Day()
	step := min(max(plan.Step, 5), 180) * 60
	if plan.Step == 0 {
		step = 30 * 60
	}
	if plan.Start == "" {
		plan.Start = p.info(p.draw, "Time")
	}
	start := startTime(plan.Start)
	mats := make([][]planned, p.mats)
	first, last := start, start
	for i := range mats {
		at, group := start, int32(-1)
		for _, k := range day.Categories {
			real := false
			for _, m := range k.Matches {
				real = real || m.Who[0] >= realPerson && m.Who[1] >= realPerson
			}
			left := max(k.All.Left, k.Part.Left)          // before the draw only an estimate, in Part
			if k.Mat != int32(i+1) || real && left == 0 { //nolint:gosec // few mats
				continue
			}
			if k.Group != group {
				mats[i] = append(mats[i], planned{at: at})
			}
			group = k.Group
			g := &mats[i][len(mats[i])-1]
			g.names = append(g.names, k.Name)
			at += int(left) * int(k.Seconds)
		}
		mats[i] = append(mats[i], planned{at: at}) // when it ends
		last = max(last, at)
	}
	pg := &paper.Page{W: paperHeight, H: paperWidth, Turn: true}
	if plan.Portrait {
		pg.W, pg.H, pg.Turn = paperWidth, paperHeight, false
	}
	size := textHeight * 1.3
	line := pg.H * 0.02 * 0.6 * 1.5 * 0.93 // the height of "Xjgy"
	left := pg.W * 0.04
	if pg.Turn {
		left = pg.W * 0.10
	}
	high := 1.3 * line
	fit := func(x, y, room float64, text string) {
		pg.Text(x, y, size, true, paper.Fit(text, "", "", room, size, true))
	}
	row := func(n int) float64 { return 1.2*float64(n)*line + pg.H*0.01 }
	fit(left, row(1)+size*0.8, pg.W-left-10, p.w(wordSchedule))
	fit(left, row(2)+size*0.8, pg.W-left-10, strings.TrimSpace(p.name+"  "+p.date+"  "+p.place))
	if plan.Portrait {
		at := 2
		for i, m := range mats {
			at += 2
			pg.Text(left, row(at)+size*0.8, size, true, "TATAMI "+p.as.mat(int32(i+1)))
			for _, g := range m {
				at++
				fit(pg.W*0.044, row(at)+size*0.8, pg.W*0.9, fmt.Sprintf("%2d:%02d:  %s", g.at/3600, g.at%3600/60, strings.Join(g.names, "  ")))
			}
		}
		return pg
	}
	top, bottom, clock, right := pg.H*0.1, pg.H*0.95, pg.W*0.04, pg.W*0.96
	wide := (right - left) / float64(len(mats))
	first = first / step * step
	last = (last + step) / step * step
	slots := make([][][]planned, min((last-first)/step, mostSlots))
	for i := range slots {
		slots[i] = make([][]planned, len(mats))
	}
	for i, m := range mats {
		for _, g := range m {
			s := min((g.at-first+step/2)/step, len(slots)-1)
			slots[s][i] = append(slots[s][i], g)
		}
	}
	y := top
	for i, s := range slots {
		if y+3*high >= bottom {
			break
		}
		rows := 0
		for _, m := range s {
			rows = max(rows, len(m))
		}
		if rows == 0 && (plan.Compressed || y == top) {
			continue
		}
		at := first + i*step
		if !plan.Compressed && (at/3600-first/3600)%2 != 0 { // deviation D-67: the text is on the grey, not under it
			pg.Fill(clock, y, right-clock, float64(max(rows, 1))*high, paper.Color{230, 230, 230})
		}
		pg.Right(left-4, y+high/2+size*0.36, size, true, fmt.Sprintf("%2d:%02d", at/3600, at%3600/60))
		for t, m := range s {
			x := left + float64(t)*wide
			if len(m) > 0 && y > top {
				pg.Line(x, y, x+wide, y, 1)
			}
			for r, g := range m {
				fit(x+4, y+high*(float64(r)+0.5)+size*0.36, wide-8, strings.Join(g.names, "  "))
			}
		}
		y += float64(max(rows, 1)) * high
	}
	pg.Box(left, top, right-left, bottom-top, 1)
	for i := range mats {
		x := left + float64(i)*wide
		if i > 0 {
			pg.Line(x, top, x, bottom, 1)
		}
		pg.Text(x+4, top-4, pg.H*0.02*0.6*1.5, true, "TATAMI "+p.as.mat(int32(i+1)))
	}
	return pg
}
