// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"slices"
	"testing"
)

// What a file says is made complete as 4.4.2 does it. All of it is seen in TestManyAsRecorded too.
func TestCompleted(t *testing.T) {
	points := func(is map[string]string, more string) (list []string) {
		for _, i := range pointItems {
			list = append(list, is[i+more])
		}
		return
	}
	for _, c := range []struct {
		name string
		info map[string]string
		draw int
		want []string
	}{
		{"nothing", nil, 0, []string{"200", "20", "2", "0"}},
		{"empty", map[string]string{"IpponValue": "", "YukoValue": "5"}, 0, []string{"200", "20", "5", "0"}},
		{"old", map[string]string{"UsePts_10_7_5_1": "1", "WazaariValue": "3"}, 0, []string{"20", "14", "10", "0"}},
		{"old, but new ones are there", map[string]string{"UsePts_10_7_5_1": "1", "IpponValue": "100", "YukoValue": "1"}, 0, []string{"100", "", "1", ""}},
		{"Finland chose before the file", map[string]string{"UsePts_10_7_5_1": "1"}, drawFinnish, []string{"20", "2", "0", "0"}},
		{"Finland, turned off", map[string]string{"UsePts_10_7_5_1": "1", "UseIjfPoints": "0"}, drawFinnish, []string{"20", "14", "10", "0"}},
	} {
		if is := points(completed(c.info, c.draw), ""); !slices.Equal(is, c.want) {
			t.Error(c.name, is)
		}
	}
	if is := completed(map[string]string{"DefaultCat1": "0 2 2 18 0"}, 0); is["DefaultCat2"] != "" {
		t.Error("the first one decides for all", is["DefaultCat2"])
	}
	if is := completed(map[string]string{"IpponValue2": "", "YukoValue2": "4"}, 0); !slices.Equal(points(is, "2"), []string{"200", "20", "4", "0"}) {
		t.Error(points(is, "2"))
	}
}

// Only what can be made again is taken away. deviation D-90
func TestForeignDrawingStays(t *testing.T) {
	c, _ := example(t)
	defer func() { _ = c.close() }()
	c.faults = true
	k := c.data.Categories[0]
	for _, kind := range []struct{ system, flag int32 }{{systemCustom, 0}, {systemPool, TeamEvent}, {systemPool, Team}} {
		i := slices.IndexFunc(c.data.Categories, func(o Category) bool { return o.Index == k.Index })
		c.data.Categories[i].System, c.data.Categories[i].Deleted, c.data.Categories[i].Count = kind.system, kind.flag, 2
		c.data.fights = []fight{{category: k.Index, number: 1, blue: 10, white: 11}}
		said(t, c.Undraw(k.Index), "This drawing can only be made in JudoShiai")
		if n := len(c.data.fights); n != 1 {
			t.Fatal(kind, n, "matches")
		}
		// without a match there is nothing to lose
		c.data.fights = nil
		if c.book().onlyThere(c.data.Categories[i]) {
			t.Error(kind, "has no matches")
		}
	}
}
