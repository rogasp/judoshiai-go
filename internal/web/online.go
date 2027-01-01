// SPDX-License-Identifier: GPL-3.0-or-later

package web

// deviation D-79, all of this file

import (
	"net/http"

	"judoshiaigo/internal/online"
	"judoshiaigo/internal/shiai"
)

// online adds the results on the web. Whoever may use the main program may use it.
func (o Options) online(get, set func(string, http.HandlerFunc)) {
	get("online", func(w http.ResponseWriter, _ *http.Request) {
		if o.Online == nil {
			reply(w, map[string]bool{"demo": true})
			return
		}
		reply(w, o.Online.State())
	})
	if o.Online == nil {
		return
	}
	set("online", func(w http.ResponseWriter, r *http.Request) {
		post(func(in online.Ask) (any, error) {
			if err := o.Online.Do(r.Context(), in); err != nil {
				return nil, err
			}
			return o.Online.State(), nil
		})(w, r)
	})
	set("online/agreement", func(w http.ResponseWriter, r *http.Request) {
		post(func(in struct{ Lang string }) (any, error) {
			if !o.Host.Settings().Main.Extra.Online {
				return nil, shiai.Problem{Text: "The function is off"}
			}
			return o.Online.Agreement(r.Context(), in.Lang)
		})(w, r)
	})
	set("online/days", func(w http.ResponseWriter, r *http.Request) {
		post(func(in struct{ Club string }) (any, error) {
			list, err := o.Online.SameDays(r.Context(), in.Club)
			return map[string]any{"days": list}, err
		})(w, r)
	})
}
