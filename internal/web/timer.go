// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"errors"
	"net/http"
	"strconv"

	"judoshiaigo/internal/timer"
	"judoshiaigo/internal/weigh"
	"judoshiaigo/internal/wire"
)

// timer adds what the clocks need. The rules of the clock are in the page.
func (o Options) timer(m *http.ServeMux) {
	if o.Timer == nil {
		return
	}
	m.HandleFunc("GET /timer/events", func(w http.ResponseWriter, r *http.Request) {
		mat, _ := strconv.Atoi(r.URL.Query().Get("mat"))
		id := r.URL.Query().Get("id")
		if _, err := o.Timer.View(mat, id); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		changed, stop := o.Timer.Watch()
		defer stop()
		stream(w, r, changed, func() any { v, _ := o.Timer.View(mat, id); return v })
	})
	m.HandleFunc("POST /timer/take", post(func(r struct {
		Mat        int
		ID, Before string
		Force      bool
	}) (any, error) {
		if !stationName.MatchString(r.ID) {
			return nil, timer.ErrState
		}
		return o.Timer.Take(r.Mat, r.ID, r.Before, r.Force)
	}))
	m.HandleFunc("POST /timer/leave", post(func(r struct {
		Mat int
		ID  string
	}) (any, error) {
		return nil, o.Timer.Leave(r.Mat, r.ID)
	}))
	m.HandleFunc("POST /timer/state", postUpTo(32<<10, func(r timer.Report) (any, error) { return nil, o.Timer.Report(r) }))
	m.HandleFunc("POST /timer/result", postFrom(8192, func(q *http.Request, r struct {
		Mat     int
		ID, RID string
		Force   bool
		Result  wire.Result
	}) (any, error) {
		o.seen(q, o.Timer.Sender(), int32(r.Mat)) //nolint:gosec // a mat, or the clock says no
		return nil, o.Timer.Result(r.Mat, r.ID, r.RID, r.Force, r.Result)
	}))
	m.HandleFunc("POST /timer/cancel", postFrom(8192, func(q *http.Request, r struct {
		Mat              int
		ID, RID          string
		Category, Number int32
		First            bool
	}) (any, error) {
		c := wire.CancelRest{Category: r.Category, Number: r.Number}
		if r.First {
			c.Blue = 1
		} else {
			c.White = 1
		}
		o.seen(q, o.Timer.Sender(), 0)
		return nil, o.Timer.CancelRest(r.Mat, r.ID, r.RID, c)
	}))
	m.HandleFunc("POST /timer/extras", post(func(r struct {
		timer.Extras
		Password string
	}) (any, error) {
		return nil, o.Host.Change(func(s *weigh.Settings) error {
			if s.Password != 0 && weigh.PasswordSum(r.Password) != s.Password {
				return errors.New("password")
			}
			s.Timer = r.Extras
			return nil
		})
	}))
}
