// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLTimeReference] class.
var (
	_PLTimeReferenceClass     PLTimeReferenceClass
	_PLTimeReferenceClassOnce sync.Once
)

func getPLTimeReferenceClass() PLTimeReferenceClass {
	_PLTimeReferenceClassOnce.Do(func() {
		_PLTimeReferenceClass = PLTimeReferenceClass{class: objc.GetClass("PLTimeReference")}
	})
	return _PLTimeReferenceClass
}

// GetPLTimeReferenceClass returns the class object for PLTimeReference.
func GetPLTimeReferenceClass() PLTimeReferenceClass {
	return getPLTimeReferenceClass()
}

type PLTimeReferenceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLTimeReferenceClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLTimeReferenceClass) Alloc() PLTimeReference {
	rv := objc.SendIfResponds[PLTimeReference](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLTimeReference.RegisterForDayChangedNotification]
//   - [PLTimeReference.GetHourBucketOffset]
//   - [PLTimeReference.RegisterForTimeZoneChangedNotification]
//   - [PLTimeReference.CurrentTime]
//   - [PLTimeReference.RemoveTimeOffsetFromReferenceTime]
//   - [PLTimeReference.WriteOffsetToDefaults]
//   - [PLTimeReference.InitializeOffsetWithEntries]
//   - [PLTimeReference.AddTimeOffsetToMonotonicTime]
//   - [PLTimeReference.ComputeHourBucketOffset]
//   - [PLTimeReference.InitWithTimeManagerEntryDefinitionKeyTimeReferenceType]
//   - [PLTimeReference.HourBucketOffset]
//   - [PLTimeReference.SetHourBucketOffset]
//   - [PLTimeReference.Offset]
//   - [PLTimeReference.SetOffset]
//   - [PLTimeReference.TimeManager]
//   - [PLTimeReference.SetTimeManager]
//   - [PLTimeReference.TimeReferenceType]
//   - [PLTimeReference.SetTimeReferenceType]
//   - [PLTimeReference.EntryDefinitionKey]
//   - [PLTimeReference.SetEntryDefinitionKey]
type PLTimeReference struct {
	objectivec.Object
}

// PLTimeReferenceFromID constructs a [PLTimeReference] from an objc.ID.
func PLTimeReferenceFromID(id objc.ID) PLTimeReference {
	return PLTimeReference{objectivec.Object{ID: id}}
}

// Ensure PLTimeReference implements IPLTimeReference.
var _ IPLTimeReference = PLTimeReference{}

// An interface definition for the [PLTimeReference] class.
//
// # Methods
//
//   - [IPLTimeReference.RegisterForDayChangedNotification]
//   - [IPLTimeReference.GetHourBucketOffset]
//   - [IPLTimeReference.RegisterForTimeZoneChangedNotification]
//   - [IPLTimeReference.CurrentTime]
//   - [IPLTimeReference.RemoveTimeOffsetFromReferenceTime]
//   - [IPLTimeReference.WriteOffsetToDefaults]
//   - [IPLTimeReference.InitializeOffsetWithEntries]
//   - [IPLTimeReference.AddTimeOffsetToMonotonicTime]
//   - [IPLTimeReference.ComputeHourBucketOffset]
//   - [IPLTimeReference.InitWithTimeManagerEntryDefinitionKeyTimeReferenceType]
//   - [IPLTimeReference.HourBucketOffset]
//   - [IPLTimeReference.SetHourBucketOffset]
//   - [IPLTimeReference.Offset]
//   - [IPLTimeReference.SetOffset]
//   - [IPLTimeReference.TimeManager]
//   - [IPLTimeReference.SetTimeManager]
//   - [IPLTimeReference.TimeReferenceType]
//   - [IPLTimeReference.SetTimeReferenceType]
//   - [IPLTimeReference.EntryDefinitionKey]
//   - [IPLTimeReference.SetEntryDefinitionKey]
type IPLTimeReference interface {
	objectivec.IObject

	// Topic: Methods

	RegisterForDayChangedNotification()
	GetHourBucketOffset() float64
	RegisterForTimeZoneChangedNotification()
	CurrentTime() objectivec.IObject
	RemoveTimeOffsetFromReferenceTime(time objectivec.IObject) objectivec.IObject
	WriteOffsetToDefaults()
	InitializeOffsetWithEntries(entries objectivec.IObject) PLTimeReference
	AddTimeOffsetToMonotonicTime(time objectivec.IObject) objectivec.IObject
	ComputeHourBucketOffset() float64
	InitWithTimeManagerEntryDefinitionKeyTimeReferenceType(manager objectivec.IObject, key objectivec.IObject, type_ int64) PLTimeReference
	HourBucketOffset() float64
	SetHourBucketOffset(value float64)
	Offset() float64
	SetOffset(value float64)
	TimeManager() unsafe.Pointer
	SetTimeManager(value unsafe.Pointer)
	TimeReferenceType() int64
	SetTimeReferenceType(value int64)
	EntryDefinitionKey() string
	SetEntryDefinitionKey(value string)
}

// Init initializes the instance.
func (p PLTimeReference) Init() PLTimeReference {
	rv := objc.SendIfResponds[PLTimeReference](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLTimeReference) Autorelease() PLTimeReference {
	rv := objc.SendIfResponds[PLTimeReference](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLTimeReference creates a new PLTimeReference instance.
func NewPLTimeReference() PLTimeReference {
	class := getPLTimeReferenceClass()
	rv := objc.SendIfResponds[PLTimeReference](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLTimeReferenceWithTimeManagerEntryDefinitionKeyTimeReferenceType(manager objectivec.IObject, key objectivec.IObject, type_ int64) PLTimeReference {
	instance := getPLTimeReferenceClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTimeManager:entryDefinitionKey:timeReferenceType:"), manager, key, type_)
	return PLTimeReferenceFromID(rv)
}

func (p PLTimeReference) RegisterForDayChangedNotification() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("registerForDayChangedNotification"))
}
func (p PLTimeReference) GetHourBucketOffset() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("getHourBucketOffset"))
	return rv
}
func (p PLTimeReference) RegisterForTimeZoneChangedNotification() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("registerForTimeZoneChangedNotification"))
}
func (p PLTimeReference) CurrentTime() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("currentTime"))
	return objectivec.Object{ID: rv}
}
func (p PLTimeReference) RemoveTimeOffsetFromReferenceTime(time objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeTimeOffsetFromReferenceTime:"), time)
	return objectivec.Object{ID: rv}
}
func (p PLTimeReference) WriteOffsetToDefaults() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("writeOffsetToDefaults"))
}
func (p PLTimeReference) InitializeOffsetWithEntries(entries objectivec.IObject) PLTimeReference {
	rv := objc.SendIfResponds[PLTimeReference](p.ID, objc.Sel("initializeOffsetWithEntries:"), entries)
	return rv
}
func (p PLTimeReference) AddTimeOffsetToMonotonicTime(time objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("addTimeOffsetToMonotonicTime:"), time)
	return objectivec.Object{ID: rv}
}
func (p PLTimeReference) ComputeHourBucketOffset() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("computeHourBucketOffset"))
	return rv
}
func (p PLTimeReference) InitWithTimeManagerEntryDefinitionKeyTimeReferenceType(manager objectivec.IObject, key objectivec.IObject, type_ int64) PLTimeReference {
	rv := objc.SendIfResponds[PLTimeReference](p.ID, objc.Sel("initWithTimeManager:entryDefinitionKey:timeReferenceType:"), manager, key, type_)
	return rv
}

func (_PLTimeReferenceClass PLTimeReferenceClass) DefaultsKeyFromEntryDefinitionKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLTimeReferenceClass.class), objc.Sel("defaultsKeyFromEntryDefinitionKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLTimeReferenceClass PLTimeReferenceClass) HourBucketOffsetKeyFromEntryDefinitionKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLTimeReferenceClass.class), objc.Sel("hourBucketOffsetKeyFromEntryDefinitionKey:"), key)
	return objectivec.Object{ID: rv}
}

func (p PLTimeReference) HourBucketOffset() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("hourBucketOffset"))
	return rv
}
func (p PLTimeReference) SetHourBucketOffset(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHourBucketOffset:"), value)
}
func (p PLTimeReference) Offset() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("offset"))
	return rv
}
func (p PLTimeReference) SetOffset(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOffset:"), value)
}
func (p PLTimeReference) TimeManager() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("timeManager"))
	return rv
}
func (p PLTimeReference) SetTimeManager(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTimeManager:"), value)
}
func (p PLTimeReference) TimeReferenceType() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("timeReferenceType"))
	return rv
}
func (p PLTimeReference) SetTimeReferenceType(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTimeReferenceType:"), value)
}
func (p PLTimeReference) EntryDefinitionKey() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryDefinitionKey"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLTimeReference) SetEntryDefinitionKey(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryDefinitionKey:"), objc.String(value))
}
