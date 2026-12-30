// SPDX-License-Identifier: GPL-3.0-or-later
// Follows JudoShiai, Copyright 2006-2023 Hannu Jokinen.

// Package wire is how the JudoShiai programs talk to their main program: message format 5, used by
// every release from 4.3.1 to 4.4.2. See common/comm.h and common/protocol.c in JudoShiai.
package wire

import (
	"encoding/binary"
	"errors"
	"fmt"
	"unicode/utf8"
)

const (
	Version = 5
	Port    = 2310

	TypeDummy          = 7
	TypeEditCompetitor = 14
	TypeLookup         = 20

	AppShiai  = 1
	AppWeight = 4
)

// What an EditCompetitor message asks for or tells.
const (
	OpGet       = 0
	OpSetWeight = 2
	OpGetByID   = 8
	OpConfirm   = 32
)

// Bits in EditCompetitor.Deleted. The field also holds gender and more: change only these two.
const (
	JudogiOK  = 0x20
	JudogiNOK = 0x40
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
	Edit   *EditCompetitor
	Lookup *Lookup
}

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

// Encode makes the bytes to send, framed.
func Encode(m Message) []byte {
	raw := []byte{Version, m.Type, 0, 0}
	raw = binary.BigEndian.AppendUint32(raw, uint32(m.Sender))
	switch {
	case m.Type == TypeDummy:
		raw = binary.BigEndian.AppendUint32(raw, uint32(m.App))
		raw = binary.BigEndian.AppendUint32(raw, 0)
	case m.Type == TypeLookup && m.Lookup != nil:
		// Only the name. With the empty room for the answer after it, as JudoShiai's own code would
		// send it, the message does not fit JudoShiai's 512 bytes for each connection and the answer
		// is empty.
		b := make([]byte, NameSize)
		copy(b, Cut(m.Lookup.Name, NameSize))
		raw = append(raw, b...)
	case m.Type == TypeEditCompetitor && m.Edit != nil:
		e := *m.Edit
		e.fields(
			func(v *int32) { raw = binary.BigEndian.AppendUint32(raw, uint32(*v)) },
			func(s *string, size int) {
				b := make([]byte, size)
				copy(b, Cut(*s, size))
				raw = append(raw, b...)
			})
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
	str := func(size int) string {
		b := take(size)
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
	num := func(v *int32) { *v = int32(binary.BigEndian.Uint32(take(4))) }
	switch m.Type {
	case TypeDummy:
		num(&m.App)
	case TypeEditCompetitor:
		m.Edit = &EditCompetitor{}
		m.Edit.fields(num, func(s *string, size int) { *s = str(size) })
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
