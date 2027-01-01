// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"net"
	"net/http"

	"judoshiaigo/internal/shiai"
)

// deviation D-149, all of this file

// from is the address of a screen, empty for this computer.
func from(r *http.Request) string {
	if local(r) {
		return ""
	}
	at, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return at
}

func source(r *http.Request) shiai.Source {
	if at, ok := r.Context().Value(through{}).(string); ok { // another main program, and the screen there
		return shiai.Source{App: shiai.AppMain, From: at}
	}
	return shiai.Source{App: shiai.AppMain, From: from(r)}
}

// seen remembers which screen is behind what a scale, a clock or a judogi control sends on.
func (o Options) seen(r *http.Request, sender, about int32) {
	if o.Main != nil {
		o.Main.Screens.Seen(sender, about, from(r))
	}
}
