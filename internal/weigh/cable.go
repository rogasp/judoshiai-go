// SPDX-License-Identifier: GPL-3.0-or-later
// Follows common/serial.c in JudoShiai, see NOTICE.

package weigh

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"judoshiaigo/internal/serial"
)

// Bauds are the speeds to choose from, in the order of the dialog.
var Bauds = [...]int{1200, 9600, 19200, 38400, 115200}

// Serial is what the dialog Serial Communication sets, apart from In Use, which is never saved.
type Serial struct {
	Device string `json:"device"`
	Baud   int    `json:"baud"` // a place in Bauds
	Type   int    `json:"type"`
}

func (s Serial) ok() bool {
	return serial.Valid(s.Device) && s.Baud >= 0 && s.Baud < len(Bauds) && s.Type >= ScaleNormal && s.Type <= ScaleMyWeight
}

// The states of a cable. JudoWeight says nothing when a port cannot be opened. (deviation D-111)
const (
	cableOff     = ""
	cableWait    = "wait"
	cableOn      = "ok"
	cableMissing = "missing"
	cableDenied  = "denied"
	cableOther   = "other"
	cableTaken   = "taken" // another screen uses the port now
)

// Cable is the physical scale, as one screen or the main program sees it.
type Cable struct {
	got  func(weight string) // called for each weight, without any lock held
	zero func() bool         // whether an empty scale takes the weight away
	open func(name string, baud int) (serial.Port, error)

	mu    sync.Mutex
	view  CableView
	stop  context.CancelFunc // nil when it is not in use
	done  chan struct{}
	watch map[chan struct{}]bool
}

// CableView is what there is to show.
type CableView struct {
	State   string `json:"state"`
	Device  string `json:"device"`
	Weight  string `json:"weight"`
	Reading int    `json:"reading"` // goes up with each weight, also when it is the same again
}

func newCable(got func(string), zero func() bool) *Cable {
	return &Cable{got: got, zero: zero, open: serial.Open, view: CableView{Weight: "---"}, watch: map[chan struct{}]bool{}}
}

// View is how it is now.
func (c *Cable) View() CableView {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.view
}

// Used is the tick In Use.
func (c *Cable) Used() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stop != nil
}

// Watch gives a channel that gets a signal at every change.
func (c *Cable) Watch() (<-chan struct{}, func()) {
	w := make(chan struct{}, 1)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.watch[w] = true
	return w, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		delete(c.watch, w)
	}
}

func (c *Cable) tell() {
	for w := range c.watch {
		select {
		case w <- struct{}{}:
		default:
		}
	}
}

// off closes the port and waits until it is closed, so that it can be opened again at once.
func (c *Cable) off(state string) {
	c.mu.Lock()
	stop, done := c.stop, c.done
	c.stop = nil
	if stop != nil {
		stop()
		c.view.Weight = "---"
	}
	c.view.State = state
	c.tell()
	c.mu.Unlock()
	if stop != nil {
		<-done
	}
}

// use starts reading, or stops. Each screen chooses for itself, as each JudoWeight does, and a port
// has one reader: the last one who asks. (deviation D-110)
func (h *Host) use(c *Cable, on bool, s Serial) {
	h.cablesMu.Lock()
	defer h.cablesMu.Unlock()
	c.off(cableOff)
	for d, o := range h.cables {
		if o == c {
			delete(h.cables, d)
		}
	}
	if !on {
		return
	}
	key := strings.TrimPrefix(s.Device, `\\.\`)
	if !strings.HasPrefix(key, "/") {
		key = strings.ToUpper(key)
	}
	if o := h.cables[key]; o != nil {
		o.off(cableTaken)
	}
	h.cables[key] = c
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	c.mu.Lock()
	c.stop, c.done = stop, done
	c.view.State, c.view.Device = cableWait, s.Device
	c.tell()
	c.mu.Unlock()
	go func() {
		defer close(done)
		c.run(ctx, s)
	}()
}

// run keeps the port open. JudoWeight never opens it again after the cable has been out, and uses a
// whole processor until it is closed.
func (c *Cable) run(ctx context.Context, s Serial) {
	say := func(state string) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if ctx.Err() == nil && c.view.State != state {
			c.view.State, c.view.Weight = state, "---"
			c.tell()
		}
	}
	for ctx.Err() == nil {
		p, err := c.open(s.Device, Bauds[s.Baud])
		switch {
		case err == nil:
			say(cableOn)
			c.read(ctx, p, s.Type)
			p.Close()
			say(cableMissing)
		case errors.Is(err, serial.ErrMissing):
			say(cableMissing)
		case errors.Is(err, serial.ErrDenied):
			say(cableDenied)
		default:
			say(cableOther)
		}
		select {
		case <-ctx.Done():
		case <-time.After(500 * time.Millisecond):
		}
	}
}

// read goes on until the port is closed or the cable is out.
func (c *Cable) read(ctx context.Context, p serial.Port, kind int) {
	r, asked, buf := ScaleReader{Kind: kind}, int64(0), make([]byte, 31)
	for ctx.Err() == nil {
		n, err := p.Read(buf)
		if err != nil {
			return
		}
		var say byte
		for _, b := range buf[:n] {
			grams, ok, reply := r.Read(b)
			if ok {
				c.weight(ctx, Text(grams))
			}
			if r.Empty && c.zero() { // deviation D-118
				c.empty(ctx)
			}
			if say == 0 {
				say = reply
			}
		}
		if now := time.Now().Unix(); say == 0 && now != asked {
			say, asked = r.Ask(), now
		}
		if say != 0 && p.Write(say) != nil {
			return
		}
	}
}

func (c *Cable) weight(ctx context.Context, w string) {
	c.mu.Lock()
	if ctx.Err() != nil {
		c.mu.Unlock()
		return
	}
	c.view.Weight = w
	c.view.Reading++
	c.tell()
	c.mu.Unlock()
	c.got(w)
}

// empty is when nobody stands on the scale any more. What is already in the field Weight stays there.
func (c *Cable) empty(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ctx.Err() == nil && c.view.Weight != "---" {
		c.view.Weight = "---"
		c.tell()
	}
}

var errDevice = errors.New("device")

// UseMain is the dialog in the main program.
func (h *Host) UseMain(on bool, s Serial) error {
	return h.useAnd(h.Desk, on, s, func(x *Settings) { x.MainSerial = s })
}

// UseScale is the dialog on the page for one scale.
func (s *Station) UseScale(on bool, c Serial) error {
	return s.host.useAnd(s.cable, on, c, func(x *Settings) { x.Serial = c })
}

func (h *Host) useAnd(c *Cable, on bool, s Serial, save func(*Settings)) error {
	s.Device = strings.TrimSpace(s.Device)
	if !s.ok() {
		return errDevice
	}
	if err := h.Change(func(x *Settings) error { save(x); return nil }); err != nil {
		return err
	}
	h.use(c, on, s)
	return h.Change(func(*Settings) error { return nil }) // open pages hear of it
}
