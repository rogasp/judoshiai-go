// SPDX-License-Identifier: GPL-3.0-or-later
// Follows drawing.c in JudoShiai, see NOTICE.

package shiai

import binary "math/bits"

// numbers are what the upper places of the pairs are called in a knockout of 128. In a smaller one every
// second, fourth and so on is used.
var numbers = [64]int{
	1, 33, 17, 49, 9, 41, 25, 57, 5, 37, 21, 53, 13, 45, 29, 61, 3, 35, 19, 51,
	11, 43, 27, 59, 7, 39, 23, 55, 15, 47, 31, 63, 2, 34, 18, 50, 10, 42, 26, 58,
	6, 38, 22, 54, 14, 46, 30, 62, 4, 36, 20, 52, 12, 44, 28, 60, 8, 40, 24, 56,
	16, 48, 32, 64,
}

// british are the numbers of all places, from the top, by the British and Finnish drawing systems.
var british = [128]int{
	1, 128, 64, 65, 32, 97, 33, 96, 16, 113, 49, 80, 17, 112, 48, 81, 8, 121, 57, 72,
	25, 104, 40, 89, 9, 120, 56, 73, 24, 105, 41, 88, 4, 125, 61, 68, 29, 100, 36, 93,
	13, 116, 52, 77, 20, 109, 45, 84, 5, 124, 60, 69, 28, 101, 37, 92, 12, 117, 53, 76,
	21, 108, 44, 85, 2, 127, 63, 66, 31, 98, 34, 95, 15, 114, 50, 79, 18, 111, 47, 82,
	7, 122, 58, 71, 26, 103, 39, 90, 10, 119, 55, 74, 23, 106, 42, 87, 3, 126, 62, 67,
	30, 99, 35, 94, 14, 115, 51, 78, 19, 110, 46, 83, 6, 123, 59, 70, 27, 102, 38, 91,
	11, 118, 54, 75, 22, 107, 43, 86,
}

// numberOf is what a place is called on the sheet, in a knockout with so many places.
func numberOf(place, places, draw int) int {
	if draw == drawBritish || draw == drawFinnish {
		return british[(place-1)*(128/places)]
	}
	n := numbers[(place-1)/2*(128/places)]
	if place%2 == 0 {
		n += places / 2
	}
	return n
}

// The knockout has eight sections, A1, A2, B1 and so on. In a mask the first one is bit 0.
const everywhere = 0xff

func (d *drawing) section(place int) int { return (place - 1) / ((len(d.places) - 1) / seeds) }

// inTree finds a place in a knockout.
func (d *drawing) inTree(i int) (at int) {
	n, seed := len(d.places)-1, int(d.who[i].Seeding)
	if d.fixed && seed > 0 && seed <= seeds {
		if d.draw == drawBritish {
			for p := 1; p <= n && at == 0; p++ {
				if numberOf(p, n, d.draw) == seed {
					at = p
				}
			}
		} else {
			at = n*[4]int{0, 2, 1, 3}[(seed-1)%4]/4 + 1
			if seed > 4 {
				at += n / 8
			}
		}
		if d.places[at] != 0 {
			at = 0
		}
	}
	if at == 0 && seed > 1 {
		// An even one comes to the other half than the one before, an odd one to the other quarter of it.
		before := 0
		for s := seed - 1; s >= 1 && before == 0; s-- {
			for p, w := range d.places {
				if w != 0 && int(d.who[w].Seeding) == s && s <= seeds {
					before |= 1 << d.section(p)
				}
			}
		}
		mask := 0x0f
		if seed%2 == 1 {
			if before&mask == 0 {
				mask = 0xf0
			}
			if quarter := mask & 0x33; before&quarter == 0 {
				mask = quarter
			} else {
				mask &= 0xcc
			}
		} else if before&mask != 0 {
			mask = 0xf0
		}
		at = d.best(i, mask&^before)
	}
	if at == 0 {
		at = d.best(i, everywhere)
	}
	return at
}

// best takes one of the best free places in the sections of the mask.
func (d *drawing) best(i, mask int) int {
	if mask == 0 {
		return 0
	}
	n := len(d.places) - 1 // JudoShiai draws a number here that it does not use
	low, high := binary.TrailingZeros(uint(mask)), binary.Len(uint(mask))
	d.dice(n/seeds*high - n/seeds*low)
	return d.bestPlace(i, d.avoid(i), func(p int) bool {
		return mask&(1<<d.section(p)) != 0 && !(d.first && numberOf(p, n, d.draw) > len(d.who)-1)
	})
}

// bestPlace takes one of the least bad free places among those that are allowed.
func (d *drawing) bestPlace(i int, bad []int, allowed func(at int) bool) int {
	least, found := 10000, []int{}
	for p := 1; p < len(d.places); p++ {
		if d.places[p] != 0 || !allowed(p) {
			continue
		}
		if bad[p] < least {
			least, found = bad[p], nil
		}
		if bad[p] == least {
			found = append(found, p)
		}
	}
	if len(found) == 0 {
		return 0
	}
	if d.who[i].Seeding != 0 { // the first of a pair, when there is one
		var odd []int
		for _, p := range found {
			if p%2 == 1 {
				odd = append(odd, p)
			}
		}
		if len(odd) > 0 {
			found = odd
		}
	}
	return found[d.dice(len(found))]
}

// avoid tells how bad every place is.
func (d *drawing) avoid(i int) []int {
	n := len(d.places) - 1
	bad := make([]int, n+1)
	for p := 1; p <= n; p++ { // someone to meet at once, and more so a seeded one
		if w := d.places[(p-1)^1+1]; w != 0 {
			bad[p]++
			if seed := int(d.who[w].Seeding); seed != 0 {
				bad[p] += seeds + 1 - seed
			}
		}
	}
	var in [4]int // the quarters, and then the halves, are to have as many
	for p := 1; p <= n; p++ {
		if d.places[p] != 0 {
			in[(p-1)/(n/4)]++
		}
	}
	for p := 1; p <= n; p++ {
		q := (p - 1) / (n / 4)
		if in[q] > in[q^1] {
			bad[p]++
		}
		if in[q]+in[q^1] > in[q^2]+in[q^3] {
			bad[p] += 2
		}
	}
	for size := 2; size < n; size *= 2 { // others from the same club or country, the nearer the worse
		for from := 1; from <= n; from += size {
			most := 0
			for _, w := range d.places[from : from+size] {
				same := 0
				if w != 0 {
					same = d.mates(w, i)
				}
				if same == 0 {
					continue
				}
				v := binary.OnesCount(uint(same))
				if d.who[w].Seeding != 0 {
					v++
				}
				most = max(most, v)
			}
			for p := from; p < from+size; p++ {
				bad[p] += 4 * most
			}
		}
	}
	return bad
}

// improve lets two change places as long as that makes the draw better: always the two that make it best.
// Seeded athletes stay where they are.
//
// deviation D-52: JudoShiai stops after a second, so that a large category is drawn better on a fast computer.
func (d *drawing) improve() {
	n := len(d.places) - 1
	at := make([]int, len(d.who)) // where an athlete is
	for p, i := range d.places {
		at[i] = p
	}
	// What two athletes from the same club or country cost, wherever they are.
	apart := make([][]int, len(d.who))
	for i := range apart {
		apart[i] = make([]int, len(d.who))
		for j := range apart[i] {
			if i == 0 || j == 0 || i == j {
				continue
			}
			same := d.mates(i, j)
			apart[i][j] = 2 * binary.OnesCount(uint(same))
			if same&sameClub != 0 && d.who[i].ClubSeeding != 0 && d.who[j].ClubSeeding != 0 {
				apart[i][j] += 6
			}
		}
	}
	levels := binary.Len(uint(n - 1))
	cost := func(i, j, p, q int) int {
		c := apart[i][j]
		if i > j {
			i, j, p, q = j, i, q, p
		}
		if d.who[i].Seeding != 0 && q == p+1 {
			c += 16
		}
		if c == 0 {
			return 0
		}
		return c << (levels - binary.Len(uint((p-1)^(q-1))))
	}
	// all is what an athlete costs in a place, but for the two that change.
	all := func(i, p, x, y int) (sum int) {
		if i == 0 {
			return 0
		}
		for j := 1; j < len(d.who); j++ {
			if j != x && j != y && at[j] != 0 { // someone may have been cut
				sum += cost(i, j, p, at[j])
			}
		}
		return sum
	}
	empty := make([]int, n/4) // empty places in every four
	for p := 1; p <= n; p++ {
		if d.places[p] == 0 {
			empty[(p-1)/4]++
		}
	}
	gaps := func() (sum int) {
		most := 0
		for _, e := range empty {
			if most = max(most, e); e > 1 {
				sum += e
			}
		}
		return sum + most
	}
	for {
		best, x, y := 0, 0, 0
		now := gaps()
		for p := 1; p < n; p++ {
			for q := p + 1; q <= n; q++ {
				i, j := d.places[p], d.places[q]
				if d.who[i].Seeding != 0 || d.who[j].Seeding != 0 || i == 0 && j == 0 {
					continue
				}
				better := all(i, p, i, j) + all(j, q, i, j) - all(i, q, i, j) - all(j, p, i, j)
				if a, b := (p-1)/4, (q-1)/4; a != b && (i == 0) != (j == 0) {
					if j == 0 {
						a, b = b, a
					}
					empty[a]--
					empty[b]++
					better += now - gaps()
					empty[a]++
					empty[b]--
				}
				if better > best {
					best, x, y = better, p, q
				}
			}
		}
		if best == 0 {
			return
		}
		i, j := d.places[x], d.places[y]
		if (i == 0) != (j == 0) {
			from, to := (x-1)/4, (y-1)/4 // the empty place moves from one to the other
			if j == 0 {
				from, to = to, from
			}
			empty[from]--
			empty[to]++
		}
		d.places[x], d.places[y] = j, i
		at[i], at[j] = y, x
	}
}
