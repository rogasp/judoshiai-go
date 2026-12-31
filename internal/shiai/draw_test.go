// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"testing"
)

// JudoShiai's own random numbers cannot be had again, but what it can come up with can: pools of thirteen
// kinds, drawn 160 times each by JudoShiai 4.4.2. Letters are the athletes in the order of the list.
func TestDrawsAsJudoShiai(t *testing.T) {
	b, err := os.ReadFile("testdata/draws.json")
	ok(t, err)
	var r struct {
		Kinds map[string][][]any // club, country, seeding and club seeding of each
		Drawn map[string][]string
	}
	ok(t, json.Unmarshal(b, &r))
	dice := rand.New(rand.NewPCG(1, 2)).IntN
	const many = 20000
	for kind, all := range r.Kinds {
		var list []Person
		for i, k := range all {
			list = append(list, Person{Index: int32(i), Club: k[0].(string), Country: k[1].(string), Seeding: int32(k[2].(float64)), ClubSeeding: int32(k[3].(float64))})
		}
		ours := map[string]int{}
		at := make([][]float64, len(list)) // how often an athlete gets a place
		for i := range at {
			at[i] = make([]float64, len(list))
		}
		for range many {
			s := ""
			for place, who := range drawPlaces(list, options{system: systemPool}, dice)[1:] {
				s += string(rune('a' + who))
				at[who][place]++
			}
			ours[s]++
		}
		theirs := make([][]float64, len(list))
		for i := range theirs {
			theirs[i] = make([]float64, len(list))
		}
		n := float64(len(r.Drawn[kind]))
		for _, s := range r.Drawn[kind] {
			if ours[s] == 0 {
				t.Errorf("%s: JudoShiai drew %s, that never comes up here", kind, s)
			}
			for place, who := range s {
				theirs[who-'a'][place]++
			}
		}
		for who := range at {
			for place := range at {
				p := at[who][place] / many
				if theirs[who][place] == 0 && p < 0.15 {
					continue
				}
				// Four and a half standard deviations: there are some four hundred of them.
				if d := theirs[who][place]/n - p; d*d > 20*max(p*(1-p), 0.01)/n {
					t.Errorf("%s: athlete %d gets place %d %.0f%% of the time, in JudoShiai %.0f%%", kind, who+1, place+1, p*100, theirs[who][place]/n*100)
				}
			}
		}
	}
}
