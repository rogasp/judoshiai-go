// SPDX-License-Identifier: GPL-3.0-or-later
// Follows JudoShiai, Copyright 2006-2023 Hannu Jokinen.

package weigh

import (
	"fmt"
	"hash/crc32"
	"sort"
)

// Grams reads a weight the way JudoWeight does: dot or comma, anything that is not a digit is skipped.
func Grams(s string) int {
	neg := len(s) > 0 && s[0] == '-'
	if neg {
		s = s[1:]
	}
	weight, decimal := 0, 0
	for i := 0; i < len(s) && weight < 1e8; i++ {
		c := s[i]
		switch {
		case c == '.' || c == ',':
			decimal = 1
		case c < '0' || c > '9':
		case decimal == 0:
			weight = 10*weight + 1000*int(c-'0')
		default:
			switch decimal {
			case 1:
				weight += 100 * int(c-'0')
			case 2:
				weight += 10 * int(c-'0')
			case 3:
				weight += int(c - '0')
			}
			decimal++
		}
	}
	if neg {
		return -weight
	}
	return weight
}

// Text writes a weight in kilograms with two decimals. The third is cut, not rounded, as in JudoWeight.
func Text(g int) string {
	sign := ""
	if g < 0 {
		sign, g = "-", -g
	}
	return fmt.Sprintf("%s%d.%02d", sign, g/1000, g%1000/10)
}

// Point says what the scale shows for a known real weight, in grams.
type Point struct {
	Real    int `json:"real"`
	Display int `json:"display"`
}

// Points is how many rows the correction table has.
const Points = 8

// Correction is the scale correction table.
type Correction struct {
	Used bool          `json:"used"`
	Rows [Points]Point `json:"rows"`
}

// Sort puts the rows in order, empty ones last. False when the table makes no sense.
func (c *Correction) Sort() bool {
	r := c.Rows[:]
	for i := 0; i < Points-1; i++ {
		for j := i + 1; j < Points; j++ {
			if (r[i].Real > r[j].Real && (i == 0 || r[j].Real > 0)) || (r[i].Real == 0 && i > 0) {
				r[i], r[j] = r[j], r[i]
			}
		}
	}
	for i := 0; i < Points-1 && r[i+1].Display != 0; i++ {
		if r[i].Display >= r[i+1].Display {
			return false
		}
	}
	return true
}

// Correct turns what the scale shows into the real weight.
func (c Correction) Correct(weight int) int {
	if !c.Used {
		return weight
	}
	r, n := c.Rows, 1
	for n < Points && r[n].Real != 0 {
		n++
	}
	last := n - 1
	if last == 0 {
		if r[0].Real != 0 || r[0].Display == 0 {
			return weight
		}
		// One row with the real weight 0: the scale is off by the same amount everywhere.
		r[1], last = Point{Real: 100000, Display: r[0].Display + 100000}, 1
	}
	i := sort.Search(last, func(i int) bool { return weight <= r[i+1].Display })
	if weight < r[0].Display || i == last {
		i = last - 1 // outside the table: the slope of its last part
		return line(r[i], r[last], r[last], weight)
	}
	return line(r[i], r[i+1], r[i], weight)
}

func line(a, b, from Point, weight int) int {
	k := float64(b.Real-a.Real) / float64(b.Display-a.Display)
	return int(float64(weight-from.Display)*k + float64(from.Real))
}

// PasswordSum is what JudoWeight stores for its password. It keeps honest hands off, nothing more.
func PasswordSum(s string) uint32 { return crc32.ChecksumIEEE([]byte(s)) }
