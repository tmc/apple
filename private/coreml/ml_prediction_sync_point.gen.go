// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLPredictionSyncPoint] class.
var (
	_MLPredictionSyncPointClass     MLPredictionSyncPointClass
	_MLPredictionSyncPointClassOnce sync.Once
)

func getMLPredictionSyncPointClass() MLPredictionSyncPointClass {
	_MLPredictionSyncPointClassOnce.Do(func() {
		_MLPredictionSyncPointClass = MLPredictionSyncPointClass{class: objc.GetClass("MLPredictionSyncPoint")}
	})
	return _MLPredictionSyncPointClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPredictionSyncPointClass returns the class object for MLPredictionSyncPoint.
func GetMLPredictionSyncPointClass() MLPredictionSyncPointClass {
	return getMLPredictionSyncPointClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPredictionSyncPointClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPredictionSyncPointClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLPredictionSyncPointClass) Alloc() MLPredictionSyncPoint {
	rv := objc.SendIfResponds[MLPredictionSyncPoint](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLPredictionSyncPoint.Notify]
//   - [MLPredictionSyncPoint.SharedEvent]
//   - [MLPredictionSyncPoint.Value]
//   - [MLPredictionSyncPoint.InitWithSharedEventValue]
type MLPredictionSyncPoint struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPredictionSyncPointFromID constructs a [MLPredictionSyncPoint] from an objc.ID.
func MLPredictionSyncPointFromID(id objc.ID) MLPredictionSyncPoint {
	return MLPredictionSyncPoint{objectivec.Object{ID: id}}
}

// Ensure MLPredictionSyncPoint implements IMLPredictionSyncPoint.
var _ IMLPredictionSyncPoint = MLPredictionSyncPoint{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLPredictionSyncPoint] class.
//
// # Methods
//
//   - [IMLPredictionSyncPoint.Notify]
//   - [IMLPredictionSyncPoint.SharedEvent]
//   - [IMLPredictionSyncPoint.Value]
//   - [IMLPredictionSyncPoint.InitWithSharedEventValue]
type IMLPredictionSyncPoint interface {
	objectivec.IObject

	// Topic: Methods

	Notify()
	SharedEvent() unsafe.Pointer
	Value() uint64
	InitWithSharedEventValue(event objectivec.IObject, value uint64) MLPredictionSyncPoint
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLPredictionSyncPoint) Init() MLPredictionSyncPoint {
	rv := objc.SendIfResponds[MLPredictionSyncPoint](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLPredictionSyncPoint) Autorelease() MLPredictionSyncPoint {
	rv := objc.SendIfResponds[MLPredictionSyncPoint](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLPredictionSyncPoint creates a new MLPredictionSyncPoint instance.
func NewMLPredictionSyncPoint() MLPredictionSyncPoint {
	class := getMLPredictionSyncPointClass()
	rv := objc.SendIfResponds[MLPredictionSyncPoint](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLPredictionSyncPointWithSharedEventValue(event objectivec.IObject, value uint64) MLPredictionSyncPoint {
	instance := getMLPredictionSyncPointClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSharedEvent:value:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLPredictionSyncPoint{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSharedEvent:value:"), event, value)
	return MLPredictionSyncPointFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionSyncPoint) Notify() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("notify"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionSyncPoint) InitWithSharedEventValue(event objectivec.IObject, value uint64) MLPredictionSyncPoint {
	rv := objc.SendIfResponds[MLPredictionSyncPoint](m.ID, objc.Sel("initWithSharedEvent:value:"), event, value)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionSyncPoint) SharedEvent() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("sharedEvent"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionSyncPoint) Value() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("value"))
	return rv
}
