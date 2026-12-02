// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build race

package atomic

// swap128 is a load and compare-and-swap loop in race builds, because TSan
// has no 128-bit exchange for Go.
func swap128(addr *[2]uint64, new1, new2 uint64) (old1, old2 uint64) {
	for {
		old1, old2 = load128(addr)
		if cas128(addr, old1, old2, new1, new2) {
			return
		}
	}
}
