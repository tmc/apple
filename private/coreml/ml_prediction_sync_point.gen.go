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

// GetMLPredictionSyncPointClass returns the class object for MLPredictionSyncPoint.
func GetMLPredictionSyncPointClass() MLPredictionSyncPointClass {
	return getMLPredictionSyncPointClass()
}

type MLPredictionSyncPointClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLPredictionSyncPointClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLPredictionSyncPointClass) Alloc() MLPredictionSyncPoint {
	rv := objc.SendIfResponds[MLPredictionSyncPoint](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLPredictionSyncPoint.Notify]
//   - [MLPredictionSyncPoint.SharedEvent]
//   - [MLPredictionSyncPoint.Value]
//   - [MLPredictionSyncPoint.InitWithSharedEventValue]
type MLPredictionSyncPoint struct {
	objectivec.Object
}

// MLPredictionSyncPointFromID constructs a [MLPredictionSyncPoint] from an objc.ID.
func MLPredictionSyncPointFromID(id objc.ID) MLPredictionSyncPoint {
	return MLPredictionSyncPoint{objectivec.Object{ID: id}}
}

// Ensure MLPredictionSyncPoint implements IMLPredictionSyncPoint.
var _ IMLPredictionSyncPoint = MLPredictionSyncPoint{}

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

// Init initializes the instance.
func (m MLPredictionSyncPoint) Init() MLPredictionSyncPoint {
	rv := objc.SendIfResponds[MLPredictionSyncPoint](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLPredictionSyncPoint) Autorelease() MLPredictionSyncPoint {
	rv := objc.SendIfResponds[MLPredictionSyncPoint](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLPredictionSyncPoint creates a new MLPredictionSyncPoint instance.
func NewMLPredictionSyncPoint() MLPredictionSyncPoint {
	class := getMLPredictionSyncPointClass()
	rv := objc.SendIfResponds[MLPredictionSyncPoint](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMLPredictionSyncPointWithSharedEventValue(event objectivec.IObject, value uint64) MLPredictionSyncPoint {
	instance := getMLPredictionSyncPointClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSharedEvent:value:"), event, value)
	return MLPredictionSyncPointFromID(rv)
}

func (m MLPredictionSyncPoint) Notify() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("notify"))
}
func (m MLPredictionSyncPoint) InitWithSharedEventValue(event objectivec.IObject, value uint64) MLPredictionSyncPoint {
	rv := objc.SendIfResponds[MLPredictionSyncPoint](m.ID, objc.Sel("initWithSharedEvent:value:"), event, value)
	return rv
}

func (m MLPredictionSyncPoint) SharedEvent() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("sharedEvent"))
	return rv
}
func (m MLPredictionSyncPoint) Value() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("value"))
	return rv
}
