// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/weigh"
)

// importing is reading athletes from other files, and writing them to one. A file is one on this computer, or the body of the
// request: then it is sent each time something is asked about it, and never kept. (deviation D-166)
func (o Options) importing(get, set func(string, http.HandlerFunc)) {
	get("import/files", func(w http.ResponseWriter, r *http.Request) {
		all, err := o.Main.ImportFiles(r.URL.Query().Get("kind"))
		if err != nil {
			refuse(w, http.StatusUnprocessableEntity, err)
			return
		}
		reply(w, map[string]any{"files": all})
	})
	get("import/json", func(w http.ResponseWriter, r *http.Request) {
		c := o.Main.Contest()
		if c == nil {
			http.Error(w, errClosed.Error(), http.StatusNotFound)
			return
		}
		b, err := c.By(source(r)).JSON()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		saved(w, "application/json", fileName(r.URL.Query().Get("name"), "competitors")+".json")
		_, _ = w.Write(b)
	})

	set("import/all", fromShiai(o, func(c *shiai.Contest, name string, d *shiai.Data, how shiai.AddAll) (any, error) {
		if !how.Look {
			if err := o.Main.BeforeImport(); err != nil {
				return nil, err
			}
		}
		return c.AddAll(name, d, how)
	}))
	set("import/weights", fromShiai(o, func(c *shiai.Contest, name string, d *shiai.Data, _ struct{}) (any, error) {
		if err := o.Main.BeforeImport(); err != nil {
			return nil, err
		}
		return c.UpdateWeights(name, d)
	}))
	set("import/inside", fromShiai(o, func(c *shiai.Contest, _ string, d *shiai.Data, _ struct{}) (any, error) { return c.Inside(d), nil }))
	set("import/person", fromShiai(o, func(c *shiai.Contest, name string, d *shiai.Data, r struct{ Index int32 }) (any, error) {
		i, err := c.CopyPerson(name, d, r.Index)
		return map[string]int32{"i": i}, err
	}))
	set("import/category", fromShiai(o, func(c *shiai.Contest, name string, d *shiai.Data, r struct{ Name string }) (any, error) {
		if !c.Has(r.Name) { // or else nothing will be changed
			if err := o.Main.BeforeImport(); err != nil {
				return nil, err
			}
		}
		return c.CopyCategory(name, d, r.Name)
	}))
	set("import/text", fromFile(o, shiai.KindText, func(c *shiai.Contest, name string, b []byte, r struct {
		Do  string // start, look, who or add
		How shiai.TextFile
	}) (any, error) {
		if r.Do == "start" {
			r.How = shiai.StartText()
			if was := o.Host.Settings().Main.Text; was != nil {
				r.How = *was
			}
			r.How.UTF8 = shiai.IsUTF8(b)
		}
		if err := r.How.Check(); err != nil {
			return nil, err
		}
		switch r.Do {
		case "start", "look":
			return struct {
				shiai.TextLook
				How shiai.TextFile `json:"how"`
			}{r.How.Look(b), r.How}, nil
		case "who":
			return c.AddText(name, b, r.How, true)
		case "add":
			if err := errors.Join(o.Host.Change(func(s *weigh.Settings) error { s.Main.Text = &r.How; return nil }), o.Main.BeforeImport()); err != nil {
				return nil, err
			}
			return c.AddText(name, b, r.How, false)
		}
		return nil, shiai.Problem{Text: "Not a value that can be used", About: r.Do}
	}))
	set("import/systems", postFrom(mostSystems, func(q *http.Request, r struct{ Files []shiai.SystemFile }) (any, error) {
		c := o.Main.Contest()
		if c == nil {
			return nil, errClosed
		}
		return c.By(source(q)).LoadSystems(r.Files, o.Main.BeforeImport)
	}))
	set("import/json", postFrom(mostJSON, func(q *http.Request, r struct {
		Files []shiai.JSONFile // that are sent in
		Names []string         // that are here
		Yes   []int            // who is added
		Look  bool
	}) (any, error) {
		c := o.Main.Contest()
		if c == nil {
			return nil, errClosed
		}
		for _, n := range r.Names {
			b, err := o.Main.ImportFile(shiai.KindJSON, n)
			if err != nil {
				return nil, err
			}
			r.Files = append(r.Files, shiai.JSONFile{Name: n, Text: string(b)})
		}
		if !r.Look {
			if err := o.Main.BeforeImport(); err != nil {
				return nil, err
			}
		}
		return c.By(source(q)).ReadJSON(r.Files, r.Yes, r.Look)
	}))
}

const (
	mostJSON    = 16 << 20
	mostSystems = shiai.Biggest
)

// fromFile gives do the file that the request is about, and what to do with it.
func fromFile[T any](o Options, kind string, do func(*shiai.Contest, string, []byte, T) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/octet-stream" { // no other web site can send this
			http.Error(w, "file only", http.StatusUnsupportedMediaType)
			return
		}
		q := r.URL.Query()
		var in T
		if s := q.Get("how"); s != "" && json.NewDecoder(strings.NewReader(s)).Decode(&in) != nil {
			http.Error(w, "not understood", http.StatusBadRequest)
			return
		}
		c := o.Main.Contest()
		if c == nil {
			refuse(w, http.StatusUnprocessableEntity, errClosed)
			return
		}
		name, b, err := q.Get("file"), []byte(nil), error(nil)
		if name != "" {
			b, err = o.Main.ImportFile(kind, name)
		} else {
			name = q.Get("name")
			b, err = io.ReadAll(http.MaxBytesReader(w, r.Body, shiai.Biggest))
		}
		var out any
		if err == nil {
			out, err = do(c.By(source(r)), name, b, in)
		}
		if err != nil {
			refuse(w, http.StatusUnprocessableEntity, err)
			return
		}
		reply(w, out)
	}
}

func fromShiai[T any](o Options, do func(*shiai.Contest, string, *shiai.Data, T) (any, error)) http.HandlerFunc {
	return fromFile(o, shiai.KindShiai, func(c *shiai.Contest, name string, b []byte, in T) (any, error) {
		d, err := o.Main.Other(name, b)
		if err != nil {
			return nil, err
		}
		return do(c, name, d, in)
	})
}
