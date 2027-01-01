// SPDX-License-Identifier: GPL-3.0-or-later

// Package web gives the screens their page and carries what happens between them and the stations.
package web

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"judoshiaigo/internal/info"
	"judoshiaigo/internal/judogi"
	"judoshiaigo/internal/online"
	"judoshiaigo/internal/paper"
	"judoshiaigo/internal/results"
	"judoshiaigo/internal/several"
	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/timer"
	"judoshiaigo/internal/weigh"
)

//go:embed page
var page embed.FS

const heartbeat = 5 * time.Second

// Options for the page.
type Options struct {
	Host    *weigh.Host
	Board   *info.Board
	Timer   *timer.Host
	Judogi  *judogi.Host
	Main    *shiai.Host
	Results *results.Keeper // the web pages with the results, nil without them
	Online  *online.Keeper  // nil: not in the trial
	Several *several.Keeper // other main programs in the same competition, nil: not in the trial
	Version string
	Demo    bool
	// Names the page may be opened under, besides localhost and plain addresses.
	Names []string
}

var stationName = regexp.MustCompile(`^[A-Za-z0-9-]{16,64}$`)
var nodeName = regexp.MustCompile(`^[A-Za-z0-9.-]{1,253}$`)

// Handler is the whole page.
func Handler(o Options) http.Handler {
	files, err := fs.Sub(page, "page")
	if err != nil {
		panic(err)
	}
	m := http.NewServeMux()
	m.Handle("GET /", http.FileServerFS(files))
	for path, name := range map[string]string{"/{$}": "index.html", "/weight": "weight.html", "/info": "info.html", "/judogi": "judogi.html", "/timer": "timer.html", "/main": "main.html", "/sheet": "sheet.html"} {
		if o.Main == nil && (path == "/main" || path == "/sheet") {
			continue
		}
		p := pageFile(files, name)
		if o.Main == nil {
			p = mainLink.ReplaceAll(p, nil)
		}
		m.HandleFunc("GET "+path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(p)
		})
	}
	// Letters as wide as those on the sheets, for a phone that has none.
	for name, b := range map[string][]byte{"plain": paper.Plain, "bold": paper.Bold} {
		m.HandleFunc("GET /letters/"+name+".ttf", func(w http.ResponseWriter, _ *http.Request) {
			h := w.Header()
			h.Set("Cache-Control", "private, max-age=86400")
			h.Set("Content-Type", "font/ttf")
			h.Set("Content-Encoding", "gzip")
			_, _ = w.Write(b)
		})
	}
	m.HandleFunc("GET /flag/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, max-age=86400")
		http.ServeFileFS(w, r, files, r.URL.Path[1:])
	})
	m.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		s, err := o.station(r.URL.Query().Get("station"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		o.seen(r, s.Sender(), 0)
		changed, stop := s.Watch()
		defer stop()
		stream(w, r, changed, func() any { return s.View() })
	})
	o.board(m)
	o.timer(m)
	o.judogi(m)
	o.main(m, files)
	m.HandleFunc("GET /settings", o.settings)
	m.HandleFunc("POST /enter", post(func(r struct{ Station, ID string }) (any, error) {
		s, err := o.station(r.Station)
		if err == nil {
			s.Enter(r.ID)
		}
		return nil, err
	}))
	m.HandleFunc("POST /ok", post(func(r struct {
		Station, Weight string
		Control         int
	}) (any, error) {
		s, err := o.station(r.Station)
		if err != nil {
			return nil, err
		}
		return map[string]bool{"sent": s.OK(r.Weight, r.Control)}, nil
	}))
	m.HandleFunc("POST /decide", post(func(r struct{ Station, To string }) (any, error) { // deviation D-09
		s, err := o.station(r.Station)
		if err != nil {
			return nil, err
		}
		return nil, s.Decide(r.To)
	}))
	m.HandleFunc("POST /search", post(func(r struct{ Station, Name string }) (any, error) {
		s, err := o.station(r.Station)
		if err != nil {
			return nil, err
		}
		return map[string]bool{"sent": s.Search(r.Name)}, nil
	}))
	m.HandleFunc("POST /pick", post(func(r struct {
		Station string
		Index   int32
	}) (any, error) {
		s, err := o.station(r.Station)
		if err != nil {
			return nil, err
		}
		return map[string]bool{"sent": s.Pick(r.Index)}, nil
	}))
	o.scale(m)
	m.HandleFunc("POST /extras", post(func(r struct {
		Search, Edit, Empty *bool
		Password            string
	}) (any, error) {
		return nil, o.Host.Change(func(s *weigh.Settings) error {
			if !o.Host.Word(r.Password, s.Password) {
				return errors.New("password")
			}
			if r.Search != nil {
				s.Search = *r.Search
			}
			if r.Edit != nil {
				s.Edit = *r.Edit
			}
			if r.Empty != nil {
				s.Empty = *r.Empty
			}
			return nil
		})
	}))
	m.HandleFunc("POST /real", post(func(r struct{ Weight string }) (any, error) {
		return map[string]string{"real": weigh.Text(o.Host.Correct(weigh.Grams(r.Weight)))}, nil
	}))
	m.HandleFunc("POST /node", post(func(r struct{ Node string }) (any, error) {
		node := strings.TrimSpace(r.Node)
		if node != "" && !nodeName.MatchString(node) || o.Demo {
			return nil, errors.New("address")
		}
		return nil, o.Host.Change(func(s *weigh.Settings) error { s.Node = node; return nil })
	}))
	m.HandleFunc("POST /correction", post(func(r struct {
		Used bool
		Rows [weigh.Points]struct{ Real, Display string }
	}) (any, error) {
		return nil, o.Host.Change(func(s *weigh.Settings) error {
			c := weigh.Correction{Used: r.Used}
			for i, row := range r.Rows {
				c.Rows[i] = weigh.Point{Real: weigh.Grams(row.Real), Display: weigh.Grams(row.Display)}
			}
			if !c.Sort() {
				return errors.New("table")
			}
			s.Correction = c
			return nil
		})
	}))
	m.HandleFunc("POST /manual", post(func(r struct {
		Off      bool
		Password string
	}) (any, error) {
		return nil, o.Host.Change(func(s *weigh.Settings) error {
			if !o.Host.Word(r.Password, s.Password) {
				return errors.New("password")
			}
			s.NoManual = r.Off
			return nil
		})
	}))
	m.HandleFunc("POST /password", post(func(r struct{ Old, New string }) (any, error) {
		return nil, o.Host.Change(func(s *weigh.Settings) error {
			if s.Password == 0 && r.Old != "" || !o.Host.Word(r.Old, s.Password) {
				return errors.New("password")
			}
			s.Password = weigh.PasswordSum(r.New)
			return nil
		})
	}))
	return o.guard(m)
}

// pageFile is a page with the files' own fingerprint in their addresses. Something between us and
// the browser may keep a file for hours whatever we say; a new version must never meet an old file.
func pageFile(files fs.FS, name string) []byte {
	b, err := fs.ReadFile(files, name)
	if err != nil {
		panic(err)
	}
	return ownFile.ReplaceAll(b, fmt.Appendf(nil, `"$1?v=%s"`, fingerprint(files)))
}

func fingerprint(files fs.FS) string {
	sum := sha256.New()
	own, err := fs.Glob(files, "*.*")
	if err != nil {
		panic(err)
	}
	for _, f := range own {
		b, err := fs.ReadFile(files, f)
		if err != nil {
			panic(err)
		}
		sum.Write(b)
	}
	return fmt.Sprintf("%x", sum.Sum(nil)[:6])
}

var mainLink = regexp.MustCompile(`<a href="main">.*</a>\n`)

var ownFile = regexp.MustCompile(`"((?:\.\./)?[a-z]+\.(?:js|css))"`)

// guard keeps other web sites from using the page through someone's browser.
func (o Options) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' blob:; connect-src 'self'; font-src 'self'; manifest-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "private, no-cache")
		if !o.known(r.Host) {
			http.Error(w, "This address is not known. Start with --name to allow it.", http.StatusForbidden)
			return
		}
		if from := r.Header.Get("Origin"); r.Method != http.MethodGet && from != "" {
			if u, err := url.Parse(from); err != nil || u.Host != r.Host {
				http.Error(w, "from another page", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (o Options) known(host string) bool {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	if host == "localhost" || net.ParseIP(strings.Trim(host, "[]")) != nil {
		return true
	}
	for _, n := range o.Names {
		if strings.EqualFold(n, host) {
			return true
		}
	}
	return false
}

func (o Options) station(name string) (*weigh.Station, error) {
	if !stationName.MatchString(name) {
		return nil, errors.New("station")
	}
	if s := o.Host.Station(name); s != nil {
		return s, nil
	}
	return nil, errors.New("full")
}

func post[T any](do func(T) (any, error)) http.HandlerFunc { return postUpTo(8192, do) }

func postUpTo[T any](limit int64, do func(T) (any, error)) http.HandlerFunc {
	return postFrom(limit, func(_ *http.Request, in T) (any, error) { return do(in) })
}

func postFrom[T any](limit int64, do func(*http.Request, T) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(w, "json only", http.StatusUnsupportedMediaType)
			return
		}
		var in T
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(&in); err != nil {
			http.Error(w, "not understood", http.StatusBadRequest)
			return
		}
		out, err := do(r, in)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(http.StatusUnprocessableEntity)
			out = map[string]string{"error": err.Error()}
		} else if out == nil {
			out = map[string]bool{"ok": true}
		}
		_ = json.NewEncoder(w).Encode(out)
	}
}

func (o Options) settings(w http.ResponseWriter, _ *http.Request) {
	s := o.Host.Settings()
	if o.Several != nil {
		if theirs, ok := o.Several.Theirs(); ok { // what is turned on goes with the competition
			s.Main.Extra, s.Main.Still, s.Main.Format = theirs.Extra, theirs.Still, theirs.Format
		}
	}
	type row struct {
		Real    string `json:"real"`
		Display string `json:"display"`
		Error   string `json:"error"`
	}
	rows := []row{}
	for _, p := range s.Correction.Rows {
		rows = append(rows, row{weigh.Text(p.Real), weigh.Text(p.Display), weigh.Text(p.Display - p.Real)})
	}
	own := []string{}
	if all, err := net.InterfaceAddrs(); err == nil {
		for _, a := range all {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
				own = append(own, n.IP.String())
			}
		}
	}
	if o.Demo { // a trial can be open to others: say nothing about the computer
		own = nil
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"node": s.Node, "address": o.Host.Address(), "own": own, "version": o.Version,
		"demo": o.Demo, "used": s.Correction.Used, "rows": rows, "noManual": s.NoManual, "password": s.Password != 0,
		"search": s.Search, "edit": s.Edit, "empty": s.Empty, "serial": s.Serial, "mainSerial": s.MainSerial, "mainScale": o.Host.Desk.Used(), "info": s.Info, "timer": s.Timer, "judogi": s.Judogi, "main": s.Main.Extra, "still": s.Main.Still, "format": s.Main.Format})
}

// stream tells a page what there is to show, at every change and every five seconds.
func stream(w http.ResponseWriter, r *http.Request, changed <-chan struct{}, view func() any) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	out := http.NewResponseController(w)
	beat := time.NewTicker(heartbeat)
	defer beat.Stop()
	for {
		b, err := json.Marshal(view())
		if err != nil {
			return
		}
		_ = out.SetWriteDeadline(time.Now().Add(2 * heartbeat))
		if _, err := fmt.Fprintf(w, "data: %s\n\n", b); err != nil || out.Flush() != nil {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-changed:
		case <-beat.C:
		}
	}
}
