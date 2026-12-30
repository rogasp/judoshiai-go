// SPDX-License-Identifier: GPL-3.0-or-later

package weigh

import (
	_ "embed"
	"fmt"
	"strings"
	"testing"
)

// What JudoWeight 4.4.2's own C functions answer.
//
//go:embed testdata/original.txt
var original string

func TestSameAsTheOriginal(t *testing.T) {
	var b strings.Builder
	for _, s := range []string{"", "?", "---", "35.4", "35,4", "29.999", "-2.5", "007.05", "1.2.3", "1.23456", "12a3.4", "300", "0.05"} {
		fmt.Fprintf(&b, "%d %s\n", Grams(s), Text(Grams(s)))
	}
	for _, rows := range [][]int{{}, {0, 500}, {20000, 20500, 40000, 41000}, {20000, 20500, 40000, 41000, 100000, 99000}, {30000, 30000}, {10000, 9000, 50000, 50100, 80000, 80900, 120000, 121500}} {
		c := Correction{Used: true}
		for i := 0; i < len(rows); i += 2 {
			c.Rows[i/2] = Point{rows[i], rows[i+1]}
		}
		for w := -1000; w < 160000; w += 777 {
			fmt.Fprintf(&b, "%d\n", c.Correct(w))
		}
	}
	got, want := strings.Split(b.String(), "\n"), strings.Split(original, "\n")
	if len(got) != len(want) {
		t.Fatal(len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("line %d: %s, want %s", i+1, got[i], want[i])
		}
	}
}

func TestTableOrder(t *testing.T) {
	c := Correction{Rows: [Points]Point{{40000, 41000}, {}, {20000, 20500}}}
	// An empty row goes first, as in JudoWeight: it stands for an empty scale showing 0.
	if !c.Sort() || c.Rows[0].Real != 0 || c.Rows[1].Real != 20000 || c.Rows[2].Real != 40000 {
		t.Fatal(c)
	}
	bad := Correction{Rows: [Points]Point{{20000, 41000}, {40000, 20500}}}
	if bad.Sort() {
		t.Fatal("the scale cannot show less for more")
	}
}
