// SPDX-License-Identifier: GPL-3.0-or-later
// Follows get_bracket in judoinfo/comm.c in JudoShiai, see NOTICE.

package info

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	countriesEvery = time.Minute
	maxSheet       = 4 << 20
)

func itoa(n int) string { return strconv.Itoa(n) }

// JudoShiai hangs up by itself after ten seconds when it is busy.
var client = &http.Client{Timeout: 12 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}

// readCountries reads the athletes' countries for the flags. The matches do not have them, and asking
// for an athlete as the scale does would show that athlete on every real JudoWeight in the hall. So we
// ask JudoShiai's own web pages, which only read. With a password there, no flags.
func (b *Board) readCountries(ctx context.Context) {
	var last time.Time
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if !b.Allowed().Flags {
			continue
		}
		if own := b.Own(); own != nil {
			b.take(own.Countries())
			continue
		}
		if time.Since(last) < countriesEvery || b.Web() == "" {
			continue
		}
		last = time.Now()
		if got, err := countries(ctx, b.Web()); err == nil {
			b.take(got)
		}
	}
}

func (b *Board) take(countries map[int32]string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !maps.Equal(b.countries, countries) {
		b.countries = countries
		b.tell()
	}
}

func countries(ctx context.Context, web string) (map[int32]string, error) {
	q := []byte(`{"op":"sql","pw":"","cmd":"select \"index\", country from competitors where deleted&1=0"}`)
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, web+"/json", bytes.NewReader(q))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Content-Type", "application/json")
	res, err := client.Do(r)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var rows [][]any
	if err := json.NewDecoder(io.LimitReader(res.Body, maxSheet)).Decode(&rows); err != nil {
		return nil, err
	}
	out := map[int32]string{}
	for i, row := range rows {
		if i == 0 || len(row) != 2 { // the first has the names of the columns
			continue
		}
		if n, err := strconv.Atoi(fmt.Sprint(row[0])); err == nil {
			out[int32(n)] = fmt.Sprint(row[1])
		}
	}
	return out, nil
}

type sheet struct {
	mu   sync.Mutex
	key  string
	body []byte
	kind string
}

// Sheet gives JudoShiai's own picture of the bracket for the next match on the mat. It is fetched once
// for each match, however many screens there are. Our own main program draws it here, in the language of the
// screen (deviation D-132), and needs no web pages for it.
func (b *Board) Sheet(ctx context.Context, mat int, lang string) ([]byte, string, error) {
	own, from := b.Own(), b.Web()
	if own != nil {
		from = fmt.Sprintf("%p", own)
	} else {
		lang = ""
	}
	if mat < 1 || mat > mats || from == "" {
		return nil, "", errors.New("no such mat")
	}
	b.mu.Lock()
	m, done := b.mats[mat-1][1], b.mats[mat-1][0]
	s := b.sheets[itoa(mat)+lang]
	if s == nil {
		s = &sheet{}
		b.sheets[itoa(mat)+lang] = s
	}
	b.mu.Unlock()
	if !m.have || m.Number >= noMatch {
		return nil, "", errors.New("no match")
	}
	key := fmt.Sprint(from, " ", m.Category, m.Number, done.Category, done.Number)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.key == key {
		return s.body, s.kind, nil
	}
	if own != nil {
		body, err := own.Bracket(m.Category, m.Number, lang)
		if err != nil || body == nil {
			return nil, "", errors.New("no picture")
		}
		s.key, s.body, s.kind = key, body, "image/png"
		return s.body, s.kind, nil
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/web?op=5&t=%d&s=1", from, mat), nil)
	if err != nil {
		return nil, "", err
	}
	res, err := client.Do(r)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxSheet))
	if err != nil || res.StatusCode != http.StatusOK {
		return nil, "", errors.New("no picture")
	}
	kind := "image/svg+xml"
	if bytes.HasPrefix(body, []byte("\x89PNG\r\n\x1a\n")) {
		kind = "image/png"
	} else if !bytes.Contains(body[:min(len(body), 2000)], []byte("<svg")) {
		return nil, "", errors.New("no picture")
	}
	s.key, s.body, s.kind = key, body, kind
	return body, kind, nil
}
