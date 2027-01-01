// SPDX-License-Identifier: GPL-3.0-or-later
// Follows JudoShiai, see NOTICE.

// Package wire is how the JudoShiai programs talk to their main program: message format 5, used by
// every release from 4.3.1 to 4.4.2. See common/comm.h and common/protocol.c in JudoShiai.
package wire

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"unicode/utf8"
)

const (
	Version = 5
	Port    = 2310

	TypeDummy          = 7
	TypeMatchInfo      = 8
	TypeNameInfo       = 9
	TypeNameReq        = 10
	TypeAllReq         = 11
	TypeEditCompetitor = 14
	TypeMatches        = 16
	TypeLookup         = 20
	TypeSettingsReq    = 23
	TypeSettings       = 24

	AppShiai  = 1
	AppInfo   = 3
	AppWeight = 4
	AppJudogi = 5
)

// What an EditCompetitor message asks for or tells.
const (
	OpGet       = 0
	OpSet       = 1
	OpSetWeight = 2
	OpGetByID   = 8
	OpSetJudogi = 16
	OpConfirm   = 32
)

// Bits in EditCompetitor.Deleted. The field holds more than these: change only what is meant.
// In EditCompetitor.MatchFlags the judogi bits are about the next match.
const (
	HansokuMake = 0x02
	JudogiOK    = 0x20
	JudogiNOK   = 0x40
	Male        = 0x80
	Female      = 0x100
)

const (
	esc     = 0xff
	ff      = 0xfe
	begin   = 0xfd
	end     = 0xfc
	maxSize = 2048
)

// EditCompetitor is one athlete, in the order of the fields on the wire.
type EditCompetitor struct {
	Operation, Index                 int32
	Last, First                      string
	BirthYear                        int32
	Club, RegCategory                string
	Belt, Weight, Visible            int32
	Category                         string
	Deleted                          int32
	Country, ID                      string
	Seeding, ClubSeeding, MatchFlags int32
	Comment, CoachID, BeltStr        string
	EstimCategory                    string
}

// Message is one decoded message. Edit is set when Type is TypeEditCompetitor, App for TypeDummy.
type Message struct {
	Type   byte
	Sender int32
	App    int32
	Mat    int32 // TypeDummy from a timer, TypeAck
	Edit   *EditCompetitor
	Lookup *Lookup

	Matches []Match // TypeMatchInfo has one, TypeMatches eleven
	Name    *Name   // TypeNameInfo; only Index for TypeNameReq
	Alpha   bool    // TypeSettings: the mats are called A, B, C

	Next   *NextMatch
	Result *Result
	Cancel *CancelRest
	Label  *Label
}

// Bits in Match.Flags and NextMatch.Flags: what the match decides, and the judogi of the first and the second.
const (
	SemifinalA = 0x0020
	SemifinalB = 0x0040
	BronzeA    = 0x0080
	BronzeB    = 0x0100
	Gold       = 0x0200
	Silver     = 0x0400
	Judogi1OK  = 0x0800
	Judogi1NOK = 0x1000
	Judogi2OK  = 0x2000
	Judogi2NOK = 0x4000
)

// Match is one row on the info board. Position 0 is the match that ended last, with the winner in Blue.
type Match struct {
	Tatami, Position, Category, Number, Blue, White, Flags, Rest, Round int32
}

func (m *Match) fields(num func(*int32)) {
	for _, v := range []*int32{&m.Tatami, &m.Position, &m.Category, &m.Number, &m.Blue, &m.White, &m.Flags, &m.Rest, &m.Round} {
		num(v)
	}
}

// Name is the name of an athlete, or of a category in Last.
type Name struct {
	Index             int32
	Last, First, Club string
}

const longName = 64

// Hits is the most athletes JudoShiai answers with.
const Hits = 8

// NameSize is the room for the name in a lookup, its ending zero included.
const NameSize = 16

const fullSize = 80

// Lookup asks for athletes whose last name starts with Name, and brings the answer.
type Lookup struct {
	Name string
	Hits []Hit
}

// Hit is one athlete found: "Last, First, Club/Country, Category". Cut when it did not all fit.
type Hit struct {
	Index int32
	Full  string
	Cut   bool
}

// field visits every field once, so writing and reading cannot disagree about the order.
func (e *EditCompetitor) fields(num func(*int32), text func(*string, int)) {
	num(&e.Operation)
	num(&e.Index)
	text(&e.Last, 32)
	text(&e.First, 32)
	num(&e.BirthYear)
	text(&e.Club, 32)
	text(&e.RegCategory, 20)
	num(&e.Belt)
	num(&e.Weight)
	num(&e.Visible)
	text(&e.Category, 20)
	num(&e.Deleted)
	text(&e.Country, 20)
	text(&e.ID, 20)
	num(&e.Seeding)
	num(&e.ClubSeeding)
	num(&e.MatchFlags)
	text(&e.Comment, 20)
	text(&e.CoachID, 20)
	text(&e.BeltStr, 16)
	text(&e.EstimCategory, 20)
}

// Cut shortens a text to fit a field with its ending zero, at a whole character.
func Cut(s string, size int) string {
	if len(s) < size {
		return s
	}
	n := size - 1
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// Same is how the other side reads this: long texts are cut.
func Same(e EditCompetitor) (out EditCompetitor, err error) {
	err = errors.New("nothing")
	var d Decoder
	d.Feed(Encode(Message{Type: TypeEditCompetitor, Edit: &e}), func(m Message, wrong error) {
		if err = wrong; err == nil {
			out = *m.Edit
		}
	})
	return
}

// Atoi reads a number as C does: as far as it goes, and 0 when there is none.
func Atoi(s string) int32 {
	n := 0
	if n < len(s) && (s[n] == '-' || s[n] == '+') {
		n++
	}
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	v, _ := strconv.Atoi(s[:n])
	return int32(v) //nolint:gosec // as C does
}

// Encode makes the bytes to send, framed.
func Encode(m Message) []byte {
	raw := []byte{Version, m.Type, 0, 0}
	raw = binary.BigEndian.AppendUint32(raw, uint32(m.Sender))
	num := func(v *int32) { raw = binary.BigEndian.AppendUint32(raw, uint32(*v)) }
	one := func(v *byte) { raw = append(raw, *v) }
	text := func(s *string, size int) {
		b := make([]byte, size)
		copy(b, Cut(*s, size))
		raw = append(raw, b...)
	}
	switch {
	case m.Next != nil:
		n := *m.Next
		n.fields(num, one, text)
	case m.Result != nil:
		r := *m.Result
		r.fields(num, one)
	case m.Cancel != nil:
		c := *m.Cancel
		c.fields(num)
	case m.Label != nil:
		raw = append(raw, m.Label.encode()...)
	case m.Type == TypeAck:
		num(&m.Mat)
	case m.Type == TypeDummy:
		raw = binary.BigEndian.AppendUint32(raw, uint32(m.App))
		raw = binary.BigEndian.AppendUint32(raw, uint32(m.Mat))
	case m.Type == TypeNameReq && m.Name != nil:
		raw = binary.BigEndian.AppendUint32(raw, uint32(m.Name.Index))
	case m.Type == TypeNameInfo && m.Name != nil:
		raw = binary.BigEndian.AppendUint32(raw, uint32(m.Name.Index))
		for _, s := range []string{m.Name.Last, m.Name.First, m.Name.Club} {
			b := make([]byte, longName)
			copy(b, Cut(s, longName))
			raw = append(raw, b...)
		}
	case m.Type == TypeMatches || m.Type == TypeMatchInfo:
		for _, x := range m.Matches {
			x.fields(num)
		}
	case m.Type == TypeSettings:
		raw = binary.BigEndian.AppendUint32(raw, map[bool]uint32{true: 1}[m.Alpha])
	case m.Type == TypeLookup && m.Lookup != nil:
		// Only the name. With the empty room for the answer after it, as JudoShiai's own code would
		// send it, the message does not fit JudoShiai's 512 bytes for each connection and the answer
		// is empty.
		b := make([]byte, NameSize)
		copy(b, Cut(m.Lookup.Name, NameSize))
		raw = append(raw, b...)
	case m.Type == TypeEditCompetitor && m.Edit != nil:
		e := *m.Edit
		e.fields(num, text)
	}
	return frame(raw)
}

// EncodeAnswer makes JudoShiai's answer to a lookup, for the made-up competition.
func EncodeAnswer(sender int32, l Lookup) []byte {
	raw := []byte{Version, TypeLookup, 0, 0}
	raw = binary.BigEndian.AppendUint32(raw, uint32(sender))
	name := make([]byte, NameSize)
	copy(name, Cut(l.Name, NameSize))
	raw = append(raw, name...)
	for i := range Hits {
		b := make([]byte, 4+fullSize)
		if i < len(l.Hits) {
			binary.BigEndian.PutUint32(b, uint32(l.Hits[i].Index))
			copy(b[4:], Cut(l.Hits[i].Full, fullSize))
		}
		raw = append(raw, b...)
	}
	return frame(raw)
}

func frame(raw []byte) []byte {
	binary.BigEndian.PutUint16(raw[2:], uint16(len(raw)))
	out := []byte{esc, begin}
	for _, c := range raw {
		if out = append(out, c); c == esc {
			out = append(out, ff)
		}
	}
	return append(out, esc, end)
}

// ErrVersion means the other program speaks a message format this one does not know.
var ErrVersion = errors.New("unknown message format")

func decode(raw []byte) (Message, error) {
	if len(raw) < 8 {
		return Message{}, errors.New("message too short")
	}
	if raw[0] != Version {
		return Message{}, fmt.Errorf("%w: %d", ErrVersion, raw[0])
	}
	m := Message{Type: raw[1], Sender: int32(binary.BigEndian.Uint32(raw[4:]))}
	rest, short := raw[8:], false
	take := func(n int) []byte {
		if len(rest) < n {
			short = true
			return make([]byte, n)
		}
		b := rest[:n]
		rest = rest[n:]
		return b
	}
	clean := func(b []byte) string {
		for i, c := range b {
			if c == 0 {
				b = b[:i]
				break
			}
		}
		for len(b) > 0 && !utf8.Valid(b) { // JudoShiai can cut inside a letter
			b = b[:len(b)-1]
		}
		return string(b)
	}
	str := func(size int) string { return clean(take(size)) }
	text := func(s *string, size int) { *s = str(size) }
	one := func(v *byte) { *v = take(1)[0] }
	num := func(v *int32) { *v = int32(binary.BigEndian.Uint32(take(4))) }
	switch m.Type {
	case TypeDummy:
		num(&m.App)
		if len(rest) >= 4 {
			num(&m.Mat)
		}
	case TypeAck:
		num(&m.Mat)
	case TypeNextMatch:
		m.Next = &NextMatch{}
		m.Next.fields(num, one, text)
	case TypeResult:
		m.Result = &Result{}
		m.Result.fields(num, one)
	case TypeCancelRest:
		m.Cancel = &CancelRest{}
		m.Cancel.fields(num)
	case TypeLabel:
		m.Label = decodeLabel(take(labelUnion+labelLooks+12), clean)
	case TypeEditCompetitor:
		m.Edit = &EditCompetitor{}
		m.Edit.fields(num, text)
	case TypeMatchInfo, TypeMatches:
		for range map[byte]int{TypeMatchInfo: 1, TypeMatches: 11}[m.Type] {
			var x Match
			x.fields(num)
			m.Matches = append(m.Matches, x)
		}
	case TypeNameReq:
		m.Name = &Name{}
		num(&m.Name.Index)
	case TypeNameInfo:
		m.Name = &Name{}
		num(&m.Name.Index)
		m.Name.Last, m.Name.First, m.Name.Club = str(longName), str(longName), str(longName)
	case TypeSettings:
		var v int32
		num(&v)
		m.Alpha = v != 0
	case TypeLookup:
		m.Lookup = &Lookup{Name: str(NameSize)}
		for i := 0; i < Hits && len(rest) > 0; i++ {
			var h Hit
			num(&h.Index)
			h.Full = str(fullSize)
			h.Cut = len(h.Full) > fullSize-6 // a letter can take four bytes
			if h.Index != 0 {
				m.Lookup.Hits = append(m.Lookup.Hits, h)
			}
		}
	}
	if short {
		return Message{}, errors.New("message too short")
	}
	return m, nil
}

// Decoder puts messages together from a stream that can be cut anywhere.
type Decoder struct {
	buf    []byte
	in     bool
	escape bool
}

// Feed takes the next bytes and calls got for every whole message.
func (d *Decoder) Feed(p []byte, got func(Message, error)) {
	for _, c := range p {
		switch {
		case d.escape:
			d.escape = false
			switch c {
			case ff:
				d.add(esc)
			case begin:
				d.buf, d.in = d.buf[:0], true
			case end:
				if d.in {
					got(decode(d.buf))
				}
				d.in = false
			}
		case c == esc:
			d.escape = true
		default:
			d.add(c)
		}
	}
}

func (d *Decoder) add(c byte) {
	if !d.in {
		return
	}
	if len(d.buf) >= maxSize {
		d.in = false
		return
	}
	d.buf = append(d.buf, c)
}
