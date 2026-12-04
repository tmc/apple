//go:build darwin

// Package metalmem provides typed unified-memory slices, zero-copy file
// mappings, arena lifetimes, and allocation accounting for Apple Metal GPUs.
//
// All constructors accept a raw [metal.MTLDevice] directly and allocate in
// shared unified memory ([metal.MTLResourceStorageModeShared]).
//
// Basic usage:
//
//	dev := metal.MTLCreateSystemDefaultDevice()
//	s, err := metalmem.AllocFromSlice(dev, []float32{1, 2, 3, 4})
//	if err != nil {
//		return err
//	}
//	defer s.Close()
//
//	enc.SetBufferWithOffsetAtIndex(s.Buffer(), s.Offset(), 0)
//
// Use [AllocMMapZeroCopy] to map a file into a Metal buffer without copying;
// the underlying mapping is unmapped from Metal's buffer deallocator once the
// GPU has finished with it.
//
// Use [Arena] to group allocations that share a single error check and
// lifetime, and [Tracker] to record explicit byte and allocation counts.
//
// The zero [Slice] is valid, empty, and binds a nil buffer. The zero [Tracker]
// is ready for concurrent use. The zero [Arena] is not usable; construct one
// with [NewArena] or [NewTrackedArena].
package metalmem
