// SPDX-License-Identifier: GPL-3.0-or-later

package several

import "time"

// Hurry makes all the waiting short, for the tests.
func Hurry(t interface{ Helper() }) {
	t.Helper()
	hold, silent, retry, looking, quick = 200*time.Millisecond, 900*time.Millisecond, 50*time.Millisecond, 150*time.Millisecond, 400*time.Millisecond
}
