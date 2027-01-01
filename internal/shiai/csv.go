// SPDX-License-Identifier: GPL-3.0-or-later
// Follows print.c in JudoShiai, see NOTICE.

package shiai

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// MatchFile is what a file of the matches is to have.
type MatchFile struct{ NotStarted, Started, Finished, Unmatched, Result, Score, Comment bool }

var decided = map[int32]string{flagGold: "Gold medal match", flagBronzeA: "Bronze match A", flagBronzeB: "Bronze match B",
	flagSemifinalA: "Semifinal A", flagSemifinalB: "Semifinal B", flagSilver: "Silver medal match"}

// MatchCSV is the matches, a line each, for a spreadsheet. Word gives a text in the language of the screen.
func (c *Contest) MatchCSV(want MatchFile, word func(string) string) string {
	p := c.printer(Look{Lang: "en"})
	c.mu.Lock()
	is := c.statuses()
	c.mu.Unlock()
	fights := slices.Clone(p.fights)
	slices.SortStableFunc(fights, func(a, b fight) int { return cmp.Or(int(a.category-b.category), int(a.number-b.number)) })
	quoted := func(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` } // deviation D-70: a quote in a name does not break the line
	who := func(i int32) string {
		a := p.athlete(i)
		if a == nil {
			return quoted(" , ")
		}
		return quoted(a.First + " " + a.Last + ", " + p.as.club(a, inLists)) // the name is as it always was, as in JudoShiai
	}
	var b strings.Builder
	for _, f := range fights {
		k := p.cat(f.category)
		s := is[f.category&0xffff]
		if f.deleted&Deleted != 0 || f.blue == bye || f.white == bye || want.Unmatched && f.fought() {
			continue
		}
		if k != nil && !(want.NotStarted && s.real && !s.fought || want.Started && s.fought && s.left || want.Finished && s.fought && !s.left) {
			continue
		}
		name := ""
		if k != nil {
			name = k.Name
		}
		fmt.Fprintf(&b, "%s,\"%d\",%s,%s", quoted(name), f.number, who(f.blue), who(f.white))
		if want.Result {
			b.WriteString("," + quoted(p.pointsText(f.bluePoints, name)+"-"+p.pointsText(f.whitePoints, name)))
		}
		if want.Score {
			fmt.Fprintf(&b, ",\"%05x-%05x\"", f.blueScore, f.whiteScore)
		}
		if want.Comment {
			text := ""
			if k != nil && k.ours() {
				if text = decided[k.decides(f.number)]; text != "" {
					text = word(text)
				}
			}
			b.WriteString("," + quoted(text))
		}
		b.WriteString("\r\n")
	}
	return b.String()
}
