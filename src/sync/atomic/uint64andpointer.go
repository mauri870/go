// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package atomic

import "unsafe"

// A Uint64AndPointer is an atomic pair of a uint64 value and a typed pointer *T.
// The zero value is a pair of (0, nil).
//
// Uint64AndPointer must not be copied after first use.
type Uint64AndPointer[T any] struct {
	// Mention *T to disallow implicit conversion between Uint64AndPointer types
	// and to ensure the GC knows that the pointer fields hold pointers.
	// See go.dev/issue/56603 for details.
	_ [0]*T

	_ noCopy
	_ align128

	// u is word 0 of the pair. p starts word 1; on 32-bit systems the rest of
	// that word is padding, which align128 rounds the struct size up to.
	u uint64
	p *T
}

// addr returns the pair as two 8-byte words. The struct's align128 field
// makes it 16-byte aligned.
//
//go:nosplit
func (x *Uint64AndPointer[T]) addr() *[2]uint64 {
	return (*[2]uint64)(unsafe.Pointer(&x.u))
}

// Load atomically loads and returns the pair stored in x.
func (x *Uint64AndPointer[T]) Load() (v1 uint64, v2 *T) {
	v, p := loadUint64AndPointer(x.addr())
	return v, (*T)(p)
}

// Store atomically stores the pair (v1, v2) into x.
func (x *Uint64AndPointer[T]) Store(v1 uint64, v2 *T) {
	storeUint64AndPointer(x.addr(), v1, unsafe.Pointer(v2))
}

// Swap atomically stores (new1, new2) into x and returns the previous pair.
func (x *Uint64AndPointer[T]) Swap(new1 uint64, new2 *T) (old1 uint64, old2 *T) {
	v, p := swapUint64AndPointer(x.addr(), new1, unsafe.Pointer(new2))
	return v, (*T)(p)
}

// CompareAndSwap executes the compare-and-swap operation for x.
func (x *Uint64AndPointer[T]) CompareAndSwap(old1 uint64, old2 *T, new1 uint64, new2 *T) (swapped bool) {
	return casUint64AndPointer(x.addr(), old1, unsafe.Pointer(old2), new1, unsafe.Pointer(new2))
}

// Implemented in runtime/atomic_pointer.go, which performs the write barrier.
// The pointer starts word 1 of addr.

func loadUint64AndPointer(addr *[2]uint64) (v uint64, p unsafe.Pointer)
func storeUint64AndPointer(addr *[2]uint64, v uint64, p unsafe.Pointer)
func swapUint64AndPointer(addr *[2]uint64, newv uint64, newp unsafe.Pointer) (oldv uint64, oldp unsafe.Pointer)
func casUint64AndPointer(addr *[2]uint64, oldv uint64, oldp unsafe.Pointer, newv uint64, newp unsafe.Pointer) (swapped bool)
