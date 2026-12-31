// SPDX-License-Identifier: GPL-3.0-or-later

package paper

import (
	"bytes"
	"math"
	"os"
	"testing"
)

const all = "Åsa Öström, Søren Ærø, Émile Łukasz Çelik, Zoë Ñandú"

func example() *Page {
	p := &Page{W: 630, H: 891}
	p.Middle(315, 60, 21.4, true, "Hundramannaslaget   Tävling Ø")
	p.Text(40, 100, 12, false, all)
	p.Text(40, 120, 12, true, all)
	p.Text(40, 140, 12, false, "Олександр Їжаківський, Γιώργος, דוד 81 כהן")
	p.Text(40, 160, 12, true, "Олександр Їжаківський, Γιώργος, דוד 81 כהן")
	p.Box(40, 200, 300, 100, 2)
	p.Fill(60, 220, 100, 40, Color{200, 200, 200})
	p.Line(40, 250, 340, 250, 1)
	p.Path("M40 400H200q10 0 10 10V500l30 30h40v20h-40z", 1)
	p.Ring(400, 400, 8, 1)
	p.Middle(400, 404, 10.7, false, "12")
	return p
}

func TestWidths(t *testing.T) { // the measures of Arial, and of Helvetica
	for _, c := range []struct {
		text string
		bold bool
		want float64
	}{{"i", false, 0.222}, {"W", false, 0.944}, {" ", false, 0.278}, {"Competitors", false, 5.391}, {"Ö", false, 0.778}, {"W", true, 0.944}, {"i", true, 0.278}, {"Pos", true, 1.834}} {
		if got := Width(c.text, 1, c.bold); math.Abs(got-c.want) > 0.002 {
			t.Error(c.text, c.bold, got, c.want)
		}
	}
}

func TestNoEmptyBoxes(t *testing.T) { // deviation D-64
	for _, l := range letters("علی a", true) {
		if l.glyph == 0 || l.char > 127 {
			t.Errorf("%c", l.char)
		}
	}
}

func TestAllLettersAreThere(t *testing.T) {
	for _, bold := range []bool{false, true} {
		for _, l := range letters(all+"Їжаківський Ґ Ъ Ы Ş Ğ İ Ț Đ ß Þ ð Γιώργος דוד „“”–—…'", bold) {
			if l.glyph == 0 {
				t.Errorf("%c is missing", l.char)
			}
		}
	}
}

func TestFiles(t *testing.T) {
	var pdf, png bytes.Buffer
	lying := &Page{W: 891, H: 630, Turn: true}
	lying.Text(50, 50, 20, true, "Liggande ä")
	if err := PDF(&pdf, "Blåbär", A4, example(), lying); err != nil {
		t.Fatal(err)
	}
	if err := example().PNG(&png, 1); err != nil {
		t.Fatal(err)
	}
	t.Log(pdf.Len(), png.Len())
	if to := os.Getenv("PAPER_OUT"); to != "" {
		_ = os.WriteFile(to+"/t.pdf", pdf.Bytes(), 0o600)
		_ = os.WriteFile(to+"/t.png", png.Bytes(), 0o600)
	}
}
