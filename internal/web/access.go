// SPDX-License-Identifier: GPL-3.0-or-later

package web

// deviation D-38, all of this file

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"judoshiaigo/internal/several"
	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/weigh"
)

const (
	sessionName    = "judoshiaigo"
	sessionTime    = 16 * time.Hour // a long day in the hall
	mostSessions   = 200
	mostWrong      = 10 // passwords a minute, from all devices together
	shortest       = 6
	passwordRounds = 600_000
)

// access is who may use the main program: whoever sits at the computer, and those with the password.
type access struct {
	host *weigh.Host
	main *shiai.Host
	demo bool
	// other main programs, nil without them
	several *several.Keeper

	mu       sync.Mutex // held while a password is checked: one at a time
	sessions map[[32]byte]session
	wrong    []time.Time
}

type session struct {
	until time.Time
	node  string // another main program (deviation D-151), empty for a screen
}

func newAccess(o Options) *access {
	return &access{host: o.Host, main: o.Main, demo: o.Demo, sessions: map[[32]byte]session{}}
}

// local is someone at this very computer. Behind something that passes others on, the name is another.
func local(r *http.Request) bool {
	from, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || !net.ParseIP(from).IsLoopback() {
		return false
	}
	for _, h := range []string{"Forwarded", "X-Forwarded-For", "X-Real-Ip", "Cf-Connecting-Ip"} {
		if r.Header.Get(h) != "" {
			return false
		}
	}
	name := r.Host
	if n, _, err := net.SplitHostPort(name); err == nil {
		name = n
	}
	return name == "localhost" || net.ParseIP(strings.Trim(name, "[]")).IsLoopback()
}

func (a *access) allowed(r *http.Request) bool {
	if a.demo || local(r) {
		return true
	}
	_, ok := a.session(r)
	return ok
}

// session is who a cookie belongs to.
func (a *access) session(r *http.Request) (session, bool) {
	c, err := r.Cookie(sessionName)
	if err != nil {
		return session{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s, ok := a.sessions[sha256.Sum256([]byte(c.Value))]
	return s, ok && time.Now().Before(s.until)
}

func sum(password string, salt []byte, rounds int) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, rounds, 32)
}

func hashed(password string) (string, error) {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt) // never fails
	key, err := sum(password, salt, passwordRounds)
	b := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("pbkdf2-sha256 %d %s %s", passwordRounds, b(salt), b(key)), err
}

func matches(password, kept string) bool {
	var kind, s, k string
	var rounds int
	if _, err := fmt.Sscan(kept, &kind, &rounds, &s, &k); err != nil || kind != "pbkdf2-sha256" {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(s)
	key, err2 := base64.RawStdEncoding.DecodeString(k)
	got, err3 := sum(password, salt, rounds)
	return errors.Join(err1, err2, err3) == nil && subtle.ConstantTimeCompare(got, key) == 1
}

// enter gives a key to whoever has the password.
func (a *access) enter(password, node string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for len(a.wrong) > 0 && now.Sub(a.wrong[0]) > time.Minute {
		a.wrong = a.wrong[1:]
	}
	if len(a.wrong) >= mostWrong {
		return "", errors.New("Too many attempts. Wait a minute.")
	}
	if !matches(password, a.host.Settings().Main.Password) {
		a.wrong = append(a.wrong, now)
		return "", errors.New("Wrong password!")
	}
	for k, s := range a.sessions {
		if now.After(s.until) || node != "" && s.node == node {
			delete(a.sessions, k)
		}
	}
	if len(a.sessions) >= mostSessions {
		clear(a.sessions)
	}
	key := rand.Text() + rand.Text()
	a.sessions[sha256.Sum256([]byte(key))] = session{now.Add(sessionTime), node}
	return key, nil
}

// login gives the device a session for the day.
func (a *access) login(w http.ResponseWriter, r *http.Request) {
	post(func(in struct{ Password string }) (any, error) {
		key, err := a.enter(in.Password, "")
		if err != nil {
			return nil, err
		}
		http.SetCookie(w, &http.Cookie{Name: sessionName, Value: key, Path: "/main", MaxAge: int(sessionTime / time.Second), HttpOnly: true,
			SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil})
		return nil, nil
	})(w, r)
}

// change is only for the one at the computer. Whoever was let in with the old password is out.
func (a *access) change(w http.ResponseWriter, r *http.Request) {
	if a.demo || !local(r) {
		http.Error(w, "only on the computer itself", http.StatusForbidden)
		return
	}
	post(func(in struct{ Password string }) (any, error) {
		kept := ""
		if in.Password != "" {
			if utf8.RuneCountInString(in.Password) < shortest {
				return nil, errors.New("At least 6 characters")
			}
			var err error
			if kept, err = hashed(in.Password); err != nil {
				return nil, err
			}
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		clear(a.sessions)
		err := a.host.Change(func(s *weigh.Settings) error { s.Main.Password = kept; return nil })
		if err == nil {
			a.main.Note(source(r), shiai.Entry{Kind: "Settings", What: "Password", Now: map[bool]string{true: "off", false: "changed"}[kept == ""]})
		}
		return nil, err
	})(w, r)
}
