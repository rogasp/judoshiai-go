// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strconv"

	"judoshiaigo/internal/several"
	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/weigh"
)

var errClosed = errors.New("No competition is open")

// contest passes on to the competition that is open.
func contest[T any](o Options, do func(*shiai.Contest, T) (any, error)) http.HandlerFunc {
	return postFrom(8192, func(r *http.Request, in T) (any, error) {
		c := o.Main.Contest()
		if c == nil {
			return nil, errClosed
		}
		return do(c.By(source(r)), in)
	})
}

type many struct {
	N   int      `json:"n"`
	Not []string `json:"not"` // those that could not be changed
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// main adds what the main program needs.
func (o Options) main(m *http.ServeMux, files fs.FS) {
	if o.Main == nil {
		return
	}
	a := newAccess(o)
	m.HandleFunc("GET /main/state", func(w http.ResponseWriter, r *http.Request) {
		s := o.Host.Settings().Main
		reply(w, map[string]bool{"in": a.allowed(r), "local": local(r) && !o.Demo, "password": s.Password != ""})
	})
	m.HandleFunc("POST /main/login", a.login)
	m.HandleFunc("POST /main/password", a.change)

	get := func(path string, do http.HandlerFunc) {
		m.HandleFunc("GET /main/"+path, a.only(o.share("GET "+path, do)))
	}
	set := func(path string, do http.HandlerFunc) {
		m.HandleFunc("POST /main/"+path, a.only(o.share("POST "+path, do)))
	}
	o.several(m, a, get, set)
	o.importing(get, set)

	o.print(get, set, pageFile(files, "print.html"))
	o.site(get, set)
	o.online(get, set)
	o.safety(get, set)
	get("events", func(w http.ResponseWriter, r *http.Request) {
		changed, stop := o.Main.Watch()
		defer stop()
		type view struct {
			shiai.View
			Set     int64          `json:"set"` // the settings
			Several *several.State `json:"several,omitempty"`
		}
		stream(w, r, changed, func() any {
			v := view{View: o.Main.View(), Set: o.Host.Revision()}
			if o.Several != nil {
				s := o.Several.State()
				if v.Several = &s; s.Role == "" {
					v.Several = nil
				}
				if b, ok := o.Several.Beat(); ok {
					v.View, v.Set = shiai.View{Rev: b.Rev, File: b.File, Bad: b.Bad}, v.Set+b.Set
				}
			}
			return v
		})
	})
	// The physical scale at the main program. The page listens while the window of a competitor is open.
	get("scale", func(w http.ResponseWriter, r *http.Request) {
		changed, stop := o.Host.Desk.Watch()
		defer stop()
		stream(w, r, changed, func() any { return o.Host.Desk.View() })
	})
	set("serial", post(func(r serialForm) (any, error) {
		if o.Demo {
			return nil, errors.New("trial")
		}
		return nil, o.Host.UseMain(r.Used, r.Serial)
	}))
	get("list", func(w http.ResponseWriter, _ *http.Request) {
		if c := o.Main.Contest(); c != nil {
			reply(w, c.List())
			return
		}
		reply(w, nil)
	})
	get("properties", func(w http.ResponseWriter, _ *http.Request) {
		if c := o.Main.Contest(); c != nil {
			reply(w, c.Properties())
			return
		}
		reply(w, nil)
	})
	get("preset", func(w http.ResponseWriter, r *http.Request) {
		draw, err := strconv.Atoi(r.URL.Query().Get("system"))
		if c := o.Main.Contest(); c != nil && err == nil {
			if info, err := c.Preset(draw); err == nil {
				reply(w, info)
				return
			}
		}
		reply(w, nil)
	})
	get("general", func(w http.ResponseWriter, _ *http.Request) {
		if c := o.Main.Contest(); c != nil {
			reply(w, c.General())
			return
		}
		reply(w, nil)
	})
	get("log", func(w http.ResponseWriter, _ *http.Request) { reply(w, o.Main.Log()) })
	get("classes", func(w http.ResponseWriter, r *http.Request) {
		if c := o.Main.Contest(); c != nil {
			category, _ := strconv.ParseInt(r.URL.Query().Get("cat"), 10, 32)
			reply(w, c.Ages(int32(category)))
			return
		}
		reply(w, nil)
	})
	// The drawing system is a choice of this computer, the international one until it is made.
	system := func() int {
		if s := o.Host.Settings().Main.System; s != nil {
			return *s
		}
		return 0
	}
	get("files", func(w http.ResponseWriter, _ *http.Request) {
		files, err := o.Main.Files()
		if err != nil {
			http.Error(w, "files", http.StatusInternalServerError)
			return
		}
		reply(w, map[string]any{"files": files, "systems": shiai.Systems, "system": system()})
	})

	type file struct {
		Name   string
		Anyway bool // though another computer has a later one (deviation D-154)
	}
	set("new", postFrom(8192, func(q *http.Request, r file) (any, error) {
		err := o.Main.New(r.Name, system())
		if err == nil {
			o.Main.Note(source(q), shiai.Entry{Kind: "Tournament", What: "new", About: r.Name})
		}
		return nil, err
	}))
	set("open", postFrom(8192, func(q *http.Request, r file) (any, error) {
		if r.Anyway && o.Several != nil {
			o.Several.Anyway(r.Name)
		}
		err := o.Main.Open(r.Name, system())
		if err == nil {
			o.Main.Note(source(q), shiai.Entry{Kind: "Tournament", What: "opened", About: r.Name})
		}
		return nil, err
	}))
	set("close", postFrom(8192, func(q *http.Request, _ struct{}) (any, error) {
		o.Main.Note(source(q), shiai.Entry{Kind: "Tournament", What: "closed"})
		return nil, o.Main.Close()
	}))
	set("upload", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/octet-stream" { // no other web site can send this
			http.Error(w, "file only", http.StatusUnsupportedMediaType)
			return
		}
		name, err := o.Main.Upload(r.URL.Query().Get("name"), http.MaxBytesReader(w, r.Body, shiai.Biggest))
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		reply(w, map[string]string{"name": name})
	})
	set("extras", postFrom(8192, func(q *http.Request, r shiai.Extras) (any, error) {
		was := o.Host.Settings().Main.Extra
		defer func() { // also when it is the log itself that is turned on or off
			if r.Log {
				o.Main.Again()
			}
			o.Main.Note(source(q), was.Differ(r)...)
			o.Main.Again()
		}()
		if err := o.Host.Change(func(s *weigh.Settings) error { s.Main.Extra = r; return nil }); err != nil {
			return nil, err
		}
		if o.Results != nil { // the new page with the results comes or goes
			_, err := o.Results.Again()
			return nil, err
		}
		return nil, nil
	}))

	type person struct {
		Index int32
		shiai.Edit
	}
	set("person", contest(o, func(c *shiai.Contest, r person) (any, error) {
		if r.Index != 0 {
			return map[string]int32{"index": r.Index}, c.Edit(r.Index, r.Edit)
		}
		i, err := c.Add(r.Edit)
		return map[string]int32{"index": i}, err
	}))
	type list struct {
		List []int32
		To   string
	}
	set("move", contest(o, func(c *shiai.Contest, r list) (any, error) {
		n, not, err := c.Move(r.List, r.To)
		return many{n, not}, err
	}))
	set("remove", contest(o, func(c *shiai.Contest, r list) (any, error) {
		n, not, err := c.Remove(r.List)
		return many{n, not}, err
	}))
	for path, do := range map[string]func(*shiai.Contest) (int, []string, error){
		"unweighted": (*shiai.Contest).RemoveUnweighted,
		"restore":    (*shiai.Contest).Restore,
		"create":     (*shiai.Contest).CreateCategories,
		"delete":     func(c *shiai.Contest) (int, []string, error) { n, err := c.DeleteRemoved(); return n, nil, err },
		"empty":      func(c *shiai.Contest) (int, []string, error) { n, err := c.RemoveEmpty(); return n, nil, err },
	} {
		set(path, contest(o, func(c *shiai.Contest, _ struct{}) (any, error) {
			n, not, err := do(c)
			return many{n, not}, err
		}))
	}
	type category struct {
		Index int32
		shiai.CategoryEdit
	}
	set("category", contest(o, func(c *shiai.Contest, r category) (any, error) {
		if r.Index != 0 {
			return nil, c.EditCategory(r.Index, r.CategoryEdit)
		}
		return nil, c.AddCategory(r.CategoryEdit)
	}))
	set("team", contest(o, func(c *shiai.Contest, r struct {
		Cat     int32
		Name    string
		Members []shiai.Member
		Default bool // make them for the teams without members instead
	}) (any, error) {
		if r.Default {
			n, err := c.AddMembers(r.Cat)
			return many{N: n}, err
		}
		return nil, c.AddTeam(r.Cat, r.Name, r.Members)
	}))
	get("day", func(w http.ResponseWriter, _ *http.Request) {
		if c := o.Main.Contest(); c != nil {
			reply(w, c.Day())
			return
		}
		reply(w, nil)
	})
	// A page of a sheet as a picture, the same as on paper. as is a format to try before it is chosen.
	get("sheet", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		category, _ := strconv.ParseInt(q.Get("cat"), 10, 32)
		page, _ := strconv.Atoi(q.Get("page"))
		var as *shiai.Format
		if s := q.Get("as"); s != "" {
			as = &shiai.Format{}
			if err := json.Unmarshal([]byte(s), as); err != nil || as.Check() != nil {
				refuse(w, http.StatusUnprocessableEntity, errors.New("not understood"))
				return
			}
		}
		if c := o.Main.Contest(); c != nil {
			if leaf, name, pages := c.Leaf(int32(category), page, look(q), as); leaf != nil {
				reply(w, map[string]any{"file": c.File, "name": name, "pages": pages, "svg": leaf.SVG()})
				return
			}
		}
		reply(w, nil)
	})
	set("place", contest(o, func(c *shiai.Contest, r struct{ Mats int32 }) (any, error) { return nil, c.PlaceOnMats(r.Mats) }))
	set("draw", contest(o, func(c *shiai.Contest, r list) (any, error) {
		n, not, err := c.DrawCategories(r.List)
		return many{n, not}, err
	}))
	set("undraw", contest(o, func(c *shiai.Contest, r struct{ Index int32 }) (any, error) { return nil, c.Undraw(r.Index) }))
	set("shift", contest(o, func(c *shiai.Contest, r struct{ Index, Mat, Group int32 }) (any, error) {
		return nil, c.Shift(r.Index, r.Mat, r.Group)
	}))
	type match struct{ Cat, N int32 }
	set("comment", contest(o, func(c *shiai.Contest, r struct {
		match
		Comment int32
		Whole   bool
	}) (any, error) {
		return nil, c.Comment(r.Cat, r.N, r.Comment, r.Whole)
	}))
	set("drop", contest(o, func(c *shiai.Contest, r struct {
		match
		Mat   int32
		Place int
		After bool
	}) (any, error) {
		return nil, c.Drop(r.Cat, r.N, r.Mat, r.Place, r.After)
	}))
	set("freeze", contest(o, func(c *shiai.Contest, r struct {
		match
		What string
		Mat  int32
	}) (any, error) {
		return nil, c.Freeze(r.What, r.Mat, r.Cat, r.N)
	}))
	set("rounds", contest(o, func(c *shiai.Contest, r struct {
		Index int32
		List  []shiai.RoundTo
	}) (any, error) {
		return nil, c.MoveRounds(r.Index, r.List)
	}))
	set("points", contest(o, func(c *shiai.Contest, r struct {
		match
		Blue   bool
		Points int32
	}) (any, error) {
		return nil, c.SetPoints(r.Cat, r.N, r.Blue, r.Points)
	}))
	set("again", contest(o, func(c *shiai.Contest, r struct {
		match
		Mat int32
	}) (any, error) {
		return nil, c.Again(r.Mat, r.Cat, r.N)
	}))
	set("score", contest(o, func(c *shiai.Contest, r struct {
		match
		Blue, Clear bool
		Score       shiai.Score
	}) (any, error) {
		if r.Clear {
			return nil, c.ClearScore(r.Cat, r.N)
		}
		return nil, c.SetScore(r.Cat, r.N, r.Blue, r.Score)
	}))
	set("instead", contest(o, func(c *shiai.Contest, r struct {
		match
		Blue bool
		Who  int32
	}) (any, error) {
		return nil, c.Instead(r.Cat, r.N, r.Blue, r.Who)
	}))
	set("time", contest(o, func(c *shiai.Contest, r struct {
		match
		Seconds int32
	}) (any, error) {
		return nil, c.SetTime(r.Cat, r.N, r.Seconds)
	}))
	set("hand", contest(o, func(c *shiai.Contest, r struct {
		Index int32
		Edit  bool
	}) (any, error) {
		return c.DrawByHand(r.Index, r.Edit)
	}))
	set("draft", contest(o, func(c *shiai.Contest, r struct {
		ID   int64
		What string
		At   int
	}) (any, error) {
		return c.DraftStep(r.ID, r.What, r.At)
	}))
	set("delay", postFrom(8192, func(q *http.Request, r struct{ On bool }) (any, error) {
		o.Main.Note(source(q), shiai.Entry{Kind: "Settings", What: "Automatic Match Delay", Now: map[bool]string{true: "on", false: "off"}[r.On]})
		if c := o.Main.Contest(); c != nil {
			c.Still(!r.On)
		}
		defer o.Main.Again()
		return nil, o.Host.Change(func(s *weigh.Settings) error { s.Main.Still = !r.On; return nil })
	}))
	// How names, clubs and mats are written. What was chosen for the medal matches stays.
	again := func() error { // what is out there follows at once
		if o.Results == nil {
			return nil
		}
		_, err := o.Results.Again()
		return err
	}
	set("format", postFrom(8192, func(q *http.Request, r shiai.Format) (any, error) {
		if err := r.Check(); err != nil {
			return nil, err
		}
		was := o.Host.Settings().Main.Format
		if err := o.Host.Change(func(s *weigh.Settings) error {
			r.Medals = s.Main.Format.Medals
			s.Main.Format = r
			return nil
		}); err != nil {
			return nil, err
		}
		o.Main.Note(source(q), was.Differ(r)...)
		o.Main.Rewrite()
		return nil, again()
	}))
	// Where the medal matches go. What was chosen is there the next time.
	set("medals", postFrom(1024, func(q *http.Request, r struct{ List [4]shiai.Medal }) (any, error) {
		c := o.Main.Contest()
		if c == nil {
			return nil, errClosed
		}
		if err := c.By(source(q)).MoveMedals(r.List); err != nil {
			return nil, err
		}
		return nil, o.Host.Change(func(s *weigh.Settings) error {
			s.Main.Format.Medals = r.List
			return nil
		})
	}))
	// The clubs to choose from while typing: those in clubs.txt and those of the competition.
	get("clubs", func(w http.ResponseWriter, _ *http.Request) { reply(w, map[string]any{"list": o.Main.Known()}) })
	set("clubs", postFrom(1<<16, func(q *http.Request, r struct{ List []shiai.Club }) (any, error) {
		was := map[string]shiai.Club{}
		for _, c := range o.Main.Clubs() {
			was[c.Name] = c
		}
		if err := o.Main.KeepClubs(r.List); err != nil {
			return nil, err
		}
		var said []shiai.Entry
		for _, c := range r.List {
			said = append(said, shiai.Entry{Kind: "Settings", About: c.Name, What: "Club list", Was: was[c.Name].Short + " > " + was[c.Name].Town, Now: c.Short + " > " + c.Town})
		}
		o.Main.Note(source(q), said...)
		return nil, again()
	}))
	set("merge", postFrom(1024, func(q *http.Request, r struct{ From, To string }) (any, error) {
		n, not, err := o.Main.MergeClubs(source(q), r.From, r.To)
		return many{n, not}, errors.Join(err, again())
	}))
	set("properties", contest(o, func(c *shiai.Contest, r struct {
		System *int
		Set    map[string]string
	}) (any, error) {
		said, err := c.SetProperties(r.System, r.Set)
		return map[string]string{"said": said}, errors.Join(err, remember(o, c.Draw()))
	}))
	// The ages and weights: all of them again, or only those that were changed.
	set("classes", contest(o, func(c *shiai.Contest, r struct {
		System  *int
		Rules   map[string]string
		Changes []shiai.AgeChange
		Options *string
		Alone   bool
	}) (any, error) {
		if r.System == nil {
			return nil, c.SetAges(r.Changes, r.Options, r.Alone)
		}
		return nil, errors.Join(c.ResetClasses(*r.System, r.Rules), remember(o, c.Draw()))
	}))
	set("paint", contest(o, func(c *shiai.Contest, r struct {
		List  []int32
		Color string
	}) (any, error) {
		return nil, c.Paint(r.List, r.Color)
	}))
}

// remember is for the next competition. JudoShiai has the drawing system in its preferences too.
func remember(o Options, system int) error {
	if s := o.Host.Settings().Main.System; s != nil && *s == system {
		return nil
	}
	return o.Host.Change(func(s *weigh.Settings) error { s.Main.System = &system; return nil })
}
