// SPDX-License-Identifier: GPL-3.0-or-later

package web

// deviation D-151, all of this file

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"runtime/debug"
	"strconv"
	"strings"

	"judoshiaigo/internal/several"
	"judoshiaigo/internal/shiai"
)

// What a screen asks for when this computer is connected to the main computer. Everything that is not here is answered by
// the main computer, so that there is one file and one set of rules.
var (
	// of this computer, also while it is connected
	ownBusiness = paths("GET events", "GET scale", "POST serial", "GET several", "POST several/connect", "POST several/disconnect", "POST several/take")
	// only for those at the main computer
	mainOnly = paths("GET files", "POST new", "POST open", "POST close", "POST upload", "POST extras", "POST delete", "POST backup", "GET folders",
		"GET online", "POST online", "POST online/agreement", "POST online/days")
)

func paths(all ...string) map[string]bool {
	m := map[string]bool{}
	for _, w := range all {
		m[w] = true
	}
	return m
}

type through struct{} // the key in a request's context for where it comes from, when another main program sent it

// share sends a request on to the main computer when we are connected to one.
func (o Options) share(path string, do http.HandlerFunc) http.HandlerFunc {
	if o.Several == nil || ownBusiness[path] {
		return do
	}
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case !o.Several.Connected():
			do(w, r)
		case mainOnly[path]:
			refuse(w, http.StatusForbidden, shiai.Problem{Text: "That is done on the main computer", About: o.Several.State().Other})
		default:
			o.Several.Forward(w, r, from(r))
		}
	}
}

func refuse(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// only lets those in who may use it.
func (a *access) only(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.demo || local(r) {
			next(w, r)
			return
		}
		s, ok := a.session(r)
		if !ok {
			http.Error(w, "password", http.StatusUnauthorized)
			return
		}
		if s.node != "" {
			path := r.Method + " " + strings.TrimPrefix(r.URL.Path, "/main/")
			if a.several == nil || a.several.Connected() || ownBusiness[path] || mainOnly[path] {
				refuse(w, http.StatusForbidden, shiai.Problem{Text: "That is done on the main computer"})
				return
			}
			at := a.several.Called(s.node)
			if screen, err := url.QueryUnescape(r.Header.Get(several.Screen)); err == nil && net.ParseIP(screen) != nil {
				at += ", " + screen
			}
			r = r.WithContext(context.WithValue(r.Context(), through{}, at))
		}
		next(w, r)
	}
}

// Build is the same for two programs that can work together.
func Build(version string) string {
	files, err := fs.Sub(page, "page")
	if err != nil {
		panic(err)
	}
	out := version + " " + fingerprint(files)
	if i, ok := debug.ReadBuildInfo(); ok {
		for _, s := range i.Settings {
			if s.Key == "vcs.revision" {
				out += " " + s.Value
			}
		}
	}
	return out
}

// several adds what the main programs say to each other, and what the pages need to connect them.
func (o Options) several(m *http.ServeMux, a *access, get, set func(string, http.HandlerFunc)) {
	k := o.Several
	if k == nil {
		return
	}
	a.several = k
	address := func(r *http.Request) string {
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		return ip
	}
	m.HandleFunc("POST /several/who", postFrom(8192, func(r *http.Request, q several.Question) (any, error) { return k.Who(address(r), q) }))
	m.HandleFunc("POST /several/join", postFrom(8192, func(r *http.Request, in several.Join) (any, error) {
		if err := k.Ready(in.Build); err != nil {
			return nil, err
		}
		if len(in.Node) < 20 {
			return nil, errors.New("not understood")
		}
		if o.Host.Settings().Main.Password == "" {
			return nil, shiai.Problem{Text: "Choose a password on the main computer first: Preferences, Password"}
		}
		key, err := a.enter(in.Password, in.Node)
		if err != nil {
			return nil, err
		}
		out, err := k.Welcome(address(r), in)
		if err != nil {
			a.leave(in.Node)
			return nil, err
		}
		out.Key = key
		o.Main.Note(source(r), shiai.Entry{Kind: "Tournament", What: "connected", About: k.Called(in.Node)})
		o.Main.Again()
		return out, nil
	}))
	// Only a main program that has joined.
	theirs := func(do func(w http.ResponseWriter, r *http.Request, node string)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			s, ok := a.session(r)
			if !ok || s.node == "" {
				http.Error(w, "password", http.StatusUnauthorized)
				return
			}
			do(w, r, s.node)
		}
	}
	m.HandleFunc("GET /several/next", theirs(func(w http.ResponseWriter, r *http.Request, node string) {
		rev, _ := strconv.ParseInt(r.URL.Query().Get("rev"), 10, 64)
		set, _ := strconv.ParseInt(r.URL.Query().Get("set"), 10, 64)
		b, err := k.Next(r.Context(), node, rev, set)
		if err != nil {
			refuse(w, http.StatusServiceUnavailable, err)
			return
		}
		reply(w, b)
	}))
	m.HandleFunc("GET /several/copy", theirs(func(w http.ResponseWriter, _ *http.Request, _ string) {
		about, b, err := k.Copy()
		if err != nil {
			refuse(w, http.StatusServiceUnavailable, err)
			return
		}
		j, err := json.Marshal(about)
		if err != nil {
			refuse(w, http.StatusInternalServerError, err)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", strconv.Itoa(len(b)))
		w.Header().Set(several.About, base64.StdEncoding.EncodeToString(j))
		_, _ = w.Write(b)
	}))
	// It is on the disk there, not only on its way.
	m.HandleFunc("POST /several/have", theirs(func(w http.ResponseWriter, r *http.Request, node string) {
		postFrom(8192, func(_ *http.Request, in struct{ Written int64 }) (any, error) {
			k.Got(node, in.Written)
			return nil, nil
		})(w, r)
	}))
	m.HandleFunc("POST /several/leave", theirs(func(w http.ResponseWriter, _ *http.Request, node string) {
		a.leave(node)
		k.Left(node)
		reply(w, map[string]bool{"ok": true})
	}))

	get("several", func(w http.ResponseWriter, r *http.Request) {
		at := "" // what was found on the network, to fill in
		if ip, _, err := net.SplitHostPort(o.Host.Address()); err == nil && ip != "" && !net.ParseIP(ip).IsLoopback() {
			at = ip
		}
		reply(w, map[string]any{"state": k.State(), "found": at, "here": local(r), "password": o.Host.Settings().Main.Password != ""})
	})
	// To connect, and above all to take over, is for the one at the computer.
	here := func(do func(r *http.Request, in struct{ Address, Password string }) error) http.HandlerFunc {
		return postFrom(8192, func(r *http.Request, in struct{ Address, Password string }) (any, error) {
			if !local(r) {
				return nil, shiai.Problem{Text: "This is done on the computer itself"}
			}
			return nil, do(r, in)
		})
	}
	set("several/connect", here(func(r *http.Request, in struct{ Address, Password string }) error {
		return k.Connect(r.Context(), in.Address, in.Password)
	}))
	set("several/disconnect", here(func(r *http.Request, _ struct{ Address, Password string }) error { return k.Disconnect(r.Context()) }))
	set("several/take", here(func(r *http.Request, _ struct{ Address, Password string }) error {
		return k.TakeOver(r.Context(), source(r))
	}))
}

// leave ends what another main program may do here.
func (a *access) leave(node string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for key, s := range a.sessions {
		if s.node == node {
			delete(a.sessions, key)
		}
	}
}
