// SPDX-License-Identifier: GPL-3.0-or-later

package paper

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"strings"
)

// Paper sizes in points.
var (
	A4      = [2]float64{595, 842}
	AsDrawn = [2]float64{}
)

// PDF writes the pages in one file. Each fills a paper of the given size, and one that lies down is turned.
func PDF(w io.Writer, title string, size [2]float64, pages ...*Page) error {
	d := &pdf{}
	d.add("<</Type/Catalog/Pages 2 0 R>>")
	d.add("") // the pages, when they are known
	info := d.add("<</Title " + pdfText(title) + "/Producer(JudoShiaiGO)>>")
	used := map[*font]map[uint16]rune{}
	fonts := d.add("")
	var kids strings.Builder
	for _, p := range pages {
		wide, high := size[0], size[1]
		var b bytes.Buffer
		switch {
		case size == AsDrawn:
			wide, high = p.W, p.H
			fmt.Fprintf(&b, "1 0 0 -1 0 %s cm\n", num(high))
		case p.Turn:
			fmt.Fprintf(&b, "0 %[1]s %[2]s 0 0 0 cm\n", num(high/p.W), num(wide/p.H))
		default:
			fmt.Fprintf(&b, "%s 0 0 %s 0 %s cm\n", num(wide/p.W), num(-high/p.H), num(high))
		}
		p.draw(&b, used)
		n := d.stream("", b.Bytes())
		n = d.add(fmt.Sprintf("<</Type/Page/Parent 2 0 R/MediaBox[0 0 %s %s]/Contents %d 0 R/Resources<</Font %d 0 R>>>>", num(wide), num(high), n, fonts))
		fmt.Fprintf(&kids, "%d 0 R ", n)
	}
	d.objects[1] = fmt.Appendf(nil, "<</Type/Pages/Kids[%s]/Count %d>>", kids.String(), len(pages))
	list := "<<"
	for i, f := range []*font{plainFont(), boldFont()} {
		if used[f] != nil {
			list += fmt.Sprintf("/F%d %d 0 R", i, d.font(f, used[f]))
		}
	}
	d.objects[fonts-1] = []byte(list + ">>")
	return d.write(w, info)
}

type pdf struct{ objects [][]byte }

func (d *pdf) add(s string) int {
	d.objects = append(d.objects, []byte(s))
	return len(d.objects)
}

func (d *pdf) stream(more string, b []byte) int {
	var z bytes.Buffer
	w := zlib.NewWriter(&z)
	_, _ = w.Write(b)
	_ = w.Close()
	return d.add(fmt.Sprintf("<<%s/Filter/FlateDecode/Length %d>>stream\n%s\nendstream", more, z.Len(), z.Bytes()))
}

func (d *pdf) write(w io.Writer, info int) error {
	var b bytes.Buffer
	b.WriteString("%PDF-1.5\n%\xe2\xe3\xcf\xd3\n")
	at := make([]int, len(d.objects))
	for i, o := range d.objects {
		at[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	start := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(at)+1)
	for _, n := range at {
		fmt.Fprintf(&b, "%010d 00000 n \n", n)
	}
	fmt.Fprintf(&b, "trailer\n<</Size %d/Root 1 0 R/Info %d 0 R>>\nstartxref\n%d\n%%%%EOF\n", len(at)+1, info, start)
	_, err := w.Write(b.Bytes())
	return err
}

func num(v float64) string {
	s := fmt.Sprintf("%.4f", v)
	if s == "-0.0000" {
		return "0"
	}
	return strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
}

func (p *Page) draw(b *bytes.Buffer, used map[*font]map[uint16]rune) {
	for _, i := range p.items {
		c := i.color
		if i.text != "" {
			t := i.turn
			if t == (turn{}) {
				t = turn{1, 0, 0, 1}
			}
			fmt.Fprintf(b, "%s %s %s rg BT %s %s %s %s %s %s Tm ", num(float64(c[0])/255), num(float64(c[1])/255), num(float64(c[2])/255),
				num(t[0]), num(t[1]), num(-t[2]), num(-t[3]), num(i.x), num(i.y))
			var now *font
			for _, l := range letters(i.text, i.bold) {
				if l.font != now {
					if now != nil {
						b.WriteString("> Tj ")
					}
					now = l.font
					fmt.Fprintf(b, "/F%d %s Tf <", map[bool]int{true: 1}[now == boldFont()], num(i.size))
				}
				if used[now] == nil {
					used[now] = map[uint16]rune{}
				}
				used[now][l.glyph] = l.char
				fmt.Fprintf(b, "%04x", l.glyph)
			}
			b.WriteString("> Tj ET\n")
			continue
		}
		x, y := 0.0, 0.0
		for _, s := range i.path {
			switch s.op {
			case 'M':
				fmt.Fprintf(b, "%s %s m ", num(s.x), num(s.y))
			case 'L':
				fmt.Fprintf(b, "%s %s l ", num(s.x), num(s.y))
			case 'Q':
				third := func(from, pull float64) string { return num(from + 2*(pull-from)/3) }
				fmt.Fprintf(b, "%s %s %s %s %s %s c ", third(x, s.a), third(y, s.b), third(s.x, s.a), third(s.y, s.b), num(s.x), num(s.y))
			case 'C':
				fmt.Fprintf(b, "%s %s %s %s %s %s c ", num(s.a), num(s.b), num(s.c), num(s.d), num(s.x), num(s.y))
			case 'Z':
				b.WriteString("h ")
			}
			x, y = s.x, s.y
		}
		if i.width > 0 {
			fmt.Fprintf(b, "%s w %s %s %s RG S\n", num(i.width), num(float64(c[0])/255), num(float64(c[1])/255), num(float64(c[2])/255))
		} else {
			fmt.Fprintf(b, "%s %s %s rg f\n", num(float64(c[0])/255), num(float64(c[1])/255), num(float64(c[2])/255))
		}
	}
}

func pdfText(s string) string {
	b := "<feff"
	for _, r := range s {
		if r > 0xffff {
			r = '?'
		}
		b += fmt.Sprintf("%04x", r)
	}
	return b + ">"
}

// font puts in only the letters that are used, under their own numbers.
func (d *pdf) font(f *font, used map[uint16]rune) int {
	ids := slices.Sorted(maps.Keys(used))
	name := "JSHGOA+" + f.name
	k := 1000 / f.units
	head, hhea := f.tables["head"], f.tables["hhea"]
	file := d.stream(fmt.Sprintf("/Length1 %d", len(f.part(ids))), f.part(ids))
	about := d.add(fmt.Sprintf("<</Type/FontDescriptor/FontName/%s/Flags 4/FontBBox[%s %s %s %s]/ItalicAngle 0/Ascent %s/Descent %s/CapHeight 729/StemV 80/FontFile2 %d 0 R>>", name,
		num(k*float64(i16(head, 36))), num(k*float64(i16(head, 38))), num(k*float64(i16(head, 40))), num(k*float64(i16(head, 42))),
		num(k*float64(i16(hhea, 4))), num(k*float64(i16(hhea, 6))), file))
	var widths, chars strings.Builder
	for _, g := range ids {
		fmt.Fprintf(&widths, "%d[%s]", g, num(1000*f.advance(g)))
	}
	for part := range slices.Chunk(ids, 100) {
		fmt.Fprintf(&chars, "%d beginbfchar\n", len(part))
		for _, g := range part {
			fmt.Fprintf(&chars, "<%04x> <%04x>\n", g, used[g])
		}
		chars.WriteString("endbfchar\n")
	}
	texts := d.stream("", []byte("/CIDInit /ProcSet findresource begin 12 dict begin begincmap\n/CIDSystemInfo <</Registry(Adobe)/Ordering(UCS)/Supplement 0>> def\n"+
		"/CMapName /Adobe-Identity-UCS def /CMapType 2 def\n1 begincodespacerange\n<0000> <ffff>\nendcodespacerange\n"+chars.String()+
		"endcmap CMapName currentdict /CMap defineresource pop end end\n"))
	inner := d.add(fmt.Sprintf("<</Type/Font/Subtype/CIDFontType2/BaseFont/%s/CIDSystemInfo<</Registry(Adobe)/Ordering(Identity)/Supplement 0>>/FontDescriptor %d 0 R/CIDToGIDMap/Identity/W[%s]>>", name, about, widths.String()))
	return d.add(fmt.Sprintf("<</Type/Font/Subtype/Type0/BaseFont/%s/Encoding/Identity-H/DescendantFonts[%d 0 R]/ToUnicode %d 0 R>>", name, inner, texts))
}

// part is the font with those letters only.
func (f *font) part(ids []uint16) []byte {
	keep := map[uint16]bool{0: true}
	var add func(g uint16)
	add = func(g uint16) {
		if keep[g] = true; f.glyph(g) != nil {
			for _, p := range portions(f.glyph(g)) {
				if !keep[p.glyph] {
					add(p.glyph)
				}
			}
		}
	}
	for _, g := range ids {
		add(g)
	}
	last := int(slices.Max(slices.Collect(maps.Keys(keep))))
	var glyf, hmtx []byte
	loca := binary.BigEndian.AppendUint32(nil, 0)
	for g := range last + 1 {
		id := uint16(g) //nolint:gosec // from 16 bits
		if keep[id] {
			glyf = append(glyf, f.glyph(id)...)
			for len(glyf)%4 != 0 {
				glyf = append(glyf, 0)
			}
		}
		loca = binary.BigEndian.AppendUint32(loca, uint32(len(glyf))) //nolint:gosec // smaller than the font
		wide, begins := 0, uint16(0)
		if keep[id] {
			wide, begins = int(math.Round(f.advance(id)*f.units)), f.bearing(id)
		}
		hmtx = binary.BigEndian.AppendUint16(hmtx, uint16(wide)) //nolint:gosec // from 16 bits
		hmtx = binary.BigEndian.AppendUint16(hmtx, begins)
	}
	with := func(name string, at int, v uint16) []byte {
		b := slices.Clone(f.tables[name])
		binary.BigEndian.PutUint16(b[at:], v)
		return b
	}
	n := uint16(last + 1) //nolint:gosec // from 16 bits
	tables := []struct {
		name string
		b    []byte
	}{{"cvt ", f.tables["cvt "]}, {"fpgm", f.tables["fpgm"]}, {"glyf", glyf}, {"head", with("head", 50, 1)}, {"hhea", with("hhea", 34, n)},
		{"hmtx", hmtx}, {"loca", loca}, {"maxp", with("maxp", 4, n)}, {"prep", f.tables["prep"]}}
	out := []byte{0, 1, 0, 0, 0, byte(len(tables)), 0, 128, 0, 3, 0, byte(len(tables)*16 - 128)}
	at := 12 + 16*len(tables)
	var body []byte
	for _, t := range tables {
		b := t.b
		for len(b)%4 != 0 {
			b = append(slices.Clip(b), 0)
		}
		sum := uint32(0)
		for i := 0; i < len(b); i += 4 {
			sum += binary.BigEndian.Uint32(b[i:])
		}
		out = append(out, t.name...)
		out = binary.BigEndian.AppendUint32(out, sum)
		out = binary.BigEndian.AppendUint32(out, uint32(at+len(body))) //nolint:gosec // small
		out = binary.BigEndian.AppendUint32(out, uint32(len(t.b)))     //nolint:gosec // small
		body = append(body, b...)
	}
	return append(out, body...)
}
