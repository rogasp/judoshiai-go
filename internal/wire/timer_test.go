// SPDX-License-Identifier: GPL-3.0-or-later

package wire

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// recorded is what the real programs sent, with made-up names.
func recorded(t *testing.T, name string) []byte {
	t.Helper()
	f, err := os.Open("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var all []byte
	s := bufio.NewScanner(f)
	s.Buffer(nil, 1<<20)
	for s.Scan() {
		var row [2]any
		if err := json.Unmarshal(s.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		b, err := hex.DecodeString(row[1].(string))
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, b...)
	}
	return all
}

// Every message the real programs sent is understood, and written again it is the same bytes.
func TestTimerSameBytes(t *testing.T) {
	for name, least := range map[string]int{"judotimer.jsonl": 150, "judotimer-golden.jsonl": 60, "judoshiai-to-timer.jsonl": 9} {
		in := recorded(t, name)
		var out []byte
		var d Decoder
		kinds := map[int32]int{}
		n := 0
		d.Feed(in, func(m Message, err error) {
			if err != nil {
				t.Fatalf("%s: message %d: %v", name, n, err)
			}
			n++
			if m.Label != nil {
				kinds[m.Label.Num]++
			}
			if m.Type != TypeSettings { // JudoShiai puts more into its settings than we read
				out = append(out, Encode(m)...)
				return
			}
			in = in[bytes.Index(in[2:], []byte{esc, begin})+2:]
		})
		if whole := bytes.LastIndex(in, []byte{esc, end}) + 2; n < least || !bytes.Equal(out, in[:whole]) {
			for i := range out {
				if i >= len(in) || out[i] != in[i] {
					t.Errorf("%s: %d messages, first difference at byte %d", name, n, i)
					break
				}
			}
			t.Errorf("%s: %d messages, %d bytes against %d", name, n, len(out), whole)
		}
		t.Log(name, n, kinds)
	}
}

func TestResultAndHello(t *testing.T) {
	want := Result{Tatami: 2, Category: 10001, Number: 7, Seconds: 95, BlueScore: 0x11200, WhiteScore: 3, WhiteVote: 1, BlueHansoku: 1, Legend: 0x104}
	b := Encode(Message{Type: TypeResult, Sender: 2, Result: &want})
	if len(b) != 2+8+7*4+4+2 {
		t.Error("length", len(b))
	}
	var d Decoder
	d.Feed(append(b, Encode(Message{Type: TypeDummy, App: AppTimer, Mat: 3})...), func(m Message, err error) {
		if err != nil || m.Result != nil && *m.Result != want || m.Result == nil && (m.App != AppTimer || m.Mat != 3) {
			t.Error(m, err)
		}
	})
}
