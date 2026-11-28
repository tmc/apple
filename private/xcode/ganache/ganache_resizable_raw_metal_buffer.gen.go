// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheResizableRawMetalBuffer] class.
var (
	_GanacheResizableRawMetalBufferClass     GanacheResizableRawMetalBufferClass
	_GanacheResizableRawMetalBufferClassOnce sync.Once
)

func getGanacheResizableRawMetalBufferClass() GanacheResizableRawMetalBufferClass {
	_GanacheResizableRawMetalBufferClassOnce.Do(func() {
		_GanacheResizableRawMetalBufferClass = GanacheResizableRawMetalBufferClass{class: objc.GetClass("Ganache.ResizableRawMetalBuffer")}
	})
	return _GanacheResizableRawMetalBufferClass
}

// GetGanacheResizableRawMetalBufferClass returns the class object for Ganache.ResizableRawMetalBuffer.
func GetGanacheResizableRawMetalBufferClass() GanacheResizableRawMetalBufferClass {
	return getGanacheResizableRawMetalBufferClass()
}

type GanacheResizableRawMetalBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheResizableRawMetalBufferClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheResizableRawMetalBufferClass) Alloc() GanacheResizableRawMetalBuffer {
	rv := objc.SendIfResponds[GanacheResizableRawMetalBuffer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheResizableRawMetalBuffer struct {
	objectivec.Object
}

// GanacheResizableRawMetalBufferFromID constructs a [GanacheResizableRawMetalBuffer] from an objc.ID.
func GanacheResizableRawMetalBufferFromID(id objc.ID) GanacheResizableRawMetalBuffer {
	return GanacheResizableRawMetalBuffer{objectivec.Object{ID: id}}
}

// Ensure GanacheResizableRawMetalBuffer implements IGanacheResizableRawMetalBuffer.
var _ IGanacheResizableRawMetalBuffer = GanacheResizableRawMetalBuffer{}

// An interface definition for the [GanacheResizableRawMetalBuffer] class.
type IGanacheResizableRawMetalBuffer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheResizableRawMetalBuffer) Autorelease() GanacheResizableRawMetalBuffer {
	rv := objc.SendIfResponds[GanacheResizableRawMetalBuffer](g.ID, objc.Sel("autorelease"))
	return rv
}
