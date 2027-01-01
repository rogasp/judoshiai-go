// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"errors"
	"net/http"

	"judoshiaigo/internal/weigh"
)

type serialForm struct {
	Station, Password string
	Used              bool
	weigh.Serial
}

// scale adds the physical scale, and the changes of competitors at the scale.
func (o Options) scale(m *http.ServeMux) {
	// deviation D-110: a port belongs to the computer. Another device needs the password, and there has to be one.
	m.HandleFunc("POST /serial", func(w http.ResponseWriter, r *http.Request) {
		post(func(in serialForm) (any, error) {
			if o.Demo {
				return nil, errors.New("trial")
			}
			s, err := o.station(in.Station)
			if err != nil {
				return nil, err
			}
			if !local(r) && !s.Trusted() && (o.Host.Settings().Password == 0 || !s.Unlock(in.Password)) {
				return nil, errors.New("password")
			}
			return nil, s.UseScale(in.Used, in.Serial)
		})(w, r)
	})
	m.HandleFunc("POST /unlock", post(func(r struct{ Station, Password string }) (any, error) {
		s, err := o.station(r.Station)
		if err != nil {
			return nil, err
		}
		if !s.Unlock(r.Password) {
			return nil, errors.New("password")
		}
		return nil, nil
	}))
	// deviation D-116
	m.HandleFunc("POST /people", post(func(r struct{ Station, Name string }) (any, error) {
		s, err := o.station(r.Station)
		if err != nil {
			return nil, err
		}
		return list(s.People(r.Name))
	}))
	m.HandleFunc("POST /competitor", post(func(r struct {
		Station, ID string
		Index       int32
	}) (any, error) {
		s, err := o.station(r.Station)
		if err != nil {
			return nil, err
		}
		return orNil(s.Open(r.ID, r.Index))
	}))
	m.HandleFunc("POST /save", post(func(r struct {
		Station string
		Index   int32
		Change  weigh.Competitor
	}) (any, error) {
		s, err := o.station(r.Station)
		if err != nil {
			return nil, err
		}
		return orNil(s.Save(r.Index, r.Change))
	}))
}

func list(l []weigh.Match, err error) (any, error) { return map[string]any{"hits": l}, err }

func orNil(f weigh.Form, err error) (any, error) { return f, err }
