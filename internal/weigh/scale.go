// SPDX-License-Identifier: GPL-3.0-or-later
// Follows JudoShiai, see NOTICE.
// Follows common/serial.c.

package weigh

// The kinds of scale JudoWeight knows.
const (
	ScaleNormal = iota
	ScaleStathmos
	ScaleAP1
	ScaleMyWeight
)

// ScaleReader puts a weight together from what a scale sends, one character at a time.
type ScaleReader struct {
	Kind            int
	weight, decimal int
}

// Read takes one character. A weight is returned when a whole one has come; reply is a character to
// send back, 0 for none.
func (s *ScaleReader) Read(c byte) (weight int, ok bool, reply byte) {
	digit := int(c) - '0'
	switch {
	case c == '.' || c == ',':
		s.decimal = 1
	case s.Kind == ScaleAP1 && c == 0x06:
		return 0, false, 0x11
	case digit < 0 || digit > 9:
		if s.done(c) {
			weight, ok = s.weight, s.weight > 5000 && s.weight < 300000
			s.weight, s.decimal = 0, 0
			if !ok {
				weight = 0
			}
		}
	case s.weight > 1e7: // noise on the line
	case s.Kind == ScaleStathmos:
		s.weight = 10*s.weight + digit
	case s.decimal == 0:
		s.weight = 10*s.weight + 1000*digit
	default:
		if s.decimal <= 3 {
			s.weight += [...]int{0, 100, 10, 1}[s.decimal] * digit
		}
		s.decimal++
	}
	return weight, ok, 0
}

func (s *ScaleReader) done(c byte) bool {
	switch s.Kind {
	case ScaleNormal:
		return c == '\r'
	case ScaleStathmos:
		return c == 0x1e
	case ScaleAP1:
		return c == 'k' || c == 0x04 || c == 0x03
	case ScaleMyWeight:
		return c == 'k' || c == '\r'
	}
	return false
}

// Ask is the character that makes the scale say its weight, sent once a second. 0 for none.
func (s *ScaleReader) Ask() byte {
	switch s.Kind {
	case ScaleStathmos, ScaleAP1:
		return 0x05
	case ScaleMyWeight:
		return 0x0d
	}
	return 0
}
