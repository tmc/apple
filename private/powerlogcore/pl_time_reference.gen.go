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
//   - [PLTimeReference.AddTimeOffsetToMonotonicTime]
//   - [PLTimeReference.ComputeHourBucketOffset]
//   - [PLTimeReference.CurrentTime]
//   - [PLTimeReference.EntryDefinitionKey]
//   - [PLTimeReference.SetEntryDefinitionKey]
//   - [PLTimeReference.GetHourBucketOffset]
//   - [PLTimeReference.HourBucketOffset]
//   - [PLTimeReference.SetHourBucketOffset]
//   - [PLTimeReference.InitializeOffsetWithEntries]
//   - [PLTimeReference.Offset]
//   - [PLTimeReference.SetOffset]
//   - [PLTimeReference.RegisterForDayChangedNotification]
//   - [PLTimeReference.RegisterForTimeZoneChangedNotification]
//   - [PLTimeReference.RemoveTimeOffsetFromReferenceTime]
//   - [PLTimeReference.TimeManager]
//   - [PLTimeReference.SetTimeManager]
//   - [PLTimeReference.TimeReferenceType]
//   - [PLTimeReference.SetTimeReferenceType]
//   - [PLTimeReference.WriteOffsetToDefaults]
//   - [PLTimeReference.InitWithTimeManagerEntryDefinitionKeyTimeReferenceType]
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
//   - [IPLTimeReference.AddTimeOffsetToMonotonicTime]
//   - [IPLTimeReference.ComputeHourBucketOffset]
//   - [IPLTimeReference.CurrentTime]
//   - [IPLTimeReference.EntryDefinitionKey]
//   - [IPLTimeReference.SetEntryDefinitionKey]
//   - [IPLTimeReference.GetHourBucketOffset]
//   - [IPLTimeReference.HourBucketOffset]
//   - [IPLTimeReference.SetHourBucketOffset]
//   - [IPLTimeReference.InitializeOffsetWithEntries]
//   - [IPLTimeReference.Offset]
//   - [IPLTimeReference.SetOffset]
//   - [IPLTimeReference.RegisterForDayChangedNotification]
//   - [IPLTimeReference.RegisterForTimeZoneChangedNotification]
//   - [IPLTimeReference.RemoveTimeOffsetFromReferenceTime]
//   - [IPLTimeReference.TimeManager]
//   - [IPLTimeReference.SetTimeManager]
//   - [IPLTimeReference.TimeReferenceType]
//   - [IPLTimeReference.SetTimeReferenceType]
//   - [IPLTimeReference.WriteOffsetToDefaults]
//   - [IPLTimeReference.InitWithTimeManagerEntryDefinitionKeyTimeReferenceType]
type IPLTimeReference interface {
	objectivec.IObject

	// Topic: Methods

	AddTimeOffsetToMonotonicTime(time objectivec.IObject) objectivec.IObject
	ComputeHourBucketOffset() float64
	CurrentTime() objectivec.IObject
	EntryDefinitionKey() string
	SetEntryDefinitionKey(value string)
	GetHourBucketOffset() float64
	HourBucketOffset() float64
	SetHourBucketOffset(value float64)
	InitializeOffsetWithEntries(entries objectivec.IObject)
	Offset() float64
	SetOffset(value float64)
	RegisterForDayChangedNotification()
	RegisterForTimeZoneChangedNotification()
	RemoveTimeOffsetFromReferenceTime(time objectivec.IObject) objectivec.IObject
	TimeManager() unsafe.Pointer
	SetTimeManager(value unsafe.Pointer)
	TimeReferenceType() int64
	SetTimeReferenceType(value int64)
	WriteOffsetToDefaults()
	InitWithTimeManagerEntryDefinitionKeyTimeReferenceType(manager objectivec.IObject, key objectivec.IObject, type_ int64) PLTimeReference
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTimeManager:entryDefinitionKey:timeReferenceType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLTimeReference{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTimeManager:entryDefinitionKey:timeReferenceType:"), manager, key, type_)
	return PLTimeReferenceFromID(rv)
}

func (p PLTimeReference) AddTimeOffsetToMonotonicTime(time objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("addTimeOffsetToMonotonicTime:"), time)
	return objectivec.Object{ID: rv}
}
func (p PLTimeReference) ComputeHourBucketOffset() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("computeHourBucketOffset"))
	return rv
}
func (p PLTimeReference) CurrentTime() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("currentTime"))
	return objectivec.Object{ID: rv}
}
func (p PLTimeReference) GetHourBucketOffset() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("getHourBucketOffset"))
	return rv
}
func (p PLTimeReference) InitializeOffsetWithEntries(entries objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initializeOffsetWithEntries:"), entries)
}
func (p PLTimeReference) RegisterForDayChangedNotification() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("registerForDayChangedNotification"))
}
func (p PLTimeReference) RegisterForTimeZoneChangedNotification() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("registerForTimeZoneChangedNotification"))
}
func (p PLTimeReference) RemoveTimeOffsetFromReferenceTime(time objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeTimeOffsetFromReferenceTime:"), time)
	return objectivec.Object{ID: rv}
}
func (p PLTimeReference) WriteOffsetToDefaults() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("writeOffsetToDefaults"))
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

func (p PLTimeReference) EntryDefinitionKey() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryDefinitionKey"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLTimeReference) SetEntryDefinitionKey(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryDefinitionKey:"), objc.String(value))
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
