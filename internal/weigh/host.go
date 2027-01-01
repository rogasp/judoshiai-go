// SPDX-License-Identifier: GPL-3.0-or-later
// Follows JudoShiai, see NOTICE.

package weigh

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"judoshiaigo/internal/info"
	"judoshiaigo/internal/judogi"
	"judoshiaigo/internal/link"
	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/timer"
	"judoshiaigo/internal/wire"
)

// Settings belong to the computer, not to one screen.
type Settings struct {
	Node       string     `json:"node"` // JudoShiai's address, empty = look for it
	Correction Correction `json:"correction"`
	NoManual   bool       `json:"noManual"`
	Password   uint32     `json:"password"`

	// Everything JudoShiai does not have is off until the organiser turns it on. (deviation D-01)
	Search bool `json:"search"`
	// Edit lets the screens change competitors. (deviation D-116)
	Edit bool `json:"edit"`
	// Empty takes the weight away when nobody stands on the scale. (deviation D-118)
	Empty bool `json:"empty"`
	// Serial is the scale chosen last, MainSerial that of the main program.
	Serial     Serial `json:"serial"`
	MainSerial Serial `json:"mainSerial"`
	// Info is what the screens with the info board may choose from.
	Info info.Extras `json:"info"`
	// Timer is what the screens with the clocks have.
	Timer timer.Extras `json:"timer"`
	// Judogi is what the screens with the judogi control have.
	Judogi judogi.Extras `json:"judogi"`
	// Main is for the main program.
	Main shiai.Settings `json:"main"`
}

// Host holds the stations and what they share.
type Host struct {
	// Own is the address of a competition that is open in this program. It goes before any other.
	Own func() string
	// Via is the main computer that this one is connected to (deviation D-151). It goes before what was typed or found.
	Via func() string
	// Placed and Decide are for the question about a wrong category (deviation D-09), and only for a
	// competition that is open in this program. Placed tells where an athlete is, whether that is red,
	// and what to ask, nil for nothing. It is not ok when the extra function is off.
	Placed func(index int32) (in string, red bool, ask any, ok bool)
	Decide func(sender int32, ask any, to string) error

	// Desk is the physical scale at the main program.
	Desk *Cable

	dir   string
	start time.Time

	mu       sync.Mutex
	settings Settings
	changes  int64
	found    string

	// Its own lock: a station holds its lock while it reads the settings.
	stationsMu sync.Mutex
	stations   map[string]*Station

	cablesMu sync.Mutex
	cables   map[string]*Cable // by device

	wordMu sync.Mutex
	wrong  []time.Time
}

// MaxStations leaves room for the timers: JudoShiai takes 32 programs in all.
const MaxStations = 16

const keepStation = 10 * time.Minute

// NewHost reads the settings in dir. With an empty dir nothing is saved.
func NewHost(dir string) (*Host, error) {
	h := &Host{Own: func() string { return "" }, Via: func() string { return "" }, Placed: func(int32) (string, bool, any, bool) { return "", false, nil, false },
		Decide: func(int32, any, string) error { return errors.New("nothing to decide") }, dir: dir, start: time.Now(), stations: map[string]*Station{},
		cables: map[string]*Cable{}}
	h.Desk = newCable(func(string) {}, h.zero)
	if dir == "" {
		return h, nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "judoweight.json"))
	if errors.Is(err, os.ErrNotExist) {
		return h, nil
	}
	if err != nil {
		return nil, err
	}
	return h, json.Unmarshal(b, &h.settings)
}

// Settings as they are now.
func (h *Host) Settings() Settings {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.settings
}

// zero is whether an empty scale takes the weight away.
func (h *Host) zero() bool { return h.Settings().Empty }

// Change saves new settings.
func (h *Host) Change(f func(*Settings) error) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	next := h.settings
	if err := f(&next); err != nil {
		return err
	}
	if h.dir != "" {
		b, err := json.MarshalIndent(next, "", "  ")
		if err != nil {
			return err
		}
		name := filepath.Join(h.dir, "judoweight.json")
		if err := os.WriteFile(name+".new", b, 0o600); err != nil {
			return err
		}
		if err := os.Rename(name+".new", name); err != nil {
			return err
		}
	}
	h.settings = next
	h.changes++
	return nil
}

const mostWrong = 10 // passwords a minute, from all screens together

// Word tells whether a password is the right one. JudoWeight's sum is short, so nobody may try for long.
func (h *Host) Word(given string, sum uint32) bool {
	if sum == 0 {
		return true
	}
	h.wordMu.Lock()
	defer h.wordMu.Unlock()
	now := time.Now()
	for len(h.wrong) > 0 && now.Sub(h.wrong[0]) > time.Minute {
		h.wrong = h.wrong[1:]
	}
	if len(h.wrong) >= mostWrong {
		return false
	}
	if PasswordSum(given) != sum {
		h.wrong = append(h.wrong, now)
		return false
	}
	return true
}

// started keeps the numbers from Revision apart from those of an earlier run.
var started = time.Now().UnixMilli()

// Revision is another number each time the settings have changed, so that open pages fetch them again.
func (h *Host) Revision() int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return started + h.changes
}

// Correct uses the scale correction table.
func (h *Host) Correct(grams int) int { return h.Settings().Correction.Correct(grams) }

// Found tells where JudoShiai answered on the network.
func (h *Host) Found(ip string) {
	if h.Own() != "" { // most likely we heard ourselves
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.found = ip
}

func (h *Host) address() string {
	if own := h.Own(); own != "" {
		return own
	}
	if via := h.Via(); via != "" {
		return via
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.settings.Node != "" {
		return link.WithPort(h.settings.Node)
	}
	return link.WithPort(h.found)
}

// Address is where JudoShiai is, as far as we know.
func (h *Host) Address() string { return h.address() }

// Station gives the station with this name, a new one if needed. Nil when there are too many.
func (h *Host) Station(name string) *Station {
	h.stationsMu.Lock()
	defer h.stationsMu.Unlock()
	if s := h.stations[name]; s != nil {
		return s
	}
	for k, s := range h.stations {
		if s.idle(keepStation) {
			s.stop()
			h.use(s.cable, false, Serial{})
			delete(h.stations, k)
		}
	}
	if len(h.stations) >= MaxStations {
		return nil
	}
	s := newStation(h)
	h.stations[name] = s
	return s
}

// Log writes each weight sent to a file, as JudoWeight does.
func (h *Host) Log(m wire.EditCompetitor) {
	if h.dir == "" {
		return
	}
	name := filepath.Join(h.dir, "judoweight_"+h.start.Format("20060102_150405")+".log")
	f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		logError("log", err)
		return
	}
	defer f.Close()
	_, err = f.WriteString(time.Now().Format("15:04:05 ") + logLine(m) + "\n")
	logError("log", err)
}
