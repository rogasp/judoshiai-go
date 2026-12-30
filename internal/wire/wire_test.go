// SPDX-License-Identifier: GPL-3.0-or-later

package wire

import (
	"bytes"
	"reflect"
	"testing"
)

func TestThereAndBack(t *testing.T) {
	in := Message{Type: TypeEditCompetitor, Sender: -1, Edit: &EditCompetitor{Operation: 32, Index: 255, Last: "Åström", Weight: 65535, ID: "T-1", EstimCategory: "U11-30"}}
	b := Encode(in)
	if bytes.Contains(b[2:len(b)-2], []byte{0xff, 0xff}) {
		t.Fatal("0xff must be escaped")
	}
	var got []Message
	var d Decoder
	for _, c := range append([]byte{1, 2, 3}, append(b, b...)...) { // noise first, one byte at a time
		d.Feed([]byte{c}, func(m Message, err error) {
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, m)
		})
	}
	if len(got) != 2 || !reflect.DeepEqual(got[1], in) {
		t.Fatalf("%+v", got)
	}
}

func TestCutsAtALetter(t *testing.T) {
	if got := Cut("ååå", 6); got != "åå" {
		t.Fatal(got)
	}
}

func FuzzDecoder(f *testing.F) {
	f.Add(Encode(Message{Type: TypeEditCompetitor, Edit: &EditCompetitor{Last: "x"}}))
	f.Fuzz(func(_ *testing.T, b []byte) { new(Decoder).Feed(b, func(Message, error) {}) })
}
