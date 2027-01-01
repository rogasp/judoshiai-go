// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"net/http"
	"path/filepath"
	"strconv"

	"judoshiaigo/internal/shiai"
)

// safety adds the backups, the database check and the log of everything that is changed.
func (o Options) safety(get, set func(string, http.HandlerFunc)) {
	here := func(r *http.Request) bool { return local(r) && !o.Demo }
	get("backup", func(w http.ResponseWriter, r *http.Request) {
		s := o.Main.Copies()
		if s.Dir != "" && !here(r) { // where it is on the disk is for those at the computer itself
			s.Dir = filepath.Base(s.Dir)
		}
		reply(w, map[string]any{"state": s, "here": here(r), "trial": o.Demo})
	})
	// deviation D-148: the folders of this computer are for those who sit at it.
	get("folders", func(w http.ResponseWriter, r *http.Request) {
		if !here(r) {
			http.Error(w, "only on the computer itself", http.StatusForbidden)
			return
		}
		at := r.URL.Query().Get("at")
		if at == "" {
			reply(w, map[string]any{"at": "", "list": append([]shiai.Folder{}, shiai.Places()...)})
			return
		}
		up, list, err := shiai.Folders(at)
		if err != nil {
			reply(w, map[string]string{"error": err.Error()})
			return
		}
		reply(w, map[string]any{"at": at, "up": up, "list": append([]shiai.Folder{}, list...)})
	})
	set("backup", postFrom(8192, func(r *http.Request, in struct {
		Dir string
		On  bool
	}) (any, error) {
		if !here(r) {
			return nil, shiai.Problem{Text: "The folder can only be changed on the computer itself"}
		}
		return nil, o.Main.SetCopies(source(r), in.Dir, in.On)
	}))
	get("check", func(w http.ResponseWriter, _ *http.Request) {
		c := o.Main.Contest()
		if c == nil {
			reply(w, nil)
			return
		}
		found, err := c.Check()
		if err != nil {
			reply(w, map[string]string{"error": err.Error()})
			return
		}
		reply(w, found)
	})
	get("changes", func(w http.ResponseWriter, r *http.Request) {
		if !o.Host.Settings().Main.Extra.Log {
			reply(w, nil)
			return
		}
		gen, _ := strconv.ParseInt(r.URL.Query().Get("gen"), 10, 64)
		n, _ := strconv.Atoi(r.URL.Query().Get("n"))
		reply(w, o.Main.Changes(gen, n))
	})
}
