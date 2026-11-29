//go:build darwin

// Package metalheap provides a zero-cgo wrapper around Metal [metal.MTLHeap]
// sub-allocation, resource aliasing, purgeability control, and
// [metal.MTLResidencySet] bulk residency management.
//
// A [Heap] wraps either a placement heap ([metal.MTLHeapTypePlacement], the
// default) with an internal alignment-aware free-list allocator, or an automatic
// heap ([metal.MTLHeapTypeAutomatic]) delegated to Metal's own sub-allocator.
//
// Basic usage:
//
//	dev := metal.MTLCreateSystemDefaultDevice()
//	h, err := metalheap.NewHeap(dev, metalheap.Config{
//		Size:        16 << 20, // 16 MiB
//		Type:        metal.MTLHeapTypePlacement,
//		StorageMode: metal.MTLStorageModeShared,
//	})
//	if err != nil {
//		return err
//	}
//	defer h.Close()
//
//	buf, err := h.AllocBuffer(4096)
//	if err != nil {
//		return err
//	}
//	defer h.Free(buf)
//
// Use [NewResidency] to stage heaps or buffers into a [metal.MTLResidencySet]
// and commit them in bulk before GPU submission.
//
// The zero values of [Heap], [Buffer], and [Residency] are not usable;
// construct them with [NewHeap], [Heap.AllocBuffer]/[Heap.AllocAt], and
// [NewResidency] respectively.
package metalheap
