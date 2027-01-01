// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import "fmt"

// newPage is the new page with the results, for phones too. It is one file that needs no other. (deviation D-73)
func (s *site) newPage() {
	b := &page{s: s}
	refresh := ""
	if s.Auto {
		refresh = "<meta http-equiv=\"refresh\" content=\"30\">\n"
	}
	name := text2(s.name)
	lang := s.Lang
	if lang == "" {
		lang = "en"
	}
	b.f("<!doctype html>\n<html lang=\"%s\">\n<meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n%s<title>%s</title>\n<style>%s</style>\n", attr(lang), refresh, name, newStyle)
	where := s.date
	if where != "" && s.printer.place != "" {
		where += ", "
	}
	b.f("<header><h1>%s</h1><p>%s</p><nav><a href=\"#results\">%s</a><a href=\"#medals\">%s</a>", name, text2(where+s.printer.place), b.w(wordResults), b.w(wordMedals))
	if s.Auto {
		b.f("<a href=\"#next\">%s</a>", b.w(wordNextUp))
	}
	b.f("</nav></header>\n<main>\n<div id=\"results\"><div class=\"grid\">")
	var left []Category
	for _, k := range s.shown {
		if len(s.ends[k.Index]) == 0 {
			left = append(left, k)
			continue
		}
		b.f("<section><h2><a href=\"%s.html\">%s</a><small>%d %s</small></h2><ol>", hexName(k.Name), text2(k.Name), k.Count, b.w(wordCompetitors))
		for _, o := range s.ends[k.Index] {
			if a := s.athlete(o.Who); !s.hidden[a.Index] {
				b.f("<li><i class=\"p%d\">%d</i><span><b>%s</b><small>%s</small></span></li>", o.Place, o.Place, text2(s.full(a)), text2(s.as.club(a, inPages)))
			}
		}
		b.f("</ol></section>\n")
	}
	b.f("</div>")
	if len(left) > 0 {
		b.f("<section class=\"left\"><h2>%s</h2><ul>", b.w(wordCategories))
		for _, k := range left {
			how := wordNotDrawn
			if k.System != 0 {
				how = wordDrawn
				for _, f := range s.fights {
					if f.category == k.Index && f.fought() {
						how = wordStarted
					}
				}
			}
			b.f("<li><a href=\"%s.html\">%s</a><small>%s</small></li>", hexName(k.Name), text2(k.Name), b.w(how))
		}
		b.f("</ul></section>")
	}
	b.f("</div>\n<div id=\"medals\"><table><tr><th></th><th>%s</th><th>I</th><th>II</th><th>III</th><th class=\"wide\">%s</th></tr>", text2(s.clubHead(s.as.clubs() == onlyCountry)), b.w(wordCompetitors))
	for _, m := range s.medalList() {
		if m.Gold+m.Silver+m.Bronze == 0 { // the old page has them all
			continue
		}
		b.f("<tr><td>%d.</td><td>%s</td><td>%d</td><td>%d</td><td>%d</td><td class=\"wide\">%d</td></tr>", m.Place, text2(m.Club), m.Gold, m.Silver, m.Bronze, m.Count)
	}
	b.f("</table></div>\n")
	if s.Auto {
		b.f("<div id=\"next\"><div class=\"grid\">")
		for mat := int32(1); mat <= s.mats; mat++ {
			b.f("<section><h2>Tatami %s</h2><ol>", s.as.mat(mat))
			for i := range nextShown {
				n, k := s.upNext(mat, i)
				if n == nil {
					continue
				}
				who := func(i int32) string {
					if a := s.athlete(i); a != nil {
						return "<b>" + text2(s.full(a)) + "</b><small>" + text2(s.as.club(a, inLists)) + "</small>"
					}
					return "<b>?</b>"
				}
				b.f("<li><i>%d</i><span><small>%s</small>%s<hr>%s</span></li>", i+1, text2(fmt.Sprintf("%s #%d", k.Name, n.number)), who(n.blue), who(n.white))
			}
			b.f("</ol></section>\n")
		}
		b.f("</div></div>\n")
	}
	b.f("</main>\n</html>\n")
	s.add("index1.html", b.Bytes())
}

const newStyle = `*{box-sizing:border-box}body{margin:0;background:#f3f5f8;color:#12202f;font:16px/1.45 system-ui,sans-serif}header{background:#12305c;color:#fff;padding:18px 20px 0}` +
	`h1{font-size:26px;line-height:1.15;margin:0;overflow-wrap:anywhere}header p{margin:2px 0 12px}nav{display:flex;gap:4px;overflow-x:auto}nav a{color:#fff;text-decoration:none;padding:11px 14px;min-height:44px;white-space:nowrap;border-radius:7px 7px 0 0}` +
	`nav a:focus-visible{outline:3px solid #ffd23f;outline-offset:-3px}main{padding:18px 20px 40px;max-width:1300px;margin:auto}main>div{display:none;scroll-margin-top:300px}main>div:target,main:not(:has(>div:target)) #results{display:block}` +
	`body:not(:has(main>div:target)) nav a:first-child,body:has(#results:target) [href="#results"],body:has(#medals:target) [href="#medals"],body:has(#next:target) [href="#next"]{background:#f3f5f8;color:#12305c;font-weight:650}` +
	`.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(100%,290px),1fr));gap:14px;align-items:start}section{background:#fff;border:1px solid #d9dfe6;border-radius:10px;padding:14px 16px}` +
	`h2{font-size:18px;margin:0 0 8px;display:flex;justify-content:space-between;gap:10px;align-items:baseline}h2 small,li small{font-weight:400;color:#51606f;font-size:14px}h2 a,li a{color:#12305c}` +
	`ol,ul{list-style:none;margin:0;padding:0}ol li{display:flex;gap:11px;padding:7px 0;border-top:1px solid #edf0f4}li span{min-width:0;flex:1;overflow-wrap:anywhere}li small{display:block}li i{font-style:normal;flex:none;width:28px;height:28px;border-radius:50%;display:grid;place-items:center;background:#e6ebf1;font-weight:650;font-size:14px}` +
	`.p1{background:#f2c230}.p2{background:#c9d0d8}.p3{background:#e0a573}hr{border:0;border-top:1px solid #edf0f4;margin:4px 0}.left{margin-top:18px}.left ul{display:flex;flex-wrap:wrap;gap:4px 22px}.left a{display:inline-block;padding:6px 0 0}` +
	`table{width:100%;border-collapse:collapse;background:#fff;border-radius:10px}td,th{padding:9px 8px;border-bottom:1px solid #d9dfe6;text-align:center}td:nth-child(2),th:nth-child(2){text-align:start;overflow-wrap:anywhere}@media(max-width:560px){.wide{display:none}main{padding:14px 12px 40px}}`
