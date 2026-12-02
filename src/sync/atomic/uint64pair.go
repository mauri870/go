// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package atomic

import (
	iatomic "internal/runtime/atomic"
	_ "unsafe" // for linkname
)

// A Uint64Pair is an atomic pair of uint64 values.
// The zero value is a pair of zeros.
//
// Uint64Pair must not be copied after first use.
type Uint64Pair struct {
	v iatomic.Uint64Pair
}

//go:nosplit
func (x *Uint64Pair) addr() *[2]uint64 {
	return x.v.Addr()
}

// Load atomically loads and returns the pair stored in x.
func (x *Uint64Pair) Load() (v1, v2 uint64) {
	return load128(x.addr())
}

// Store atomically stores the pair v1, v2 into x.
func (x *Uint64Pair) Store(v1, v2 uint64) {
	store128(x.addr(), v1, v2)
}

// Swap atomically stores new1, new2 into x and returns the old pair.
func (x *Uint64Pair) Swap(new1, new2 uint64) (old1, old2 uint64) {
	return swap128(x.addr(), new1, new2)
}

// CompareAndSwap executes the compare-and-swap operation for x.
func (x *Uint64Pair) CompareAndSwap(old1, old2, new1, new2 uint64) (swapped bool) {
	return cas128(x.addr(), old1, old2, new1, new2)
}

// The 128-bit primitives are implemented in asm.s (!race), which jumps to
// internal/runtime/atomic, and in runtime/race_<arch>.s (race), which calls
// TSan. The runtime's PointerPair and Uint64AndPointer operations also call
// them, so that the race detector sees those accesses. swap128 is in
// uint64pair_norace.go and uint64pair_race.go.
//
//go:linknamestd load128
//go:linknamestd store128
//go:linknamestd cas128

func load128(addr *[2]uint64) (v1, v2 uint64)
func store128(addr *[2]uint64, v1, v2 uint64)
func cas128(addr *[2]uint64, old1, old2, new1, new2 uint64) (swapped bool)
