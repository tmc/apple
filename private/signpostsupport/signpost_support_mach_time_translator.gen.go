// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportMachTimeTranslator] class.
var (
	_SignpostSupportMachTimeTranslatorClass     SignpostSupportMachTimeTranslatorClass
	_SignpostSupportMachTimeTranslatorClassOnce sync.Once
)

func getSignpostSupportMachTimeTranslatorClass() SignpostSupportMachTimeTranslatorClass {
	_SignpostSupportMachTimeTranslatorClassOnce.Do(func() {
		_SignpostSupportMachTimeTranslatorClass = SignpostSupportMachTimeTranslatorClass{class: objc.GetClass("SignpostSupportMachTimeTranslator")}
	})
	return _SignpostSupportMachTimeTranslatorClass
}

// GetSignpostSupportMachTimeTranslatorClass returns the class object for SignpostSupportMachTimeTranslator.
func GetSignpostSupportMachTimeTranslatorClass() SignpostSupportMachTimeTranslatorClass {
	return getSignpostSupportMachTimeTranslatorClass()
}

type SignpostSupportMachTimeTranslatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportMachTimeTranslatorClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportMachTimeTranslatorClass) Alloc() SignpostSupportMachTimeTranslator {
	rv := objc.SendIfResponds[SignpostSupportMachTimeTranslator](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportMachTimeTranslator.DataRepresentation]
//   - [SignpostSupportMachTimeTranslator.AddTimestampPairWithMachAbsoluteTimeMachContinuousTime]
//   - [SignpostSupportMachTimeTranslator.MachAbsoluteTimeForMachContinuousTime]
//   - [SignpostSupportMachTimeTranslator.MachContinuousTimeForMachAbsoluteTime]
//   - [SignpostSupportMachTimeTranslator.SerializableDictionaryRepresentation]
//   - [SignpostSupportMachTimeTranslator.InitWithDictionaryRepresentation]
//   - [SignpostSupportMachTimeTranslator.InitWithDataRepresentation]
//   - [SignpostSupportMachTimeTranslator.TranslationRanges]
//   - [SignpostSupportMachTimeTranslator.StartMachAbsoluteTimes]
//   - [SignpostSupportMachTimeTranslator.StartMachContinuousTimes]
//   - [SignpostSupportMachTimeTranslator.MaxEntries]
//   - [SignpostSupportMachTimeTranslator.SetMaxEntries]
//   - [SignpostSupportMachTimeTranslator.SynchronizationQueue]
//   - [SignpostSupportMachTimeTranslator.SetSynchronizationQueue]
//   - [SignpostSupportMachTimeTranslator.IsMonitoringSleepWake]
//   - [SignpostSupportMachTimeTranslator.SetIsMonitoringSleepWake]
//   - [SignpostSupportMachTimeTranslator.ContainsContinuousTimeJumps]
type SignpostSupportMachTimeTranslator struct {
	objectivec.Object
}

// SignpostSupportMachTimeTranslatorFromID constructs a [SignpostSupportMachTimeTranslator] from an objc.ID.
func SignpostSupportMachTimeTranslatorFromID(id objc.ID) SignpostSupportMachTimeTranslator {
	return SignpostSupportMachTimeTranslator{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportMachTimeTranslator implements ISignpostSupportMachTimeTranslator.
var _ ISignpostSupportMachTimeTranslator = SignpostSupportMachTimeTranslator{}

// An interface definition for the [SignpostSupportMachTimeTranslator] class.
//
// # Methods
//
//   - [ISignpostSupportMachTimeTranslator.DataRepresentation]
//   - [ISignpostSupportMachTimeTranslator.AddTimestampPairWithMachAbsoluteTimeMachContinuousTime]
//   - [ISignpostSupportMachTimeTranslator.MachAbsoluteTimeForMachContinuousTime]
//   - [ISignpostSupportMachTimeTranslator.MachContinuousTimeForMachAbsoluteTime]
//   - [ISignpostSupportMachTimeTranslator.SerializableDictionaryRepresentation]
//   - [ISignpostSupportMachTimeTranslator.InitWithDictionaryRepresentation]
//   - [ISignpostSupportMachTimeTranslator.InitWithDataRepresentation]
//   - [ISignpostSupportMachTimeTranslator.TranslationRanges]
//   - [ISignpostSupportMachTimeTranslator.StartMachAbsoluteTimes]
//   - [ISignpostSupportMachTimeTranslator.StartMachContinuousTimes]
//   - [ISignpostSupportMachTimeTranslator.MaxEntries]
//   - [ISignpostSupportMachTimeTranslator.SetMaxEntries]
//   - [ISignpostSupportMachTimeTranslator.SynchronizationQueue]
//   - [ISignpostSupportMachTimeTranslator.SetSynchronizationQueue]
//   - [ISignpostSupportMachTimeTranslator.IsMonitoringSleepWake]
//   - [ISignpostSupportMachTimeTranslator.SetIsMonitoringSleepWake]
//   - [ISignpostSupportMachTimeTranslator.ContainsContinuousTimeJumps]
type ISignpostSupportMachTimeTranslator interface {
	objectivec.IObject

	// Topic: Methods

	DataRepresentation() objectivec.IObject
	AddTimestampPairWithMachAbsoluteTimeMachContinuousTime(time uint64, time2 uint64)
	MachAbsoluteTimeForMachContinuousTime(time uint64) uint64
	MachContinuousTimeForMachAbsoluteTime(time uint64) uint64
	SerializableDictionaryRepresentation() objectivec.IObject
	InitWithDictionaryRepresentation(representation objectivec.IObject) SignpostSupportMachTimeTranslator
	InitWithDataRepresentation(representation objectivec.IObject) SignpostSupportMachTimeTranslator
	TranslationRanges() foundation.INSArray
	StartMachAbsoluteTimes() foundation.INSArray
	StartMachContinuousTimes() foundation.INSArray
	MaxEntries() uint64
	SetMaxEntries(value uint64)
	SynchronizationQueue() objectivec.Object
	SetSynchronizationQueue(value objectivec.Object)
	IsMonitoringSleepWake() bool
	SetIsMonitoringSleepWake(value bool)
	ContainsContinuousTimeJumps() bool
}

// Init initializes the instance.
func (s SignpostSupportMachTimeTranslator) Init() SignpostSupportMachTimeTranslator {
	rv := objc.SendIfResponds[SignpostSupportMachTimeTranslator](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportMachTimeTranslator) Autorelease() SignpostSupportMachTimeTranslator {
	rv := objc.SendIfResponds[SignpostSupportMachTimeTranslator](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportMachTimeTranslator creates a new SignpostSupportMachTimeTranslator instance.
func NewSignpostSupportMachTimeTranslator() SignpostSupportMachTimeTranslator {
	class := getSignpostSupportMachTimeTranslatorClass()
	rv := objc.SendIfResponds[SignpostSupportMachTimeTranslator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportMachTimeTranslatorWithDataRepresentation(representation objectivec.IObject) SignpostSupportMachTimeTranslator {
	instance := getSignpostSupportMachTimeTranslatorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDataRepresentation:"), representation)
	return SignpostSupportMachTimeTranslatorFromID(rv)
}

func NewSignpostSupportMachTimeTranslatorWithDictionaryRepresentation(representation objectivec.IObject) SignpostSupportMachTimeTranslator {
	instance := getSignpostSupportMachTimeTranslatorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionaryRepresentation:"), representation)
	return SignpostSupportMachTimeTranslatorFromID(rv)
}

func (s SignpostSupportMachTimeTranslator) DataRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dataRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportMachTimeTranslator) AddTimestampPairWithMachAbsoluteTimeMachContinuousTime(time uint64, time2 uint64) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("addTimestampPairWithMachAbsoluteTime:machContinuousTime:"), time, time2)
}
func (s SignpostSupportMachTimeTranslator) MachAbsoluteTimeForMachContinuousTime(time uint64) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("machAbsoluteTimeForMachContinuousTime:"), time)
	return rv
}
func (s SignpostSupportMachTimeTranslator) MachContinuousTimeForMachAbsoluteTime(time uint64) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("machContinuousTimeForMachAbsoluteTime:"), time)
	return rv
}
func (s SignpostSupportMachTimeTranslator) SerializableDictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("serializableDictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportMachTimeTranslator) InitWithDictionaryRepresentation(representation objectivec.IObject) SignpostSupportMachTimeTranslator {
	rv := objc.SendIfResponds[SignpostSupportMachTimeTranslator](s.ID, objc.Sel("initWithDictionaryRepresentation:"), representation)
	return rv
}
func (s SignpostSupportMachTimeTranslator) InitWithDataRepresentation(representation objectivec.IObject) SignpostSupportMachTimeTranslator {
	rv := objc.SendIfResponds[SignpostSupportMachTimeTranslator](s.ID, objc.Sel("initWithDataRepresentation:"), representation)
	return rv
}

func (s SignpostSupportMachTimeTranslator) TranslationRanges() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("translationRanges"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostSupportMachTimeTranslator) StartMachAbsoluteTimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startMachAbsoluteTimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostSupportMachTimeTranslator) StartMachContinuousTimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startMachContinuousTimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostSupportMachTimeTranslator) MaxEntries() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("maxEntries"))
	return rv
}
func (s SignpostSupportMachTimeTranslator) SetMaxEntries(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMaxEntries:"), value)
}
func (s SignpostSupportMachTimeTranslator) SynchronizationQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("synchronizationQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SignpostSupportMachTimeTranslator) SetSynchronizationQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSynchronizationQueue:"), value)
}
func (s SignpostSupportMachTimeTranslator) IsMonitoringSleepWake() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isMonitoringSleepWake"))
	return rv
}
func (s SignpostSupportMachTimeTranslator) SetIsMonitoringSleepWake(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIsMonitoringSleepWake:"), value)
}
func (s SignpostSupportMachTimeTranslator) ContainsContinuousTimeJumps() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("containsContinuousTimeJumps"))
	return rv
}
