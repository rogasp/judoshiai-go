// SPDX-License-Identifier: GPL-3.0-or-later

package paper

import (
	"encoding/xml"
	"errors"
	"io"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

/* drawings made in other programs */

// What a drawing may have that is not drawn here.
const (
	NoPictures = "pictures"
	NoScripts  = "scripts"
	NoShades   = "shades"
	NoCuts     = "cuts"
	NoCopies   = "copies"
	NoPages    = "pages"
)

var (
	errNotSVG  = errors.New("not a drawing")
	errTooMuch = errors.New("the drawing is too big")
)

const (
	mostNodes = 200000
	mostDeep  = 100
	mostSteps = 1000000
	farAway   = 1e6
	plainSize = 12 // of letters when nothing else is said
)

// matrix is x' = ax + cy + e, y' = bx + dy + f.
type matrix [6]float64

func (m matrix) times(n matrix) matrix {
	return matrix{m[0]*n[0] + m[2]*n[1], m[1]*n[0] + m[3]*n[1], m[0]*n[2] + m[2]*n[3], m[1]*n[2] + m[3]*n[3],
		m[0]*n[4] + m[2]*n[5] + m[4], m[1]*n[4] + m[3]*n[5] + m[5]}
}

func (m matrix) at(x, y float64) (float64, float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

func (m matrix) scale() float64 { return math.Sqrt(math.Abs(m[0]*m[3] - m[1]*m[2])) }

// look is what an element gets from those it is in.
type look struct {
	fill, stroke         string
	fillSeen, strokeSeen float64 // how much is seen through
	seen                 float64
	width, size          float64
	bold, hidden         bool
	anchor               string
	keep                 bool // all spaces
	who                  int32
	struck               bool
	m                    matrix
}

type rule struct {
	kind, class, id string
	set             [][2]string
}

type reader struct {
	page   *Page
	rules  []rule
	missed map[string]bool
	nodes  int
	steps  int
	lines  []run // the line of text that is being gathered
	x, y   float64
	space  bool // the text so far ends with one, or has not begun
	wide   float64
	high   float64
}

type run struct {
	text string
	look look
	x, y float64
	dx   float64
}

type node struct {
	name string
	is   map[string]string
	kids []node
	text string // of a node without a name
}

// Size is how big a drawing says it is. Nothing but its beginning is read.
func Size(svg string) (w, h float64, err error) {
	d := decoder(svg)
	for range mostNodes {
		t, err := d.RawToken()
		if err != nil {
			return 0, 0, err
		}
		if t, ok := t.(xml.StartElement); ok {
			n := begin(t)
			if n.name != "svg" {
				return 0, 0, errNotSVG
			}
			w, h, _ = n.size()
			return w, h, nil
		}
	}
	return 0, 0, errTooMuch
}

// Draw puts a drawing in SVG on a page, as wide as the page. It also tells what it did not draw.
func (p *Page) Draw(svg string) (missed []string, err error) {
	root, err := parse(svg)
	if err != nil {
		return nil, err
	}
	w, _, in := root.size()
	r := &reader{page: p, missed: map[string]bool{}, wide: w}
	r.styles(root, 0)
	s := p.W / w
	at := look{fill: "black", stroke: "none", fillSeen: 1, strokeSeen: 1, seen: 1, width: 1, size: plainSize, m: matrix{s, 0, 0, s, 0, 0}.times(in)}
	if err = r.draw(root, at, 0); err != nil {
		return nil, err
	}
	return slices.Sorted(maps.Keys(r.missed)), nil
}

func decoder(svg string) *xml.Decoder {
	d := xml.NewDecoder(strings.NewReader(svg))
	d.Strict, d.Entity = false, xml.HTMLEntity
	d.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil } // it is a string already
	return d
}

func begin(t xml.StartElement) node {
	whole := func(n xml.Name) string {
		if n.Space != "" && n.Space != "svg" { // of the program that made it
			return n.Space + ":" + n.Local
		}
		return n.Local
	}
	n := node{name: whole(t.Name), is: map[string]string{}}
	for _, a := range t.Attr {
		n.is[whole(a.Name)] = a.Value
	}
	return n
}

func parse(svg string) (node, error) {
	d := decoder(svg)
	open, count := []node{{}}, 0
	for {
		t, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return node{}, err
		}
		if count++; count > mostNodes || len(open) > mostDeep {
			return node{}, errTooMuch
		}
		top := &open[len(open)-1]
		switch t := t.(type) {
		case xml.StartElement:
			open = append(open, begin(t))
		case xml.EndElement:
			name := t.Name.Local
			if t.Name.Space != "" && t.Name.Space != "svg" {
				name = t.Name.Space + ":" + name
			}
			if len(open) < 2 || top.name != name {
				return node{}, errNotSVG
			}
			n := *top
			open = open[:len(open)-1]
			up := &open[len(open)-1]
			up.kids = append(up.kids, n)
		case xml.CharData:
			if len(open) > 1 {
				top.kids = append(top.kids, node{text: string(t)})
			}
		}
	}
	if len(open) == 1 {
		for _, n := range open[0].kids {
			if n.name == "svg" {
				return n, nil
			}
		}
	}
	return node{}, errNotSVG
}

// size gives how big a drawing is, and how it lies in that.
func (n node) size() (w, h float64, in matrix) {
	box := numbers(n.is["viewBox"])
	if len(box) != 4 || box[2] <= 0 || box[3] <= 0 {
		box = nil
	}
	of := func(name string, whole float64) float64 {
		s := strings.TrimSpace(n.is[name])
		if s == "" {
			s = "100%"
		}
		v := length(s, plainSize, whole)
		if !(v > 0) || v > farAway {
			return whole
		}
		return v
	}
	if box == nil {
		return of("width", A4[0]), of("height", A4[1]), matrix{1, 0, 0, 1, 0, 0}
	}
	w, h = of("width", box[2]), of("height", box[3])
	x, y := w/box[2], h/box[3]
	if n.is["preserveAspectRatio"] != "none" {
		x = min(x, y)
		y = x
	}
	return w, h, matrix{x, 0, 0, y, (w-box[2]*x)/2 - box[0]*x, (h-box[3]*y)/2 - box[1]*y}
}

// numbers reads them as they are written in SVG, where there need not be anything between them.
func numbers(s string) (list []float64) {
	for s != "" {
		v, rest, ok := number(s)
		if !ok {
			return list
		}
		list, s = append(list, v), rest
	}
	return list
}

func number(s string) (v float64, rest string, ok bool) {
	s = strings.TrimLeft(s, " \t\r\n,")
	i, dot, digits := 0, false, 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	for ; i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.' && !dot); i++ {
		if s[i] == '.' {
			dot = true
		} else {
			digits++
		}
	}
	if digits == 0 {
		return 0, s, false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if j < len(s) && s[j] >= '0' && s[j] <= '9' {
			for i = j; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
			}
		}
	}
	v, _ = strconv.ParseFloat(s[:i], 64)
	if math.IsInf(v, 0) {
		return 0, s, false
	}
	return v, s[i:], true
}

func length(s string, size, whole float64) float64 {
	v, unit, ok := number(s)
	if !ok {
		return 0
	}
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "%":
		return v * whole / 100
	case "em":
		return v * size
	case "ex":
		return v * size / 2
	case "pt":
		return v * 96 / 72
	case "pc":
		return v * 16
	case "mm":
		return v * 96 / 25.4
	case "cm":
		return v * 96 / 2.54
	case "in":
		return v * 96
	}
	return v
}

/* how things look */

func (r *reader) styles(n node, deep int) {
	if n.name == "style" {
		var text strings.Builder
		for _, k := range n.kids {
			text.WriteString(k.text)
		}
		r.sheet(text.String())
	}
	for _, k := range n.kids {
		r.styles(k, deep+1)
	}
}

func declarations(s string) (set [][2]string) {
	for _, d := range strings.Split(s, ";") {
		if name, value, ok := strings.Cut(d, ":"); ok {
			value, _, _ = strings.Cut(value, "!important")
			set = append(set, [2]string{strings.ToLower(strings.TrimSpace(name)), strings.TrimSpace(value)})
		}
	}
	return set
}

func (r *reader) sheet(s string) {
	for {
		a, rest, ok := strings.Cut(s, "/*")
		if !ok {
			break
		}
		_, rest, _ = strings.Cut(rest, "*/")
		s = a + rest
	}
	for s != "" && len(r.rules) < 1000 {
		who, rest, ok := strings.Cut(s, "{")
		if !ok {
			return
		}
		what, next, _ := strings.Cut(rest, "}")
		s = next
		for _, w := range strings.Split(who, ",") {
			w = strings.TrimSpace(w)
			if w == "" || strings.ContainsAny(w, " >+~:[@") { // only the simple ones
				continue
			}
			var is rule
			w, is.id, _ = strings.Cut(w, "#")
			is.kind, is.class, _ = strings.Cut(w, ".")
			is.kind = strings.TrimPrefix(is.kind, "*")
			is.set = declarations(what)
			r.rules = append(r.rules, is)
		}
	}
}

func (r *reader) looks(n node, l look) look {
	seen := 1.0
	set := func(name, v string) {
		if v == "inherit" {
			return
		}
		switch name {
		case "fill":
			l.fill = v
		case "stroke":
			l.stroke = v
		case "fill-opacity":
			l.fillSeen = share(v)
		case "stroke-opacity":
			l.strokeSeen = share(v)
		case "opacity":
			seen = share(v)
		case "stroke-width":
			l.width = length(v, l.size, r.wide)
		case "font-size":
			if words := map[string]float64{"xx-small": 7, "x-small": 9, "small": 10, "medium": 12, "large": 14, "x-large": 18, "xx-large": 24}[v]; words > 0 {
				l.size = words
			} else {
				l.size = length(v, l.size, l.size)
			}
		case "font-weight":
			w, _ := strconv.Atoi(v)
			l.bold = v == "bold" || v == "bolder" || w >= 600
		case "text-anchor":
			l.anchor = v
		case "text-decoration", "text-decoration-line":
			l.struck = strings.Contains(v, "line-through")
		case "visibility":
			l.hidden = v == "hidden" || v == "collapse"
		case "display":
			if v == "none" {
				seen = 0
			}
		case "filter", "clip-path", "mask":
			if v != "none" && v != "" {
				r.missed[NoCuts] = true
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(n.is)) {
		set(name, strings.TrimSpace(n.is[name]))
	}
	classes := strings.Fields(n.is["class"])
	for worth := range 3 { // a name of its own says more than a class, and that more than what kind it is
		for _, s := range r.rules {
			mine := 0
			if s.class != "" {
				mine = 1
			}
			if s.id != "" {
				mine = 2
			}
			if mine == worth && (s.kind == "" || s.kind == n.name) && (s.class == "" || slices.Contains(classes, s.class)) && (s.id == "" || s.id == n.is["id"]) {
				for _, d := range s.set {
					set(d[0], d[1])
				}
			}
		}
	}
	for _, d := range declarations(n.is["style"]) {
		set(d[0], d[1])
	}
	l.seen *= seen
	if s, ok := n.is["xml:space"]; ok {
		l.keep = s == "preserve"
	}
	for _, c := range classes {
		if v, ok := strings.CutPrefix(c, "cmp"); ok {
			if who, err := strconv.ParseInt(v, 10, 32); err == nil && who > 0 {
				l.who = int32(who)
			}
		}
	}
	if t := n.is["transform"]; t != "" {
		l.m = l.m.times(transform(t))
	}
	return l
}

func share(s string) float64 {
	v, unit, ok := number(s)
	if !ok {
		return 1
	}
	if strings.HasPrefix(unit, "%") {
		v /= 100
	}
	return min(max(v, 0), 1)
}

func transform(s string) matrix {
	m := matrix{1, 0, 0, 1, 0, 0}
	for {
		name, rest, ok := strings.Cut(s, "(")
		if !ok {
			return m
		}
		inside, next, _ := strings.Cut(rest, ")")
		s = next
		v := numbers(inside)
		n := len(v)
		v = append(v, 0, 0, 0, 0, 0, 0)
		turned := func(a float64) matrix {
			sin, cos := math.Sincos(a * math.Pi / 180)
			return matrix{cos, sin, -sin, cos, 0, 0}
		}
		switch strings.Trim(name, " \t\r\n,") {
		case "matrix":
			if n == 6 {
				m = m.times(matrix(v[:6]))
			}
		case "translate":
			m = m.times(matrix{1, 0, 0, 1, v[0], v[1]})
		case "scale":
			if n == 1 {
				v[1] = v[0]
			}
			m = m.times(matrix{v[0], 0, 0, v[1], 0, 0})
		case "rotate":
			m = m.times(matrix{1, 0, 0, 1, v[1], v[2]}).times(turned(v[0])).times(matrix{1, 0, 0, 1, -v[1], -v[2]})
		case "skewX":
			m = m.times(matrix{1, 0, math.Tan(v[0] * math.Pi / 180), 1, 0, 0})
		case "skewY":
			m = m.times(matrix{1, math.Tan(v[0] * math.Pi / 180), 0, 1, 0, 0})
		}
	}
}

// color gives how a colour comes out on white paper. ok is false when nothing is to be drawn.
func (r *reader) color(s string, seen float64) (c Color, ok bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch {
	case s == "none" || s == "transparent" || s == "" || seen < 0.004:
		return c, false
	case strings.HasPrefix(s, "url("):
		r.missed[NoShades] = true
		_, s, _ = strings.Cut(s, ")") // what to take instead
		if s = strings.TrimSpace(s); s == "" || s == "none" {
			return c, false
		}
		return r.color(s, seen)
	case strings.HasPrefix(s, "#"):
		if len(s) == 4 || len(s) == 5 {
			s = "#" + strings.Repeat(s[1:2], 2) + strings.Repeat(s[2:3], 2) + strings.Repeat(s[3:4], 2)
		}
		if len(s) >= 7 {
			v, _ := strconv.ParseUint(s[1:7], 16, 32)
			c = Color{uint8(v >> 16), uint8(v >> 8), uint8(v)} //nolint:gosec // that is the part that is wanted
		}
	case strings.HasPrefix(s, "rgb"):
		_, s, _ = strings.Cut(s, "(")
		for i := range c {
			v, rest, _ := number(s)
			if after, percent := strings.CutPrefix(rest, "%"); percent {
				v, rest = v*2.55, after
			}
			c[i], s = uint8(min(max(math.Round(v), 0), 255)), rest
		}
		if v, _, more := number(strings.TrimLeft(s, " ,/")); more {
			seen *= min(max(v, 0), 1)
		}
	default:
		c = colors[s]
	}
	for i := range c {
		c[i] = uint8(math.Round(255 + (float64(c[i])-255)*seen))
	}
	return c, seen >= 0.004
}

var colors = map[string]Color{"white": White, "red": {255, 0, 0}, "green": {0, 128, 0}, "lime": {0, 255, 0}, "blue": {0, 0, 255}, "navy": {0, 0, 128},
	"yellow": {255, 255, 0}, "orange": {255, 165, 0}, "gold": {255, 215, 0}, "silver": {192, 192, 192}, "gray": {128, 128, 128}, "grey": {128, 128, 128},
	"lightgray": {211, 211, 211}, "lightgrey": {211, 211, 211}, "darkgray": {169, 169, 169}, "darkgrey": {169, 169, 169}, "dimgray": {105, 105, 105},
	"dimgrey": {105, 105, 105}, "gainsboro": {220, 220, 220}, "whitesmoke": {245, 245, 245}, "maroon": {128, 0, 0}, "purple": {128, 0, 128},
	"fuchsia": {255, 0, 255}, "magenta": {255, 0, 255}, "aqua": {0, 255, 255}, "cyan": {0, 255, 255}, "teal": {0, 128, 128}, "olive": {128, 128, 0},
	"brown": {165, 42, 42}, "pink": {255, 192, 203}, "darkred": {139, 0, 0}, "darkblue": {0, 0, 139}, "darkgreen": {0, 100, 0}, "lightblue": {173, 216, 230},
	"lightgreen": {144, 238, 144}, "lightyellow": {255, 255, 224}, "beige": {245, 245, 220}, "ivory": {255, 255, 240}, "skyblue": {135, 206, 235},
	"steelblue": {70, 130, 180}, "royalblue": {65, 105, 225}, "crimson": {220, 20, 60}, "tomato": {255, 99, 71}, "khaki": {240, 230, 140}, "tan": {210, 180, 140}}

/* what there is to draw */

func (r *reader) draw(n node, l look, deep int) error {
	switch n.name {
	case "defs", "symbol", "metadata", "title", "desc", "style", "linearGradient", "radialGradient", "pattern", "clipPath", "mask", "marker", "filter", "":
		return nil
	case "script":
		r.missed[NoScripts] = true
		return nil
	case "image":
		r.missed[NoPictures] = true
		return nil
	case "use":
		r.missed[NoCopies] = true
		return nil
	case "foreignObject":
		r.missed[NoPages] = true
		return nil
	}
	if strings.Contains(n.name, ":") {
		return nil
	}
	l = r.looks(n, l)
	if l.seen < 0.004 {
		return nil
	}
	of := func(name string) float64 { return length(n.is[name], l.size, r.wide) }
	switch n.name {
	case "svg", "g", "a", "switch":
		if n.name == "svg" && deep > 0 {
			l.m = l.m.times(matrix{1, 0, 0, 1, of("x"), of("y")})
			if n.is["viewBox"] != "" {
				_, _, in := n.size()
				l.m = l.m.times(in)
			}
		}
		for _, k := range n.kids {
			if err := r.draw(k, l, deep+1); err != nil {
				return err
			}
		}
	case "text":
		r.lines, r.space, r.x, r.y = nil, true, 0, 0
		r.text(n, l)
		r.write()
	case "path":
		return r.shape(path(n.is["d"]), l)
	case "line":
		return r.shape([]step{{op: 'M', x: of("x1"), y: of("y1")}, {op: 'L', x: of("x2"), y: of("y2")}}, l)
	case "rect":
		return r.shape(rounded(of("x"), of("y"), of("width"), of("height"), of("rx"), of("ry")), l)
	case "circle":
		return r.shape(oval(of("cx"), of("cy"), of("r"), of("r")), l)
	case "ellipse":
		return r.shape(oval(of("cx"), of("cy"), of("rx"), of("ry")), l)
	case "polyline", "polygon":
		var s []step
		v := numbers(n.is["points"])
		for i := 0; i+1 < len(v); i += 2 {
			s = append(s, step{op: 'L', x: v[i], y: v[i+1]})
		}
		if len(s) > 0 {
			s[0].op = 'M'
			if n.name == "polygon" {
				s = append(s, step{op: 'Z', x: s[0].x, y: s[0].y})
			}
		}
		return r.shape(s, l)
	}
	return nil
}

const roundness = 0.5522847

func oval(x, y, a, b float64) []step {
	if a <= 0 || b <= 0 {
		return nil
	}
	c, d := a*roundness, b*roundness
	return []step{{op: 'M', x: x + a, y: y}, {'C', x, y + b, x + a, y + d, x + c, y + b}, {'C', x - a, y, x - c, y + b, x - a, y + d},
		{'C', x, y - b, x - a, y - d, x - c, y - b}, {'C', x + a, y, x + c, y - b, x + a, y - d}, {op: 'Z', x: x + a, y: y}}
}

func rounded(x, y, w, h, a, b float64) []step {
	if w <= 0 || h <= 0 {
		return nil
	}
	if a <= 0 {
		a = b
	} else if b <= 0 {
		b = a
	}
	if a <= 0 {
		return box(x, y, w, h)
	}
	a, b = min(a, w/2), min(b, h/2)
	c, d := a*(1-roundness), b*(1-roundness)
	return []step{{op: 'M', x: x + a, y: y}, {op: 'L', x: x + w - a, y: y}, {'C', x + w, y + b, x + w - c, y, x + w, y + d},
		{op: 'L', x: x + w, y: y + h - b}, {'C', x + w - a, y + h, x + w, y + h - d, x + w - c, y + h},
		{op: 'L', x: x + a, y: y + h}, {'C', x, y + h - b, x + c, y + h, x, y + h - d},
		{op: 'L', x: x, y: y + b}, {'C', x + a, y, x, y + d, x + c, y}, {op: 'Z', x: x + a, y: y}}
}

func (r *reader) shape(s []step, l look) error {
	if len(s) < 2 || l.hidden {
		return nil
	}
	if r.steps += len(s); r.steps > mostSteps {
		return errTooMuch
	}
	far := false
	for i := range s {
		p := &s[i]
		p.x, p.y = l.m.at(p.x, p.y)
		p.a, p.b = l.m.at(p.a, p.b)
		p.c, p.d = l.m.at(p.c, p.d)
		far = far || !(math.Abs(p.x) < farAway && math.Abs(p.y) < farAway)
	}
	if far {
		return nil
	}
	if c, ok := r.color(l.fill, l.fillSeen*l.seen); ok && len(s) > 2 {
		closed := make([]step, 0, len(s)+2)
		for _, p := range s { // what is filled is always closed
			if p.op == 'M' && len(closed) > 0 && closed[len(closed)-1].op != 'Z' {
				closed = append(closed, step{op: 'Z'})
			}
			closed = append(closed, p)
		}
		if closed[len(closed)-1].op != 'Z' {
			closed = append(closed, step{op: 'Z'})
		}
		r.page.items = append(r.page.items, item{path: closed, color: c})
	}
	if c, ok := r.color(l.stroke, l.strokeSeen*l.seen); ok && l.width > 0 {
		r.page.items = append(r.page.items, item{path: s, color: c, width: max(l.width*l.m.scale(), 0.05)})
	}
	return nil
}

func (r *reader) text(n node, l look) {
	first := func(name string) (v float64, ok bool) {
		s := strings.FieldsFunc(n.is[name], func(c rune) bool { return c == ' ' || c == ',' || c == '\n' || c == '\t' })
		if len(s) == 0 {
			return 0, false
		}
		return length(s[0], l.size, r.wide), true
	}
	x, a := first("x")
	y, b := first("y")
	if a || b {
		r.write()
		if r.space = true; a {
			r.x = x
		}
		if b {
			r.y = y
		}
	}
	dx, _ := first("dx")
	dy, _ := first("dy")
	r.y += dy
	for _, k := range n.kids {
		switch k.name {
		case "tspan", "a":
			if at := r.looks(k, l); at.seen >= 0.004 {
				r.text(k, at)
			}
		case "":
			s := k.text
			if l.keep {
				s = strings.NewReplacer("\r\n", " ", "\n", " ", "\t", " ").Replace(s)
			} else {
				var b strings.Builder
				for _, c := range strings.ReplaceAll(s, "\t", " ") {
					if c == '\n' || c == '\r' || c == ' ' && r.space {
						continue
					}
					r.space = c == ' '
					b.WriteRune(c)
				}
				s = b.String()
			}
			if s != "" {
				r.lines = append(r.lines, run{text: s, look: l, x: r.x, y: r.y, dx: dx})
				dx = 0
			}
		}
	}
}

// write puts the line of text on the page: all of it goes to the left, around or to the right of where it is.
func (r *reader) write() {
	list := r.lines
	r.lines = nil
	if len(list) == 0 {
		return
	}
	if last := &list[len(list)-1]; !last.look.keep {
		last.text = strings.TrimRight(last.text, " ")
	}
	wide := 0.0
	for _, t := range list {
		wide += t.dx + Width(t.text, t.look.size, t.look.bold)
	}
	x := list[0].x
	switch list[0].look.anchor {
	case "middle":
		x -= wide / 2
	case "end":
		x -= wide
	}
	for _, t := range list {
		l := t.look
		x += t.dx
		long := Width(t.text, l.size, l.bold)
		from := x
		x += long
		c, ok := r.color(l.fill, l.fillSeen*l.seen)
		big := l.m.scale()
		size := l.size * big
		if !ok || l.hidden || size < 0.1 || size > 5000 || strings.TrimSpace(t.text) == "" {
			continue
		}
		i := item{text: t.text, size: size, bold: l.bold, color: c}
		i.x, i.y = l.m.at(from, t.y)
		if !(math.Abs(i.x) < farAway && math.Abs(i.y) < farAway) {
			continue
		}
		if way := (turn{l.m[0] / big, l.m[1] / big, l.m[2] / big, l.m[3] / big}); math.Abs(way[0]-1)+math.Abs(way[1])+math.Abs(way[2])+math.Abs(way[3]-1) > 1e-6 {
			i.turn = way
		} else if len(list) == 1 && (l.anchor == "middle" || l.anchor == "end") {
			i.anchor = l.anchor
		}
		r.page.items = append(r.page.items, i)
		if l.struck {
			a, b := l.m.at(from, t.y-l.size*0.3)
			c2, d := l.m.at(x, t.y-l.size*0.3)
			r.page.items = append(r.page.items, item{path: []step{{op: 'M', x: a, y: b}, {op: 'L', x: c2, y: d}}, width: size / 14, color: c})
		}
		if l.who != 0 && i.turn == (turn{}) {
			r.page.Areas = append(r.page.Areas, Area{X1: i.x, Y1: i.y - size*0.9, X2: i.x + long*big, Y2: i.y + size*0.2, Who: l.who})
		}
	}
}

// path reads what the lines of a drawing are. It stops where it does not understand, as others do.
func path(d string) (list []step) {
	var x, y, x0, y0, pullX, pullY float64
	op, was := byte(0), byte(0)
	for {
		d = strings.TrimLeft(d, " \t\r\n,")
		if d == "" || len(list) > mostSteps {
			return list
		}
		if c := d[0]; c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' {
			op, d = c, d[1:]
		} else if op == 0 || op == 'Z' || op == 'z' {
			return list
		}
		big := op &^ 0x20
		need := map[byte]int{'M': 2, 'L': 2, 'H': 1, 'V': 1, 'C': 6, 'S': 4, 'Q': 4, 'T': 2, 'A': 7}[big]
		if need == 0 && big != 'Z' {
			return list
		}
		var v [7]float64
		for i := range need {
			if big == 'A' && (i == 3 || i == 4) { // one digit, and then the next may follow at once
				if d = strings.TrimLeft(d, " \t\r\n,"); d == "" || d[0] != '0' && d[0] != '1' {
					return list
				}
				v[i], d = float64(d[0]-'0'), d[1:]
				continue
			}
			var ok bool
			if v[i], d, ok = number(d); !ok {
				return list
			}
		}
		if op >= 'a' { // from where it is
			switch big {
			case 'H':
				v[0] += x
			case 'V':
				v[0] += y
			case 'A':
				v[5], v[6] = v[5]+x, v[6]+y
			default:
				for i := 0; i < need; i += 2 {
					v[i], v[i+1] = v[i]+x, v[i+1]+y
				}
			}
		}
		if len(list) == 0 && big != 'M' {
			return list
		}
		switch big {
		case 'M':
			x, y, x0, y0 = v[0], v[1], v[0], v[1]
			list = append(list, step{op: 'M', x: x, y: y})
			op-- // more of them are lines
		case 'L', 'H', 'V':
			switch big {
			case 'L':
				x, y = v[0], v[1]
			case 'H':
				x = v[0]
			case 'V':
				y = v[0]
			}
			list = append(list, step{op: 'L', x: x, y: y})
		case 'C', 'S':
			if big == 'S' {
				v[2], v[3], v[4], v[5] = v[0], v[1], v[2], v[3]
				if v[0], v[1] = x, y; was == 'C' || was == 'S' {
					v[0], v[1] = 2*x-pullX, 2*y-pullY
				}
			}
			pullX, pullY = v[2], v[3]
			x, y = v[4], v[5]
			list = append(list, step{'C', x, y, v[0], v[1], v[2], v[3]})
		case 'Q', 'T':
			if big == 'T' {
				v[2], v[3] = v[0], v[1]
				if v[0], v[1] = x, y; was == 'Q' || was == 'T' {
					v[0], v[1] = 2*x-pullX, 2*y-pullY
				}
			}
			pullX, pullY = v[0], v[1]
			x, y = v[2], v[3]
			list = append(list, step{op: 'Q', x: x, y: y, a: v[0], b: v[1]})
		case 'A':
			list = append(list, arc(x, y, v)...)
			x, y = v[5], v[6]
		case 'Z':
			x, y = x0, y0
			list = append(list, step{op: 'Z', x: x, y: y})
		}
		was = big
	}
}

// arc is a part of an oval, as the SVG standard tells how to find its middle.
func arc(x, y float64, v [7]float64) (list []step) {
	a, b, toX, toY := math.Abs(v[0]), math.Abs(v[1]), v[5], v[6]
	if x == toX && y == toY {
		return nil
	}
	if a == 0 || b == 0 {
		return []step{{op: 'L', x: toX, y: toY}}
	}
	sin, cos := math.Sincos(v[2] * math.Pi / 180)
	hx, hy := (x-toX)/2, (y-toY)/2
	px, py := cos*hx+sin*hy, cos*hy-sin*hx
	if over := px*px/(a*a) + py*py/(b*b); over > 1 {
		a, b = a*math.Sqrt(over), b*math.Sqrt(over)
	}
	k := math.Sqrt(max(0, (a*a*b*b-a*a*py*py-b*b*px*px)/(a*a*py*py+b*b*px*px)))
	if v[3] == v[4] {
		k = -k
	}
	mx, my := k*a*py/b, -k*b*px/a
	cx, cy := cos*mx-sin*my+(x+toX)/2, sin*mx+cos*my+(y+toY)/2
	from := math.Atan2((py-my)/b, (px-mx)/a)
	long := math.Atan2((-py-my)/b, (-px-mx)/a) - from
	if v[4] == 0 && long > 0 {
		long -= 2 * math.Pi
	} else if v[4] == 1 && long < 0 {
		long += 2 * math.Pi
	}
	n := max(int(math.Ceil(math.Abs(long)/(math.Pi/2)-1e-9)), 1)
	part := long / float64(n)
	t := 4.0 / 3 * math.Tan(part/4)
	at := func(x, y float64) (float64, float64) {
		return cx + cos*a*x - sin*b*y, cy + sin*a*x + cos*b*y
	}
	for i := range n {
		s1, c1 := math.Sincos(from + part*float64(i))
		s2, c2 := math.Sincos(from + part*float64(i+1))
		s := step{op: 'C'}
		s.a, s.b = at(c1-t*s1, s1+t*c1)
		s.c, s.d = at(c2+t*s2, s2-t*c2)
		if s.x, s.y = at(c2, s2); i == n-1 {
			s.x, s.y = toX, toY
		}
		list = append(list, s)
	}
	return list
}
