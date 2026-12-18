// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTVMBufferCapture] class.
var (
	_GTVMBufferCaptureClass     GTVMBufferCaptureClass
	_GTVMBufferCaptureClassOnce sync.Once
)

func getGTVMBufferCaptureClass() GTVMBufferCaptureClass {
	_GTVMBufferCaptureClassOnce.Do(func() {
		_GTVMBufferCaptureClass = GTVMBufferCaptureClass{class: objc.GetClass("GTVMBuffer_capture")}
	})
	return _GTVMBufferCaptureClass
}

// GetGTVMBufferCaptureClass returns the class object for GTVMBuffer_capture.
func GetGTVMBufferCaptureClass() GTVMBufferCaptureClass {
	return getGTVMBufferCaptureClass()
}

type GTVMBufferCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTVMBufferCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTVMBufferCaptureClass) Alloc() GTVMBufferCapture {
	rv := objc.SendIfResponds[GTVMBufferCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTVMBufferCapture.Bytes]
//   - [GTVMBufferCapture.Length]
//   - [GTVMBufferCapture.MutableBytes]
//   - [GTVMBufferCapture.SetLength]
//   - [GTVMBufferCapture.SubdataWithRange]
//   - [GTVMBufferCapture.VmBuffer]
//   - [GTVMBufferCapture.InitWithCapacity]
//   - [GTVMBufferCapture.InitWithLength]
//   - [GTVMBufferCapture.InitWithVMBuffer]
//   - [GTVMBufferCapture.DebugDescription]
//   - [GTVMBufferCapture.Description]
//   - [GTVMBufferCapture.Hash]
//   - [GTVMBufferCapture.Superclass]
type GTVMBufferCapture struct {
	objectivec.Object
}

// GTVMBufferCaptureFromID constructs a [GTVMBufferCapture] from an objc.ID.
func GTVMBufferCaptureFromID(id objc.ID) GTVMBufferCapture {
	return GTVMBufferCapture{objectivec.Object{ID: id}}
}

// GTVMBuffer_captureFromID is an alias for [GTVMBufferCaptureFromID] for cross-framework compatibility.
func GTVMBuffer_captureFromID(id objc.ID) GTVMBufferCapture { return GTVMBufferCaptureFromID(id) }

// Ensure GTVMBufferCapture implements IGTVMBufferCapture.
var _ IGTVMBufferCapture = GTVMBufferCapture{}

// An interface definition for the [GTVMBufferCapture] class.
//
// # Methods
//
//   - [IGTVMBufferCapture.Bytes]
//   - [IGTVMBufferCapture.Length]
//   - [IGTVMBufferCapture.MutableBytes]
//   - [IGTVMBufferCapture.SetLength]
//   - [IGTVMBufferCapture.SubdataWithRange]
//   - [IGTVMBufferCapture.VmBuffer]
//   - [IGTVMBufferCapture.InitWithCapacity]
//   - [IGTVMBufferCapture.InitWithLength]
//   - [IGTVMBufferCapture.InitWithVMBuffer]
//   - [IGTVMBufferCapture.DebugDescription]
//   - [IGTVMBufferCapture.Description]
//   - [IGTVMBufferCapture.Hash]
//   - [IGTVMBufferCapture.Superclass]
type IGTVMBufferCapture interface {
	objectivec.IObject

	// Topic: Methods

	Bytes() unsafe.Pointer
	Length() uint64
	MutableBytes() unsafe.Pointer
	SetLength(length uint64)
	SubdataWithRange(range_ foundation.NSRange) objectivec.IObject
	VmBuffer() *VMBuffer
	InitWithCapacity(capacity uint64) GTVMBufferCapture
	InitWithLength(length uint64) GTVMBufferCapture
	InitWithVMBuffer(vMBuffer *VMBuffer) GTVMBufferCapture
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GTVMBufferCapture) Init() GTVMBufferCapture {
	rv := objc.SendIfResponds[GTVMBufferCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTVMBufferCapture) Autorelease() GTVMBufferCapture {
	rv := objc.SendIfResponds[GTVMBufferCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTVMBufferCapture creates a new GTVMBufferCapture instance.
func NewGTVMBufferCapture() GTVMBufferCapture {
	class := getGTVMBufferCaptureClass()
	rv := objc.SendIfResponds[GTVMBufferCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTVMBufferCaptureWithCapacity(capacity uint64) GTVMBufferCapture {
	instance := getGTVMBufferCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCapacity:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTVMBufferCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCapacity:"), capacity)
	return GTVMBufferCaptureFromID(rv)
}

func NewGTVMBufferCaptureWithLength(length uint64) GTVMBufferCapture {
	instance := getGTVMBufferCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLength:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTVMBufferCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLength:"), length)
	return GTVMBufferCaptureFromID(rv)
}

func NewGTVMBufferCaptureWithVMBuffer(vMBuffer *VMBuffer) GTVMBufferCapture {
	instance := getGTVMBufferCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTVMBufferCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMBuffer:"), unsafe.Pointer(vMBuffer))
	return GTVMBufferCaptureFromID(rv)
}

func (g GTVMBufferCapture) Bytes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("bytes"))
	return rv
}
func (g GTVMBufferCapture) Length() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("length"))
	return rv
}
func (g GTVMBufferCapture) MutableBytes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("mutableBytes"))
	return rv
}
func (g GTVMBufferCapture) SetLength(length uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLength:"), length)
}
func (g GTVMBufferCapture) SubdataWithRange(range_ foundation.NSRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("subdataWithRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (g GTVMBufferCapture) InitWithCapacity(capacity uint64) GTVMBufferCapture {
	rv := objc.SendIfResponds[GTVMBufferCapture](g.ID, objc.Sel("initWithCapacity:"), capacity)
	return rv
}
func (g GTVMBufferCapture) InitWithLength(length uint64) GTVMBufferCapture {
	rv := objc.SendIfResponds[GTVMBufferCapture](g.ID, objc.Sel("initWithLength:"), length)
	return rv
}
func (g GTVMBufferCapture) InitWithVMBuffer(vMBuffer *VMBuffer) GTVMBufferCapture {
	rv := objc.SendIfResponds[GTVMBufferCapture](g.ID, objc.Sel("initWithVMBuffer:"), unsafe.Pointer(vMBuffer))
	return rv
}

func (g GTVMBufferCapture) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTVMBufferCapture) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTVMBufferCapture) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTVMBufferCapture) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}
func (g GTVMBufferCapture) VmBuffer() *VMBuffer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("vmBuffer"))
	return (*VMBuffer)(rv)
}
