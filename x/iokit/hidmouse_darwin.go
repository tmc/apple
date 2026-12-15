//go:build darwin

package iokit

import (
	"errors"
	"fmt"
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/iokit"
	"github.com/tmc/apple/kernel"
)

const (
	ioHIDParamConnectType = 1 // kIOHIDParamConnectType
	nxEventVersion        = 2 // kNXEventDataVersion
	nxMouseMoved          = 5 // NX_MOUSEMOVED
	ioHIDSetRelativePos   = 0x0002
)

// HIDMouse wraps an open IOHIDSystem IOHIDParamConnect handle for posting
// low-level HID mouse events via [iokit.IOHIDPostEvent].
type HIDMouse struct {
	mu      sync.Mutex
	connect uint32
	closed  bool
}

// OpenHIDMouse opens a connection to the macOS IOHIDSystem service.
// Call [HIDMouse.Close] when done.
func OpenHIDMouse() (*HIDMouse, error) {
	matching := iokit.IOServiceMatching("IOHIDSystem")
	if matching == 0 {
		return nil, errors.New("x/iokit: IOServiceMatching(IOHIDSystem) returned nil")
	}
	service := iokit.IOServiceGetMatchingService(0, corefoundation.CFDictionaryRef(matching))
	if service == 0 {
		return nil, errors.New("x/iokit: IOHIDSystem service not found")
	}
	defer iokit.IOObjectRelease(service)

	var connect uint32
	kr := iokit.IOServiceOpen(service, kernel.Mach_task_self(), ioHIDParamConnectType, &connect)
	if kr != 0 {
		return nil, fmt.Errorf("x/iokit: IOServiceOpen(IOHIDSystem) failed: kern_return=%d", kr)
	}
	return &HIDMouse{connect: connect}, nil
}

// PostEvent posts a raw NXEventData to the open IOHIDSystem connection.
func (m *HIDMouse) PostEvent(eventType uint32, location iokit.IOGPoint, data *kernel.NXEventData, flags, options uint32) error {
	if m == nil {
		return errors.New("x/iokit: nil HIDMouse")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || m.connect == 0 {
		return errors.New("x/iokit: HIDMouse closed")
	}
	kr := iokit.IOHIDPostEvent(m.connect, eventType, location, data, nxEventVersion, flags, options)
	if kr != 0 {
		return fmt.Errorf("x/iokit: IOHIDPostEvent failed: kern_return=%d", kr)
	}
	return nil
}

// MoveRelative posts a relative mouse movement delta (dx, dy).
func (m *HIDMouse) MoveRelative(dx, dy int32) error {
	var data kernel.NXEventData
	// NXEventData.mouseMove.dx / dy are SInt32 at offsets 0 and 4.
	data[0] = uint32(dx)
	data[1] = uint32(dy)
	return m.PostEvent(nxMouseMoved, iokit.IOGPoint{}, &data, 0, ioHIDSetRelativePos)
}

// Close closes the underlying IOHIDSystem connection. Close is idempotent.
func (m *HIDMouse) Close() error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil
	}
	m.closed = true
	c := m.connect
	m.connect = 0
	m.mu.Unlock()
	if c != 0 {
		if kr := iokit.IOServiceClose(c); kr != 0 {
			return fmt.Errorf("x/iokit: IOServiceClose failed: kern_return=%d", kr)
		}
	}
	return nil
}
