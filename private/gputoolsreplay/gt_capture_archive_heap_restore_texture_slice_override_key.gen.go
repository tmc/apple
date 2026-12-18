// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey] class.
var (
	_GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass     GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass
	_GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClassOnce sync.Once
)

func getGTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass() GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass {
	_GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClassOnce.Do(func() {
		_GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass = GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass{class: objc.GetClass("GTCaptureArchiveHeapRestoreTextureSliceOverrideKey")}
	})
	return _GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass
}

// GetGTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass returns the class object for GTCaptureArchiveHeapRestoreTextureSliceOverrideKey.
func GetGTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass() GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass {
	return getGTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass()
}

type GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass) Alloc() GTCaptureArchiveHeapRestoreTextureSliceOverrideKey {
	rv := objc.SendIfResponds[GTCaptureArchiveHeapRestoreTextureSliceOverrideKey](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey.DepthPlane]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey.SetDepthPlane]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey.EncodeWithCoder]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey.MipLevel]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey.SetMipLevel]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey.Plane]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey.SetPlane]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey.Slice]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey.SetSlice]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey.InitWithCoder]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey.InitWithSliceMipLevelDepthPlanePlane]
type GTCaptureArchiveHeapRestoreTextureSliceOverrideKey struct {
	objectivec.Object
}

// GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyFromID constructs a [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey] from an objc.ID.
func GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyFromID(id objc.ID) GTCaptureArchiveHeapRestoreTextureSliceOverrideKey {
	return GTCaptureArchiveHeapRestoreTextureSliceOverrideKey{objectivec.Object{ID: id}}
}

// Ensure GTCaptureArchiveHeapRestoreTextureSliceOverrideKey implements IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey.
var _ IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey = GTCaptureArchiveHeapRestoreTextureSliceOverrideKey{}

// An interface definition for the [GTCaptureArchiveHeapRestoreTextureSliceOverrideKey] class.
//
// # Methods
//
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey.DepthPlane]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey.SetDepthPlane]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey.EncodeWithCoder]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey.MipLevel]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey.SetMipLevel]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey.Plane]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey.SetPlane]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey.Slice]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey.SetSlice]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey.InitWithCoder]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey.InitWithSliceMipLevelDepthPlanePlane]
type IGTCaptureArchiveHeapRestoreTextureSliceOverrideKey interface {
	objectivec.IObject

	// Topic: Methods

	DepthPlane() uint64
	SetDepthPlane(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	MipLevel() uint64
	SetMipLevel(value uint64)
	Plane() foundation.NSNumber
	SetPlane(value foundation.NSNumber)
	Slice() uint64
	SetSlice(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTCaptureArchiveHeapRestoreTextureSliceOverrideKey
	InitWithSliceMipLevelDepthPlanePlane(slice int64, level int64, plane int64, plane2 objectivec.IObject) GTCaptureArchiveHeapRestoreTextureSliceOverrideKey
}

// Init initializes the instance.
func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) Init() GTCaptureArchiveHeapRestoreTextureSliceOverrideKey {
	rv := objc.SendIfResponds[GTCaptureArchiveHeapRestoreTextureSliceOverrideKey](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) Autorelease() GTCaptureArchiveHeapRestoreTextureSliceOverrideKey {
	rv := objc.SendIfResponds[GTCaptureArchiveHeapRestoreTextureSliceOverrideKey](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureArchiveHeapRestoreTextureSliceOverrideKey creates a new GTCaptureArchiveHeapRestoreTextureSliceOverrideKey instance.
func NewGTCaptureArchiveHeapRestoreTextureSliceOverrideKey() GTCaptureArchiveHeapRestoreTextureSliceOverrideKey {
	class := getGTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass()
	rv := objc.SendIfResponds[GTCaptureArchiveHeapRestoreTextureSliceOverrideKey](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureArchiveHeapRestoreTextureSliceOverrideKeyWithCoder(coder objectivec.IObject) GTCaptureArchiveHeapRestoreTextureSliceOverrideKey {
	instance := getGTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureArchiveHeapRestoreTextureSliceOverrideKey{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyFromID(rv)
}

func NewGTCaptureArchiveHeapRestoreTextureSliceOverrideKeyWithSliceMipLevelDepthPlanePlane(slice int64, level int64, plane int64, plane2 objectivec.IObject) GTCaptureArchiveHeapRestoreTextureSliceOverrideKey {
	instance := getGTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSlice:mipLevel:depthPlane:plane:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureArchiveHeapRestoreTextureSliceOverrideKey{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSlice:mipLevel:depthPlane:plane:"), slice, level, plane, plane2)
	return GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyFromID(rv)
}

func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) InitWithCoder(coder foundation.INSCoder) GTCaptureArchiveHeapRestoreTextureSliceOverrideKey {
	rv := objc.SendIfResponds[GTCaptureArchiveHeapRestoreTextureSliceOverrideKey](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) InitWithSliceMipLevelDepthPlanePlane(slice int64, level int64, plane int64, plane2 objectivec.IObject) GTCaptureArchiveHeapRestoreTextureSliceOverrideKey {
	rv := objc.SendIfResponds[GTCaptureArchiveHeapRestoreTextureSliceOverrideKey](g.ID, objc.Sel("initWithSlice:mipLevel:depthPlane:plane:"), slice, level, plane, plane2)
	return rv
}

func (_GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCaptureArchiveHeapRestoreTextureSliceOverrideKeyClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) DepthPlane() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("depthPlane"))
	return rv
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) SetDepthPlane(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthPlane:"), value)
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) MipLevel() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("mipLevel"))
	return rv
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) SetMipLevel(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMipLevel:"), value)
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) Plane() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("plane"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) SetPlane(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPlane:"), value)
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) Slice() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("slice"))
	return rv
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverrideKey) SetSlice(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSlice:"), value)
}
