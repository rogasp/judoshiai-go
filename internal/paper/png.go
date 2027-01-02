// SPDX-License-Identifier: GPL-3.0-or-later

package paper

import (
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
)

// PNG writes the page as a picture, scale dots to each unit.
func (p *Page) PNG(w io.Writer, scale float64) error {
	r := newRaster(int(math.Round(p.W*scale)), int(math.Round(p.H*scale)))
	at := func(x, y float64) (float64, float64) { return x * scale, y * scale }
	for _, i := range p.items {
		switch {
		case i.text != "":
			t, from := i.turn, 0.0
			if t == (turn{}) {
				t = turn{1, 0, 0, 1}
			}
			for _, l := range letters(i.text, i.bold) {
				k := i.size / l.font.units
				r.fill(l.font.outline(l.glyph, 0), func(x, y float64) (float64, float64) {
					x, y = from+k*x, -k*y
					return at(i.x+t[0]*x+t[2]*y, i.y+t[1]*x+t[3]*y)
				})
				r.paint(i.color)
				from += l.font.advance(l.glyph) * i.size
			}
		case i.width > 0:
			r.stroke(i.path, max(i.width*scale, 1)/2, i.color, at)
		default:
			r.fill(i.path, at)
			r.paint(i.color)
		}
	}
	return (&png.Encoder{CompressionLevel: png.DefaultCompression}).Encode(w, r.image())
}

// raster gathers how much of each dot a shape covers. As in font-rs: each line adds what it covers to the right of it.
type raster struct {
	w, h           int
	cover          []float32
	x1, y1, x2, y2 int // touched since the last paint
	dots           []uint8
	gray           bool
}

func newRaster(w, h int) *raster {
	r := &raster{w: w, h: h, cover: make([]float32, (w+2)*h), dots: make([]uint8, 3*w*h), gray: true}
	for i := range r.dots {
		r.dots[i] = 255
	}
	r.clear()
	return r
}

func (r *raster) clear() { r.x1, r.y1, r.x2, r.y2 = r.w, r.h, 0, 0 }

func (r *raster) line(ax, ay, bx, by float64) {
	if ay == by {
		return
	}
	way := float32(1)
	if ay > by {
		way, ax, ay, bx, by = -1, bx, by, ax, ay
	}
	if by <= 0 || ay >= float64(r.h) {
		return
	}
	slope := (bx - ax) / (by - ay)
	if ay < 0 {
		ax, ay = ax-ay*slope, 0
	}
	by = min(by, float64(r.h))
	x := ax
	for row := int(ay); row < r.h && float64(row) < by; row++ {
		top, bottom := max(ay, float64(row)), min(by, float64(row+1))
		high := bottom - top
		next := x + high*slope
		r.row(row, min(x, next), max(x, next), way*float32(high))
		x = next
	}
	r.y1, r.y2 = min(r.y1, int(ay)), max(r.y2, min(int(math.Ceil(by)), r.h))
}

// row shares what a line covers between the dots it goes over.
func (r *raster) row(row int, left, right float64, much float32) {
	edge := float64(r.w)
	left, right = min(max(left, 0), edge), min(max(right, 0), edge)
	line := r.cover[row*(r.w+2) : (row+1)*(r.w+2)]
	from, to := int(left), int(right)
	r.x1, r.x2 = min(r.x1, from), max(r.x2, min(to+2, r.w))
	if from == to {
		middle := float32((left+right)/2 - float64(from))
		line[from] += much * (1 - middle)
		line[from+1] += much * middle
		return
	}
	wide := right - left
	before := float32(0)
	for c := from; c <= to; c++ { // how much is covered up to and with each dot
		a, b := max(left, float64(c)), min(right, float64(c+1))
		share := (b - a) / wide
		done := (a - left) / wide
		now := much * float32(done*1+share*(1-((a+b)/2-float64(c))))
		line[c] += now - before
		before = now
	}
	line[to+1] += much - before
}

func (r *raster) fill(path []step, at func(x, y float64) (float64, float64)) {
	var x, y, x0, y0 float64
	for _, s := range path {
		nx, ny := at(s.x, s.y)
		switch s.op {
		case 'M':
			x0, y0 = nx, ny
		case 'L':
			r.line(x, y, nx, ny)
		case 'Z':
			r.line(x, y, x0, y0)
			nx, ny = x0, y0
		case 'Q':
			cx, cy := at(s.a, s.b)
			curve(x, y, cx, cy, nx, ny, r.line)
		case 'C':
			cx, cy := at(s.a, s.b)
			dx, dy := at(s.c, s.d)
			cubic(x, y, cx, cy, dx, dy, nx, ny, r.line)
		}
		x, y = nx, ny
	}
}

func curve(x, y, cx, cy, nx, ny float64, line func(ax, ay, bx, by float64)) {
	n := int(math.Sqrt(math.Hypot(x-2*cx+nx, y-2*cy+ny)))*2 + 2
	px, py := x, y
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		qx, qy := (1-t)*(1-t)*x+2*t*(1-t)*cx+t*t*nx, (1-t)*(1-t)*y+2*t*(1-t)*cy+t*t*ny
		line(px, py, qx, qy)
		px, py = qx, qy
	}
}

func cubic(x, y, cx, cy, dx, dy, nx, ny float64, line func(ax, ay, bx, by float64)) {
	n := int(math.Sqrt(math.Hypot(x-2*cx+dx, y-2*cy+dy)+math.Hypot(cx-2*dx+nx, cy-2*dy+ny)))*2 + 2
	px, py := x, y
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		u := 1 - t
		qx, qy := u*u*u*x+3*u*u*t*cx+3*u*t*t*dx+t*t*t*nx, u*u*u*y+3*u*u*t*cy+3*u*t*t*dy+t*t*t*ny
		line(px, py, qx, qy)
		px, py = qx, qy
	}
}

// stroke covers the lines of a path. Lines that are straight up or along lie on whole dots, so that they are sharp.
func (r *raster) stroke(path []step, half float64, c Color, at func(x, y float64) (float64, float64)) {
	draw := func(ax, ay, bx, by float64) {
		if ax == bx || ay == by {
			wide := max(math.Round(2*half), 1)
			snap := func(v float64) float64 { return math.Round(v - wide/2) }
			x1, y1, x2, y2 := snap(min(ax, bx)), snap(min(ay, by)), snap(max(ax, bx))+wide, snap(max(ay, by))+wide
			r.line(x1, y1, x1, y2)
			r.line(x2, y2, x2, y1)
			r.paint(c)
			return
		}
		long := math.Hypot(bx-ax, by-ay)
		dx, dy := (by-ay)/long*half, (ax-bx)/long*half
		r.line(ax+dx, ay+dy, bx+dx, by+dy)
		r.line(bx+dx, by+dy, bx-dx, by-dy)
		r.line(bx-dx, by-dy, ax-dx, ay-dy)
		r.line(ax-dx, ay-dy, ax+dx, ay+dy)
		r.paint(c)
	}
	var x, y, x0, y0 float64
	for _, s := range path {
		nx, ny := at(s.x, s.y)
		switch s.op {
		case 'M':
			x0, y0 = nx, ny
		case 'L':
			draw(x, y, nx, ny)
		case 'Z':
			draw(x, y, x0, y0)
			nx, ny = x0, y0
		case 'Q':
			cx, cy := at(s.a, s.b)
			curve(x, y, cx, cy, nx, ny, draw)
		case 'C':
			cx, cy := at(s.a, s.b)
			dx, dy := at(s.c, s.d)
			cubic(x, y, cx, cy, dx, dy, nx, ny, draw)
		}
		x, y = nx, ny
	}
}

func (r *raster) paint(c Color) {
	r.gray = r.gray && c[0] == c[1] && c[1] == c[2]
	for y := r.y1; y < r.y2; y++ {
		line, sum := r.cover[y*(r.w+2):(y+1)*(r.w+2)], float32(0)
		for x := r.x1; x < r.w+2; x++ {
			sum += line[x]
			line[x] = 0
			if x >= r.w {
				continue
			}
			if x > r.x2 && sum < 0.001 && sum > -0.001 {
				break
			}
			if a := min(max(sum, -sum), 1); a > 0.002 {
				for i, v := range c {
					d := &r.dots[3*(y*r.w+x)+i]
					*d = uint8(float32(*d)*(1-a) + float32(v)*a + 0.5)
				}
			}
		}
	}
	r.clear()
}

func (r *raster) image() image.Image {
	if r.gray {
		m := image.NewGray(image.Rect(0, 0, r.w, r.h))
		for i := range m.Pix {
			m.Pix[i] = r.dots[3*i]
		}
		return m
	}
	m := image.NewRGBA(image.Rect(0, 0, r.w, r.h))
	for i := range r.w * r.h {
		m.SetRGBA(i%r.w, i/r.w, color.RGBA{r.dots[3*i], r.dots[3*i+1], r.dots[3*i+2], 255})
	}
	return m
}
