// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportMachTimeTranslationRange] class.
var (
	_SignpostSupportMachTimeTranslationRangeClass     SignpostSupportMachTimeTranslationRangeClass
	_SignpostSupportMachTimeTranslationRangeClassOnce sync.Once
)

func getSignpostSupportMachTimeTranslationRangeClass() SignpostSupportMachTimeTranslationRangeClass {
	_SignpostSupportMachTimeTranslationRangeClassOnce.Do(func() {
		_SignpostSupportMachTimeTranslationRangeClass = SignpostSupportMachTimeTranslationRangeClass{class: objc.GetClass("SignpostSupportMachTimeTranslationRange")}
	})
	return _SignpostSupportMachTimeTranslationRangeClass
}

// GetSignpostSupportMachTimeTranslationRangeClass returns the class object for SignpostSupportMachTimeTranslationRange.
func GetSignpostSupportMachTimeTranslationRangeClass() SignpostSupportMachTimeTranslationRangeClass {
	return getSignpostSupportMachTimeTranslationRangeClass()
}

type SignpostSupportMachTimeTranslationRangeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportMachTimeTranslationRangeClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportMachTimeTranslationRangeClass) Alloc() SignpostSupportMachTimeTranslationRange {
	rv := objc.SendIfResponds[SignpostSupportMachTimeTranslationRange](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportMachTimeTranslationRange.AbsoluteMinusContinuousDelta]
//   - [SignpostSupportMachTimeTranslationRange.ContainsMachAbsoluteTime]
//   - [SignpostSupportMachTimeTranslationRange.ContainsMachContinuousTime]
//   - [SignpostSupportMachTimeTranslationRange.ContinuousMinusAbsoluteDelta]
//   - [SignpostSupportMachTimeTranslationRange.EndMachAbsoluteTime]
//   - [SignpostSupportMachTimeTranslationRange.EndMachContinuousTime]
//   - [SignpostSupportMachTimeTranslationRange.MachAbsoluteTimeForMachContinuousTime]
//   - [SignpostSupportMachTimeTranslationRange.MachContinuousTimeDuration]
//   - [SignpostSupportMachTimeTranslationRange.MachContinuousTimeForMachAbsoluteTime]
//   - [SignpostSupportMachTimeTranslationRange.SerializableArrayRepresentation]
//   - [SignpostSupportMachTimeTranslationRange.SetEndMachAbsoluteTimestampEndMachContinuousTime]
//   - [SignpostSupportMachTimeTranslationRange.StartMachAbsoluteTime]
//   - [SignpostSupportMachTimeTranslationRange.StartMachContinuousTime]
//   - [SignpostSupportMachTimeTranslationRange.InitWithArrayRepresentation]
//   - [SignpostSupportMachTimeTranslationRange.InitWithStartMachAbsoluteTimeStartContinuousTime]
type SignpostSupportMachTimeTranslationRange struct {
	objectivec.Object
}

// SignpostSupportMachTimeTranslationRangeFromID constructs a [SignpostSupportMachTimeTranslationRange] from an objc.ID.
func SignpostSupportMachTimeTranslationRangeFromID(id objc.ID) SignpostSupportMachTimeTranslationRange {
	return SignpostSupportMachTimeTranslationRange{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportMachTimeTranslationRange implements ISignpostSupportMachTimeTranslationRange.
var _ ISignpostSupportMachTimeTranslationRange = SignpostSupportMachTimeTranslationRange{}

// An interface definition for the [SignpostSupportMachTimeTranslationRange] class.
//
// # Methods
//
//   - [ISignpostSupportMachTimeTranslationRange.AbsoluteMinusContinuousDelta]
//   - [ISignpostSupportMachTimeTranslationRange.ContainsMachAbsoluteTime]
//   - [ISignpostSupportMachTimeTranslationRange.ContainsMachContinuousTime]
//   - [ISignpostSupportMachTimeTranslationRange.ContinuousMinusAbsoluteDelta]
//   - [ISignpostSupportMachTimeTranslationRange.EndMachAbsoluteTime]
//   - [ISignpostSupportMachTimeTranslationRange.EndMachContinuousTime]
//   - [ISignpostSupportMachTimeTranslationRange.MachAbsoluteTimeForMachContinuousTime]
//   - [ISignpostSupportMachTimeTranslationRange.MachContinuousTimeDuration]
//   - [ISignpostSupportMachTimeTranslationRange.MachContinuousTimeForMachAbsoluteTime]
//   - [ISignpostSupportMachTimeTranslationRange.SerializableArrayRepresentation]
//   - [ISignpostSupportMachTimeTranslationRange.SetEndMachAbsoluteTimestampEndMachContinuousTime]
//   - [ISignpostSupportMachTimeTranslationRange.StartMachAbsoluteTime]
//   - [ISignpostSupportMachTimeTranslationRange.StartMachContinuousTime]
//   - [ISignpostSupportMachTimeTranslationRange.InitWithArrayRepresentation]
//   - [ISignpostSupportMachTimeTranslationRange.InitWithStartMachAbsoluteTimeStartContinuousTime]
type ISignpostSupportMachTimeTranslationRange interface {
	objectivec.IObject

	// Topic: Methods

	AbsoluteMinusContinuousDelta() int64
	ContainsMachAbsoluteTime(time uint64) bool
	ContainsMachContinuousTime(time uint64) bool
	ContinuousMinusAbsoluteDelta() int64
	EndMachAbsoluteTime() uint64
	EndMachContinuousTime() uint64
	MachAbsoluteTimeForMachContinuousTime(time uint64) uint64
	MachContinuousTimeDuration() uint64
	MachContinuousTimeForMachAbsoluteTime(time uint64) uint64
	SerializableArrayRepresentation() objectivec.IObject
	SetEndMachAbsoluteTimestampEndMachContinuousTime(timestamp uint64, time uint64) bool
	StartMachAbsoluteTime() uint64
	StartMachContinuousTime() uint64
	InitWithArrayRepresentation(representation objectivec.IObject) SignpostSupportMachTimeTranslationRange
	InitWithStartMachAbsoluteTimeStartContinuousTime(time uint64, time2 uint64) SignpostSupportMachTimeTranslationRange
}

// Init initializes the instance.
func (s SignpostSupportMachTimeTranslationRange) Init() SignpostSupportMachTimeTranslationRange {
	rv := objc.SendIfResponds[SignpostSupportMachTimeTranslationRange](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportMachTimeTranslationRange) Autorelease() SignpostSupportMachTimeTranslationRange {
	rv := objc.SendIfResponds[SignpostSupportMachTimeTranslationRange](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportMachTimeTranslationRange creates a new SignpostSupportMachTimeTranslationRange instance.
func NewSignpostSupportMachTimeTranslationRange() SignpostSupportMachTimeTranslationRange {
	class := getSignpostSupportMachTimeTranslationRangeClass()
	rv := objc.SendIfResponds[SignpostSupportMachTimeTranslationRange](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportMachTimeTranslationRangeWithArrayRepresentation(representation objectivec.IObject) SignpostSupportMachTimeTranslationRange {
	instance := getSignpostSupportMachTimeTranslationRangeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithArrayRepresentation:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportMachTimeTranslationRange{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArrayRepresentation:"), representation)
	return SignpostSupportMachTimeTranslationRangeFromID(rv)
}

func NewSignpostSupportMachTimeTranslationRangeWithStartMachAbsoluteTimeStartContinuousTime(time uint64, time2 uint64) SignpostSupportMachTimeTranslationRange {
	instance := getSignpostSupportMachTimeTranslationRangeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMachAbsoluteTime:startContinuousTime:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportMachTimeTranslationRange{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMachAbsoluteTime:startContinuousTime:"), time, time2)
	return SignpostSupportMachTimeTranslationRangeFromID(rv)
}

func (s SignpostSupportMachTimeTranslationRange) ContainsMachAbsoluteTime(time uint64) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("containsMachAbsoluteTime:"), time)
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) ContainsMachContinuousTime(time uint64) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("containsMachContinuousTime:"), time)
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) MachAbsoluteTimeForMachContinuousTime(time uint64) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("machAbsoluteTimeForMachContinuousTime:"), time)
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) MachContinuousTimeForMachAbsoluteTime(time uint64) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("machContinuousTimeForMachAbsoluteTime:"), time)
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) SerializableArrayRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("serializableArrayRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportMachTimeTranslationRange) SetEndMachAbsoluteTimestampEndMachContinuousTime(timestamp uint64, time uint64) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("setEndMachAbsoluteTimestamp:endMachContinuousTime:"), timestamp, time)
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) InitWithArrayRepresentation(representation objectivec.IObject) SignpostSupportMachTimeTranslationRange {
	rv := objc.SendIfResponds[SignpostSupportMachTimeTranslationRange](s.ID, objc.Sel("initWithArrayRepresentation:"), representation)
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) InitWithStartMachAbsoluteTimeStartContinuousTime(time uint64, time2 uint64) SignpostSupportMachTimeTranslationRange {
	rv := objc.SendIfResponds[SignpostSupportMachTimeTranslationRange](s.ID, objc.Sel("initWithStartMachAbsoluteTime:startContinuousTime:"), time, time2)
	return rv
}

func (s SignpostSupportMachTimeTranslationRange) AbsoluteMinusContinuousDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("absoluteMinusContinuousDelta"))
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) ContinuousMinusAbsoluteDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("continuousMinusAbsoluteDelta"))
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) EndMachAbsoluteTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachAbsoluteTime"))
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) MachContinuousTimeDuration() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("machContinuousTimeDuration"))
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) StartMachAbsoluteTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachAbsoluteTime"))
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
