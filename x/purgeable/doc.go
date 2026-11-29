//go:build darwin

// Package purgeable wraps Darwin's Mach purgeable virtual memory API
// (mach_vm_allocate with VM_FLAGS_PURGABLE and mach_vm_purgable_control)
// without cgo.
//
// Purgeable memory lets an application cache reconstructible data (such as KV
// cache blocks, prefix states, or decoded assets) in kernel-managed slabs.
// While a [Slab] is [NonVolatile], its pages are pinned like ordinary
// anonymous memory. Marking it [Volatile] tells the XNU VM subsystem that it
// may discard the slab's physical pages synchronously under memory pressure
// instead of paging them out or killing the process via jetsam.
//
// Before reading a volatile slab again, callers transition it back to
// [NonVolatile] via [Slab.MarkNonVolatile] or [Slab.Pin]. The kernel
// atomically reports whether the slab's contents survived or were purged
// ([Empty] / [ErrPurged]) while volatile.
//
// [Pool] manages a bounded set of fixed-size [Slab] allocations with
// acquire/release tracking and purged-slab accounting.
//
// Basic usage:
//
//	slab, err := purgeable.Alloc(4<<20, purgeable.Options{Behavior: purgeable.FIFO})
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer slab.Close()
//
//	copy(slab.Bytes(), data)
//	if err := slab.MarkVolatile(purgeable.FIFO); err != nil {
//		log.Fatal(err)
//	}
//	purged, err := slab.MarkNonVolatile()
//	if err != nil {
//		log.Fatal(err)
//	}
//	if purged {
//		// Kernel discarded the pages under pressure; recompute data.
//	}
package purgeable
