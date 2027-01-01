// SPDX-License-Identifier: GPL-3.0-or-later
// Follows properties.c and db.c in JudoShiai, see NOTICE.

package shiai

import (
	"errors"
	"slices"
	"strings"
)

// How older versions wrote what a win is worth, and the points each of them stands for: ippon, waza-ari, yuko and
// hantei, twice as many for the halves. The first one that is chosen counts.
var oldPoints = []struct {
	item   string
	points [4]string
}{
	{"UseIjfPoints", [4]string{"20", "2", "0", "0"}},
	{"UsePts_100_10_1_h", [4]string{"200", "20", "2", "0"}},
	{"UsePts_10_7_5_1", [4]string{"20", "14", "10", "0"}},
	{"UsePts_10_1_h", [4]string{"20", "2", "1", "0"}},
	{"UsePts_10_3_1", [4]string{"20", "6", "2", "0"}},
	{"UsePts_10_5_1", [4]string{"20", "10", "2", "0"}},
}

var (
	pointItems = [4]string{"IpponValue", "WazaariValue", "YukoValue", "HanteiValue"}
	usual      = [4]string{"200", "20", "2", "0"}
)

// completed is the settings as JudoShiai has them when a competition is open: one that is missing or empty gets the value of the
// drawing system, and the points of older versions are made into those of now.
func completed(info map[string]string, draw int) map[string]string {
	is := map[string]string{}
	standard := defaults.Systems[draw].Info
	for _, i := range standard {
		is[i[0]] = info[i[0]]
	}
	systems, second := is["DefaultCat1"] == "", is["IpponValue2"] == "" // the first of them decides for all
	for _, i := range standard {
		item, value := i[0], i[1]
		switch {
		case strings.HasPrefix(item, "DefaultCat"):
			if systems {
				is[item] = value
			}
		case slices.Contains(pointItems[:], item), slices.Contains(pointItems[:], strings.TrimSuffix(item, "2")):
		case is[item] == "":
			is[item] = value
		}
	}
	if is["IpponValue"] == "" {
		at := slices.IndexFunc(oldPoints, func(o struct {
			item   string
			points [4]string
		}) bool {
			return strings.HasPrefix(is[o.item], "1")
		})
		for n, item := range pointItems {
			if at >= 0 {
				is[item] = oldPoints[at].points[n]
			} else if is[item] == "" {
				is[item] = usual[n]
			}
		}
	}
	for n, item := range pointItems {
		if second && is[item+"2"] == "" {
			is[item+"2"] = usual[n]
		}
	}
	return is
}

// complete puts the settings in the file in order. "Three matches for two" is a system of its own since long: a category that is
// drawn that way gets it.
func (f *file) complete(draw int) error {
	info := map[string]string{}
	if err := read(f, "info", "", []string{"item", "value"}, func(i *[2]string) []any { return []any{&i[0], &i[1]} }, func(i [2]string) { info[i[0]] = i[1] }); err != nil {
		return err
	}
	is := completed(info, draw)
	three := number(is["three_matches_for_two"]) != 0
	if three {
		is["three_matches_for_two"] = "0"
	}
	changed := []string{}
	for item, value := range is {
		if was, there := info[item]; !there || was != value {
			changed = append(changed, item)
		}
	}
	if len(changed) == 0 {
		return nil
	}
	slices.Sort(changed)
	return f.write(func(run func(string, ...any) error) (err error) {
		for _, item := range changed {
			err = errors.Join(err, run("INSERT INTO info VALUES (?, ?) ON CONFLICT(item) DO UPDATE SET value=excluded.value", item, is[item]))
		}
		if three {
			err = errors.Join(err, run(`UPDATE categories SET "system"=?, "wishsys"=? WHERE "system"=? AND "numcomp"=2`, systemBestOf3, wantBestOf3, systemPool))
		}
		return err
	})
}
