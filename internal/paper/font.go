// SPDX-License-Identifier: GPL-3.0-or-later

package paper

import (
	"bytes"
	"compress/gzip"
	_ "embed" // the letters
	"encoding/binary"
	"io"
	"slices"
	"sync"
)

// Liberation Sans, SIL Open Font License, see LICENSE-liberation. It is as wide as Arial, which the sheets of JudoShiai
// are written in, and has Latin, Greek, Cyrillic and Hebrew. See docs/results.md.
// The files are packed with gzip.
var (
	//go:embed LiberationSans-Regular.ttf.gz
	Plain []byte
	//go:embed LiberationSans-Bold.ttf.gz
	Bold []byte

	plainFont = sync.OnceValue(func() *font { return open(Plain, "LiberationSans") })
	boldFont  = sync.OnceValue(func() *font { return open(Bold, "LiberationSans-Bold") })
)

type font struct {
	name   string
	tables map[string][]byte
	units  float64
	glyphs map[rune]uint16
	wide   int // how many have a width of their own
	long   bool
}

func u16(b []byte, at int) int {
	if at < 0 || at+2 > len(b) {
		return 0
	}
	return int(binary.BigEndian.Uint16(b[at:]))
}

func i16(b []byte, at int) int { return int(int16(u16(b, at))) } //nolint:gosec // that is how it is written

func u32(b []byte, at int) int {
	if at < 0 || at+4 > len(b) {
		return 0
	}
	return int(binary.BigEndian.Uint32(b[at:]))
}

func open(file []byte, name string) *font {
	r, err := gzip.NewReader(bytes.NewReader(file))
	if err != nil {
		panic(err)
	}
	b, err := io.ReadAll(r)
	if err != nil {
		panic(err)
	}
	f := &font{name: name, tables: map[string][]byte{}, glyphs: map[rune]uint16{}}
	for i := range u16(b, 4) {
		at := 12 + 16*i
		from := u32(b, at+8)
		f.tables[string(b[at:at+4])] = b[from : from+u32(b, at+12)]
	}
	f.units, f.long = float64(u16(f.tables["head"], 18)), u16(f.tables["head"], 50) == 1
	f.wide = u16(f.tables["hhea"], 34)
	c := f.tables["cmap"]
	for i := range u16(c, 2) {
		if u16(c, 4+8*i) == 3 && u16(c, 6+8*i) == 1 {
			f.letters(c[u32(c, 8+8*i):])
		}
	}
	return f
}

// letters reads which picture is which letter, in format 4.
func (f *font) letters(t []byte) {
	n := u16(t, 6) / 2
	for i := range n {
		last, first := u16(t, 14+2*i), u16(t, 16+2*n+2*i)
		delta, at := u16(t, 16+4*n+2*i), 16+6*n+2*i
		for c := first; c <= last && c != 0xffff; c++ {
			g := c + delta
			if from := u16(t, at); from != 0 {
				if g = u16(t, at+from+2*(c-first)); g != 0 {
					g += delta
				}
			}
			if g &= 0xffff; g != 0 {
				f.glyphs[rune(c)] = uint16(g) //nolint:gosec // masked
			}
		}
	}
}

func (f *font) advance(g uint16) float64 {
	return float64(u16(f.tables["hmtx"], 4*min(int(g), f.wide-1))) / f.units
}

// bearing is how far to the right of where it is written a letter begins, as it stands in the file.
func (f *font) bearing(g uint16) uint16 {
	at := 4*int(g) + 2
	if int(g) >= f.wide {
		at = 4*f.wide + 2*(int(g)-f.wide)
	}
	return uint16(u16(f.tables["hmtx"], at)) //nolint:gosec // 16 bits
}

func (f *font) glyph(g uint16) []byte {
	loca, i := f.tables["loca"], int(g)
	from, to := 2*u16(loca, 2*i), 2*u16(loca, 2*i+2)
	if f.long {
		from, to = u32(loca, 4*i), u32(loca, 4*i+4)
	}
	if to <= from || to > len(f.tables["glyf"]) {
		return nil
	}
	return f.tables["glyf"][from:to]
}

type portion struct {
	glyph      uint16
	a, b, c, d float64
	x, y       float64
}

// portions are the pictures that a picture is put together from.
func portions(g []byte) (list []portion) {
	if i16(g, 0) >= 0 {
		return nil
	}
	f2 := func(at int) float64 { return float64(i16(g, at)) / 16384 }
	for at, more := 10, true; more && at+4 <= len(g); {
		flags := u16(g, at)
		p := portion{glyph: uint16(u16(g, at+2)), a: 1, d: 1} //nolint:gosec // 16 bits
		at += 4
		if flags&1 != 0 {
			p.x, p.y = float64(i16(g, at)), float64(i16(g, at+2))
			at += 4
		} else {
			p.x, p.y = float64(int8(g[at])), float64(int8(g[at+1])) //nolint:gosec // signed in the file
			at += 2
		}
		switch {
		case flags&8 != 0:
			p.a = f2(at)
			p.d = p.a
			at += 2
		case flags&0x40 != 0:
			p.a, p.d = f2(at), f2(at+2)
			at += 4
		case flags&0x80 != 0:
			p.a, p.b, p.c, p.d = f2(at), f2(at+2), f2(at+4), f2(at+6)
			at += 8
		}
		list = append(list, p)
		more = flags&0x20 != 0
	}
	return list
}

// outline is the shape of a letter in the units of the font, y upwards.
func (f *font) outline(id uint16, deep int) (path []step) {
	g := f.glyph(id)
	if g == nil || deep > 5 {
		return nil
	}
	n := i16(g, 0)
	if n < 0 {
		for _, p := range portions(g) {
			move := func(x, y float64) (float64, float64) { return p.a*x + p.c*y + p.x, p.b*x + p.d*y + p.y }
			for _, s := range f.outline(p.glyph, deep+1) {
				s.x, s.y = move(s.x, s.y)
				s.a, s.b = move(s.a, s.b)
				path = append(path, s)
			}
		}
		return path
	}
	if n == 0 {
		return nil
	}
	count, at := u16(g, 10+2*(n-1))+1, 10+2*n
	at += 2 + u16(g, at)
	next := func() int {
		if at++; at > len(g) {
			return 0
		}
		return int(g[at-1])
	}
	flags := make([]int, 0, count)
	for len(flags) < count {
		v := next()
		flags = append(flags, v)
		if v&8 != 0 {
			for range next() {
				flags = append(flags, v)
			}
		}
	}
	read := func(short, same int) []float64 {
		list, v := make([]float64, count), 0
		for i := range list {
			switch {
			case flags[i]&short != 0 && flags[i]&same != 0:
				v += next()
			case flags[i]&short != 0:
				v -= next()
			case flags[i]&same == 0:
				v += i16(g, at)
				at += 2
			}
			list[i] = float64(v)
		}
		return list
	}
	x := read(2, 16)
	y := read(4, 32)
	from := 0
	for i := range n {
		to := u16(g, 10+2*i) + 1
		if to > count || to-from < 2 {
			from = to
			continue
		}
		m := to - from
		dot := func(i int) (float64, float64, bool) {
			i = from + i%m
			return x[i], y[i], flags[i]&1 != 0
		}
		first := 0
		for first < m-1 && flags[from+first]&1 == 0 {
			first++
		}
		sx, sy, on := dot(first)
		if !on { // none of them is on the line
			ax, ay, _ := dot(first + 1)
			sx, sy = (sx+ax)/2, (sy+ay)/2
		}
		path = append(path, step{op: 'M', x: sx, y: sy})
		for j := 1; j <= m; j++ {
			px, py, on := dot(first + j)
			if on {
				path = append(path, step{op: 'L', x: px, y: py})
				continue
			}
			nx, ny, on := dot(first + j + 1)
			if j == m {
				nx, ny, on = sx, sy, true
			}
			if !on {
				nx, ny = (px+nx)/2, (py+ny)/2
			} else {
				j++
			}
			path = append(path, step{op: 'Q', x: nx, y: ny, a: px, b: py})
		}
		path = append(path, step{op: 'Z', x: sx, y: sy})
		from = to
	}
	return path
}

// letter is a picture in one of the fonts.
type letter struct {
	font  *font
	glyph uint16
	char  rune
}

// letters are the pictures of a text from left to right. What is not in the bold font is taken from the other.
func letters(text string, bold bool) []letter {
	list := make([]letter, 0, len(text))
	for _, r := range ordered(text) {
		f := plainFont()
		if bold {
			f = boldFont()
		}
		if r == '\u00a0' || r == '\t' {
			r = ' '
		}
		g, ok := f.glyphs[r]
		if !ok && bold {
			if g, ok = plainFont().glyphs[r]; ok {
				f = plainFont()
			}
		}
		if !ok { // deviation D-64: Arabic letters are not in it
			g, r = f.glyphs['?'], '?'
		}
		list = append(list, letter{f, g, r})
	}
	return list
}

// ordered turns Hebrew, which is read from the right, and leaves the numbers in it as they are.
func ordered(text string) []rune {
	r := []rune(text)
	right := func(c rune) bool { return c >= 0x590 && c <= 0x8ff }
	if !slices.ContainsFunc(r, right) {
		return r
	}
	for from := 0; from < len(r); from++ {
		if !right(r[from]) {
			continue
		}
		to := from
		for i := from; i < len(r) && (right(r[i]) || r[i] == ' ' || r[i] == '-' || r[i] == '\''); i++ {
			if right(r[i]) {
				to = i
			}
		}
		slices.Reverse(r[from : to+1])
		from = to
	}
	return r
}

// Width is how long a text is.
func Width(text string, size float64, bold bool) (w float64) {
	for _, l := range letters(text, bold) {
		w += l.font.advance(l.glyph)
	}
	return w * size
}
