// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"regexp"
	"strings"
	"testing"

	"judoshiaigo/internal/paper"
)

var tags = regexp.MustCompile(`<[^>]*>`)

// What JudoShiai 4.4.2 wrote for each word, read from its own picture of this sheet.
const asWritten = `n Cleo Demoqvist Testbyns Judo SWE
q Demoqvist/1.kyu/62.63
d Cleo Demoqvist, Testbyns Judo (1.kyu)
p 100 a 100 b 100 c 100 d win e win f 100 w HAN
s 100 a 100 b 100
n Inès Provmäki Fiktivstads Budo SWE
q Provmäki/2.kyu/62.26
d Inès Provmäki, Fiktivstads Budo (2.kyu)
p 0 a 0 b 0 c 0 d 0 e  f zip w
s 000H a 000H b 000H
t 3:43 time 3:43 no 1 mn 1 win Cleo
n Cleo Demoqvist Testbyns Judo SWE
q Demoqvist/1.kyu/62.63
d Cleo Demoqvist, Testbyns Judo (1.kyu)
p 0 a 0 b 0 c 0 d 0 e  f zip w
s 000s1 a 000s1 b 000s1
n Nora Mallström Eksempel Judoklubb NOR
q Mallström/6.kyu/63.00
d Nora Mallström, Eksempel Judoklubb (6.kyu)
p 100 a 100 b 100 c 100 d win e win f 100 w IPO
s 100 a 100 b 100
t 3:27 time 3:27 no 2 mn 2 win Nora
n Inès Provmäki Fiktivstads Budo SWE
q Provmäki/2.kyu/62.26
d Inès Provmäki, Fiktivstads Budo (2.kyu)
p 100 a 100 b 100 c 100 d win e win f 100 w (H)
s 100 a 100 b 100
n Nora Mallström Eksempel Judoklubb NOR
q Mallström/6.kyu/63.00
d Nora Mallström, Eksempel Judoklubb (6.kyu)
p 10 a 10 b 10 c 10 d 10 e  f 10 w (H)
s 010 a 010 b 010
t 2:48 time 2:48 no 3 mn 3 win Inès
c1 Cleo Demoqvist w 1 p 100 r 2 n
c2 Inès Provmäki w 1 p 100 r 3 n
c3 Nora Mallström w 1 p 110 r 1 n
c4  w  p  r  n
r1 Nora Mallström Eksempel Judoklubb
r2
r3 Inès Provmäki Fiktivstads Budo
r4
i Hundramannaslaget  Testbyhallen SeniorF-63 tat 3 n 3 pct 100%  Competitors Pos
struck
struck2`

func words(t *testing.T) (*printer, Category) {
	t.Helper()
	p := copied(t, "custom/words.shi").printer(Look{Lang: "en"})
	return p, *p.cat(10012)
}

func lines(s string) (list []string) {
	for _, l := range strings.Split(strings.ReplaceAll(s, "</text>", "\n"), "\n") {
		if l = strings.TrimSpace(tags.ReplaceAllString(l, "")); l != "" {
			list = append(list, l)
		}
	}
	return list
}

func TestTemplateAsRecorded(t *testing.T) {
	p, k := words(t)
	got, want := lines(p.fill(k, plain(k.written.templates[0]))), strings.Split(asWritten, "\n")
	if len(got) != len(want) {
		t.Fatalf("%d lines, not %d", len(got), len(want))
	}
	for i := range want {
		if strings.Join(strings.Fields(strings.ReplaceAll(got[i], "%x50", "")), " ") != strings.Join(strings.Fields(want[i]), " ") {
			t.Errorf("got  %q\nwant %q", got[i], want[i])
		}
	}
}

// Match 10 is an ippon in golden score, which is worth 1 in the table of matches. JudoShiai 4.4.2 writes 100.
func TestPointsInGoldenScore(t *testing.T) {
	p := copied(t, "custom/gold.shi").printer(Look{Lang: "en"})
	k := *p.cat(10001)
	if got := p.fill(k, "%m10p1-1 %m10p2-1 %m9p1-1 %m8p1-1"); tags.ReplaceAllString(got, "") != "100 0 100 1" {
		t.Error(got)
	}
}

func TestTemplateWords(t *testing.T) {
	p, k := words(t)
	k.written.pools[0].name = "Pool_A1"
	for _, c := range [][2]string{
		{"%m1-1-hm1-last!", `<tspan class="cmp105"></tspan><tspan class="cmp105" text-decoration="line-through">Demoqvist</tspan>`}, // deviation D-211
		{"%m1-1-hm2-last!", `<tspan class="cmp105"></tspan>`},
		{"<text%h-m1-1>", `<text text-decoration='line-through'>`}, // deviation D-212
		{"%c-Pool_A1-1last! %c-Pool_A1-1w", `<tspan class="cmp105">Demoqvist</tspan> 1`},
		{"%r0last %r99last %t99 %m0-1-last %m99-1-last %m-1 %c99last %c0w", "       "}, // D-213
		{"100% %", "100% %"},
		{"%(lisp (x))m1-1-last!after%[lua]!", "after"},
		{"%(never ends", ""},
		{"%m1-1-'&lt;x'last!", `<tspan class="cmp105">&lt;xDemoqvist</tspan>`},
		{"%m1-1-'never ends", `<tspan class="cmp105">never ends</tspan>`},
	} {
		if got := p.fill(k, c[0]); got != c[1] {
			t.Errorf("%s\ngot  %s\nwant %s", c[0], got, c[1])
		}
	}
}

func TestWaysToWin(t *testing.T) {
	p, _ := words(t)
	for _, c := range []struct {
		f    fight
		want string
	}{
		{fight{bluePoints: 10, legend: 2}, "(H)"},
		{fight{bluePoints: 10, blueScore: 1 << 16}, "IPO"},
		{fight{bluePoints: 10, blueScore: 2 << 12}, "WIP"}, // deviation D-209, and the next two
		{fight{whitePoints: 7, whiteScore: 1 << 12}, "WAZ"},
		{fight{whitePoints: 5, whiteScore: 1 << 8, legend: 0x100}, "GSY"},
		{fight{whitePoints: 1, legend: 0x100}, "GSD"},
		{fight{whitePoints: 10, blueScore: 3}, "HAN"},
		{fight{legend: 99}, ""},
		{fight{legend: -1}, ""},
	} {
		if got := p.wayToWin(c.f); got != c.want {
			t.Errorf("%+v: %q, not %q", c.f, got, c.want)
		}
	}
}

// An example shows everybody, every match and every place once it is filled in.
func TestExampleSheets(t *testing.T) {
	var day teamDay
	unpacked(t, "custom/day-e1", &day)
	systems := copied(t, "custom/d1.shi").data.systems
	systems = append(systems, day.open(t).data.systems...)
	for _, k := range systems {
		svg := k.example()
		w, h, err := paper.Size(svg)
		if err != nil || w < 600 || w > 2000 || h < w || h > 4000 {
			t.Errorf("%s: %v x %v %v", k.short, w, h, err)
		}
		if missed, err := (&paper.Page{W: 595, H: 842}).Draw(svg); err != nil || len(missed) > 0 {
			t.Errorf("%s: %v %v", k.short, missed, err)
		}
		if n := strings.Count(svg, "%r"); n != len(k.places) {
			t.Errorf("%s: %d places", k.short, n)
		}
	}
}

func FuzzFill(f *testing.F) {
	for _, s := range []string{"%m1-1-hm1-first!", "%m1p1-3=10'x'1!", "%c-a-1w", "%(a", "%[a]", "%r1|a|", "%hm1-1"} {
		f.Add(s)
	}
	var p *printer
	var k Category
	f.Fuzz(func(t *testing.T, s string) {
		if p == nil {
			p, k = words(t)
		}
		if out := p.fill(k, s); len(out) > 200*len(s)+1000 {
			t.Fatalf("%d of %d", len(out), len(s))
		}
	})
}
