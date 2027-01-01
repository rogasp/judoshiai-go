// SPDX-License-Identifier: GPL-3.0-or-later
// Follows src/guide.ts in CompDesk's program for the hall
// (https://github.com/rogasp/compdesk-hall), Copyright 2026 Roger Aspelin, GPL-3.0-or-later.

package online

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"judoshiaigo/internal/shiai"
)

const (
	mostMats   = 20
	wholeAfter = 20 * time.Second // for the first time everything is sent
	stillSends = time.Minute      // a program that has been heard within this
)

// guide does nothing that a person cannot do at CompDesk, and as that person: signed in with a code by mail. The sign-in is
// kept in memory only and is gone when the program ends.
type guide struct {
	cookie string
	asked  string // the address a code was sent to
	me     *me
	clubs  []Club
	page   *page
	event  string // the one page is for
	made   made
	done   int // results CompDesk has
}

type made struct{ key, id string }

// Club is one the person may publish for.
type Club struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type terms struct {
	Version string `json:"version"`
	Links   struct {
		Terms          string `json:"terms"`
		DataProcessing string `json:"dataProcessing"`
		Privacy        string `json:"privacy"`
	} `json:"links"`
	Missing []Club `json:"missing"`
}

type me struct {
	Email     string   `json:"email"`
	TenantIDs []string `json:"tenantIds"`
	Terms     *terms   `json:"terms"`
	Standard  bool     `json:"standardPages"` // deviation D-80
	Signup    *struct {
		Application *struct {
			TenantID     string `json:"tenantId"`
			Organisation string `json:"organisation"`
			Status       string `json:"status"`
		} `json:"application"`
	} `json:"signup"`
}

type page struct {
	Show       Show      `json:"show"`
	Children   string    `json:"children"`
	ChildAge   int32     `json:"childAge"`
	Listed     bool      `json:"listed"`
	URL        string    `json:"url"`
	PreviewKey string    `json:"previewKey"`
	Agreement  *struct{} `json:"agreement"`
	Open       bool      `json:"open"`
	CanOpen    bool      `json:"canOpen"`
	Approved   bool      `json:"approved"`

	Look     string `json:"look"` // deviation D-80
	Standard bool   `json:"standardPages"`
}

// State is what the window shows. No sign-in, no token, no name of an athlete.
type State struct {
	Progress
	Name     string    `json:"name"`
	Day      string    `json:"day"` // empty when the date is not one we can read
	Email    string    `json:"email"`
	Account  string    `json:"account"` // out, code-sent, no-club, waiting, declined or ready
	Clubs    []Club    `json:"clubs"`
	Missing  []string  `json:"missing"` // clubs that have not accepted the terms
	Terms    [3]string `json:"terms"`   // addresses: terms, data processing, privacy
	Paired   bool      `json:"paired"`
	Mine     bool      `json:"mine"` // whoever is signed in may change this page
	Open     bool      `json:"open"`
	MayOpen  bool      `json:"mayOpen"`
	Approved bool      `json:"approved"`
	URL      string    `json:"url"`
	Preview  string    `json:"preview"`
	Children string    `json:"children"`
	ChildAge int32     `json:"childAge"`
	Show     Show      `json:"show"`
	Listed   bool      `json:"listed"`
	Look     string    `json:"look"`          // live or standard
	Standard bool      `json:"standardPages"` // the standard pages can be chosen (deviation D-80)
}

// mine are the clubs this person may prepare a page for. One that waits for our answer can do all but publish.
func (g *guide) mine() []Club {
	switch {
	case g.me == nil:
		return nil
	case len(g.me.TenantIDs) > 0:
		list := []Club{}
		for _, id := range g.me.TenantIDs {
			c := Club{id, id}
			if i := slices.IndexFunc(g.clubs, func(c Club) bool { return c.ID == id }); i >= 0 {
				c = g.clubs[i]
			}
			list = append(list, c)
		}
		return list
	}
	if s := g.me.Signup; s != nil && s.Application != nil && s.Application.Status == "waiting" {
		return []Club{{s.Application.TenantID, s.Application.Organisation}}
	}
	return nil
}

func (g *guide) account() string {
	switch {
	case g.me == nil && g.asked != "":
		return "code-sent"
	case g.me == nil:
		return "out"
	case len(g.me.TenantIDs) > 0:
		return "ready"
	case g.me.Signup == nil || g.me.Signup.Application == nil:
		return "no-club"
	}
	return g.me.Signup.Application.Status
}

func (g *guide) missing() []string {
	list := []string{}
	if g.me != nil && g.me.Terms != nil {
		for _, c := range g.mine() {
			if slices.ContainsFunc(g.me.Terms.Missing, func(m Club) bool { return m.ID == c.ID }) {
				list = append(list, c.ID)
			}
		}
	}
	return list
}

// State as it is now.
func (k *Keeper) State() State {
	on := k.Saved().Extra.Online
	k.mu.Lock()
	defer k.mu.Unlock()
	p, g := k.look(), &k.guide
	if !on {
		k.state("off")
	}
	s := State{Progress: k.now, Account: g.account(), Email: g.asked, Clubs: g.mine(), Missing: g.missing(), Children: shiai.ChildFirst, ChildAge: shiai.ChildAge,
		Show: Show{Mats: true, Tree: true, Results: true}, Listed: true, Look: lookLive}
	if s.Clubs == nil {
		s.Clubs = []Club{}
	}
	if g.me != nil {
		s.Email, s.Standard = g.me.Email, g.me.Standard
		if t := g.me.Terms; t != nil {
			s.Terms = [3]string{link(t.Links.Terms), link(t.Links.DataProcessing), link(t.Links.Privacy)}
		}
	}
	if k.contest != nil {
		name, date := k.contest.Same()
		s.Name, s.Day = name, shiai.DayOf(date)
	}
	if p == nil {
		if s.State == "" {
			s.State = "not-paired"
		}
		return s
	}
	s.Paired, s.Open, s.MayOpen, s.URL, s.Children, s.ChildAge = true, p.Chosen.Open, p.Chosen.MayOpen, link(p.Chosen.URL), p.Chosen.Children, p.Chosen.ChildAge
	s.Approved = true
	if p.Chosen.Look == lookStandard {
		s.Look = lookStandard
	}
	s.Standard = s.Standard || p.Chosen.Standard
	if g.page != nil && g.event == p.Event {
		s.Mine, s.Approved, s.Show, s.Listed = true, g.page.Approved, g.page.Show, g.page.Listed
		if !s.Open && s.URL != "" && g.page.PreviewKey != "" {
			s.Preview = s.URL + "?preview=" + url.QueryEscape(g.page.PreviewKey)
		}
	}
	return s
}

// said are CompDesk's answers in words.
var said = map[string]string{
	"wrong-or-expired-code": "The code is wrong or too old",
	"already-applied":       "You have already asked for a club. We will answer by mail.",
	"agreement-needed":      "Accept the agreement to go on",
	"agreement-changed":     "The agreement has changed. Read it and accept it again.",
	"terms-needed":          "Accept the terms to go on",
	"terms-changed":         "The terms have changed. Read them and accept them again.",
	"not-open-yet":          "Pages cannot be published yet",
	"not-approved":          "Your club has not been approved yet. We will write to you.",
	"has-draws":             "That competition is drawn at CompDesk and cannot be shown from here",
	"look-not-available":    "The standard pages cannot be chosen right now",
	"not-followed":          "The competition is not shown from the hall any more",
}

func problem(err error) error {
	if err == nil {
		return nil
	}
	if p, ok := err.(shiai.Problem); ok {
		return p
	}
	r, ok := err.(refusal)
	switch {
	case !ok:
		return shiai.Problem{Text: "No contact with CompDesk. Is the internet working?"}
	case said[r.said] != "":
		return shiai.Problem{Text: said[r.said]}
	case r.status == http.StatusTooManyRequests:
		return shiai.Problem{Text: "Too many attempts. Wait a while."}
	case r.status == http.StatusUnauthorized:
		return errSignIn
	}
	return shiai.Problem{Text: "CompDesk could not do it"}
}

// ErrSignIn needs a person.
var errSignIn = shiai.Problem{Text: "Sign in first"}

// person calls as the one who has signed in. Only one at a time, see do.
func (k *Keeper) person(ctx context.Context, method, path string, body, answer any) error {
	k.mu.Lock()
	cookie := k.guide.cookie
	k.mu.Unlock()
	head := http.Header{}
	if cookie != "" {
		head.Set("Cookie", cookie)
	}
	got, err := call(ctx, k.Cloud, method, path, head, body, answer)
	k.mu.Lock()
	defer k.mu.Unlock()
	if set := got.Get("Set-Cookie"); set != "" {
		k.guide.cookie, _, _ = strings.Cut(set, ";")
	}
	if statusOf(err) == http.StatusUnauthorized && k.guide.me != nil {
		k.guide.me, k.guide.page = nil, nil
	}
	return err
}

// Ask is one thing the window wants done.
type Ask struct {
	What                              string
	Email, Code                       string
	Club, Name, Country, Agreed, Zone string
	Event                             string // empty: the one with this name and day, or a new one. new: a new one.
	Terms, Listed, Take               bool
	Children                          string
	Show                              Show
	Look                              string // live or standard. Empty: as it is.
}

// deviation D-80: the looks there are.
const (
	lookLive     = "live"
	lookStandard = "standard"
)

// with adds the look to the choices, if CompDesk knows of it: an older one takes nothing that it does not know.
func (p page) with(choices map[string]any, look string) (map[string]any, error) {
	switch {
	case look != "" && look != lookLive && look != lookStandard:
		return nil, shiai.Problem{Text: "Not understood"}
	case p.Standard && look != "":
		choices["look"] = look
	case look == lookStandard:
		return nil, shiai.Problem{Text: said["look-not-available"]}
	}
	return choices, nil
}

var (
	mailAddress = regexp.MustCompile(`^\S+@\S+\.\S+$`)
	notDigits   = regexp.MustCompile(`\D`)
	twoLetters  = regexp.MustCompile(`^[A-Z]{2}$`)
	anID        = regexp.MustCompile(`^[0-9a-f-]{36}$`)
)

// Do does it. One thing at a time: a second press while the first is under way does nothing.
func (k *Keeper) Do(ctx context.Context, a Ask) error {
	if !k.doing.TryLock() {
		return shiai.Problem{Text: "Wait, the last press is not done yet"}
	}
	defer k.doing.Unlock()
	if !k.Saved().Extra.Online && a.What != "close" {
		return shiai.Problem{Text: "The function is off"}
	}
	defer k.again()
	switch a.What {
	case "code":
		return problem(k.code(ctx, a))
	case "login":
		return problem(k.login(ctx, a))
	case "out":
		k.out(ctx)
		return nil
	case "refresh":
		return problem(k.refresh(ctx))
	case "club":
		return problem(k.club(ctx, a))
	case "terms":
		return problem(k.accept(ctx, a))
	case "publish":
		return problem(k.publish(ctx, a))
	case "children":
		return problem(k.children(ctx, a.Children, a.Look))
	case "open":
		return problem(k.turn(ctx, true))
	case "close":
		return problem(k.turn(ctx, false))
	case "same": // the file is the competition it was, with a new name or date
		return k.same()
	case "take":
		return k.take()
	}
	return shiai.Problem{Text: "Not understood"}
}

func (k *Keeper) code(ctx context.Context, a Ask) error {
	email := strings.ToLower(strings.TrimSpace(a.Email))
	if !mailAddress.MatchString(email) {
		return shiai.Problem{Text: "Write your mail address"}
	}
	if err := k.person(ctx, "POST", "/auth/code", map[string]string{"email": email}, nil); err != nil {
		return err
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	k.guide.asked = email
	return nil
}

func (k *Keeper) login(ctx context.Context, a Ask) error {
	k.mu.Lock()
	email := k.guide.asked
	k.mu.Unlock()
	var got struct{ Tenants []Club }
	if err := k.person(ctx, "POST", "/auth/login", map[string]string{"email": email, "code": notDigits.ReplaceAllString(a.Code, "")}, &got); err != nil {
		if statusOf(err) == http.StatusUnauthorized || statusOf(err) == http.StatusBadRequest {
			return shiai.Problem{Text: said["wrong-or-expired-code"]}
		}
		return err
	}
	k.mu.Lock()
	k.guide.clubs = got.Tenants
	k.mu.Unlock()
	return k.refresh(ctx)
}

func (k *Keeper) out(ctx context.Context) {
	_ = k.person(ctx, "POST", "/auth/logout", nil, nil) // forgotten here in any case
	k.mu.Lock()
	defer k.mu.Unlock()
	k.guide = guide{done: k.guide.done}
}

// refresh asks who is signed in, and for the page if there is one.
func (k *Keeper) refresh(ctx context.Context) error {
	var who me
	if err := k.person(ctx, "GET", "/auth/me", nil, &who); err != nil {
		return err
	}
	k.mu.Lock()
	k.guide.me = &who
	event, ours := "", false
	if p := k.look(); p != nil && !k.other && p.Cloud == k.Cloud {
		event = p.Event
	}
	ours = len(k.guide.mine()) > 0
	k.mu.Unlock()
	if event == "" || !ours {
		return nil
	}
	var pg page
	err := k.person(ctx, "GET", "/events/"+event+"/live-page", nil, &pg)
	if s := statusOf(err); s == http.StatusNotFound || s == http.StatusForbidden { // another club's
		k.seen(nil, "")
		return nil
	}
	if err == nil {
		k.seen(&pg, event)
	}
	return err
}

// seen keeps the page as CompDesk has it now, and the choices for what is sent.
func (k *Keeper) seen(pg *page, event string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.guide.page, k.guide.event = pg, event
	if p := k.tie(); pg != nil && p != nil && p.Event == event && pg.Agreement != nil {
		now := Chosen{pg.Children, pg.ChildAge, pg.Open, link(pg.URL), p.Chosen.MayOpen && !pg.Open, pg.Look, pg.Standard}
		if now != p.Chosen {
			p.Chosen = now
			k.keep()
		}
	}
}

func (k *Keeper) club(ctx context.Context, a Ask) error {
	name := strings.TrimSpace(a.Name)
	if len(name) < 2 || !twoLetters.MatchString(a.Country) {
		return shiai.Problem{Text: "Write the name of the club and choose the country"}
	}
	version, err := k.agrees(a)
	if err != nil {
		return err
	}
	if err := k.person(ctx, "POST", "/auth/application", map[string]string{"organisation": name, "country": a.Country, "sport": "judo", "terms": version}, nil); err != nil {
		return err
	}
	return k.refresh(ctx)
}

func (k *Keeper) agrees(a Ask) (string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.guide.me == nil {
		return "", errSignIn
	}
	if !a.Terms || k.guide.me.Terms == nil {
		return "", shiai.Problem{Text: said["terms-needed"]}
	}
	return k.guide.me.Terms.Version, nil
}

// accept is for the club that was named in the window, and no other.
func (k *Keeper) accept(ctx context.Context, a Ask) error {
	version, err := k.agrees(a)
	if err != nil {
		return err
	}
	k.mu.Lock()
	known := slices.Contains(k.guide.missing(), a.Club)
	k.mu.Unlock()
	if !known {
		return nil
	}
	err = k.person(ctx, "POST", "/tenants/"+a.Club+"/agreement", map[string]string{"version": version}, nil)
	if e := k.refresh(ctx); err == nil { // also when the text has changed: then the new one is what is asked about
		err = e
	}
	return err
}

// Agreement is the text for the page.
func (k *Keeper) Agreement(ctx context.Context, lang string) (any, error) {
	var a struct {
		Version string   `json:"version"`
		Title   string   `json:"title"`
		Points  []string `json:"points"`
		Rest    string   `json:"rest"`
		Link    string   `json:"link"`
	}
	if !slices.Contains([]string{"en", "sv", "de", "fr", "es", "fi"}, lang) {
		lang = "en"
	}
	_, err := call(ctx, k.Cloud, "GET", "/live-agreement?lang="+lang, nil, nil, &a)
	a.Link = link(a.Link)
	return a, problem(err)
}

// SameDay is one of the club's competitions on the day of this one.
type SameDay struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Entries  int    `json:"entries"`
	Clubs    int    `json:"clubs"`
	Followed bool   `json:"followed"` // shown from a hall already
	Drawn    bool   `json:"drawn"`    // run at CompDesk, and cannot be shown from here
}

// SameDays are those to choose from. Without a day there is none to ask about.
func (k *Keeper) SameDays(ctx context.Context, club string) ([]SameDay, error) {
	if !k.Saved().Extra.Online {
		return nil, shiai.Problem{Text: "The function is off"}
	}
	list, day := []SameDay{}, k.State().Day
	k.mu.Lock()
	known := slices.ContainsFunc(k.guide.mine(), func(c Club) bool { return c.ID == club })
	k.mu.Unlock()
	if day == "" || !known {
		return list, nil
	}
	err := k.person(ctx, "GET", "/tenants/"+club+"/same-day-events?day="+day, nil, &list)
	return list, problem(err)
}

// publish makes the page, ties the open file to it and sends. Before this nothing about the competition has left the computer.
func (k *Keeper) publish(ctx context.Context, a Ask) error {
	k.mu.Lock()
	k.look()
	c, club := k.contest, ""
	if i := slices.IndexFunc(k.guide.mine(), func(c Club) bool { return c.ID == a.Club }); i >= 0 {
		club = a.Club
	}
	in, had := k.guide.me != nil, k.guide.made
	k.mu.Unlock()
	switch {
	case !in:
		return errSignIn
	case club == "":
		return shiai.Problem{Text: "Choose a club"}
	case c == nil:
		return shiai.Problem{Text: "No competition is open"}
	case a.Agreed == "":
		return shiai.Problem{Text: said["agreement-needed"]}
	case !slices.Contains([]string{shiai.ChildFirst, shiai.ChildFull, shiai.ChildNone}, a.Children):
		return shiai.Problem{Text: "Not understood"}
	case a.Event != "" && a.Event != "new" && !anID.MatchString(a.Event):
		return shiai.Problem{Text: "Not understood"}
	}
	name, date := c.Same()
	ask := map[string]any{"name": eventName(name), "startsOn": nil, "timeZone": a.Zone, "matCount": min(max(c.General().Mats, 1), mostMats), "agreement": a.Agreed}
	if day := shiai.DayOf(date); day != "" {
		ask["startsOn"] = day
	}
	switch a.Event {
	case "":
	case "new":
		ask["anew"] = true
	default:
		ask["eventId"] = a.Event
	}
	// Pressed again after something went wrong further down: not one more.
	key := strings.Join([]string{club, name, date, a.Event, c.File}, "\x00")
	if had.key != key {
		var got struct{ ID string }
		if err := k.person(ctx, "POST", "/tenants/"+club+"/followed-events", ask, &got); err != nil {
			return err
		}
		if !anID.MatchString(got.ID) {
			return shiai.Problem{Text: "CompDesk could not do it"}
		}
		had = made{key, got.ID}
		k.mu.Lock()
		k.guide.made = had
		k.mu.Unlock()
	}
	event := had.id
	if !a.Take {
		if err := k.others(ctx, event); err != nil {
			return err
		}
	}
	var pg page
	if err := k.person(ctx, "GET", "/events/"+event+"/live-page", nil, &pg); err != nil {
		return err
	}
	show, age := a.Show, max(pg.ChildAge, shiai.ChildAge)
	show.Stream = pg.Agreement != nil && pg.Show.Stream
	choices, err := pg.with(map[string]any{"show": show, "children": a.Children, "childAge": age, "listed": a.Listed, "agreement": a.Agreed}, a.Look)
	if err != nil {
		return err
	}
	if err := k.person(ctx, "PUT", "/events/"+event+"/live-page", choices, &pg); err != nil {
		return err
	}
	var code struct{ Code string }
	if err := k.person(ctx, "POST", "/events/"+event+"/pairing-code", nil, &code); err != nil {
		return err
	}
	var tied struct{ Token, EventID string }
	host, _ := os.Hostname()
	if _, err := call(ctx, k.Cloud, "POST", "/devices/pair", nil, map[string]any{"code": code.Code, "name": cut("JudoShiaiGO ("+host+")", 80), "allMats": true}, &tied); err != nil {
		return err
	}
	k.mu.Lock()
	if k.Host.Contest() != c {
		k.mu.Unlock()
		return shiai.Problem{Text: "Another competition was opened meanwhile. Start again."}
	}
	k.look()
	k.guide.page, k.guide.event, k.guide.made = &pg, event, made{}
	err = k.put(pairing{Cloud: k.Cloud, Token: tied.Token, Event: event, File: c.File, Name: name, Date: date, Chosen: Chosen{Children: pg.Children, ChildAge: pg.ChildAge, Open: pg.Open, URL: link(pg.URL), Look: pg.Look, Standard: pg.Standard}})
	k.mu.Unlock()
	if err != nil {
		return shiai.Problem{Text: "Not saved", About: err.Error()}
	}
	k.again()
	if pg.Open || !pg.CanOpen { // a new club has to be approved first: all is ready, and it can be looked at
		return nil
	}
	for end := time.Now().Add(wholeAfter); ; time.Sleep(100 * time.Millisecond) {
		k.mu.Lock()
		state := k.now.State
		k.mu.Unlock()
		if state == "online" {
			return k.turn(ctx, true)
		}
		if state != "starting" || time.Now().After(end) || ctx.Err() != nil {
			return shiai.Problem{Text: "Everything has not been sent yet. Open the page when it has."}
		}
	}
}

func eventName(name string) string {
	if name = cut(strings.TrimSpace(name), 200); name == "" {
		return "JudoShiai"
	}
	return name
}

func cut(s string, most int) string {
	if r := []rune(s); len(r) > most {
		return string(r[:most])
	}
	return s
}

// others tells when another program sends the competition right now.
func (k *Keeper) others(ctx context.Context, event string) error {
	var is struct {
		Program    string    `json:"program"`
		ReceivedAt time.Time `json:"receivedAt"`
	}
	if err := k.person(ctx, "GET", "/events/"+event+"/followed", nil, &is); err != nil {
		if s := statusOf(err); s == http.StatusForbidden || s == http.StatusNotFound { // a club that waits is not told
			return nil
		}
		return err
	}
	k.mu.Lock()
	p := k.look()
	ours := p != nil && p.Event == event && k.now.State == "online"
	k.mu.Unlock()
	if ours || is.Program == "" || time.Since(is.ReceivedAt) > stillSends {
		return nil
	}
	return shiai.Problem{Text: "Another program already sends this competition", About: is.Program}
}

// children changes what is seen of the young, and how the page looks. Everyone who looks at the page gets it at once.
func (k *Keeper) children(ctx context.Context, children, look string) error {
	k.mu.Lock()
	pg, event, in := k.guide.page, k.guide.event, k.guide.me != nil
	p := k.look()
	k.mu.Unlock()
	if !in || pg == nil || p == nil || p.Event != event {
		return errSignIn
	}
	choices, err := pg.with(map[string]any{"show": pg.Show, "children": children, "childAge": pg.ChildAge, "listed": pg.Listed}, look)
	if err != nil {
		return err
	}
	var now page
	if err := k.person(ctx, "PUT", "/events/"+event+"/live-page", choices, &now); err != nil {
		return err
	}
	k.seen(&now, event)
	return nil
}

// turn opens or closes the page. Nobody signed in: the computer itself may close, and open again what it closed. All else is
// for a person.
func (k *Keeper) turn(ctx context.Context, open bool) error {
	k.mu.Lock()
	var p pairing
	if t := k.look(); t != nil {
		p = *t
	}
	other, in := k.other, k.guide.me != nil && k.guide.page != nil && k.guide.event == p.Event
	k.mu.Unlock()
	if p.Token == "" {
		return shiai.Problem{Text: "The competition has not been published"}
	}
	if open && other {
		return shiai.Problem{Text: "Is this the same competition?"}
	}
	if !in && (!open || p.Chosen.MayOpen) {
		var now Chosen
		_, err := call(ctx, p.Cloud, "POST", "/device/followed/page", bearer(p.Token), map[string]bool{"open": open}, &now)
		if err == nil {
			k.chose(p.Event, now)
			return nil
		}
		// Decided by the organiser meanwhile, or the computer was disconnected: then it takes a person.
		if s := statusOf(err); s != http.StatusConflict && s != http.StatusUnauthorized {
			return err
		}
	}
	if !in {
		return errSignIn
	}
	way := "close"
	if open {
		way = "open"
	}
	var pg page
	if err := k.person(ctx, "POST", "/events/"+p.Event+"/live-page/"+way, nil, &pg); err != nil {
		return err
	}
	k.seen(&pg, p.Event)
	return nil
}

func (k *Keeper) chose(event string, now Chosen) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if p := k.tie(); p != nil && p.Event == event {
		now.URL = link(now.URL)
		p.Chosen = now
		k.keep()
	}
	if k.guide.page != nil && k.guide.event == event {
		k.guide.page.Open = now.Open
	}
}

func (k *Keeper) same() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	p := k.look()
	if p == nil {
		return nil
	}
	p.Name, p.Date = k.contest.Same()
	k.other = false
	return k.save()
}

func (k *Keeper) take() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if p := k.look(); p != nil {
		p.Stopped, k.sender = false, nil
		k.state("starting")
		return k.save()
	}
	return nil
}
