// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostMetrics] class.
var (
	_SignpostMetricsClass     SignpostMetricsClass
	_SignpostMetricsClassOnce sync.Once
)

func getSignpostMetricsClass() SignpostMetricsClass {
	_SignpostMetricsClassOnce.Do(func() {
		_SignpostMetricsClass = SignpostMetricsClass{class: objc.GetClass("SignpostMetrics")}
	})
	return _SignpostMetricsClass
}

// GetSignpostMetricsClass returns the class object for SignpostMetrics.
func GetSignpostMetricsClass() SignpostMetricsClass {
	return getSignpostMetricsClass()
}

type SignpostMetricsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostMetricsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostMetricsClass) Alloc() SignpostMetrics {
	rv := objc.SendIfResponds[SignpostMetrics](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostMetrics.BinarySnapshot]
//   - [SignpostMetrics.CpuInstructionsKI]
//   - [SignpostMetrics.CpuTimeNsec]
//   - [SignpostMetrics.DirtyMemoryKB]
//   - [SignpostMetrics.DirtyMemoryLifetimePeakKB]
//   - [SignpostMetrics.StorageDirtiedKB]
//   - [SignpostMetrics.InitWithSnapshotDictData]
type SignpostMetrics struct {
	objectivec.Object
}

// SignpostMetricsFromID constructs a [SignpostMetrics] from an objc.ID.
func SignpostMetricsFromID(id objc.ID) SignpostMetrics {
	return SignpostMetrics{objectivec.Object{ID: id}}
}

// Ensure SignpostMetrics implements ISignpostMetrics.
var _ ISignpostMetrics = SignpostMetrics{}

// An interface definition for the [SignpostMetrics] class.
//
// # Methods
//
//   - [ISignpostMetrics.BinarySnapshot]
//   - [ISignpostMetrics.CpuInstructionsKI]
//   - [ISignpostMetrics.CpuTimeNsec]
//   - [ISignpostMetrics.DirtyMemoryKB]
//   - [ISignpostMetrics.DirtyMemoryLifetimePeakKB]
//   - [ISignpostMetrics.StorageDirtiedKB]
//   - [ISignpostMetrics.InitWithSnapshotDictData]
type ISignpostMetrics interface {
	objectivec.IObject

	// Topic: Methods

	BinarySnapshot() foundation.NSData
	CpuInstructionsKI() foundation.NSNumber
	CpuTimeNsec() foundation.NSNumber
	DirtyMemoryKB() foundation.NSNumber
	DirtyMemoryLifetimePeakKB() foundation.NSNumber
	StorageDirtiedKB() foundation.NSNumber
	InitWithSnapshotDictData(dict objectivec.IObject, data objectivec.IObject) SignpostMetrics
}

// Init initializes the instance.
func (s SignpostMetrics) Init() SignpostMetrics {
	rv := objc.SendIfResponds[SignpostMetrics](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostMetrics) Autorelease() SignpostMetrics {
	rv := objc.SendIfResponds[SignpostMetrics](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostMetrics creates a new SignpostMetrics instance.
func NewSignpostMetrics() SignpostMetrics {
	class := getSignpostMetricsClass()
	rv := objc.SendIfResponds[SignpostMetrics](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostMetricsWithSnapshotDictData(dict objectivec.IObject, data objectivec.IObject) SignpostMetrics {
	instance := getSignpostMetricsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSnapshotDict:data:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostMetrics{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSnapshotDict:data:"), dict, data)
	return SignpostMetricsFromID(rv)
}

func (s SignpostMetrics) InitWithSnapshotDictData(dict objectivec.IObject, data objectivec.IObject) SignpostMetrics {
	rv := objc.SendIfResponds[SignpostMetrics](s.ID, objc.Sel("initWithSnapshotDict:data:"), dict, data)
	return rv
}

func (_SignpostMetricsClass SignpostMetricsClass) _deltaDescription(description objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostMetricsClass.class), objc.Sel("_deltaDescription:"), description)
	return objectivec.Object{ID: rv}
}

// DeltaDescription is an exported wrapper for the private method _deltaDescription.
func (_SignpostMetricsClass SignpostMetricsClass) DeltaDescription(description objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostMetricsClass.class), objc.Sel("_deltaDescription:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_deltaDescription:"}
		return nil, err
	}
	return _SignpostMetricsClass._deltaDescription(description), nil
}

// CanDeltaDescription reports whether the receiver responds to the private selector _deltaDescription:.
func (_SignpostMetricsClass SignpostMetricsClass) CanDeltaDescription() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostMetricsClass.class), objc.Sel("_deltaDescription:"))
}
func (_SignpostMetricsClass SignpostMetricsClass) _newMetricsFromData(data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostMetricsClass.class), objc.Sel("_newMetricsFromData:"), data)
	return objectivec.Object{ID: rv}
}

// NewMetricsFromData is an exported wrapper for the private method _newMetricsFromData.
func (_SignpostMetricsClass SignpostMetricsClass) NewMetricsFromData(data objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostMetricsClass.class), objc.Sel("_newMetricsFromData:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_newMetricsFromData:"}
		return nil, err
	}
	return _SignpostMetricsClass._newMetricsFromData(data), nil
}

// CanNewMetricsFromData reports whether the receiver responds to the private selector _newMetricsFromData:.
func (_SignpostMetricsClass SignpostMetricsClass) CanNewMetricsFromData() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostMetricsClass.class), objc.Sel("_newMetricsFromData:"))
}
func (_SignpostMetricsClass SignpostMetricsClass) NewMetricsForSignpostEvent(event objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostMetricsClass.class), objc.Sel("newMetricsForSignpostEvent:"), event)
	return objectivec.Object{ID: rv}
}

func (s SignpostMetrics) BinarySnapshot() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("binarySnapshot"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (s SignpostMetrics) CpuInstructionsKI() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cpuInstructionsKI"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostMetrics) CpuTimeNsec() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cpuTimeNsec"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostMetrics) DirtyMemoryKB() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dirtyMemoryKB"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostMetrics) DirtyMemoryLifetimePeakKB() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dirtyMemoryLifetimePeakKB"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostMetrics) StorageDirtiedKB() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("storageDirtiedKB"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
