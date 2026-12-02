// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/goarch"
	"internal/goexperiment"
	"internal/runtime/atomic"
	"unsafe"
)

// These functions cannot have go:noescape annotations,
// because while ptr does not escape, new does.
// If new is marked as not escaping, the compiler will make incorrect
// escape analysis decisions about the pointer value being stored.

// atomicwb performs a write barrier before an atomic pointer write.
// The caller should guard the call with "if writeBarrier.enabled".
//
// atomicwb should be an internal detail,
// but widely used packages access it using linkname.
// Notable members of the hall of shame include:
//   - github.com/bytedance/gopkg
//   - github.com/songzhibin97/gkit
//
// Do not remove or change the type signature.
// See go.dev/issue/67401.
//
//go:linkname atomicwb
//go:nosplit
func atomicwb(ptr *unsafe.Pointer, new unsafe.Pointer) {
	slot := (*uintptr)(unsafe.Pointer(ptr))
	buf := getg().m.p.ptr().wbBuf.get2()
	buf[0] = *slot
	buf[1] = uintptr(new)
}

// atomicstorep performs *ptr = new atomically and invokes a write barrier.
//
//go:nosplit
func atomicstorep(ptr unsafe.Pointer, new unsafe.Pointer) {
	if writeBarrier.enabled {
		atomicwb((*unsafe.Pointer)(ptr), new)
	}
	if goexperiment.CgoCheck2 {
		cgoCheckPtrWrite((*unsafe.Pointer)(ptr), new)
	}
	atomic.StorepNoWB(noescape(ptr), new)
}

// atomic_storePointer is the implementation of internal/runtime/atomic.UnsafePointer.Store
// (like StoreNoWB but with the write barrier).
//
//go:nosplit
//go:linkname atomic_storePointer internal/runtime/atomic.storePointer
func atomic_storePointer(ptr *unsafe.Pointer, new unsafe.Pointer) {
	atomicstorep(unsafe.Pointer(ptr), new)
}

// atomic_casPointer is the implementation of internal/runtime/atomic.UnsafePointer.CompareAndSwap
// (like CompareAndSwapNoWB but with the write barrier).
//
//go:nosplit
//go:linkname atomic_casPointer internal/runtime/atomic.casPointer
func atomic_casPointer(ptr *unsafe.Pointer, old, new unsafe.Pointer) bool {
	if writeBarrier.enabled {
		atomicwb(ptr, new)
	}
	if goexperiment.CgoCheck2 {
		cgoCheckPtrWrite(ptr, new)
	}
	return atomic.Casp1(ptr, old, new)
}

// Like above, but implement in terms of sync/atomic's uintptr operations.
// We cannot just call the runtime routines, because the race detector expects
// to be able to intercept the sync/atomic forms but not the runtime forms.

//go:linkname sync_atomic_StoreUintptr sync/atomic.StoreUintptr
func sync_atomic_StoreUintptr(ptr *uintptr, new uintptr)

//go:linkname sync_atomic_StorePointer sync/atomic.StorePointer
//go:nosplit
func sync_atomic_StorePointer(ptr *unsafe.Pointer, new unsafe.Pointer) {
	if writeBarrier.enabled {
		atomicwb(ptr, new)
	}
	if goexperiment.CgoCheck2 {
		cgoCheckPtrWrite(ptr, new)
	}
	sync_atomic_StoreUintptr((*uintptr)(unsafe.Pointer(ptr)), uintptr(new))
}

//go:linkname sync_atomic_SwapUintptr sync/atomic.SwapUintptr
func sync_atomic_SwapUintptr(ptr *uintptr, new uintptr) uintptr

//go:linkname sync_atomic_SwapPointer sync/atomic.SwapPointer
//go:nosplit
func sync_atomic_SwapPointer(ptr *unsafe.Pointer, new unsafe.Pointer) unsafe.Pointer {
	if writeBarrier.enabled {
		atomicwb(ptr, new)
	}
	if goexperiment.CgoCheck2 {
		cgoCheckPtrWrite(ptr, new)
	}
	old := unsafe.Pointer(sync_atomic_SwapUintptr((*uintptr)(noescape(unsafe.Pointer(ptr))), uintptr(new)))
	return old
}

//go:linkname sync_atomic_CompareAndSwapUintptr sync/atomic.CompareAndSwapUintptr
func sync_atomic_CompareAndSwapUintptr(ptr *uintptr, old, new uintptr) bool

//go:linkname sync_atomic_CompareAndSwapPointer sync/atomic.CompareAndSwapPointer
//go:nosplit
func sync_atomic_CompareAndSwapPointer(ptr *unsafe.Pointer, old, new unsafe.Pointer) bool {
	if writeBarrier.enabled {
		atomicwb(ptr, new)
	}
	if goexperiment.CgoCheck2 {
		cgoCheckPtrWrite(ptr, new)
	}
	return sync_atomic_CompareAndSwapUintptr((*uintptr)(noescape(unsafe.Pointer(ptr))), uintptr(old), uintptr(new))
}

// Pair operations for sync/atomic.PointerPair and sync/atomic.Uint64AndPointer.
// Both types are a 16-byte aligned [2]uint64 in which a pointer starts its
// 8-byte word. The write barriers and the store have to happen in the same
// non-preemptible runtime function, as above, so the whole operation lives
// here and calls sync/atomic's 128-bit primitives for the race detector.

//go:linkname sync_atomic_load128 sync/atomic.load128
func sync_atomic_load128(ptr *[2]uint64) (v1, v2 uint64)

//go:linkname sync_atomic_store128 sync/atomic.store128
func sync_atomic_store128(ptr *[2]uint64, v1, v2 uint64)

//go:linkname sync_atomic_cas128 sync/atomic.cas128
func sync_atomic_cas128(ptr *[2]uint64, old1, old2, new1, new2 uint64) bool

// ptrWord returns the 8-byte word holding p at its start.
//
//go:nosplit
func ptrWord(p unsafe.Pointer) uint64 {
	if goarch.PtrSize == 4 && goarch.BigEndian {
		return uint64(uintptr(p)) << 32
	}
	return uint64(uintptr(p))
}

// wordPtr returns the pointer at the start of the 8-byte word w.
//
//go:nosplit
func wordPtr(w uint64) unsafe.Pointer {
	if goarch.PtrSize == 4 && goarch.BigEndian {
		w >>= 32
	}
	return unsafe.Pointer(uintptr(w))
}

// pairSlot returns word i of ptr as a pointer slot.
//
//go:nosplit
func pairSlot(ptr *[2]uint64, i int) *unsafe.Pointer {
	return (*unsafe.Pointer)(unsafe.Pointer(&ptr[i]))
}

// pairWriteBarrier performs the write barriers for storing new1 and new2
// into ptr. Word 1 always holds a pointer; isPtr1 reports whether word 0
// does too (PointerPair) or holds a uint64 (Uint64AndPointer).
//
//go:nosplit
func pairWriteBarrier(ptr *[2]uint64, isPtr1 bool, new1 unsafe.Pointer, new2 unsafe.Pointer) {
	if writeBarrier.enabled {
		if isPtr1 {
			atomicwb(pairSlot(ptr, 0), new1)
		}
		atomicwb(pairSlot(ptr, 1), new2)
	}
	if goexperiment.CgoCheck2 {
		if isPtr1 {
			cgoCheckPtrWrite(pairSlot(ptr, 0), new1)
		}
		cgoCheckPtrWrite(pairSlot(ptr, 1), new2)
	}
}

//go:linkname sync_atomic_loadPointerPair sync/atomic.loadPointerPair
//go:nosplit
func sync_atomic_loadPointerPair(ptr *[2]uint64) (p1, p2 unsafe.Pointer) {
	w1, w2 := sync_atomic_load128(ptr)
	return wordPtr(w1), wordPtr(w2)
}

//go:linkname sync_atomic_storePointerPair sync/atomic.storePointerPair
//go:nosplit
func sync_atomic_storePointerPair(ptr *[2]uint64, new1, new2 unsafe.Pointer) {
	pairWriteBarrier(ptr, true, new1, new2)
	sync_atomic_store128(ptr, ptrWord(new1), ptrWord(new2))
}

//go:linkname sync_atomic_swapPointerPair sync/atomic.swapPointerPair
//go:nosplit
func sync_atomic_swapPointerPair(ptr *[2]uint64, new1, new2 unsafe.Pointer) (old1, old2 unsafe.Pointer) {
	pairWriteBarrier(ptr, true, new1, new2)
	for {
		w1, w2 := sync_atomic_load128(ptr)
		if sync_atomic_cas128(ptr, w1, w2, ptrWord(new1), ptrWord(new2)) {
			return wordPtr(w1), wordPtr(w2)
		}
	}
}

//go:linkname sync_atomic_casPointerPair sync/atomic.casPointerPair
//go:nosplit
func sync_atomic_casPointerPair(ptr *[2]uint64, old1, old2, new1, new2 unsafe.Pointer) bool {
	pairWriteBarrier(ptr, true, new1, new2)
	return sync_atomic_cas128(ptr, ptrWord(old1), ptrWord(old2), ptrWord(new1), ptrWord(new2))
}

//go:linkname sync_atomic_loadUint64AndPointer sync/atomic.loadUint64AndPointer
//go:nosplit
func sync_atomic_loadUint64AndPointer(ptr *[2]uint64) (v uint64, p unsafe.Pointer) {
	v, w := sync_atomic_load128(ptr)
	return v, wordPtr(w)
}

//go:linkname sync_atomic_storeUint64AndPointer sync/atomic.storeUint64AndPointer
//go:nosplit
func sync_atomic_storeUint64AndPointer(ptr *[2]uint64, v uint64, p unsafe.Pointer) {
	pairWriteBarrier(ptr, false, nil, p)
	sync_atomic_store128(ptr, v, ptrWord(p))
}

//go:linkname sync_atomic_swapUint64AndPointer sync/atomic.swapUint64AndPointer
//go:nosplit
func sync_atomic_swapUint64AndPointer(ptr *[2]uint64, newv uint64, newp unsafe.Pointer) (oldv uint64, oldp unsafe.Pointer) {
	pairWriteBarrier(ptr, false, nil, newp)
	for {
		v, w := sync_atomic_load128(ptr)
		if sync_atomic_cas128(ptr, v, w, newv, ptrWord(newp)) {
			return v, wordPtr(w)
		}
	}
}

//go:linkname sync_atomic_casUint64AndPointer sync/atomic.casUint64AndPointer
//go:nosplit
func sync_atomic_casUint64AndPointer(ptr *[2]uint64, oldv uint64, oldp unsafe.Pointer, newv uint64, newp unsafe.Pointer) bool {
	pairWriteBarrier(ptr, false, nil, newp)
	return sync_atomic_cas128(ptr, oldv, ptrWord(oldp), newv, ptrWord(newp))
}
