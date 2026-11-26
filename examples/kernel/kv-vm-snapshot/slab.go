//go:build darwin

package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"sync/atomic"

	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/x/mach"
)

const (
	vmFlagsAnywhere = 1
	vmProtReadWrite = kernel.VmProt(3) // VM_PROT_READ | VM_PROT_WRITE
)

// Slab is a page-aligned Mach virtual memory region outside the Go heap.
// It models a contiguous KV-cache prefix slab that can be forked copy-on-write
// across decoding branches and explicitly unmapped under memory pressure.
type Slab struct {
	addr     uintptr
	size     uintptr
	pageSize uintptr
	closed   atomic.Bool
}

// alignUp rounds n up to a multiple of align (a power of two).
func alignUp(n, align uintptr) uintptr {
	return (n + align - 1) &^ (align - 1)
}

// AllocSlab allocates a page-aligned Mach VM region of at least size bytes.
func AllocSlab(size uintptr) (*Slab, error) {
	if size == 0 {
		return nil, fmt.Errorf("alloc slab: zero size")
	}
	pageSize := uintptr(os.Getpagesize())
	aligned := alignUp(size, pageSize)

	var addr uint64
	if kr := kernel.Mach_vm_allocate(kernel.Mach_task_self(), &addr, uint64(aligned), vmFlagsAnywhere); kr != kernel.KERN_SUCCESS {
		return nil, fmt.Errorf("mach_vm_allocate(%d): kern_return %d", aligned, kr)
	}
	return &Slab{
		addr:     uintptr(addr),
		size:     aligned,
		pageSize: pageSize,
	}, nil
}

// Bytes returns the backing byte slice for the slab.
// Returns nil if the slab has been closed.
func (s *Slab) Bytes() []byte {
	if s == nil || s.closed.Load() {
		return nil
	}
	return mach.Bytes(s.addr, s.size)
}

// Size returns the page-aligned byte length of the slab.
func (s *Slab) Size() uintptr { return s.size }

// PageSize returns the system page size used for this slab.
func (s *Slab) PageSize() uintptr { return s.pageSize }

// NumPages returns the number of OS pages in the slab.
func (s *Slab) NumPages() int { return int(s.size / s.pageSize) }

// Closed reports whether the slab has been unmapped.
func (s *Slab) Closed() bool { return s.closed.Load() }

// Close unmaps the slab from the current Mach task. It is safe to call more than once.
func (s *Slab) Close() error {
	if s == nil || !s.closed.CompareAndSwap(false, true) {
		return nil
	}
	return mach.Unmap(s.addr, s.size)
}

// pageStamp computes a deterministic 64-bit value for a (seed, pageIdx) pair.
func pageStamp(seed uint64, pageIdx int) uint64 {
	x := seed ^ (uint64(pageIdx) * 0x9e3779b97f4a7c15)
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

// PopulatePrefix writes deterministic synthetic KV-cache block markers into
// every OS page of the slab, faulting all pages into resident memory.
func (s *Slab) PopulatePrefix(seed uint64) {
	b := s.Bytes()
	ps := int(s.pageSize)
	nPages := len(b) / ps
	for p := 0; p < nPages; p++ {
		off := p * ps
		stamp := pageStamp(seed, p)
		binary.LittleEndian.PutUint64(b[off:off+8], stamp)
		binary.LittleEndian.PutUint64(b[off+ps-8:off+ps], ^stamp)
	}
}

// Fork creates a copy-on-write sibling mapping of the slab using mach_vm_remap
// with copy=true. No physical pages are copied until a page is written.
func (s *Slab) Fork() (*Slab, error) {
	if s == nil || s.closed.Load() {
		return nil, fmt.Errorf("fork slab: slab is closed")
	}
	dst, err := mach.Remap(s.addr, s.size, mach.RemapOptions{
		Copy:       true,
		Protection: vmProtReadWrite,
	})
	if err != nil {
		return nil, fmt.Errorf("fork slab: %w", err)
	}
	return &Slab{
		addr:     dst,
		size:     s.size,
		pageSize: s.pageSize,
	}, nil
}

// CloneMemcpy allocates a fresh slab and copies all bytes from s as a control baseline.
func (s *Slab) CloneMemcpy() (*Slab, error) {
	if s == nil || s.closed.Load() {
		return nil, fmt.Errorf("clone memcpy: slab is closed")
	}
	dst, err := AllocSlab(s.size)
	if err != nil {
		return nil, err
	}
	copy(dst.Bytes(), s.Bytes())
	return dst, nil
}

// MutatePages overwrites fraction (in [0, 1]) of the slab's pages with a
// branch-distinct deterministic pattern, triggering copy-on-write faults only
// on the touched pages. Returns the number of pages mutated.
func (s *Slab) MutatePages(fraction float64, branchTag uint64) int {
	if fraction <= 0 {
		return 0
	}
	if fraction > 1 {
		fraction = 1
	}
	b := s.Bytes()
	ps := int(s.pageSize)
	nPages := len(b) / ps
	count := int(math.Ceil(fraction * float64(nPages)))
	if count > nPages {
		count = nPages
	}
	for p := 0; p < count; p++ {
		off := p * ps
		stamp := pageStamp(branchTag, p)
		binary.LittleEndian.PutUint64(b[off:off+8], stamp)
		binary.LittleEndian.PutUint64(b[off+ps-8:off+ps], ^stamp)
	}
	return count
}

// VerifyPrefix checks that every page in the slab matches the deterministic
// pattern written by PopulatePrefix(seed).
func (s *Slab) VerifyPrefix(seed uint64) error {
	return s.VerifyBranch(seed, 0, 0)
}

// VerifyBranch checks that pages [0, mutatedPages) match branchTag and pages
// [mutatedPages, NumPages) still match the original prefix seed.
func (s *Slab) VerifyBranch(seed uint64, mutatedPages int, branchTag uint64) error {
	if s == nil || s.closed.Load() {
		return fmt.Errorf("verify slab: slab is closed")
	}
	b := s.Bytes()
	ps := int(s.pageSize)
	nPages := len(b) / ps
	for p := 0; p < nPages; p++ {
		off := p * ps
		wantSeed := seed
		if p < mutatedPages {
			wantSeed = branchTag
		}
		want := pageStamp(wantSeed, p)
		gotHead := binary.LittleEndian.Uint64(b[off : off+8])
		gotTail := binary.LittleEndian.Uint64(b[off+ps-8 : off+ps])
		if gotHead != want || gotTail != ^want {
			return fmt.Errorf("page %d mismatch: got (%#x, %#x), want (%#x, %#x)", p, gotHead, gotTail, want, ^want)
		}
	}
	return nil
}
