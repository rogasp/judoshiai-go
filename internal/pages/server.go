// SPDX-License-Identifier: GPL-3.0-or-later

package pages

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"

	"judoshiaigo/internal/results"
	"judoshiaigo/internal/shiai"
)

// Rules for the browser. The pages are JudoShiai's and have scripts in them, but none that makes a script of a text: eval is
// not allowed. They get nothing from anywhere else and cannot be shown inside another page.
const rules = "default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self'; connect-src 'self'; " +
	"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

const closed = `<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>JudoShiaiGO</title>
<style>body{font:18px/1.5 sans-serif;max-width:34em;margin:15vh auto;padding:0 1em}</style>
<p>%EN%</p><p lang="sv">%SV%</p><p lang="fi">%FI%</p></html>
`

var (
	notHere  = said("There is no such page, or the organiser has closed it.", "Sidan finns inte, eller så har arrangören stängt den.", "Sivua ei ole tai järjestäjä on sulkenut sen.")
	notNow   = said("The page cannot be shown right now. Try again in a while.", "Sidan kan inte visas just nu. Försök igen om en stund.", "Sivua ei voi näyttää juuri nyt. Yritä hetken kuluttua uudelleen.")
	slugs    = regexp.MustCompile(`^[a-z0-9-]{1,80}$`)
	keys     = regexp.MustCompile(`^[A-Za-z0-9_-]{20,64}$`)
	zipped   = regexp.MustCompile(`(?i)(^|[ ,])gzip *(,|$|; *q=(1|0\.0*[1-9]))`)
	fileName = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._-]{0,99}$`)
	kinds    = map[string]string{".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8",
		".map": "text/plain; charset=utf-8", ".png": "image/png"}
)

func said(en, sv, fi string) []byte {
	return []byte(strings.NewReplacer("%EN%", en, "%SV%", sv, "%FI%", fi).Replace(closed))
}

type server struct {
	store  *store
	common map[string]file
}

// New gives out the pages. at is where CompDesk is on the inside, memory the most bytes to keep.
func New(at, secret string, memory int64) (http.Handler, error) {
	c, err := newCloud(at, secret)
	if err != nil {
		return nil, err
	}
	s := &server{store: newStore(c, memory), common: map[string]file{}}
	for _, f := range results.Common() {
		b, err := packed(f.Make)
		if err != nil {
			return nil, err
		}
		s.common[f.Name] = file{sum: f.Sum, text: b}
	}
	return s, nil
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", rules)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Robots-Tag", "noindex, nofollow")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		h.Set("Allow", "GET, HEAD")
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path == "/healthz" {
		h.Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
		return
	}
	// /<address>/<file>, or /<address>/<key>/<file> for who may see it before it is published. The key is in the way and not
	// after a question mark, so that the links in the pages have it too.
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
	at, name := address{slug: parts[0]}, ""
	if !slugs.MatchString(at.slug) {
		tell(w, http.StatusNotFound, notHere)
		return
	}
	rest := parts[1:]
	if len(rest) > 0 && keys.MatchString(rest[0]) && !strings.Contains(rest[0], ".") {
		at.key, rest = rest[0], rest[1:]
	}
	home := "/" + at.slug + "/"
	if at.key != "" {
		home += at.key + "/"
	} else if key := r.URL.Query().Get("preview"); keys.MatchString(key) && (len(rest) == 0 || rest[0] == "") {
		w.Header().Set("Location", home+key+"/")
		w.WriteHeader(http.StatusFound)
		return
	}
	switch {
	case len(rest) == 0:
		w.Header().Set("Location", home)
		w.WriteHeader(http.StatusFound)
		return
	case len(rest) > 1:
		tell(w, http.StatusNotFound, notHere)
		return
	case rest[0] == "":
		name = "index.html"
	default:
		name = rest[0]
	}
	if !fileName.MatchString(name) {
		tell(w, http.StatusNotFound, notHere)
		return
	}
	if f, ok := s.common[name]; ok { // the same for all, so it says nothing about whether there is a competition
		h.Set("Cache-Control", "public, max-age=3600")
		send(w, r, name, f.sum, f.text, true)
		return
	}
	ctx, stop := context.WithTimeout(r.Context(), 20*time.Second)
	defer stop()
	f, moved, err := s.store.find(ctx, at, shiai.LangFor(r.Header.Get("Accept-Language")), name)
	switch {
	case errors.Is(err, errGone):
		tell(w, http.StatusNotFound, notHere)
		return
	case err != nil:
		h.Set("Retry-After", "10")
		tell(w, http.StatusServiceUnavailable, notNow)
		return
	case moved != "":
		h.Set("Location", moved)
		w.WriteHeader(http.StatusFound)
		return
	}
	// The pages are in the language of the browser, so nothing between us and it may keep them. It may, and asks each time.
	if at.key == "" {
		h.Set("Cache-Control", "private, no-cache")
	}
	if f.make != nil && !known(r, f.sum) && r.Method != http.MethodHead {
		if f.text, err = s.store.pictures.draw(ctx, f); err != nil {
			h.Set("Cache-Control", "no-store")
			tell(w, http.StatusServiceUnavailable, notNow)
			return
		}
	}
	send(w, r, name, f.sum, f.text, f.make == nil)
}

func tag(sum [32]byte) string { return `W/"` + hex.EncodeToString(sum[:16]) + `"` }

func known(r *http.Request, sum [32]byte) bool {
	for _, t := range strings.Split(r.Header.Get("If-None-Match"), ",") {
		if "W/"+strings.TrimPrefix(strings.TrimSpace(t), "W/") == tag(sum) {
			return true
		}
	}
	return false
}

// send gives out a file. The pages are packed, and are unpacked only for the few who cannot do it themselves.
func send(w http.ResponseWriter, r *http.Request, name string, sum [32]byte, b []byte, packed bool) {
	h := w.Header()
	h.Set("ETag", tag(sum))
	h.Set("Vary", "Accept-Language, Accept-Encoding")
	if known(r, sum) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Type", kinds[path.Ext(name)])
	if r.Method == http.MethodHead {
		return
	}
	if !packed {
		_, _ = w.Write(b)
		return
	}
	if zipped.MatchString(r.Header.Get("Accept-Encoding")) {
		h.Set("Content-Encoding", "gzip")
		_, _ = w.Write(b)
		return
	}
	if z, err := gzip.NewReader(bytes.NewReader(b)); err == nil {
		_, _ = io.Copy(w, z) //nolint:gosec // we have packed it
	}
}

func tell(w http.ResponseWriter, status int, b []byte) {
	w.Header().Set("Content-Type", kinds[".html"])
	w.WriteHeader(status)
	_, _ = w.Write(b)
}
