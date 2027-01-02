// SPDX-License-Identifier: GPL-3.0-or-later
// Follows get_bracket_2 in judoshiai/httpd.c and match_on_page in match-data.c in JudoShiai, see NOTICE.

package shiai

import "bytes"

/* what an info board gets straight from our own competition */

// Countries of the athletes, for the flags.
func (c *Contest) Countries() map[int32]string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[int32]string{}
	for _, p := range c.data.People {
		if p.Deleted&Deleted == 0 {
			out[p.Index] = p.Country
		}
	}
	return out
}

// Bracket is a picture of the page of the sheet that a match is on, nil when there is none. As in JudoShiai
// 4.4.2 the match is not marked: the part that would write the names in red is switched off in its source.
func (c *Contest) Bracket(category, number int32, lang string) ([]byte, error) {
	p := c.printer(Look{Lang: lang})
	k := p.cat(category)
	if k == nil || k.System == 0 || !k.ours() {
		return nil, nil
	}
	var out bytes.Buffer
	err := p.sheetPage(*k, p.pageOf(*k, fight{category: category, number: number}.bout())).PNG(&out, 2)
	return out.Bytes(), err
}

// pageOf gives the page a match is on, from 0.
func (b book) pageOf(k Category, number int32) int {
	size := k.System - knockout
	switch t := k.tree(); {
	case t != nil && size < 3:
		return 0
	case t != nil && number <= 16*(size-1): // the first round, 16 matches on each page
		return int(number-1) / 16
	case t != nil && int(number) < len(t.pages):
		return min(int(t.pages[number]), k.Pages()-1)
	case t != nil || k.pools() < 2 || number < 1:
		return 0
	}
	// deviation D-130
	// JudoShiai takes the matches that decide off the matches in the pools, so that it shows the last page too soon.
	pairs := b.pairs(k.System, k.Count)
	if int(number) > len(pairs) {
		return k.Pages() - 1
	}
	if k.pools() == 4 {
		for i, part := range (&pool{n: k.Count}).parts(4) {
			if first := pairs[number-1][0]; first >= part.from && first < part.from+part.n {
				return i / 2
			}
		}
	}
	return 0
}

// Speaks tells whether the sheets have a language.
func Speaks(lang string) bool { return wordLists[lang].Words != nil }
