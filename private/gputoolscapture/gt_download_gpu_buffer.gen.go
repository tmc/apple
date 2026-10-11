// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDownloadGPUBuffer] class.
var (
	_GTDownloadGPUBufferClass     GTDownloadGPUBufferClass
	_GTDownloadGPUBufferClassOnce sync.Once
)

func getGTDownloadGPUBufferClass() GTDownloadGPUBufferClass {
	_GTDownloadGPUBufferClassOnce.Do(func() {
		_GTDownloadGPUBufferClass = GTDownloadGPUBufferClass{class: objc.GetClass("GTDownloadGPUBuffer")}
	})
	return _GTDownloadGPUBufferClass
}

// GetGTDownloadGPUBufferClass returns the class object for GTDownloadGPUBuffer.
func GetGTDownloadGPUBufferClass() GTDownloadGPUBufferClass {
	return getGTDownloadGPUBufferClass()
}

type GTDownloadGPUBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDownloadGPUBufferClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDownloadGPUBufferClass) Alloc() GTDownloadGPUBuffer {
	rv := objc.SendIfResponds[GTDownloadGPUBuffer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDownloadGPUBuffer.GetTensorAlias]
//   - [GTDownloadGPUBuffer.InitWithTracking]
//   - [GTDownloadGPUBuffer.Buffer]
//   - [GTDownloadGPUBuffer.SetBuffer]
//   - [GTDownloadGPUBuffer.Offset]
//   - [GTDownloadGPUBuffer.SetOffset]
//   - [GTDownloadGPUBuffer.Size]
//   - [GTDownloadGPUBuffer.SetSize]
type GTDownloadGPUBuffer struct {
	objectivec.Object
}

// GTDownloadGPUBufferFromID constructs a [GTDownloadGPUBuffer] from an objc.ID.
func GTDownloadGPUBufferFromID(id objc.ID) GTDownloadGPUBuffer {
	return GTDownloadGPUBuffer{objectivec.Object{ID: id}}
}

// Ensure GTDownloadGPUBuffer implements IGTDownloadGPUBuffer.
var _ IGTDownloadGPUBuffer = GTDownloadGPUBuffer{}

// An interface definition for the [GTDownloadGPUBuffer] class.
//
// # Methods
//
//   - [IGTDownloadGPUBuffer.GetTensorAlias]
//   - [IGTDownloadGPUBuffer.InitWithTracking]
//   - [IGTDownloadGPUBuffer.Buffer]
//   - [IGTDownloadGPUBuffer.SetBuffer]
//   - [IGTDownloadGPUBuffer.Offset]
//   - [IGTDownloadGPUBuffer.SetOffset]
//   - [IGTDownloadGPUBuffer.Size]
//   - [IGTDownloadGPUBuffer.SetSize]
type IGTDownloadGPUBuffer interface {
	objectivec.IObject

	// Topic: Methods

	GetTensorAlias(alias objectivec.IObject) objectivec.IObject
	InitWithTracking(tracking *uint64) GTDownloadGPUBuffer
	Buffer() objectivec.IObject
	SetBuffer(value objectivec.IObject)
	Offset() uint64
	SetOffset(value uint64)
	Size() uint64
	SetSize(value uint64)
}

// Init initializes the instance.
func (g GTDownloadGPUBuffer) Init() GTDownloadGPUBuffer {
	rv := objc.SendIfResponds[GTDownloadGPUBuffer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDownloadGPUBuffer) Autorelease() GTDownloadGPUBuffer {
	rv := objc.SendIfResponds[GTDownloadGPUBuffer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDownloadGPUBuffer creates a new GTDownloadGPUBuffer instance.
func NewGTDownloadGPUBuffer() GTDownloadGPUBuffer {
	class := getGTDownloadGPUBufferClass()
	rv := objc.SendIfResponds[GTDownloadGPUBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDownloadGPUBufferWithTracking(tracking *uint64) GTDownloadGPUBuffer {
	instance := getGTDownloadGPUBufferClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTracking:"), unsafe.Pointer(tracking))
	return GTDownloadGPUBufferFromID(rv)
}

func (g GTDownloadGPUBuffer) GetTensorAlias(alias objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getTensorAlias:"), alias)
	return objectivec.Object{ID: rv}
}
func (g GTDownloadGPUBuffer) InitWithTracking(tracking *uint64) GTDownloadGPUBuffer {
	rv := objc.SendIfResponds[GTDownloadGPUBuffer](g.ID, objc.Sel("initWithTracking:"), unsafe.Pointer(tracking))
	return rv
}

func (g GTDownloadGPUBuffer) Buffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("buffer"))
	return objectivec.Object{ID: rv}
}
func (g GTDownloadGPUBuffer) SetBuffer(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBuffer:"), value)
}
func (g GTDownloadGPUBuffer) Offset() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("offset"))
	return rv
}
func (g GTDownloadGPUBuffer) SetOffset(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOffset:"), value)
}
func (g GTDownloadGPUBuffer) Size() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("size"))
	return rv
}
func (g GTDownloadGPUBuffer) SetSize(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSize:"), value)
}
