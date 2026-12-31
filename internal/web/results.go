// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"cmp"
	"errors"
	"io/fs"
	"net/http"
	"path"
	"path/filepath"

	"judoshiaigo/internal/results"
	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/weigh"
)

const (
	mostLinks = 20
	mostAge   = 120
)

// The pages with the results have scripts of JudoShiai's in them, so they cannot have the strict rules of our own pages. Every
// name in them is escaped (deviation D-70).
const resultRules = "default-src 'none'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'; connect-src 'self'; " +
	"object-src http: https:; frame-src http: https:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

var kinds = map[string]string{".html": "text/html; charset=utf-8", ".json": "application/json", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8",
	".txt": "text/plain; charset=utf-8", ".map": "text/plain; charset=utf-8", ".png": "image/png", ".pdf": "application/pdf"}

// site adds the web pages with the results.
func (o Options) site(get, set func(string, http.HandlerFunc)) {
	if o.Results == nil {
		return
	}
	here := func(r *http.Request) bool { return local(r) && !o.Demo }
	// Where the files are on the disk is for those at the computer itself.
	shown := func(r *http.Request, s results.State) results.State {
		if !here(r) {
			for _, d := range []*string{&s.Dir, &s.Made} {
				if *d != "" {
					*d = "results/" + filepath.Base(*d)
				}
			}
		}
		return s
	}
	get("site", func(w http.ResponseWriter, r *http.Request) {
		s := o.Host.Settings().Main
		reply(w, map[string]any{"state": shown(r, o.Results.State()), "links": append([]shiai.ExtraLink{}, s.Links...), "limits": s.Limits, "here": here(r), "new": s.Extra.Site})
	})
	set("site", func(w http.ResponseWriter, r *http.Request) {
		post(func(in struct {
			Statistics, Auto bool
			Links            []shiai.ExtraLink
			Dir, Lang        string
			Grade            bool
		}) (any, error) {
			if in.Dir != "" && !here(r) {
				return nil, shiai.Problem{Text: "The folder can only be changed on the computer itself"}
			}
			if len(in.Links) > mostLinks {
				return nil, errors.New("too many links")
			}
			if err := shiai.CheckLinks(in.Links); err != nil {
				return nil, err
			}
			if !langName.MatchString(in.Lang) {
				in.Lang = "en"
			}
			if err := o.Host.Change(func(s *weigh.Settings) error { s.Main.Links = in.Links; return nil }); err != nil {
				return nil, err
			}
			s, err := o.Results.Make(shiai.Site{Statistics: in.Statistics, Auto: in.Auto, Links: in.Links}, shiai.Look{Lang: in.Lang, NoGrade: !in.Grade}, in.Dir)
			return shown(r, s), err
		})(w, r)
	})
	set("limits", func(w http.ResponseWriter, r *http.Request) {
		post(func(in shiai.AgeLimits) (any, error) {
			in.Category, in.Name = min(max(in.Category, 0), mostAge), min(max(in.Name, 0), mostAge)
			if err := o.Host.Change(func(s *weigh.Settings) error { s.Main.Limits = in; return nil }); err != nil {
				return nil, err
			}
			s, err := o.Results.Again() // what is there already has to follow
			if err != nil {
				return nil, err
			}
			categories, names := 0, 0
			if c := o.Main.Contest(); c != nil {
				categories, names = c.Hides(in)
			}
			return map[string]any{"categories": categories, "names": names, "state": shown(r, s)}, nil
		})(w, r)
	})
	get("results/{file}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("file")
		b, err := o.Results.File(name)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				http.Error(w, "No web pages have been written", http.StatusNotFound)
				return
			}
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Security-Policy", resultRules)
		w.Header().Set("Content-Type", cmp.Or(kinds[path.Ext(name)], "application/octet-stream"))
		_, _ = w.Write(b)
	})
}
