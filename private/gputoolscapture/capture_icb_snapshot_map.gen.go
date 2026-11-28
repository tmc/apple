// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureICBSnapshotMap] class.
var (
	_CaptureICBSnapshotMapClass     CaptureICBSnapshotMapClass
	_CaptureICBSnapshotMapClassOnce sync.Once
)

func getCaptureICBSnapshotMapClass() CaptureICBSnapshotMapClass {
	_CaptureICBSnapshotMapClassOnce.Do(func() {
		_CaptureICBSnapshotMapClass = CaptureICBSnapshotMapClass{class: objc.GetClass("CaptureICBSnapshotMap")}
	})
	return _CaptureICBSnapshotMapClass
}

// GetCaptureICBSnapshotMapClass returns the class object for CaptureICBSnapshotMap.
func GetCaptureICBSnapshotMapClass() CaptureICBSnapshotMapClass {
	return getCaptureICBSnapshotMapClass()
}

type CaptureICBSnapshotMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureICBSnapshotMapClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureICBSnapshotMapClass) Alloc() CaptureICBSnapshotMap {
	rv := objc.SendIfResponds[CaptureICBSnapshotMap](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureICBSnapshotMap.ClearOnBarrier]
//   - [CaptureICBSnapshotMap.Create]
//   - [CaptureICBSnapshotMap.Find]
//   - [CaptureICBSnapshotMap.Remove]
type CaptureICBSnapshotMap struct {
	objectivec.Object
}

// CaptureICBSnapshotMapFromID constructs a [CaptureICBSnapshotMap] from an objc.ID.
func CaptureICBSnapshotMapFromID(id objc.ID) CaptureICBSnapshotMap {
	return CaptureICBSnapshotMap{objectivec.Object{ID: id}}
}

// Ensure CaptureICBSnapshotMap implements ICaptureICBSnapshotMap.
var _ ICaptureICBSnapshotMap = CaptureICBSnapshotMap{}

// An interface definition for the [CaptureICBSnapshotMap] class.
//
// # Methods
//
//   - [ICaptureICBSnapshotMap.ClearOnBarrier]
//   - [ICaptureICBSnapshotMap.Create]
//   - [ICaptureICBSnapshotMap.Find]
//   - [ICaptureICBSnapshotMap.Remove]
type ICaptureICBSnapshotMap interface {
	objectivec.IObject

	// Topic: Methods

	ClearOnBarrier(barrier uint64)
	Create(create objectivec.IObject) *CaptureFuncSnapshot
	Find(find objectivec.IObject) *CaptureFuncSnapshot
	Remove(remove objectivec.IObject)
}

// Init initializes the instance.
func (c CaptureICBSnapshotMap) Init() CaptureICBSnapshotMap {
	rv := objc.SendIfResponds[CaptureICBSnapshotMap](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureICBSnapshotMap) Autorelease() CaptureICBSnapshotMap {
	rv := objc.SendIfResponds[CaptureICBSnapshotMap](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureICBSnapshotMap creates a new CaptureICBSnapshotMap instance.
func NewCaptureICBSnapshotMap() CaptureICBSnapshotMap {
	class := getCaptureICBSnapshotMapClass()
	rv := objc.SendIfResponds[CaptureICBSnapshotMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (c CaptureICBSnapshotMap) ClearOnBarrier(barrier uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("clearOnBarrier:"), barrier)
}
func (c CaptureICBSnapshotMap) Create(create objectivec.IObject) *CaptureFuncSnapshot {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("create:"), create)
	return (*CaptureFuncSnapshot)(rv)
}
func (c CaptureICBSnapshotMap) Find(find objectivec.IObject) *CaptureFuncSnapshot {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("find:"), find)
	return (*CaptureFuncSnapshot)(rv)
}
func (c CaptureICBSnapshotMap) Remove(remove objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("remove:"), remove)
}
