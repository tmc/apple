// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheSmartUnsafePageAlignedMutableRawBuffer] class.
var (
	_GanacheSmartUnsafePageAlignedMutableRawBufferClass     GanacheSmartUnsafePageAlignedMutableRawBufferClass
	_GanacheSmartUnsafePageAlignedMutableRawBufferClassOnce sync.Once
)

func getGanacheSmartUnsafePageAlignedMutableRawBufferClass() GanacheSmartUnsafePageAlignedMutableRawBufferClass {
	_GanacheSmartUnsafePageAlignedMutableRawBufferClassOnce.Do(func() {
		_GanacheSmartUnsafePageAlignedMutableRawBufferClass = GanacheSmartUnsafePageAlignedMutableRawBufferClass{class: objc.GetClass("Ganache.SmartUnsafePageAlignedMutableRawBuffer")}
	})
	return _GanacheSmartUnsafePageAlignedMutableRawBufferClass
}

// GetGanacheSmartUnsafePageAlignedMutableRawBufferClass returns the class object for Ganache.SmartUnsafePageAlignedMutableRawBuffer.
func GetGanacheSmartUnsafePageAlignedMutableRawBufferClass() GanacheSmartUnsafePageAlignedMutableRawBufferClass {
	return getGanacheSmartUnsafePageAlignedMutableRawBufferClass()
}

type GanacheSmartUnsafePageAlignedMutableRawBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheSmartUnsafePageAlignedMutableRawBufferClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheSmartUnsafePageAlignedMutableRawBufferClass) Alloc() GanacheSmartUnsafePageAlignedMutableRawBuffer {
	rv := objc.SendIfResponds[GanacheSmartUnsafePageAlignedMutableRawBuffer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheSmartUnsafePageAlignedMutableRawBuffer struct {
	objectivec.Object
}

// GanacheSmartUnsafePageAlignedMutableRawBufferFromID constructs a [GanacheSmartUnsafePageAlignedMutableRawBuffer] from an objc.ID.
func GanacheSmartUnsafePageAlignedMutableRawBufferFromID(id objc.ID) GanacheSmartUnsafePageAlignedMutableRawBuffer {
	return GanacheSmartUnsafePageAlignedMutableRawBuffer{objectivec.Object{ID: id}}
}

// Ensure GanacheSmartUnsafePageAlignedMutableRawBuffer implements IGanacheSmartUnsafePageAlignedMutableRawBuffer.
var _ IGanacheSmartUnsafePageAlignedMutableRawBuffer = GanacheSmartUnsafePageAlignedMutableRawBuffer{}

// An interface definition for the [GanacheSmartUnsafePageAlignedMutableRawBuffer] class.
type IGanacheSmartUnsafePageAlignedMutableRawBuffer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheSmartUnsafePageAlignedMutableRawBuffer) Autorelease() GanacheSmartUnsafePageAlignedMutableRawBuffer {
	rv := objc.SendIfResponds[GanacheSmartUnsafePageAlignedMutableRawBuffer](g.ID, objc.Sel("autorelease"))
	return rv
}
