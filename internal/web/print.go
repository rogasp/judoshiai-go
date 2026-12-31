// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"judoshiaigo/internal/paper"
	"judoshiaigo/internal/shiai"
)

var langName = regexp.MustCompile(`^[a-z]{2}(_[A-Z]{2})?$`)

// numbered reads "10001,10002".
func numbered(s string) (list []int32, err error) {
	for _, t := range strings.Split(s, ",") {
		if t == "" {
			continue
		}
		n, err := strconv.ParseInt(t, 10, 32)
		if err != nil {
			return nil, errors.New("not understood")
		}
		list = append(list, int32(n))
	}
	return list, nil
}

func look(q url.Values) shiai.Look {
	l := shiai.Look{Lang: "en", NoGrade: q.Get("grade") == "0"}
	if langName.MatchString(q.Get("lang")) {
		l.Lang = q.Get("lang")
	}
	return l
}

// saved is what a file is called when the browser keeps it.
func saved(w http.ResponseWriter, kind, name string) {
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
}

var notInName = regexp.MustCompile(`[^\pL\pN+_. -]`)

func fileName(name, otherwise string) string {
	if name = strings.Trim(notInName.ReplaceAllString(name, ""), ". "); name != "" {
		return name
	}
	return otherwise
}

// words gives JudoShiai's own texts in a language.
func words(lang string) func(string) string {
	var all []struct {
		Code  string
		Texts map[string]string
	}
	b, err := page.ReadFile("page/texts.json")
	if err == nil {
		err = json.Unmarshal(b, &all)
	}
	if err != nil {
		panic(err)
	}
	for _, l := range all {
		if l.Code == lang {
			return func(s string) string {
				if t := l.Texts[s]; t != "" {
					return t
				}
				return s
			}
		}
	}
	return func(s string) string { return s }
}

// print gives what goes on paper: a file, or a page that opens the browser's own window for printing (deviation D-68).
func (o Options) print(get func(string, http.HandlerFunc), set func(string, http.HandlerFunc), sheet []byte) {
	get("print", func(w http.ResponseWriter, r *http.Request) {
		c := o.Main.Contest()
		if c == nil {
			http.Error(w, errClosed.Error(), http.StatusNotFound)
			return
		}
		q := r.URL.Query()
		list, err := numbered(q.Get("list"))
		var pages []*paper.Page
		size := paper.A4
		if err == nil {
			switch kind := q.Get("kind"); kind {
			case shiai.Sheets, shiai.WeighInSheet, shiai.MedalSheet:
				pages, err = c.Print(kind, list, look(q))
			case "schedule":
				step, _ := strconv.Atoi(q.Get("step"))
				pages = []*paper.Page{c.Schedule(shiai.Plan{Start: q.Get("start"), Step: step, Compressed: q.Get("compressed") == "1", Portrait: q.Get("portrait") == "1"}, look(q))}
			case "cards":
				size = paper.AsDrawn
				pages, err = c.Cards(list, shiai.CardPlan{Size: q.Get("size"), OneByOne: q.Get("one") == "1", Landscape: q.Get("landscape") == "1"}, look(q))
			default:
				err = errors.New("not understood")
			}
		}
		if err != nil {
			http.Error(w, strings.TrimSuffix(strings.Replace(err.Error(), "|", ": ", 1), ": "), http.StatusUnprocessableEntity)
			return
		}
		name := fileName(q.Get("name"), "all")
		if q.Get("as") == "pdf" {
			var b bytes.Buffer
			if err := paper.PDF(&b, name, size, pages...); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			saved(w, "application/pdf", name+".pdf")
			_, _ = w.Write(b.Bytes())
			return
		}
		var b strings.Builder
		for _, p := range pages {
			turned, svg := "", p.SVG()
			switch {
			case p.Turn:
				turned = ` class="turned"`
			case size == paper.AsDrawn:
				turned = ` class="card"`
				svg = strings.Replace(svg, "<svg ", fmt.Sprintf(`<svg width="%.4gpt" height="%.4gpt" `, p.W, p.H), 1)
			}
			fmt.Fprintf(&b, "<div%s>%s</div>\n", turned, svg)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		before, after, _ := bytes.Cut(sheet, []byte("<!-- pages -->"))
		_, _ = w.Write(before)
		_, _ = w.Write([]byte(b.String()))
		_, _ = w.Write(after)
	})
	get("matches.csv", func(w http.ResponseWriter, r *http.Request) {
		c := o.Main.Contest()
		if c == nil {
			http.Error(w, errClosed.Error(), http.StatusNotFound)
			return
		}
		q := r.URL.Query()
		on := func(name string) bool { return q.Get(name) == "1" }
		saved(w, "text/csv; charset=utf-8", fileName(q.Get("name"), "matches")+".csv")
		_, _ = w.Write([]byte(c.MatchCSV(shiai.MatchFile{NotStarted: on("not"), Started: on("started"), Finished: on("finished"), Unmatched: on("unmatched"),
			Result: on("result"), Score: on("score"), Comment: on("comment")}, words(look(q).Lang))))
	})
	set("printed", contest(o, func(c *shiai.Contest, r struct{ List []int32 }) (any, error) {
		c.Printed(r.List)
		return nil, nil
	}))
}
