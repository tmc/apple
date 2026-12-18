// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTVMBufferSubRegionCapture] class.
var (
	_GTVMBufferSubRegionCaptureClass     GTVMBufferSubRegionCaptureClass
	_GTVMBufferSubRegionCaptureClassOnce sync.Once
)

func getGTVMBufferSubRegionCaptureClass() GTVMBufferSubRegionCaptureClass {
	_GTVMBufferSubRegionCaptureClassOnce.Do(func() {
		_GTVMBufferSubRegionCaptureClass = GTVMBufferSubRegionCaptureClass{class: objc.GetClass("GTVMBufferSubRegion_capture")}
	})
	return _GTVMBufferSubRegionCaptureClass
}

// GetGTVMBufferSubRegionCaptureClass returns the class object for GTVMBufferSubRegion_capture.
func GetGTVMBufferSubRegionCaptureClass() GTVMBufferSubRegionCaptureClass {
	return getGTVMBufferSubRegionCaptureClass()
}

type GTVMBufferSubRegionCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTVMBufferSubRegionCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTVMBufferSubRegionCaptureClass) Alloc() GTVMBufferSubRegionCapture {
	rv := objc.SendIfResponds[GTVMBufferSubRegionCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTVMBufferSubRegionCapture.GTGPUToolsData]
//   - [GTVMBufferSubRegionCapture.Bytes]
//   - [GTVMBufferSubRegionCapture.Length]
//   - [GTVMBufferSubRegionCapture.SubdataWithRange]
//   - [GTVMBufferSubRegionCapture.InitWithGTVMBufferRange]
//   - [GTVMBufferSubRegionCapture.DebugDescription]
//   - [GTVMBufferSubRegionCapture.Description]
//   - [GTVMBufferSubRegionCapture.Hash]
//   - [GTVMBufferSubRegionCapture.Superclass]
type GTVMBufferSubRegionCapture struct {
	objectivec.Object
}

// GTVMBufferSubRegionCaptureFromID constructs a [GTVMBufferSubRegionCapture] from an objc.ID.
func GTVMBufferSubRegionCaptureFromID(id objc.ID) GTVMBufferSubRegionCapture {
	return GTVMBufferSubRegionCapture{objectivec.Object{ID: id}}
}

// GTVMBufferSubRegion_captureFromID is an alias for [GTVMBufferSubRegionCaptureFromID] for cross-framework compatibility.
func GTVMBufferSubRegion_captureFromID(id objc.ID) GTVMBufferSubRegionCapture {
	return GTVMBufferSubRegionCaptureFromID(id)
}

// Ensure GTVMBufferSubRegionCapture implements IGTVMBufferSubRegionCapture.
var _ IGTVMBufferSubRegionCapture = GTVMBufferSubRegionCapture{}

// An interface definition for the [GTVMBufferSubRegionCapture] class.
//
// # Methods
//
//   - [IGTVMBufferSubRegionCapture.GTGPUToolsData]
//   - [IGTVMBufferSubRegionCapture.Bytes]
//   - [IGTVMBufferSubRegionCapture.Length]
//   - [IGTVMBufferSubRegionCapture.SubdataWithRange]
//   - [IGTVMBufferSubRegionCapture.InitWithGTVMBufferRange]
//   - [IGTVMBufferSubRegionCapture.DebugDescription]
//   - [IGTVMBufferSubRegionCapture.Description]
//   - [IGTVMBufferSubRegionCapture.Hash]
//   - [IGTVMBufferSubRegionCapture.Superclass]
type IGTVMBufferSubRegionCapture interface {
	objectivec.IObject

	// Topic: Methods

	GTGPUToolsData() objectivec.IObject
	Bytes() unsafe.Pointer
	Length() uint64
	SubdataWithRange(range_ foundation.NSRange) objectivec.IObject
	InitWithGTVMBufferRange(gTVMBuffer objectivec.IObject, range_ foundation.NSRange) GTVMBufferSubRegionCapture
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GTVMBufferSubRegionCapture) Init() GTVMBufferSubRegionCapture {
	rv := objc.SendIfResponds[GTVMBufferSubRegionCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTVMBufferSubRegionCapture) Autorelease() GTVMBufferSubRegionCapture {
	rv := objc.SendIfResponds[GTVMBufferSubRegionCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTVMBufferSubRegionCapture creates a new GTVMBufferSubRegionCapture instance.
func NewGTVMBufferSubRegionCapture() GTVMBufferSubRegionCapture {
	class := getGTVMBufferSubRegionCaptureClass()
	rv := objc.SendIfResponds[GTVMBufferSubRegionCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTVMBufferSubRegionCaptureWithGTVMBufferRange(gTVMBuffer objectivec.IObject, range_ foundation.NSRange) GTVMBufferSubRegionCapture {
	instance := getGTVMBufferSubRegionCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGTVMBuffer:range:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTVMBufferSubRegionCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGTVMBuffer:range:"), gTVMBuffer, range_)
	return GTVMBufferSubRegionCaptureFromID(rv)
}

func (g GTVMBufferSubRegionCapture) GTGPUToolsData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("GTGPUToolsData"))
	return objectivec.Object{ID: rv}
}
func (g GTVMBufferSubRegionCapture) Bytes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("bytes"))
	return rv
}
func (g GTVMBufferSubRegionCapture) Length() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("length"))
	return rv
}
func (g GTVMBufferSubRegionCapture) SubdataWithRange(range_ foundation.NSRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("subdataWithRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (g GTVMBufferSubRegionCapture) InitWithGTVMBufferRange(gTVMBuffer objectivec.IObject, range_ foundation.NSRange) GTVMBufferSubRegionCapture {
	rv := objc.SendIfResponds[GTVMBufferSubRegionCapture](g.ID, objc.Sel("initWithGTVMBuffer:range:"), gTVMBuffer, range_)
	return rv
}

func (g GTVMBufferSubRegionCapture) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTVMBufferSubRegionCapture) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTVMBufferSubRegionCapture) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTVMBufferSubRegionCapture) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}
