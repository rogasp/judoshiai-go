// SPDX-License-Identifier: GPL-3.0-or-later

// Package pages gives out the web pages of competitions that CompDesk has. It has no database, no files and no sign-in: it asks
// CompDesk what may be shown, makes the pages in memory and forgets them again.
package pages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"judoshiaigo/internal/shiai"
)

const (
	askFor      = 3 * time.Second
	mostAnswer  = 32 << 20
	mostAsks    = 16 // at the same time
	mostVersion = 100
)

// errGone: there is no such page, or it is closed.
var errGone = errors.New("no such page")

// cloud is CompDesk on the inside. The secret is only for this.
type cloud struct {
	at, secret string
	client     *http.Client
	room       chan struct{}
}

func newCloud(at, secret string) (*cloud, error) {
	u, err := url.Parse(at)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" || u.Path != "" && u.Path != "/" || u.User != nil || u.RawQuery != "" {
		return nil, errors.New("the address of CompDesk has to be like http://compdesk-cloud:4320")
	}
	if len(secret) < 32 {
		return nil, errors.New("the secret has to have at least 32 characters")
	}
	return &cloud{at: u.Scheme + "://" + u.Host, secret: secret, room: make(chan struct{}, mostAsks), client: &http.Client{
		Timeout:       askFor,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport:     &http.Transport{Proxy: nil, MaxIdleConnsPerHost: mostAsks, IdleConnTimeout: time.Minute},
	}}, nil
}

// answer is one of three: another look has been chosen and Moved says where, Version is the one we have, or all of it.
type answer struct {
	Moved   string `json:"moved"`
	Version string `json:"version"`
	Same    bool   `json:"same"`
	shiai.Given
}

func (c *cloud) ask(ctx context.Context, slug, key, has string) (*answer, error) {
	select {
	case c.room <- struct{}{}:
		defer func() { <-c.room }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, c.at+"/api/standard-pages/"+url.PathEscape(slug)+"?has="+url.QueryEscape(has), nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("Authorization", "Bearer "+c.secret)
	if key != "" {
		r.Header.Set("X-Preview-Key", key)
	}
	res, err := c.client.Do(r)
	if err != nil {
		return nil, errors.New("CompDesk does not answer") // the error has the address of the page in it
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, errGone
	default:
		return nil, fmt.Errorf("CompDesk says %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, mostAnswer+1))
	if err != nil {
		return nil, errors.New("CompDesk does not answer")
	}
	if len(b) > mostAnswer {
		return nil, errors.New("the answer is too large")
	}
	a := &answer{}
	if err := json.Unmarshal(b, a); err != nil {
		return nil, errors.New("the answer cannot be read")
	}
	if a.Moved != "" {
		if u, err := url.Parse(a.Moved); err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
			return nil, errors.New("the answer cannot be read")
		}
		return a, nil
	}
	if a.Version == "" || len(a.Version) > mostVersion || a.Same && a.Version != has {
		return nil, errors.New("the answer cannot be read")
	}
	return a, nil
}
