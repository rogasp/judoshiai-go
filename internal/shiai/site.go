// SPDX-License-Identifier: GPL-3.0-or-later
// Follows write-results.c, gdpr.c, trees.c, category-graph.c, db-matches.c, db-competitors.c and matches.c in JudoShiai, see NOTICE.

package shiai

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"judoshiaigo/internal/paper"
)

/* the web pages with the results */

// AgeLimits hide the young on the web pages, 0 for no limit. What comes on paper is not changed.
type AgeLimits struct {
	Category int32 `json:"category"` // hide a category if its age is less than this
	Name     int32 `json:"name"`     // and the name of an athlete
}

// ExtraLink is a link of the organiser's own on every page.
type ExtraLink struct {
	Name   string `json:"name"`
	Href   string `json:"href"`
	Embed  bool   `json:"embed"`
	Window bool   `json:"window"`
}

// Site is what the web pages are to have.
type Site struct {
	Statistics bool        `json:"statistics"`
	Auto       bool        `json:"auto"`
	Links      []ExtraLink `json:"links"`
	Limits     AgeLimits   `json:"limits"`
	New        bool        `json:"new"` // the new page with the results (deviation D-73)
}

// SiteFile is a file of the web pages. A file with the same Sum has the same bytes; Make is slow for the pictures.
type SiteFile struct {
	Name string
	Sum  [sha256.Size]byte
	Make func() ([]byte, error)
}

const (
	wordNotDrawn  = 38
	wordFinished  = 39
	wordOngoing   = 40
	wordStarted   = 41
	wordDrawn     = 42
	wordSurname   = 44
	wordStatus    = 45
	wordDisplay   = 46
	wordAfter     = 47
	wordAfterMany = 48
)

const (
	nextShown = 10    // matches to come, for each mat
	coachRows = 10000 // lines in the files that the page for the coaches reads
	nobody    = "Xxx"
)

type waiting struct{ mat, wait, number int32 }

// pageKinds are the pages there are.
type pageKinds struct{ sheets, athletes, medals, statistics, next, coach, pdf, data bool }

type site struct {
	*printer
	Site
	has     pageKinds
	files   []SiteFile
	place   map[int32]int        // where everyone came
	ends    map[int32][]SheetEnd // of each category
	wait    map[int32]waiting
	members map[under]int // how many each club has
	groups  []counted     // the statistics, by age group
	other   counted       // of those without one
	total   counted
	listed  []*Person  // by name
	shown   []Category // in the order of the list
	err     error
}

// CheckLinks tells what is wrong with links. They are on a page that anyone may read, so they may not be scripts. (deviation D-77)
func CheckLinks(list []ExtraLink) error {
	for _, l := range list {
		u, err := url.Parse(strings.TrimSpace(l.Href))
		if err != nil || u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https" {
			return Problem{"The link has to begin with https://", l.Href}
		}
	}
	return nil
}

// Hides is how many categories the limits hide, and how many names besides those who are in them.
func (c *Contest) Hides(l AgeLimits) (categories, names int) {
	p := c.printer(Look{})
	n := len(p.Categories)
	p.hide(l)
	return n - len(p.Categories), len(p.hidden)
}

// hide takes away what is not to be seen, before anything is written: no file can have what is not there.
//
// deviation D-71: JudoShiai looks at the limits in some of the files only. The names of those it hides are among the next
// matches and in the files for the coaches, and the sheet of a hidden category is there for who knows its address.
func (p *printer) hide(l AgeLimits) {
	names := map[string]bool{}
	p.Categories = slices.DeleteFunc(p.Categories, func(k Category) bool {
		age := p.rules.ageOf(k.Name)
		if l.Category <= 0 || age == 0 || age+1 >= l.Category {
			return false
		}
		p.gone[k.Index], names[k.Name] = true, true
		return true
	})
	p.fights = slices.DeleteFunc(p.fights, func(f fight) bool { return p.gone[f.category&0xffff] })
	p.People = slices.DeleteFunc(p.People, func(a Person) bool { return names[a.Category] })
	year := int32(p.now.Year()) //nolint:gosec // a year
	for i := range p.People {
		a := &p.People[i]
		if names[a.RegCategory] {
			a.RegCategory = ""
		}
		if a.Deleted&HideName == 0 && (l.Name <= 0 || year-a.BirthYear >= l.Name) {
			continue
		}
		if here(*a) && a.Visible != 0 {
			p.hidden[a.Index] = true
		}
		// Only what the sheets need is left.
		*a = Person{Index: a.Index, First: nobody, Last: nobody, Club: nobody, Belt: a.Belt, Category: a.Category, Visible: a.Visible, Deleted: a.Deleted & (HansokuMake | Deleted)}
	}
}

// ageOf is the highest age in a category, from its name. 0 when it is not known.
func (r rules) ageOf(category string) int32 {
	at := strings.LastIndexByte(category, '-')
	if at < 0 {
		at = strings.LastIndexByte(category, '+')
	}
	if at >= 0 {
		category = category[:at]
	}
	for _, g := range r {
		if g.name == category {
			return g.age
		}
	}
	return 0
}

// Site makes the web pages. They are of the moment it is called.
func (c *Contest) Site(x Site, l Look) ([]SiteFile, error) {
	p := c.printer(l)
	c.mu.Lock()
	is, prints := c.statuses(), map[int32]bool{}
	for k, v := range c.prints {
		prints[k] = v
	}
	c.mu.Unlock()
	s := p.site(x, pageKinds{sheets: true, athletes: x.Statistics, medals: x.Statistics, statistics: x.Statistics, next: x.Auto, coach: x.Auto, pdf: !x.Auto, data: true})
	s.waits()
	s.count()
	s.hide(x.Limits)
	for who := range s.wait {
		if s.hidden[who] || s.athlete(who) == nil {
			delete(s.wait, who)
		}
	}
	s.write(is, prints)
	return s.files, s.err
}

func (p *printer) site(x Site, has pageKinds) *site {
	s := &site{printer: p, Site: x, has: has, place: map[int32]int{}, ends: map[int32][]SheetEnd{}, wait: map[int32]waiting{}, members: map[under]int{}}
	for _, a := range p.People {
		if here(a) {
			s.members[s.under(&a)]++
		}
	}
	return s
}

func (s *site) write(is map[int32]status, prints map[int32]bool) {
	s.results()
	for i := range s.People {
		a := &s.People[i]
		if here(*a) && a.Visible != 0 && isCategory(a.Category) && !s.hidden[a.Index] {
			s.listed = append(s.listed, a)
		}
	}
	slices.SortStableFunc(s.listed, func(a, b *Person) int {
		return cmp.Or(strings.Compare(a.Last, b.Last), strings.Compare(a.First, b.First))
	})

	s.extraLinks()
	s.json("info.json", struct {
		Name  string `json:"name"`
		Date  string `json:"date"`
		Place string `json:"place"`
	}{s.name, s.date, s.printer.place})
	s.categories(is, prints)
	s.index()
	if s.has.sheets {
		for _, k := range s.shown {
			s.sheets(k)
		}
	}
	s.competitors()
	s.byClub()
	if s.has.medals {
		s.medals()
	}
	if s.has.athletes {
		for _, a := range s.listed {
			s.athletePage(a)
		}
		for _, k := range s.Categories {
			if k.Mat > 0 {
				s.categoryPage(k)
			}
		}
	}
	if s.has.statistics {
		s.statistics()
	}
	if s.Statistics || s.Auto {
		s.matches()
	}
	if s.has.next {
		s.nextMatches()
	}
	if s.has.coach {
		s.coaches()
	}
	if s.New {
		s.newPage()
	}
	if s.has.data {
		s.wordFile()
	}
}

func isCategory(name string) bool { return name != "" && name[0] != '?' && name[0] != '_' }

func (s *site) add(name string, b []byte) {
	s.files = append(s.files, SiteFile{name, sha256.Sum256(b), func() ([]byte, error) { return b, nil }})
}

func (s *site) json(name string, v any) {
	if !s.has.data {
		return
	}
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil && s.err == nil {
		s.err = err
	}
	s.add(name, bytes.TrimRight(b.Bytes(), "\n"))
}

// Names in a page. JudoShiai writes them as they are: deviation D-70.
var inText, inQuotes = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;"), strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")

func text2(s string) string { return inText.Replace(s) }
func attr(s string) string  { return inQuotes.Replace(s) }

// quoted is a text in quotes in a script in an attribute.
func quoted(s string) string {
	return attr(strings.NewReplacer(`\`, `\\`, `'`, `\'`, "<", `\x3c`, "\n", " ", "\r", " ").Replace(s))
}

func hexName(category string) string {
	return hex.EncodeToString([]byte(category[:min(len(category), 31)]))
}

// full is the name without the club. In Icelandic the first name is always first.
func (s *site) full(a *Person) string {
	if s.Lang == "is" {
		return a.First + " " + a.Last
	}
	return s.as.name(a)
}

// resultClub is the club in the list with the results, where JudoShiai does it in a way of its own.
func (s *site) resultClub(a *Person) string {
	if s.as.clubs() == clubAndLand {
		return a.Club + "/" + a.Country
	}
	return s.as.club(a, inPages)
}

// under is what the medals and the lists by club go by.
type under struct{ country, club string }

func (s *site) under(a *Person) under {
	switch s.as.clubs() {
	case onlyCountry:
		return under{country: a.Country}
	case clubAndLand:
		return under{a.Country, a.Club}
	}
	return under{club: a.Club}
}

func (u under) compare(v under) int {
	return cmp.Or(compareFold(u.country, v.country), compareFold(u.club, v.club))
}

/* what everyone needs to know */

// waits tells the coaches where everyone is to fight next, and after how many matches.
func (s *site) waits() {
	for mat := int32(1); mat <= s.mats; mat++ {
		for i, n := range s.order[mat] {
			for _, who := range []int32{n.blue, n.white} {
				if who < realPerson {
					continue
				}
				w, ok := s.wait[who]
				if !ok {
					w.wait = int32(i) //nolint:gosec // at most 40
				}
				if !ok || n.number < w.number {
					w.mat, w.number = mat, n.number
				}
				s.wait[who] = w
			}
		}
	}
}

func (s *site) results() {
	some := map[string]bool{}
	for _, a := range s.People {
		if here(a) && a.Visible != 0 {
			some[a.Category] = true
		}
	}
	for _, k := range s.inList() {
		if !isCategory(k.Name) || !some[k.Name] {
			continue
		}
		s.shown = append(s.shown, k)
		if !k.ours() {
			continue
		}
		for i, o := range s.printer.book.results(k) {
			if s.athlete(o.Who) != nil && i < 8 {
				s.ends[k.Index] = append(s.ends[k.Index], o)
				s.place[o.Who] = o.Place
			}
		}
	}
}

/* pages */

type page struct {
	bytes.Buffer
	s *site
}

func (b *page) f(format string, a ...any) { fmt.Fprintf(b, format, a...) }

func (b *page) w(n int) string { return text2(b.s.w(n)) }

func (s *site) page(head string, title bool) *page {
	b := &page{s: s}
	name := text2(s.name + "  " + s.date + "  " + s.printer.place)
	b.f("<html><head><meta name=\"viewport\" content=\"width=device-width, target-densitydpi=device-dpi\">\r\n"+
		"<meta http-equiv=\"Content-Type\" content=\"text/html; charset=utf-8\">\r\n%s"+
		"<link rel=\"stylesheet\" type=\"text/css\" href=\"style.css\">\r\n"+
		"<meta name=\"keywords\" content=\"JudoShiaiGO\" />\r\n"+
		"<title>%s</title></head>\r\n<body class=\"titleframe\"><table><tr>\r\n", head, name)
	if title {
		b.f("<td colspan=\"2\" align=\"center\" class=\"tournamentheader\"><h1>%s</h1></td></tr><tr>\r\n", name)
	}
	return b
}

func (b *page) end(name string) {
	b.f("</tr></table></body></html>\r\n")
	b.s.add(name, b.Bytes())
}

func (b *page) menu() {
	s := b.s
	b.f("<td valign=\"top\">\r\n")
	links := 0
	for i, l := range s.Links {
		if l.Name == "" || l.Href == "" {
			continue
		}
		if links++; links == 1 {
			b.f("<table class=\"extralink\">")
		}
		to, window := l.Href, ""
		if l.Embed {
			to = fmt.Sprintf("extralink%d.html", i)
		}
		if l.Window {
			window = `target="_blank"`
		}
		b.f("<tr><td class=\"extralink\"><a href=\"%s\" %s>%s</a></td></tr>", attr(to), window, text2(l.Name))
	}
	if links > 0 {
		b.f("</table>\r\n")
	}
	link := func(class, to, more, name string) {
		b.f("<table class=\"%s\"><tr><td class=\"%s\"><a href=\"%s\"%s>%s</a></td></tr></table>\r\n", class, class, to, more, name)
	}
	if s.New { // deviation D-73: a page of its own, where JudoShiai has a program that is not among its source files
		link("resultslink", "index1.html", ` target="_blank"`, text2(s.words.Mobile))
	}
	link("resultslink", "index.html", "", b.w(wordResults))
	link("competitorslink", "competitors.html", "", b.w(wordCompetitors))
	if s.has.medals {
		link("medalslink", "medals.html", "", b.w(wordMedals))
	}
	if s.has.statistics {
		link("statisticslink", "statistics.html", "", b.w(wordStatistics))
	}
	if s.has.next {
		link("nextmatcheslink", "nextmatches.html", "", b.w(wordNextUp))
	}
	if s.has.coach {
		link("nextmatcheslink", "coach.html", "", b.w(wordCoach))
	}
	b.f("<table class=\"categorieshdr\"><tr><td class=\"categorieshdr\">%s</td></tr></table>\r\n<table class=\"categorylinks\">", b.w(wordCategories))
	for _, k := range s.shown {
		if k.Deleted&Team != 0 {
			continue
		}
		file, name := hexName(k.Name), text2(k.Name)
		if !s.has.sheets {
			b.f("<tr><td class=\"categorylinksonly\">%s</td></tr>\r\n", name)
		} else if !s.has.pdf {
			b.f("<tr><td class=\"categorylinksonly\"><a href=\"%s.html\">%s</a></td></tr>\r\n", file, name)
		} else {
			b.f("<tr><td class=\"categorylinksleft\"><a href=\"%s.html\">%s</a></td><td class=\"categorylinksright\"><a href=\"%s.pdf\" target=\"_blank\"> (PDF)</a></td></tr>\r\n", file, name, file)
		}
	}
	b.f("</table></td>\r\n")
}

func (s *site) extraLinks() {
	for i, l := range s.Links {
		if l.Name != "" && l.Href != "" {
			b := s.page("", true)
			b.menu()
			b.f("<td valign=\"top\"><embed src=\"%s\" style=\"width:640; height:900\"></td>\r\n", attr(l.Href))
			b.end(fmt.Sprintf("extralink%d.html", i))
		}
	}
}

type jsonResult struct {
	Index   int32  `json:"ix"`
	Place   int    `json:"pos"`
	First   string `json:"first"`
	Last    string `json:"last"`
	Club    string `json:"club"`
	Country string `json:"country"`
}

func (s *site) index() {
	type category struct {
		Category string       `json:"category"`
		Count    int32        `json:"numcomp"`
		ClubText int          `json:"clubtext"`
		NameOrd  int          `json:"nameord"`
		People   []jsonResult `json:"competitors"`
	}
	all, first := []category{}, 0
	if s.Lang == "is" || s.as.Names == firstLastClub {
		first = 1
	}
	b := s.page("", true)
	b.menu()
	b.f("<td valign=\"top\"><table class=\"resultlist\">\n<tr><td colspan=\"3\" align=\"center\"><h2>%s</h2></td></tr>\r\n", b.w(wordResults))
	for _, k := range s.shown {
		name := text2(k.Name)
		if s.has.sheets {
			name = fmt.Sprintf("<a href=\"%s.html\">%s</a>", hexName(k.Name), name)
		}
		b.f("<tr><td colspan=\"3\"><b>%s</b> (%d) </td></tr>\r\n", name, k.Count)
		j := category{k.Name, k.Count, s.as.clubs(), first, []jsonResult{}}
		for _, o := range s.ends[k.Index] {
			if a := s.athlete(o.Who); !s.hidden[a.Index] {
				b.f("<tr><td>%d.</td><td>%s</td><td>%s</td></tr>\r\n", o.Place, text2(s.full(a)), text2(s.resultClub(a)))
				j.People = append(j.People, jsonResult{a.Index, o.Place, a.First, a.Last, a.Club, a.Country})
			}
		}
		all = append(all, j)
	}
	b.f("</table></td>\n")
	b.end("index.html")
	s.json("results.json", all)
}

func (s *site) sheets(k Category) {
	file := hexName(k.Name)
	b := s.page("<script defer=\"defer\" type=\"text/javascript\" src=\"sie.js\"></script>\r\n"+
		"<script type=\"text/javascript\" src=\"jquery-1.10.2.min.js\" charset=\"utf-8\"></script>\r\n"+
		"<script type=\"text/javascript\" src=\"coach.js\" charset=\"utf-8\"></script>\r\n", true)
	b.menu()
	b.f("<td valign=\"top\"><table>")
	pages := s.pages(Sheets, k)
	for i, pg := range pages {
		name, number := file, ""
		if i == 0 {
			b.f("<tr class=\"cattr1\"><td><div class=\"catdiv\"><img src=\"%s.png\" class=\"catimg\" usemap=\"#judokas\"/>", file)
		} else {
			name, number = fmt.Sprintf("%s-%d", file, i), strconv.Itoa(i)
			b.f("  <tr class=\"cattr2\"><td><div class=\"catdiv\"><img src=\"%s.png\" class=\"catimg\" usemap=\"#judokas%d\"/>\r\n", name, i)
		}
		var areas strings.Builder
		b.f("<map name=\"judokas%s\">\r\n", number) // deviation D-76: every page has a map of its own
		for _, a := range pg.Areas {
			if s.hidden[a.Who] {
				continue
			}
			at := fmt.Sprintf("%d,%d,%d,%d", int(a.X1), int(a.Y1), int(a.X2), int(a.Y2))
			fmt.Fprintf(&areas, "%s,%d\n", at, a.Who)
			if s.has.athletes {
				b.f("<area shape=\"rect\" coords=\"%s\" href=\"%d.html\">\r\n", at, a.Who)
			}
		}
		b.f("</map>\r\n</div></td></tr>\r\n")
		s.add(name+".map", []byte(areas.String()))
		s.files = append(s.files, SiteFile{name + ".png", pg.Sum(), func() ([]byte, error) {
			var b bytes.Buffer
			err := pg.PNG(&b, 1)
			return b.Bytes(), err
		}})
	}
	b.f("  </table>")
	if s.has.athletes && k.Mat > 0 { // deviation D-76: without statistics there is no such page
		b.f("<br><a href=\"%d.html\" class=\"dflt\">%s</a>", k.Index, text2(s.words.Matches))
	}
	b.f("\r\n</td>\r\n")
	b.end(file + ".html")
	if s.has.pdf {
		sum := sha256.New()
		sum.Write([]byte(k.Name))
		for _, pg := range pages {
			one := pg.Sum()
			sum.Write(one[:])
		}
		s.files = append(s.files, SiteFile{file + ".pdf", [sha256.Size]byte(sum.Sum(nil)), func() ([]byte, error) {
			var b bytes.Buffer
			err := paper.PDF(&b, k.Name, paper.AsDrawn, pages...)
			return b.Bytes(), err
		}})
	}
}

/* athletes */

func (s *site) placeText(who int32) string {
	if n := s.place[who]; n > 0 {
		return strconv.Itoa(n) + "."
	}
	return "-"
}

func (s *site) linked(a *Person) string {
	if s.has.athletes {
		return fmt.Sprintf("<a href=\"%d.html\">%s</a>", a.Index, text2(s.full(a)))
	}
	return text2(s.full(a))
}

const coachScript = "<script type=\"text/javascript\" src=\"coach.js\" charset=\"utf-8\"></script>"

func (s *site) lastCell(a *Person) string {
	if s.Statistics {
		return "<td align=\"center\">" + s.placeText(a.Index) + "</td>"
	}
	return "<td>&nbsp;</td>"
}

// toSheet is the cell that opens the sheet with the athlete marked.
func (s *site) toSheet(a *Person, page string) string {
	if !s.has.sheets {
		return "<td>" + text2(a.Category) + "</td>"
	}
	return fmt.Sprintf("<td onclick=\"openCatWindow('%s','%d')\"><a href=\"%s\">%s</a></td>", quoted(a.Category), a.Index, page, text2(a.Category))
}

func (s *site) headings() (grade, place string) {
	if !s.NoGrade {
		grade = text2(s.w(wordGrade))
	}
	if s.Statistics {
		place = text2(s.w(wordPlace))
	}
	return
}

func (s *site) competitors() {
	type person struct {
		Index    int32  `json:"ix"`
		ID       string `json:"id"`
		Coach    string `json:"coachid"`
		Place    int    `json:"pos"`
		Flags    int32  `json:"flags"`
		Last     string `json:"last"`
		First    string `json:"first"`
		Club     string `json:"club"`
		Country  string `json:"country"`
		Category string `json:"category"`
		Belt     string `json:"belt"`
		Born     int32  `json:"yob"`
		Mat      int32  `json:"tatami"`
		Wait     int32  `json:"waittime"`
		Number   int32  `json:"matchnum"`
		Round    int32  `json:"round"`
	}
	all := []person{}
	b := s.page(coachScript, true)
	b.menu()
	grade, place := s.headings()
	b.f("<td><table class=\"competitors\"><tr><td colspan=\"5\" align=\"center\"><h2>%s</h2></td></tr>\n", b.w(wordCompetitors))
	b.f("<tr><th>%s</th><th>%s</th><th><a href=\"competitors2.html\">%s</a></th><th>%s</th><th>&nbsp;%s&nbsp;</th></tr>\n", b.w(wordName), grade, text2(s.clubHead(s.as.clubs()&onlyCountry != 0)), b.w(wordCategory), place)
	for _, a := range s.listed {
		w := s.waitOf(a.Index)
		j := person{a.Index, a.ID, a.CoachID, s.place[a.Index], a.Deleted, a.Last, a.First, s.as.club(a, inPages), a.Country, a.Category, s.belt(a), a.BirthYear, w.mat, w.wait, w.number, 0}
		if w.mat > 0 {
			j.Round = 1 // deviation D-74: how many times JudoShiai has worked out the order, which tells nobody anything
		}
		all = append(all, j)
		b.f("<tr><td>%s</td><td>%s</td><td>%s</td>%s%s</tr>\r\n",
			s.linked(a), text2(s.belt(a)), text2(s.as.club(a, inPages)), s.toSheet(a, "competitors.html"), s.lastCell(a))
	}
	b.f("</table></td>\n")
	b.end("competitors.html")
	s.json("competitors.json", all)
}

// byClubOrder is the order in lists by club: in JudoShiai the club, the country, or the country and the club.
func (p *printer) byClubOrder(a, b *Person) int {
	kind, n := p.as.clubs(), 0
	if kind&onlyCountry != 0 {
		n = strings.Compare(a.Country, b.Country)
	}
	if n == 0 && kind&onlyClub != 0 {
		n = strings.Compare(a.Club, b.Club)
	}
	return n
}

func (s *site) byClub() {
	b := s.page(coachScript, true)
	b.menu()
	grade, place := s.headings()
	b.f("<td><table class=\"competitors\"><tr><td colspan=\"6\" align=\"center\"><h2>%s</h2></td></tr>\n", b.w(wordCompetitors))
	b.f("<tr><th></th><th>%s</th><th><a href=\"competitors.html\">%s</a></th><th>%s</th><th>%s</th><th>&nbsp;%s&nbsp;</th></tr>\n", b.w(wordClub), b.w(wordName), grade, b.w(wordCategory), place)
	list := slices.Clone(s.listed)
	slices.SortStableFunc(list, func(a, b *Person) int { return s.byClubOrder(a, b) })
	n := 0 // deviation D-189: with no club the first one is 1 here too
	for i, a := range list {
		club := ""
		if n++; i == 0 || s.as.club(list[i-1], inPages) != s.as.club(a, inPages) {
			n, club = 1, text2(s.as.club(a, inPages))
		}
		b.f("<tr><td>%d</td><td>%s</td><td>%s</td><td>%s</td>%s%s</tr>\r\n",
			n, club, s.linked(a), text2(s.belt(a)), s.toSheet(a, "competitors2.html"), s.lastCell(a))
	}
	b.f("</table></td>\n")
	b.end("competitors2.html")
}

/* statistics */

type clubMedals struct {
	Club   string `json:"club"`
	Place  int    `json:"pos"`
	Gold   int    `json:"p1"`
	Silver int    `json:"p2"`
	Bronze int    `json:"p3"`
	Count  int    `json:"numcompetitors"`
}

func (s *site) medalList() []clubMedals {
	type row struct {
		under
		clubMedals
	}
	by := map[under]*row{}
	for u, n := range s.members {
		by[u] = &row{u, clubMedals{Club: s.as.club(&Person{Club: u.club, Country: u.country}, inPages), Count: n}}
	}
	for _, list := range s.ends {
		for _, o := range list {
			a := s.athlete(o.Who)
			if m := by[s.under(a)]; !s.hidden[a.Index] && m != nil {
				switch o.Place {
				case 1:
					m.Gold++
				case 2:
					m.Silver++
				case 3:
					m.Bronze++
				}
			}
		}
	}
	rows := []row{}
	for _, m := range by {
		rows = append(rows, *m)
	}
	same := func(a, b clubMedals) int { return cmp.Or(b.Gold-a.Gold, b.Silver-a.Silver, b.Bronze-a.Bronze) }
	slices.SortFunc(rows, func(a, b row) int { return cmp.Or(same(a.clubMedals, b.clubMedals), a.compare(b.under)) })
	list := make([]clubMedals, len(rows))
	for i := range list {
		list[i] = rows[i].clubMedals
		if list[i].Place = i + 1; i > 0 && same(list[i-1], list[i]) == 0 {
			list[i].Place = list[i-1].Place
		}
	}
	return list
}

func (s *site) medals() {
	list := s.medalList()
	b := s.page("", true)
	b.menu()
	b.f("<td valign=\"top\"><table class=\"medals\"><tr><td class=\"medalhdr\" colspan=\"6\"><h2>%s</h2></td></tr><tr><th></th><th>%s</th><th class=\"medalcnt\">I</th>"+
		"<th class=\"medalcnt\">II</th><th class=\"medalcnt\">III</th><th class=\"medalcnt\">%s</th></tr>\n", b.w(wordMedals), b.w(wordClub), b.w(wordCompetitors))
	for _, m := range list {
		b.f("<tr><td>%d.</td><td>%s</td><td class=\"medalcnt\">%d</td><td class=\"medalcnt\">%d</td><td class=\"medalcnt\">%d</td><td class=\"medalcnt\">%d</td></tr>\n",
			m.Place, text2(m.Club), m.Gold, m.Silver, m.Bronze, m.Count)
	}
	b.f("</table></td>")
	b.end("medals.html")
	s.json("medals.json", list)
}

// scoreHead is what the columns with the scores are called. The old rules have no yuko.
func (s *site) scoreHead(category string) string {
	if s.isFor("Rules2017", category) || s.isFor("Rules2018", category) {
		return "IW/S"
	}
	return "IWY/S"
}

func (s *site) scoreText(score int32, category string) string {
	t := fmt.Sprintf("%d%d", score>>16&15, score>>12&15)
	if s.scoreHead(category) == "IWY/S" {
		t += strconv.Itoa(int(score >> 8 & 15))
	}
	t += fmt.Sprintf("/%d", score&7)
	if score&hansokuMakeScore != 0 {
		t += "H"
	}
	return t
}

// toAthlete goes to a page, when there is one.
func (s *site) toAthlete(who int32, bold bool) string {
	style := ""
	if bold {
		style = "font-weight:bold"
	}
	if s.hidden[who] || !s.has.athletes {
		return fmt.Sprintf("style=\"%s\"", style)
	}
	return fmt.Sprintf("onclick=\"top.location.href='%d.html'\" style=\"cursor: pointer;%s\"", who, style)
}

func (b *page) match(first, category string, f fight) {
	s := b.s
	one, two := s.athlete(f.blue), s.athlete(f.white)
	if one == nil || two == nil || !f.fought() {
		return
	}
	left, right := "bscore", "wscore"
	if s.is("WhiteFirst") {
		left, right = right, left
	}
	b.f("<tr>%s<td %s>%s</td><td class=\"%s\">%s</td><td align=\"center\">%s - %s</td><td class=\"%s\">%s</td><td %s>%s</td><td>%s</td></tr>\r\n", first,
		s.toAthlete(one.Index, f.blueWon()), text2(s.full(one)), left, s.scoreText(f.blueScore, category),
		s.pointsText(f.bluePoints, category), s.pointsText(f.whitePoints, category),
		right, s.scoreText(f.whiteScore, category), s.toAthlete(two.Index, !f.blueWon()), text2(s.full(two)), s.timeOf(f))
}

func (b *page) matchHead(title, first, category string) {
	h := b.s.scoreHead(category)
	b.f("<td valign=\"top\"><table class=\"compstat\"><tr><th colspan=\"7\">%s</th></tr>\r\n<tr><td class=\"cshdr\">%s<td class=\"cshdr\">%s<td class=\"cshdr\">%s"+
		"<td align=\"center\" class=\"cshdr\">%s<td class=\"cshdr\">%s<td class=\"cshdr\">%s<td class=\"cshdr\">%s</tr>\r\n", title, first, b.w(wordName), h, b.w(wordPoints), h, b.w(wordName), b.w(wordTime))
}

func (s *site) athletePage(a *Person) {
	b := s.page("", true)
	b.menu()
	b.matchHead(text2(s.full(a)+", "+a.Club), b.w(wordCategory), "")
	list := []fight{}
	for _, f := range s.fights {
		if f.deleted&Deleted == 0 && (f.blue == a.Index || f.white == a.Index) && s.onMat(f) {
			list = append(list, f)
		}
	}
	slices.SortStableFunc(list, func(a, b fight) int { return int(a.category - b.category) })
	for _, f := range list {
		if k := s.cat(f.category); k != nil {
			first := fmt.Sprintf("<td onclick=\"top.location.href='%s.html'\" style=\"cursor: pointer\">%s</td>", hexName(k.Name), text2(k.Name))
			b.match(first, k.Name, f)
		}
	}
	b.f("</table></td>")
	b.end(fmt.Sprintf("%d.html", a.Index))
}

func (s *site) categoryPage(k Category) {
	b := s.page("", true)
	b.menu()
	b.matchHead(text2(k.Name), "#", k.Name)
	for _, f := range s.fights {
		if f.event() == k.Index && f.deleted&Deleted == 0 && k.own(f) {
			number := strconv.Itoa(int(f.number))
			if f.sub() != 0 {
				number = fmt.Sprintf("%d/%d", f.sub(), f.number)
			}
			b.match("<td>"+number+"</td>", k.Name, f)
		}
	}
	b.f("</table></td>")
	b.end(fmt.Sprintf("%d.html", k.Index))
}

type counted struct {
	Group    string `json:"cat"`
	People   int32  `json:"competitors"`
	Matches  int32  `json:"matches"`
	Ippon    int32  `json:"ippons"`
	Wazaari  int32  `json:"wazaaris"`
	Shido    int32  `json:"shidowins"`
	Golden   int32  `json:"goldenscores"`
	Time     int32  `json:"time"` // the average
	yuko     int32
	allTimes int32
}

func (n *counted) match(f fight) {
	n.Matches++
	n.allTimes += f.seconds
	switch is := func(points int32) bool { return f.bluePoints == points || f.whitePoints == points }; {
	case is(10):
		n.Ippon++
	case is(7):
		n.Wazaari++
	case is(5):
		n.yuko++
	case is(3): // koka
	case f.blueScore&0xffff0 == f.whiteScore&0xffff0:
		n.Shido++
	}
	if f.legend&0x300 == 0x100 {
		n.Golden++
	}
}

func (n *counted) with(o counted) {
	n.People += o.People
	n.Matches += o.Matches
	n.Ippon += o.Ippon
	n.Wazaari += o.Wazaari
	n.Shido += o.Shido
	n.Golden += o.Golden
	n.yuko += o.yuko
	n.allTimes += o.allTimes
}

func (n *counted) average() int32 {
	if n.Matches == 0 {
		return 0
	}
	return n.allTimes / n.Matches
}

// count is done before anyone is hidden: there are no names in the statistics, and JudoShiai counts everyone in them too.
func (s *site) count() {
	groups, other := make([]counted, len(s.rules)), counted{}
	at := func(category string) *counted {
		if g := s.rules.group(category); g >= 0 {
			return &groups[g]
		}
		return &other
	}
	for _, f := range s.fights {
		if k := s.cat(f.category); k != nil && f.fought() && f.deleted&Deleted == 0 {
			at(k.Name).match(f)
		}
	}
	for _, a := range s.People {
		if here(a) {
			at(a.Category).People++
		}
	}
	total := counted{Group: "total"}
	for i := range groups {
		groups[i].Group, groups[i].Time = s.rules[i].name, groups[i].average()
		total.with(groups[i])
	}
	if other.Matches > 0 {
		total.with(other)
	}
	total.Time = total.average()
	s.groups, s.other, s.total = groups, other, total
}

func (s *site) statistics() {
	groups, other, total := s.groups, s.other, s.total
	clock := func(t int32) string { return fmt.Sprintf("%d:%02d", t/60, t%60) }
	b := s.page("", true)
	b.menu()
	b.f("<td valign=\"top\"><table class=\"statistics\">\n<tr><td class=\"stat2\" colspan=\"%d\"><h2>%s</h2></td></tr>\r\n", len(groups)+3, b.w(wordStatistics))
	b.f("<tr><th class=\"stat1\">%s:<th>%s", b.w(wordCategory), b.w(wordTotal))
	if other.Matches > 0 {
		b.f("<th>%s", b.w(wordOther))
	}
	for _, g := range groups {
		if g.Matches > 0 {
			b.f("<th>%s", text2(g.Group))
		}
	}
	row := func(name string, value func(counted) string, others string) {
		b.f("\n<tr><td class=\"stat1\">%s:<td>%s", name, value(total))
		if other.Matches > 0 {
			b.f("<td>%s", others)
		}
		for _, g := range groups {
			if g.Matches > 0 {
				b.f("<td>%s", value(g))
			}
		}
	}
	for _, r := range []struct {
		name string
		of   func(counted) int32
	}{
		{b.w(wordCompetitors), func(n counted) int32 { return n.People }}, {b.w(wordMatches), func(n counted) int32 { return n.Matches }},
		{"Ippon", func(n counted) int32 { return n.Ippon }}, {"Waza-ari", func(n counted) int32 { return n.Wazaari }}, {"Yuko", func(n counted) int32 { return n.yuko }},
		{"Shido", func(n counted) int32 { return n.Shido }}, {"Golden score", func(n counted) int32 { return n.Golden }},
	} {
		if s.given && r.name == "Golden score" { // CompDesk does not know which they were
			continue
		}
		value := func(n counted) string { return strconv.Itoa(int(r.of(n))) }
		row(r.name, value, value(other))
	}
	t := other.allTimes // as in JudoShiai all of the time, not the average
	row(b.w(wordTime), func(n counted) string { return clock(n.average()) }, fmt.Sprintf("%d:%02d:%02d", t/3600, t/60%60, t%60))
	b.f("</table></td>\n")
	b.end("statistics.html")
	s.json("statistics.json", append(groups, total))
}

func (s *site) matches() {
	type match struct {
		Category int32 `json:"category"`
		Number   int32 `json:"number"`
		Blue     int32 `json:"comp1"`
		White    int32 `json:"comp2"`
		Score1   int32 `json:"score1"`
		Score2   int32 `json:"score2"`
		Points1  int32 `json:"points1"`
		Points2  int32 `json:"points2"`
		Time     int32 `json:"time"`
		Flags    int32 `json:"flags"`
		Date     int32 `json:"date"`
		Legend   int32 `json:"legend"`
	}
	all := []match{}
	for _, f := range s.fights {
		m := match{f.category, f.number, f.blue, f.white, f.blueScore, f.whiteScore, f.bluePoints, f.whitePoints, f.seconds, f.deleted, f.date, f.legend}
		if s.hidden[f.blue] {
			m.Blue = 0
		}
		if s.hidden[f.white] {
			m.White = 0
		}
		all = append(all, m)
	}
	s.json("matches.json", all)
}

/* while it goes on */

func (s *site) waitOf(who int32) waiting {
	if w, ok := s.wait[who]; ok {
		return w
	}
	return waiting{0, -1, 0} // deviation D-74: also for who has no more matches, where JudoShiai has 0 sometimes
}

// statusBits is how far a category has come, as in JudoShiai: drawn 1, begun 2, not finished 4, printed 8, has real matches 16,
// has a system 32.
func statusBits(k Category, is status, all, done int, printed bool) (bits int32) {
	for bit, on := range map[int32]bool{1: is.exists, 2: done > 0, 4: is.exists && done < all && !(k.System == systemBestOf3 && !is.left), 8: printed, 16: is.real, 32: k.System != 0} {
		if on {
			bits |= bit
		}
	}
	return bits
}

func (s *site) categories(is map[int32]status, prints map[int32]bool) {
	type part struct {
		Mat  int32 `json:"tatami"`
		All  int   `json:"matches"`
		Done int   `json:"matched"`
	}
	type category struct {
		Index  int32  `json:"ix"`
		Name   string `json:"category"`
		Mat    int32  `json:"tatami"`
		Group  int32  `json:"group"`
		Status int32  `json:"match_status"`
		Flags  int32  `json:"flags"`
		Time   int32  `json:"mtime"`
		Many   int    `json:"mul"`
		Parts  []part `json:"matches"`
	}
	all := []category{}
	queue := slices.DeleteFunc(slices.Clone(s.Categories), func(k Category) bool { return !isCategory(k.Name) })
	slices.SortStableFunc(queue, func(a, b Category) int {
		return cmp.Or(int(a.Mat-b.Mat), int(a.Group-b.Group), int(a.Index-b.Index))
	})
	for _, k := range queue {
		parts, n, done := make([]part, s.mats+1), 0, 0
		for i := range parts {
			parts[i].Mat = int32(i) //nolint:gosec // a mat
		}
		for _, f := range s.fights {
			if f.category != k.Index || f.deleted&Deleted != 0 || f.blue == bye || f.white == bye || int(f.mat) >= len(parts) {
				continue
			}
			parts[f.mat].All++
			n++
			if f.blue >= realPerson && f.white >= realPerson && (f.fought() || s.out(f.blue) || s.out(f.white)) {
				parts[f.mat].Done++
				done++
			}
		}
		c := category{k.Index, k.Name, k.Mat, k.Group, statusBits(k, is[k.Index], n, done, prints[k.Index]), k.Deleted, 0, max(1, len(s.classes(k.Name))),
			slices.DeleteFunc(parts, func(p part) bool { return p.All == 0 })}
		if k.Deleted&TeamEvent == 0 {
			c.Many = 1
		}
		if g := s.rules.group(k.Name); g >= 0 {
			c.Time = s.rules[g].times.match
		}
		all = append(all, c)
		if s.has.coach {
			var b strings.Builder
			for _, v := range []int32{k.Index, k.Mat, k.Group, k.System, k.Count, k.Table, k.Wanted, c.Status, int32(n), int32(done)} { //nolint:gosec // few
				fmt.Fprintln(&b, v)
			}
			s.add("c-"+hexName(k.Name)+".txt", []byte(b.String()))
		}
	}
	s.json("categories.json", map[string]any{"categories": all})
}

const emptyMatch = "<table class=\"nmcell\">\n<tr><td class=\"white\">&nbsp;</td><td class=\"white\">&nbsp;</td></tr>\n<tr><td class=\"white\">&nbsp;</td><td class=\"white\">&nbsp;</td></tr>\n" +
	"<tr><td class=\"white\">&nbsp;</td><td class=\"white\">&nbsp;</td></tr>\n<tr><td class=\"white\">&nbsp;</td><td class=\"white\">&nbsp;</td></tr>\n</table>\n"

// upNext is a match to come, or nil when there is none that may be seen.
func (s *site) upNext(mat int32, i int) (*next, *Category) {
	if list := s.order[mat]; i < len(list) {
		if k := s.cat(list[i].category); k != nil {
			return &list[i], k
		}
	}
	return nil, nil
}

func (s *site) nextMatches() {
	rows := &page{s: s}
	rows.f("<td><table class=\"nextm\" id=\"nmtbl\"><tr>")
	for mat := range s.mats {
		rows.f("<th align=\"center\">Tatami %s</th>", s.as.mat(mat+1))
	}
	rows.f("</tr>")
	if !s.given {
		rows.f("<tr>\r\n")
	}
	lastOn := func(mat int32) (string, *Person) {
		w, ok := s.won[mat]
		if k := s.cat(w.category); ok && k != nil {
			return k.Name, s.athlete(w.who)
		}
		return "", nil
	}
	if !s.given { // who won last is not known at CompDesk
		for mat := int32(1); mat <= s.mats; mat++ {
			rows.f("<td style=\"width:calc(100%%/%d); background-color:yellow;\"><table class=\"nmcell\" id=\"yellowcell\">\n<tr><td>%s</b></td><td>&nbsp;</td></tr>\n", s.mats, rows.w(wordLast))
			if category, a := lastOn(mat); a != nil {
				rows.f("<tr><td><b>%s</b></td><td>%s</td></tr>\n<tr><td>&nbsp;</b></td><td><b>%s</b></td></tr>\n<tr><td>&nbsp;</b></td><td>%s</td></tr>\n</table>\n", text2(category), text2(a.First), text2(a.Last), text2(s.as.club(a, inLists)))
			} else {
				rows.f("%s</table>\n", strings.Repeat("<tr><td>&nbsp;</b></td><td>&nbsp;</td></tr>\n", 3))
			}
			rows.f("</td>")
		}
		rows.f("</tr>\r\n")
	}
	for i := range nextShown {
		rows.f("<tr>")
		for mat := int32(1); mat <= s.mats; mat++ {
			rows.f("<td style=\"width:calc(100%%/%d);\">", s.mats)
			if n, k := s.upNext(mat, i); n == nil {
				rows.f("%s", emptyMatch)
			} else {
				rows.f("<table class=\"nmcell\">\n<tr><td class=\"white\"><b>%s #%d</b></td><td class=\"white\">&nbsp;</td></tr>\n", text2(k.Name), n.number)
				one, two := s.athlete(n.blue), s.athlete(n.white)
				for _, of := range []func(*Person) string{func(a *Person) string { return a.First }, func(a *Person) string { return a.Last }, func(a *Person) string { return s.as.club(a, inLists) }} {
					show := func(a *Person) string {
						if a == nil {
							return "&nbsp;"
						}
						return text2(of(a))
					}
					rows.f("<tr><td class=\"white\">%s</td><td class=\"blue\">%s</td></tr>\n", show(one), show(two))
				}
				rows.f("</table>")
			}
			rows.f("</td>")
		}
		rows.f("</tr>")
	}
	rows.f("%s", "</table></td>\n<script type='text/javascript'>\nwindow.onload = function(){ var tbl=document.getElementById('nmtbl'), biggestRow=0, rowHeight=0, row=0;"+
		"for (row=0; row < tbl.rows.length; row++) {rowHeight=parseInt(tbl.rows[row].offsetHeight);if (rowHeight > biggestRow) {biggestRow=rowHeight;}}"+
		"for (row=1; row < tbl.rows.length; row++) {tbl.rows[row].style.height=biggestRow + 'px';}}\n</script>\n")
	for _, menu := range []bool{true, false} {
		b := s.page("<meta http-equiv=\"refresh\" content=\"30\"/>\r\n", menu)
		name := "nextm.html"
		if menu {
			name = "nextmatches.html"
			b.menu()
		} else {
			b.f("<td></td>\r\n")
		}
		b.Write(rows.Bytes())
		b.end(name)
	}

	type match struct {
		Number   int     `json:"num"`
		Category string  `json:"cat"`
		First1   string  `json:"first1"`
		Last1    string  `json:"last1"`
		Club1    string  `json:"club1"`
		First2   *string `json:"first2,omitempty"`
		Last2    *string `json:"last2,omitempty"`
		Club2    *string `json:"club2,omitempty"`
	}
	type onMat struct {
		Mat     int32   `json:"tatami"`
		Matches []match `json:"matches"`
	}
	all := []onMat{}
	for mat := int32(1); mat <= s.mats; mat++ {
		category, a := lastOn(mat)
		if a == nil {
			a = &Person{}
		}
		m := onMat{mat, []match{{Category: category, First1: a.First, Last1: a.Last, Club1: s.as.club(a, inLists)}}}
		for i := range nextShown {
			if n, k := s.upNext(mat, i); n != nil {
				one, two := s.athlete(n.blue), s.athlete(n.white)
				if one == nil {
					one = &Person{}
				}
				if two == nil {
					two = &Person{}
				}
				other := s.as.club(two, inLists)
				m.Matches = append(m.Matches, match{i + 1, k.Name, one.First, one.Last, s.as.club(one, inLists), &two.First, &two.Last, &other})
			}
		}
		all = append(all, m)
	}
	s.json("nextmatches.json", all)
}

// coaches are the files that the page for the coaches reads.
func (s *site) coaches() {
	ids, where, places := bytes.Repeat([]byte("\t\t"+strings.Repeat(" ", 32)+"\n"), coachRows), strings.Builder{}, bytes.Repeat([]byte{' '}, coachRows)
	drawn := func(who int32) {
		if who >= 0 && who < coachRows && !s.hidden[who] {
			places[who] |= 16
		}
	}
	for _, f := range s.fights {
		if f.deleted&Deleted == 0 {
			drawn(f.blue)
			drawn(f.white)
		}
	}
	place := maps.Clone(s.place)
	for _, k := range s.shown { // everybody in a finished pool, also who is not in the results for want of a win
		if k.ours() && k.pools() == 1 {
			for _, o := range s.printer.book.order(k) {
				place[o.Who] = o.Place
			}
		}
	}
	line := func(s string) string { return strings.NewReplacer("\n", " ", "\r", " ", "\t", " ").Replace(s) }
	for _, a := range s.listed {
		if a.Index >= coachRows {
			continue
		}
		if id, coach := line(a.ID), line(a.CoachID); len(id)+len(coach) <= 32 {
			copy(ids[int(a.Index)*35:], id+"\t"+coach+"\t"+strings.Repeat(".", 32-len(id)-len(coach)))
		}
		if n := place[a.Index]; n > 0 && n < 16 {
			places[a.Index] = ' ' + 16 + byte(n)
		}
		belt := "?"
		if a.Belt >= 0 && int(a.Belt) < len(s.belts) {
			belt = s.belts[a.Belt]
		}
		b := strings.Builder{}
		for i, v := range []any{line(a.Last), line(a.First), a.BirthYear, belt, line(a.Club), line(a.RegCategory), a.Weight, line(a.Category), a.Deleted,
			line(a.Country), line(a.ID), a.Seeding, a.ClubSeeding, line(a.Comment), line(a.CoachID)} {
			if i > 0 {
				b.WriteByte('\n')
			}
			fmt.Fprint(&b, v)
		}
		s.add(fmt.Sprintf("c-%d.txt", a.Index), []byte(b.String()))
	}
	for i := range int32(coachRows) {
		w := waiting{}
		if _, ok := s.wait[i]; ok {
			w = s.waitOf(i)
		}
		fmt.Fprintf(&where, "%s\t%d\n", s.as.mat(w.mat), w.wait)
	}
	s.add("c-ids.txt", ids)
	s.add("c-matches.txt", []byte(where.String()))
	s.add("c-winners.txt", places)
}

func (s *site) wordFile() {
	var b strings.Builder
	for _, v := range []struct {
		name string
		word int
	}{{"not_drawn", wordNotDrawn}, {"finished", wordFinished}, {"match_ongoing", wordOngoing}, {"started", wordStarted}, {"drawing_ready", wordDrawn}, {"coach", wordCoach},
		{"firstname", wordName}, {"lastname", wordSurname}, {"weight", wordWeight}, {"category", wordCategory}, {"status", wordStatus}, {"place", wordPlace},
		{"display", wordDisplay}, {"match_after_1", wordAfter}, {"match_after_2", wordAfterMany}} {
		fmt.Fprintf(&b, "var txt_%s = %q;\n", v.name, s.w(v.word))
	}
	s.add("words.js", []byte(b.String()))
}
