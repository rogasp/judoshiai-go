// SPDX-License-Identifier: GPL-3.0-or-later
// Follows set_judogi_status and get_judogi_status in db-matches.c in JudoShiai, see NOTICE.

package shiai

import (
	"slices"

	"judoshiaigo/internal/wire"
)

const (
	flagControl1NOK = 0x1000
	flagControl2NOK = 0x4000

	checkedAhead = 3  // only the first matches on each mat can be marked
	matchesAhead = 40 // as many as JudoShiai keeps in order
)

// SetJudogi marks the judogi of an athlete as checked. It belongs to the matches, not to the athlete: the next
// match has to be checked again. Nothing else changes, so the order of the matches is left as it is.
func (c *Contest) SetJudogi(index, flags int32) error {
	if index <= realPerson {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	k := c.desk()
	for mat := int32(1); mat <= mostMats; mat++ {
		q := slices.Clone(k.order[mat]) // the other one is still shown if it cannot be saved
		for n := range min(checkedAhead, len(q)) {
			m := &q[n]
			ok, nok := int32(flagControl1OK), int32(flagControl1NOK)
			if m.blue != index {
				if m.white != index {
					continue
				}
				ok, nok = flagControl2OK, flagControl2NOK
			}
			m.deleted &^= ok | nok
			if flags&wire.JudogiOK != 0 {
				m.deleted |= ok
			} else if flags&wire.JudogiNOK != 0 {
				m.deleted |= nok
			}
			if f := k.fight(m.category, m.number); f != nil {
				f.deleted = m.deleted
			}
			k.order[mat], k.mats[mat] = q, true
		}
	}
	return c.finish(k, Change{})
}

// judogi is what the first match an athlete has to come says. OK from the weigh-in is not in it, though the
// boards are told of it: so it is in JudoShiai. With the lock held.
func (c *Contest) judogi(index int32) int32 {
	for n := range matchesAhead {
		for mat := int32(1); mat <= mostMats; mat++ {
			if n >= len(c.order[mat]) {
				continue
			}
			m, ok, nok := c.order[mat][n], int32(flagControl1OK), int32(flagControl1NOK)
			if m.blue != index {
				if m.white != index {
					continue
				}
				ok, nok = flagControl2OK, flagControl2NOK
			}
			switch {
			case m.deleted&ok != 0:
				return wire.JudogiOK
			case m.deleted&nok != 0:
				return wire.JudogiNOK
			}
			return 0
		}
	}
	return 0
}
