//go:build darwin

package metalmem

import (
	"errors"
	"fmt"

	"github.com/tmc/apple/metal"
)

// Arena groups allocations that share a lifetime. Allocations made through
// [AllocIn] and [UploadIn] are checked once with [Arena.Err] and released
// together by [Arena.Close], so a structure holding many buffers needs one
// error check and one cleanup path.
//
// The zero Arena is not usable; obtain one from [NewArena] or
// [NewTrackedArena]. An Arena is not safe for concurrent use.
type Arena struct {
	dev     metal.MTLDevice
	tracker *Tracker
	err     error
	closed  bool
	frees   []func()
}

// NewArena returns an empty Arena allocating from dev.
func NewArena(dev metal.MTLDevice) (*Arena, error) {
	if err := validateDevice(dev); err != nil {
		return nil, err
	}
	return &Arena{dev: dev}, nil
}

// NewTrackedArena returns an Arena whose successful allocations are charged to
// tracker until their shared Slice owner is closed. If tracker is nil,
// allocations are untracked.
func NewTrackedArena(dev metal.MTLDevice, tracker *Tracker) (*Arena, error) {
	if err := validateDevice(dev); err != nil {
		return nil, err
	}
	return &Arena{dev: dev, tracker: tracker}, nil
}

// Device returns the Metal device the arena allocates from, or nil if a is nil.
func (a *Arena) Device() metal.MTLDevice {
	if a == nil {
		return nil
	}
	return a.dev
}

// AllocIn allocates a [Slice] of count elements from a and records it for
// release by [Arena.Close].
//
// After the first failure, AllocIn allocates nothing further and returns the
// zero Slice, so callers may defer error handling to a single [Arena.Err]
// check. Calling AllocIn on a nil Arena returns the zero Slice.
func AllocIn[T Element](a *Arena, count int) Slice[T] {
	if a == nil || a.err != nil {
		return Slice[T]{}
	}
	if a.closed {
		a.err = errors.New("metalmem: arena closed")
		return Slice[T]{}
	}
	s, err := alloc[T](a.dev, count, a.tracker)
	if err != nil {
		a.err = fmt.Errorf("metalmem: arena alloc: %w", err)
		return Slice[T]{}
	}
	a.keep(s.owner)
	return s
}

// UploadIn allocates a [Slice] holding a copy of data and records it for
// release by [Arena.Close].
//
// After the first failure, UploadIn allocates nothing further and returns the
// zero Slice. Calling UploadIn on a nil Arena returns the zero Slice.
func UploadIn[T Element](a *Arena, data []T) Slice[T] {
	if a == nil || a.err != nil {
		return Slice[T]{}
	}
	if a.closed {
		a.err = errors.New("metalmem: arena closed")
		return Slice[T]{}
	}
	s, err := allocFromSlice[T](a.dev, data, a.tracker)
	if err != nil {
		a.err = fmt.Errorf("metalmem: arena upload: %w", err)
		return Slice[T]{}
	}
	a.keep(s.owner)
	return s
}

func (a *Arena) keep(o *owner) {
	if o != nil {
		a.frees = append(a.frees, o.release)
	}
}

// Err returns the first error from an allocation made through the arena, or nil
// if every allocation succeeded or a is nil.
func (a *Arena) Err() error {
	if a == nil {
		return nil
	}
	return a.err
}

// Close releases every allocation the arena still holds, in reverse allocation
// order. Close is idempotent and safe to call on a nil Arena.
func (a *Arena) Close() error {
	if a == nil {
		return nil
	}
	a.closed = true
	frees := a.frees
	a.frees = nil
	for i := len(frees) - 1; i >= 0; i-- {
		frees[i]()
	}
	return nil
}
