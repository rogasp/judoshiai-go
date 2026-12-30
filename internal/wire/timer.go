// SPDX-License-Identifier: GPL-3.0-or-later
// Follows common/comm.h and common/protocol.c in JudoShiai, Copyright 2006-2026 Hannu Jokinen.

package wire

import (
	"encoding/binary"
	"math"
)

const (
	// LabelPort is where a JudoTimer tells its second displays what it shows.
	LabelPort = 2312

	TypeNextMatch  = 1
	TypeResult     = 2
	TypeAck        = 3
	TypeCancelRest = 12
	TypeLabel      = 13

	AppTimer = 2
)

// NextMatch is the match a mat should have, and the one after it. The names are "last\tfirst\tcountry\tclub".
type NextMatch struct {
	Tatami    int32  `json:"tatami"`
	Category  int32  `json:"category"`
	Number    int32  `json:"number"`
	Minutes   int32  `json:"minutes"` // not zero: the times below count. Holds the rest flags too.
	MatchTime int32  `json:"matchTime"`
	GSTime    int32  `json:"gsTime"`
	RepTime   int32  `json:"repTime"`
	RestTime  int32  `json:"restTime"`
	Ippon     byte   `json:"ippon"` // seconds of holding
	Wazaari   byte   `json:"wazaari"`
	Yuko      byte   `json:"yuko"`
	Koka      byte   `json:"-"`
	Cat1      string `json:"cat1"`
	Blue1     string `json:"blue1"`
	White1    string `json:"white1"`
	Cat2      string `json:"cat2"`
	Blue2     string `json:"blue2"`
	White2    string `json:"white2"`
	Flags     int32  `json:"flags"`
	Round     int32  `json:"round"`
	Layout    string `json:"-"`
}

func (n *NextMatch) fields(num func(*int32), one func(*byte), text func(*string, int)) {
	for _, v := range []*int32{&n.Tatami, &n.Category, &n.Number, &n.Minutes, &n.MatchTime, &n.GSTime, &n.RepTime, &n.RestTime} {
		num(v)
	}
	for _, v := range []*byte{&n.Ippon, &n.Wazaari, &n.Yuko, &n.Koka} {
		one(v)
	}
	for _, p := range []struct{ cat, blue, white *string }{{&n.Cat1, &n.Blue1, &n.White1}, {&n.Cat2, &n.Blue2, &n.White2}} {
		text(p.cat, 32)
		text(p.blue, 64)
		text(p.white, 64)
	}
	num(&n.Flags)
	num(&n.Round)
	text(&n.Layout, 8)
}

// Result is how a match ended. Blue is the one named first, who has the white judogi.
type Result struct {
	Tatami       int32 `json:"tatami"`
	Category     int32 `json:"category"`
	Number       int32 `json:"number"`
	Seconds      int32 `json:"seconds"`
	BlueScore    int32 `json:"blueScore"` // ippon<<16 | wazaari<<12 | yuko<<8 | shido
	WhiteScore   int32 `json:"whiteScore"`
	BlueVote     byte  `json:"blueVote"`
	WhiteVote    byte  `json:"whiteVote"`
	BlueHansoku  byte  `json:"blueHansoku"`
	WhiteHansoku byte  `json:"whiteHansoku"`
	Legend       int32 `json:"legend"` // 0x100: golden score
}

func (r *Result) fields(num func(*int32), one func(*byte)) {
	for _, v := range []*int32{&r.Tatami, &r.Category, &r.Number, &r.Seconds, &r.BlueScore, &r.WhiteScore} {
		num(v)
	}
	for _, v := range []*byte{&r.BlueVote, &r.WhiteVote, &r.BlueHansoku, &r.WhiteHansoku} {
		one(v)
	}
	num(&r.Legend)
}

// CancelRest tells that the rest before a match was cut short.
type CancelRest struct{ Category, Number, Blue, White int32 }

func (c *CancelRest) fields(num func(*int32)) {
	for _, v := range []*int32{&c.Category, &c.Number, &c.Blue, &c.White} {
		num(v)
	}
}

// What a label is about.
const (
	LabelComment          = 31
	LabelStartBig         = 128
	LabelStopBig          = 129
	LabelStartCompetitors = 131
	LabelStopCompetitors  = 132
	LabelStartWinner      = 133
	LabelStopWinner       = 134
	LabelLastNames        = 135
	LabelMessage          = 136
	LabelScore            = 137
	LabelPoints           = 138
	LabelHold             = 139
	LabelTime             = 140
	LabelHoldColour       = 141
	LabelRunColour        = 142
)

// Label is one thing a JudoTimer tells its second displays. Which fields count depends on Num.
type Label struct {
	Num, XAlign, Round int32
	Text, Text2, Text3 string    // comment, big, competitors, winner, last names
	Winner             byte      // LabelStartWinner: 1 the first, 2 the second
	Names              [6]string // LabelMessage: category, first, second, and the same for the next match
	Numbers            [10]int32 // the kinds with numbers; for LabelPoints five for each
}

const (
	labelUnion = 208
	labelLooks = 88 // place, size and colours: eleven doubles, as the sender's processor writes them
)

var nameSizes = [6]int{8, 48, 48, 8, 48, 48}

func (l *Label) encode() []byte {
	b := make([]byte, labelUnion+labelLooks)
	put := func(at, size int, s string) { copy(b[at:at+size], Cut(s, size)) }
	switch l.Num {
	case LabelMessage:
		at := 0
		for i, size := range nameSizes {
			put(at, size, l.Names[i])
			at += size
		}
	case LabelPoints, LabelHold, LabelTime, LabelHoldColour, LabelRunColour:
		for i, v := range l.Numbers {
			binary.BigEndian.PutUint32(b[4*i:], uint32(v))
		}
	default:
		put(64, 64, l.Text)
		put(128, 64, l.Text2)
		put(192, 16, l.Text3)
		if l.Num == LabelStartWinner {
			b[192] = l.Winner
		}
	}
	if l.Num == LabelComment { // white on black
		for i := range 3 {
			binary.LittleEndian.PutUint64(b[labelUnion+8*(4+i):], math.Float64bits(65535.0/65536))
		}
	}
	for _, v := range []int32{l.Num, l.XAlign, l.Round} {
		b = binary.BigEndian.AppendUint32(b, uint32(v))
	}
	return b
}

func decodeLabel(b []byte, str func([]byte) string) *Label {
	l := &Label{}
	for i, v := range []*int32{&l.Num, &l.XAlign, &l.Round} {
		*v = int32(binary.BigEndian.Uint32(b[labelUnion+labelLooks+4*i:]))
	}
	switch l.Num {
	case LabelMessage:
		at := 0
		for i, size := range nameSizes {
			l.Names[i] = str(b[at : at+size])
			at += size
		}
	case LabelPoints, LabelHold, LabelTime, LabelHoldColour, LabelRunColour:
		for i := range l.Numbers {
			l.Numbers[i] = int32(binary.BigEndian.Uint32(b[4*i:]))
		}
	default:
		l.Text, l.Text2 = str(b[64:128]), str(b[128:192])
		if l.Num == LabelStartWinner {
			l.Winner = b[192]
		} else {
			l.Text3 = str(b[192:208])
		}
	}
	return l
}
