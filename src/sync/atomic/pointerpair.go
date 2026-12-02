// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package atomic

import (
	iatomic "internal/runtime/atomic"
	"unsafe"
)

// A PointerPair is an atomic pair of typed pointers (*T1, *T2).
// The zero value is a pair of nil pointers.
//
// PointerPair must not be copied after first use.
type PointerPair[T1, T2 any] struct {
	// Mention *T1, *T2 to disallow implicit conversion between PointerPair types
	// and to ensure the GC knows the fields hold pointers.
	// See go.dev/issue/56603 for details.
	_ [0]*T1
	_ [0]*T2

	v iatomic.PointerPair
}

// Load atomically loads and returns the pair stored in x.
func (x *PointerPair[T1, T2]) Load() (v1 *T1, v2 *T2) {
	p1, p2 := loadPointerPair(x.v.Addr())
	return (*T1)(p1), (*T2)(p2)
}

// Store atomically stores the pair (v1, v2) into x.
func (x *PointerPair[T1, T2]) Store(v1 *T1, v2 *T2) {
	storePointerPair(x.v.Addr(), unsafe.Pointer(v1), unsafe.Pointer(v2))
}

// Swap atomically stores (new1, new2) into x and returns the previous pair.
func (x *PointerPair[T1, T2]) Swap(new1 *T1, new2 *T2) (old1 *T1, old2 *T2) {
	p1, p2 := swapPointerPair(x.v.Addr(), unsafe.Pointer(new1), unsafe.Pointer(new2))
	return (*T1)(p1), (*T2)(p2)
}

// CompareAndSwap executes the compare-and-swap operation for x.
func (x *PointerPair[T1, T2]) CompareAndSwap(old1 *T1, old2 *T2, new1 *T1, new2 *T2) (swapped bool) {
	return casPointerPair(x.v.Addr(),
		unsafe.Pointer(old1), unsafe.Pointer(old2),
		unsafe.Pointer(new1), unsafe.Pointer(new2))
}

// Implemented in runtime/atomic_pointer.go, which performs the write barriers.
// Each pointer starts its own 8-byte word of addr.

func loadPointerPair(addr *[2]uint64) (p1, p2 unsafe.Pointer)
func storePointerPair(addr *[2]uint64, new1, new2 unsafe.Pointer)
func swapPointerPair(addr *[2]uint64, new1, new2 unsafe.Pointer) (old1, old2 unsafe.Pointer)
func casPointerPair(addr *[2]uint64, old1, old2, new1, new2 unsafe.Pointer) (swapped bool)
