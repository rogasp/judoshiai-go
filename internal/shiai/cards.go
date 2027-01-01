// SPDX-License-Identifier: GPL-3.0-or-later
// Follows print.c in JudoShiai, see NOTICE.

package shiai

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"judoshiaigo/internal/paper"
)

// PaperSize is a size of paper, in points and millimetres.
type PaperSize struct {
	Name       string
	w, h       float64
	wide, high float64
}

// PaperSizes that cards can be printed on.
var PaperSizes = []PaperSize{{"A4", 595, 842, 210, 297}, {"A5", 419, 595, 148, 210}, {"A6", 297, 419, 105, 148}, {"A7", 209, 297, 74, 105}, {"A8", 147, 207, 52, 74},
	{"US Legal", 612, 1008, 216, 356}, {"US Letter", 612, 792, 216, 279}, {"5×7", 360, 504, 127, 177.8}, {"6×9 Envelope", 432, 648, 154.4, 228.6}, {"8×10 Envelope", 576, 720, 203.2, 254}}

// CardPlan is how the accreditation cards are to come.
type CardPlan struct {
	Size      string // one of PaperSizes, otherwise A4
	OneByOne  bool   // one on each page
	Landscape bool
}

const cardWide, cardHigh, millimetre = 105.0, 59.4, 72 / 25.4

// Cards are the accreditation cards of those who are chosen, in that order, or of all by club.
func (c *Contest) Cards(chosen []int32, plan CardPlan, l Look) ([]*paper.Page, error) {
	p := c.printer(l)
	list := []Person{}
	for _, a := range p.People {
		if here(a) && a.Visible != 0 && (len(chosen) == 0 || slices.Contains(chosen, a.Index)) {
			list = append(list, a)
		}
	}
	if len(list) == 0 {
		return nil, Problem{"Nobody found", ""}
	}
	slices.SortStableFunc(list, func(a, b Person) int {
		if len(chosen) > 0 {
			return slices.Index(chosen, a.Index) - slices.Index(chosen, b.Index)
		}
		return cmp.Or(p.byClubOrder(&a, &b), strings.Compare(a.Last, b.Last), strings.Compare(a.First, b.First))
	})
	size := PaperSizes[max(0, slices.IndexFunc(PaperSizes, func(s PaperSize) bool { return s.Name == plan.Size }))]
	if plan.Landscape {
		size.w, size.h, size.wide, size.high = size.h, size.w, size.high, size.wide
	}
	var pages []*paper.Page
	x, y := 0.0, 0.0
	for _, a := range list {
		if x == 0 && y == 0 {
			pages = append(pages, &paper.Page{W: size.w, H: size.h})
		}
		p.card(pages[len(pages)-1], &a, x*millimetre, y*millimetre)
		if x += cardWide; plan.OneByOne || x+cardWide > size.wide+0.4 {
			x = 0
			if y += cardHigh; plan.OneByOne || y+cardHigh > size.high+0.4 {
				y = 0
			}
		}
	}
	return pages, nil
}

func (p *printer) card(pg *paper.Page, a *Person, x, y float64) {
	pg.Box(x, y, cardWide*millimetre, cardHigh*millimetre, 1)
	const size, left = 12.0, 22.0
	room := (cardWide - left - 3) * millimetre
	at := func(mx, my, room float64, text string) {
		pg.Text(x+mx*millimetre, y+my*millimetre, size, true, paper.Fit(text, "", "", room, size, true))
	}
	at(left, 15, room, a.RegCategory)
	club := max(36.0, left+(paper.Width(a.RegCategory, size, true)+8)/millimetre) // deviation D-69: not on the category
	at(club, 15, (cardWide-club-3)*millimetre, p.as.club(a, inLists))
	at(left, 23, room, a.Last+", "+a.First)
	at(left, 30, room, p.w(wordWeight))
	number := fmt.Sprintf("%04d", a.Index)
	at(60, 44, room, number)
	code39(pg, x+55*millimetre, y+34*millimetre, pg.H*0.02, number)
}

// Code 39, the bars in the first five bits and the spaces in the last four. A set bit is a wide one.
var code39s = map[rune]int{'*': 0x068, '0': 0x064, '1': 0x114, '2': 0x094, '3': 0x184, '4': 0x054, '5': 0x144, '6': 0x0c4, '7': 0x034, '8': 0x124, '9': 0x0a4}

func code39(pg *paper.Page, x, y, high float64, text string) {
	x -= 0.5
	for _, r := range "*" + text + "*" {
		code := code39s[r]
		x++
		for i := range 5 {
			wide := func(bit int) float64 {
				if code&bit != 0 {
					return 3
				}
				return 1
			}
			w := wide(0x100 >> i)
			pg.Fill(x, y, w, high, paper.Black)
			if x += w; i < 4 {
				x += wide(0x8 >> i)
			}
		}
	}
}
