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
//   - [SignpostSupportMachTimeTranslationRange.SerializableArrayRepresentation]
//   - [SignpostSupportMachTimeTranslationRange.ContainsMachAbsoluteTime]
//   - [SignpostSupportMachTimeTranslationRange.ContainsMachContinuousTime]
//   - [SignpostSupportMachTimeTranslationRange.MachAbsoluteTimeForMachContinuousTime]
//   - [SignpostSupportMachTimeTranslationRange.MachContinuousTimeForMachAbsoluteTime]
//   - [SignpostSupportMachTimeTranslationRange.SetEndMachAbsoluteTimestampEndMachContinuousTime]
//   - [SignpostSupportMachTimeTranslationRange.InitWithArrayRepresentation]
//   - [SignpostSupportMachTimeTranslationRange.InitWithStartMachAbsoluteTimeStartContinuousTime]
//   - [SignpostSupportMachTimeTranslationRange.StartMachAbsoluteTime]
//   - [SignpostSupportMachTimeTranslationRange.EndMachAbsoluteTime]
//   - [SignpostSupportMachTimeTranslationRange.StartMachContinuousTime]
//   - [SignpostSupportMachTimeTranslationRange.EndMachContinuousTime]
//   - [SignpostSupportMachTimeTranslationRange.AbsoluteMinusContinuousDelta]
//   - [SignpostSupportMachTimeTranslationRange.ContinuousMinusAbsoluteDelta]
//   - [SignpostSupportMachTimeTranslationRange.MachContinuousTimeDuration]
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
//   - [ISignpostSupportMachTimeTranslationRange.SerializableArrayRepresentation]
//   - [ISignpostSupportMachTimeTranslationRange.ContainsMachAbsoluteTime]
//   - [ISignpostSupportMachTimeTranslationRange.ContainsMachContinuousTime]
//   - [ISignpostSupportMachTimeTranslationRange.MachAbsoluteTimeForMachContinuousTime]
//   - [ISignpostSupportMachTimeTranslationRange.MachContinuousTimeForMachAbsoluteTime]
//   - [ISignpostSupportMachTimeTranslationRange.SetEndMachAbsoluteTimestampEndMachContinuousTime]
//   - [ISignpostSupportMachTimeTranslationRange.InitWithArrayRepresentation]
//   - [ISignpostSupportMachTimeTranslationRange.InitWithStartMachAbsoluteTimeStartContinuousTime]
//   - [ISignpostSupportMachTimeTranslationRange.StartMachAbsoluteTime]
//   - [ISignpostSupportMachTimeTranslationRange.EndMachAbsoluteTime]
//   - [ISignpostSupportMachTimeTranslationRange.StartMachContinuousTime]
//   - [ISignpostSupportMachTimeTranslationRange.EndMachContinuousTime]
//   - [ISignpostSupportMachTimeTranslationRange.AbsoluteMinusContinuousDelta]
//   - [ISignpostSupportMachTimeTranslationRange.ContinuousMinusAbsoluteDelta]
//   - [ISignpostSupportMachTimeTranslationRange.MachContinuousTimeDuration]
type ISignpostSupportMachTimeTranslationRange interface {
	objectivec.IObject

	// Topic: Methods

	SerializableArrayRepresentation() objectivec.IObject
	ContainsMachAbsoluteTime(time uint64) bool
	ContainsMachContinuousTime(time uint64) bool
	MachAbsoluteTimeForMachContinuousTime(time uint64) uint64
	MachContinuousTimeForMachAbsoluteTime(time uint64) uint64
	SetEndMachAbsoluteTimestampEndMachContinuousTime(timestamp uint64, time uint64) bool
	InitWithArrayRepresentation(representation objectivec.IObject) SignpostSupportMachTimeTranslationRange
	InitWithStartMachAbsoluteTimeStartContinuousTime(time uint64, time2 uint64) SignpostSupportMachTimeTranslationRange
	StartMachAbsoluteTime() uint64
	EndMachAbsoluteTime() uint64
	StartMachContinuousTime() uint64
	EndMachContinuousTime() uint64
	AbsoluteMinusContinuousDelta() int64
	ContinuousMinusAbsoluteDelta() int64
	MachContinuousTimeDuration() uint64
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArrayRepresentation:"), representation)
	return SignpostSupportMachTimeTranslationRangeFromID(rv)
}

func NewSignpostSupportMachTimeTranslationRangeWithStartMachAbsoluteTimeStartContinuousTime(time uint64, time2 uint64) SignpostSupportMachTimeTranslationRange {
	instance := getSignpostSupportMachTimeTranslationRangeClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMachAbsoluteTime:startContinuousTime:"), time, time2)
	return SignpostSupportMachTimeTranslationRangeFromID(rv)
}

func (s SignpostSupportMachTimeTranslationRange) SerializableArrayRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("serializableArrayRepresentation"))
	return objectivec.Object{ID: rv}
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

func (s SignpostSupportMachTimeTranslationRange) StartMachAbsoluteTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachAbsoluteTime"))
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) EndMachAbsoluteTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachAbsoluteTime"))
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SignpostSupportMachTimeTranslationRange) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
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
func (s SignpostSupportMachTimeTranslationRange) MachContinuousTimeDuration() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("machContinuousTimeDuration"))
	return rv
}
