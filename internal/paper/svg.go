// SPDX-License-Identifier: GPL-3.0-or-later

package paper

import (
	"fmt"
	"html"
	"strings"
)

// SVG is the page for a browser, which prints it. It has the letters of the browser.
func (p *Page) SVG() string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" font-family="Arial,Liberation Sans,sans-serif">`, num(p.W), num(p.H))
	hex := func(c Color) string { return fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2]) }
	for _, i := range p.items {
		if i.text != "" {
			x, more := i.x, ""
			switch i.anchor {
			case "middle":
				x += Width(i.text, i.size, i.bold) / 2
			case "end":
				x += Width(i.text, i.size, i.bold)
			}
			if i.anchor != "" {
				more = ` text-anchor="` + i.anchor + `"`
			}
			if i.bold {
				more += ` font-weight="700"`
			}
			if i.color != Black {
				more += ` fill="` + hex(i.color) + `"`
			}
			if t := i.turn; t != (turn{}) {
				more += fmt.Sprintf(` transform="matrix(%s %s %s %s %s %s)"`, num(t[0]), num(t[1]), num(t[2]), num(t[3]), num(i.x), num(i.y))
				x, i.y = 0, 0
			}
			fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="%s"%s xml:space="preserve">%s</text>`, num(x), num(i.y), num(i.size), more, html.EscapeString(i.text))
			continue
		}
		b.WriteString(`<path d="`)
		for _, s := range i.path {
			switch s.op {
			case 'Q':
				fmt.Fprintf(&b, "Q%s %s %s %s", num(s.a), num(s.b), num(s.x), num(s.y))
			case 'C':
				fmt.Fprintf(&b, "C%s %s %s %s %s %s", num(s.a), num(s.b), num(s.c), num(s.d), num(s.x), num(s.y))
			case 'Z':
				b.WriteString("Z")
			default:
				fmt.Fprintf(&b, "%c%s %s", s.op, num(s.x), num(s.y))
			}
		}
		if i.width > 0 {
			fmt.Fprintf(&b, `" fill="none" stroke="%s" stroke-width="%s"/>`, hex(i.color), num(i.width))
		} else {
			fmt.Fprintf(&b, `" fill="%s"/>`, hex(i.color))
		}
	}
	b.WriteString("</svg>")
	return b.String()
}
