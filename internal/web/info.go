// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"errors"
	"net/http"
	"strconv"

	"judoshiaigo/internal/info"
	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/weigh"
)

// board adds what the info board needs. All its screens share one connection to JudoShiai.
func (o Options) board(m *http.ServeMux) {
	if o.Board == nil {
		return
	}
	m.HandleFunc("GET /info/events", func(w http.ResponseWriter, r *http.Request) {
		changed, stop := o.Board.Watch()
		defer stop()
		stream(w, r, changed, func() any { return o.Board.View() })
	})
	m.HandleFunc("GET /info/sheet", func(w http.ResponseWriter, r *http.Request) {
		mat, _ := strconv.Atoi(r.URL.Query().Get("mat"))
		lang := r.URL.Query().Get("lang")
		if !langName.MatchString(lang) || !shiai.Speaks(lang) {
			lang = "en"
		}
		body, kind, err := o.Board.Sheet(r.Context(), mat, lang)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", kind)
		_, _ = w.Write(body)
	})
	m.HandleFunc("GET /info/matches.csv", func(w http.ResponseWriter, r *http.Request) {
		mat, _ := strconv.Atoi(r.URL.Query().Get("mat"))
		rows, _ := strconv.Atoi(r.URL.Query().Get("lines"))
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		_, _ = w.Write([]byte(o.Board.Text(mat, min(max(rows, 0), 10))))
	})
	m.HandleFunc("POST /info/again", post(func(struct{}) (any, error) {
		return map[string]bool{"sent": o.Board.Again()}, nil
	}))
	m.HandleFunc("POST /info/extras", post(func(r struct {
		info.Extras
		Password string
	}) (any, error) {
		return nil, o.Host.Change(func(s *weigh.Settings) error {
			if s.Password != 0 && weigh.PasswordSum(r.Password) != s.Password {
				return errors.New("password")
			}
			s.Info = r.Extras
			return nil
		})
	}))
}
