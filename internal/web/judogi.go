// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"errors"
	"net/http"

	"judoshiaigo/internal/judogi"
	"judoshiaigo/internal/weigh"
)

// judogi adds what the judogi control needs.
func (o Options) judogi(m *http.ServeMux) {
	if o.Judogi == nil {
		return
	}
	m.HandleFunc("GET /judogi/events", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("station")
		if !stationName.MatchString(name) {
			http.Error(w, "station", http.StatusServiceUnavailable)
			return
		}
		changed, stop, err := o.Judogi.Watch(name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		defer stop()
		stream(w, r, changed, func() any { return o.Judogi.View(name) })
	})
	m.HandleFunc("POST /judogi/enter", post(func(r struct {
		Station, ID string
		Mats        []int
	}) (any, error) {
		return nil, o.Judogi.Enter(r.Station, r.ID, r.Mats)
	}))
	m.HandleFunc("POST /judogi/pick", post(func(r struct {
		Station string
		Index   int32
		Mats    []int
	}) (any, error) {
		return nil, o.Judogi.Pick(r.Station, r.Index, r.Mats)
	}))
	m.HandleFunc("POST /judogi/set", postFrom(8192, func(q *http.Request, r struct {
		Station string
		Index   int32
		OK      bool
	}) (any, error) {
		o.seen(q, o.Judogi.Sender(), r.Index)
		sent, err := o.Judogi.Set(r.Station, r.Index, r.OK)
		return map[string]bool{"sent": sent}, err
	}))
	m.HandleFunc("POST /judogi/again", post(func(struct{}) (any, error) {
		return map[string]bool{"sent": o.Judogi.Again()}, nil
	}))
	m.HandleFunc("POST /judogi/extras", post(func(r struct {
		judogi.Extras
		Password string
	}) (any, error) {
		return nil, o.Host.Change(func(s *weigh.Settings) error {
			if s.Password != 0 && weigh.PasswordSum(r.Password) != s.Password {
				return errors.New("password")
			}
			s.Judogi = r.Extras
			return nil
		})
	}))
}
