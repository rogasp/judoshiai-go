// SPDX-License-Identifier: GPL-3.0-or-later

package several

import (
	"sync"
	"time"
)

var once sync.Once

// Hurry makes all the waiting short, for the tests. Call it before the first New.
func Hurry() {
	once.Do(func() {
		hold, silent, retry, looking, quick = 200*time.Millisecond, 1500*time.Millisecond, 50*time.Millisecond, 150*time.Millisecond, 700*time.Millisecond
	})
}
