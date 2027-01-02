// SPDX-License-Identifier: GPL-3.0-or-later
// Follows medal-matches.c and db-matches.c in judoshiai/, see NOTICE.

package shiai

import (
	"cmp"
	"slices"
)

// The kinds of medal matches that Move Medal Matches knows, in the order of Format.Medals.
const (
	medalFinal = iota
	medalBronze1
	medalBronze2
	medalPoolLast
)

// medal is the number of a kind of medal match, 0 when the category has none.
func (k *desk) medal(c *Category, kind int) int32 {
	switch c.System {
	case systemPool, systemBestOf3, systemTwoPools2, systemTwoPools3:
		last := int32(0)
		if kind == medalPoolLast {
			for _, f := range k.fights {
				if f.category == c.Index {
					last = max(last, f.number)
				}
			}
		}
		return last
	case systemTwoPools:
		if kind != medalPoolLast {
			return inPools(c.System, c.Count) + [...]int32{3, 1, 2}[kind]
		}
		return 0
	case systemFourPools:
		if kind != medalPoolLast {
			return inPools(c.System, c.Count) + [...]int32{7, 5, 6}[kind]
		}
		return 0
	}
	t := c.tree()
	if t == nil || kind == medalPoolLast || c.Table == tableModified && kind == medalBronze2 {
		return 0
	}
	at := [...]int{2, 0, 1}[kind]
	if c.Table == tableModified && kind == medalBronze1 {
		at = 1
	}
	return int32(t.medals[at]) //nolint:gosec // at most 511
}

// MoveMedals gives the medal matches of every category a mat, or lets them wait. Those that have been moved already stay.
func (c *Contest) MoveMedals(to [4]Medal) error {
	return c.work(func(k *desk) error {
		for _, m := range to {
			if m.Mat < 0 || m.Mat > k.tatamis() {
				return Problem{"The number of mats is not right", ""}
			}
		}
		list := slices.Clone(k.Categories)
		slices.SortStableFunc(list, func(x, y Category) int {
			return cmp.Or(int(x.Mat-y.Mat), int(x.Group-y.Group), int(x.Index-y.Index))
		})
		for i := range list {
			o := &list[i]
			if !o.ours() {
				continue
			}
			for kind, m := range to {
				f := k.fight(o.Index, k.medal(o, kind))
				if f == nil || f.mat != 0 || f.order != 0 {
					continue
				}
				f.mat, f.comment = m.Mat, 0
				if m.Delay && !f.fought() { // deviation D-165
					f.comment = isWaiting
				}
				if o.Deleted&TeamEvent == 0 || k.faults {
					continue
				}
				for i := range k.fights { // deviation D-191: with teams it is the weight classes that are fought
					if s := &k.fights[i]; s.event() == o.Index && s.sub() == f.number && !s.fought() {
						s.mat, s.order, s.comment = f.mat, 0, f.comment
					}
				}
			}
			if o.Count == 2 {
				k.numbered(o.Index)
			}
		}
		k.all()
		return nil
	})
}
