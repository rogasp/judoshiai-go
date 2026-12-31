// SPDX-License-Identifier: GPL-3.0-or-later
// Follows src/cloud.ts and src/guide.ts in CompDesk's program for the hall
// (https://github.com/rogasp/compdesk-hall), Copyright 2026 Roger Aspelin, GPL-3.0-or-later.

// Package online shows the competition on the web while it goes on, at CompDesk (deviation D-79). It is off from the start,
// and nothing about the competition leaves the computer before the organiser has chosen what is shown and published it.
package online

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Production is where CompDesk is.
const Production = "https://compdesk.app"

const (
	patience  = 10 * time.Second
	mostHeard = 4 << 20
)

// refusal is an answer that says no.
type refusal struct {
	status int
	said   string // CompDesk's word for it
}

func (r refusal) Error() string { return fmt.Sprintf("%d %s", r.status, r.said) }

func statusOf(err error) int {
	var r refusal
	if errors.As(err, &r) {
		return r.status
	}
	return 0
}

// Address checks where CompDesk is. Only https, except to this computer.
func Address(text string) (string, error) {
	u, err := url.Parse(text)
	if err != nil {
		return "", err
	}
	ip := net.ParseIP(u.Hostname())
	if u.Host == "" || u.User != nil || u.Scheme != "https" && (u.Scheme != "http" || u.Hostname() != "localhost" && !ip.IsLoopback()) {
		return "", errors.New("the address of CompDesk must begin with https://")
	}
	return u.Scheme + "://" + u.Host, nil
}

var client = &http.Client{Timeout: patience, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("sent somewhere else") }}

// call asks CompDesk. The errors never have the token, the code or the address of a person in them.
func call(ctx context.Context, cloud, method, path string, head http.Header, body, answer any) (http.Header, error) {
	var b io.Reader
	if body != nil {
		var buf bytes.Buffer
		e := json.NewEncoder(&buf)
		e.SetEscapeHTML(false)
		if err := e.Encode(body); err != nil {
			return nil, err
		}
		b = &buf
	}
	q, err := http.NewRequestWithContext(ctx, method, cloud+"/api"+path, b)
	if err != nil {
		return nil, err
	}
	for k, v := range head {
		q.Header[k] = v
	}
	if body != nil {
		q.Header.Set("Content-Type", "application/json")
	}
	q.Header.Set("User-Agent", "JudoShiaiGO")
	r, err := client.Do(q)
	if err != nil {
		return nil, errors.New("no contact with CompDesk")
	}
	defer r.Body.Close()
	got, err := io.ReadAll(io.LimitReader(r.Body, mostHeard))
	if err != nil {
		return nil, errors.New("no contact with CompDesk")
	}
	if r.StatusCode < 200 || r.StatusCode > 299 {
		var said struct{ Error string }
		_ = json.Unmarshal(got, &said) // it may be someone in between who answers
		return r.Header, refusal{r.StatusCode, said.Error}
	}
	if answer != nil && len(bytes.TrimSpace(got)) > 0 {
		if err := json.Unmarshal(got, answer); err != nil {
			return r.Header, errors.New("an answer that is not CompDesk's")
		}
	}
	return r.Header, nil
}

func bearer(token string) http.Header { return http.Header{"Authorization": {"Bearer " + token}} }

// link lets only ordinary addresses through to the page.
func link(text string) string {
	if u, err := url.Parse(text); err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" || strings.ContainsAny(text, "\"<> ") {
		return ""
	}
	return text
}
