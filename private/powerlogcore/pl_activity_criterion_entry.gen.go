// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLActivityCriterionEntry] class.
var (
	_PLActivityCriterionEntryClass     PLActivityCriterionEntryClass
	_PLActivityCriterionEntryClassOnce sync.Once
)

func getPLActivityCriterionEntryClass() PLActivityCriterionEntryClass {
	_PLActivityCriterionEntryClassOnce.Do(func() {
		_PLActivityCriterionEntryClass = PLActivityCriterionEntryClass{class: objc.GetClass("PLActivityCriterionEntry")}
	})
	return _PLActivityCriterionEntryClass
}

// GetPLActivityCriterionEntryClass returns the class object for PLActivityCriterionEntry.
func GetPLActivityCriterionEntryClass() PLActivityCriterionEntryClass {
	return getPLActivityCriterionEntryClass()
}

type PLActivityCriterionEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLActivityCriterionEntryClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLActivityCriterionEntryClass) Alloc() PLActivityCriterionEntry {
	rv := objc.SendIfResponds[PLActivityCriterionEntry](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLActivityCriterionEntry.ScheduleEntryListener]
//   - [PLActivityCriterionEntry.InitWithEntryKeyWithFilterWithCriterionBlock]
//   - [PLActivityCriterionEntry.InitWithEntryKeyWithCriterionBlock]
//   - [PLActivityCriterionEntry.CriterionBlock]
//   - [PLActivityCriterionEntry.SetCriterionBlock]
//   - [PLActivityCriterionEntry.Filter]
//   - [PLActivityCriterionEntry.SetFilter]
//   - [PLActivityCriterionEntry.EntryListener]
//   - [PLActivityCriterionEntry.SetEntryListener]
//   - [PLActivityCriterionEntry.EntryKey]
type PLActivityCriterionEntry struct {
	PLActivityCriterion
}

// PLActivityCriterionEntryFromID constructs a [PLActivityCriterionEntry] from an objc.ID.
func PLActivityCriterionEntryFromID(id objc.ID) PLActivityCriterionEntry {
	return PLActivityCriterionEntry{PLActivityCriterion: PLActivityCriterionFromID(id)}
}

// Ensure PLActivityCriterionEntry implements IPLActivityCriterionEntry.
var _ IPLActivityCriterionEntry = PLActivityCriterionEntry{}

// An interface definition for the [PLActivityCriterionEntry] class.
//
// # Methods
//
//   - [IPLActivityCriterionEntry.ScheduleEntryListener]
//   - [IPLActivityCriterionEntry.InitWithEntryKeyWithFilterWithCriterionBlock]
//   - [IPLActivityCriterionEntry.InitWithEntryKeyWithCriterionBlock]
//   - [IPLActivityCriterionEntry.CriterionBlock]
//   - [IPLActivityCriterionEntry.SetCriterionBlock]
//   - [IPLActivityCriterionEntry.Filter]
//   - [IPLActivityCriterionEntry.SetFilter]
//   - [IPLActivityCriterionEntry.EntryListener]
//   - [IPLActivityCriterionEntry.SetEntryListener]
//   - [IPLActivityCriterionEntry.EntryKey]
type IPLActivityCriterionEntry interface {
	IPLActivityCriterion

	// Topic: Methods

	ScheduleEntryListener()
	InitWithEntryKeyWithFilterWithCriterionBlock(key objectivec.IObject, filter objectivec.IObject, block unsafe.Pointer) PLActivityCriterionEntry
	InitWithEntryKeyWithCriterionBlock(key objectivec.IObject, block unsafe.Pointer) PLActivityCriterionEntry
	CriterionBlock() unsafe.Pointer
	SetCriterionBlock(value unsafe.Pointer)
	Filter() foundation.INSDictionary
	SetFilter(value foundation.INSDictionary)
	EntryListener() IPLEntryNotificationOperatorComposition
	SetEntryListener(value IPLEntryNotificationOperatorComposition)
	EntryKey() string
}

// Init initializes the instance.
func (p PLActivityCriterionEntry) Init() PLActivityCriterionEntry {
	rv := objc.SendIfResponds[PLActivityCriterionEntry](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLActivityCriterionEntry) Autorelease() PLActivityCriterionEntry {
	rv := objc.SendIfResponds[PLActivityCriterionEntry](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLActivityCriterionEntry creates a new PLActivityCriterionEntry instance.
func NewPLActivityCriterionEntry() PLActivityCriterionEntry {
	class := getPLActivityCriterionEntryClass()
	rv := objc.SendIfResponds[PLActivityCriterionEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLActivityCriterionEntryWithEntryKeyWithCriterionBlock(key objectivec.IObject, block unsafe.Pointer) PLActivityCriterionEntry {
	instance := getPLActivityCriterionEntryClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withCriterionBlock:"), key, block)
	return PLActivityCriterionEntryFromID(rv)
}

func NewPLActivityCriterionEntryWithEntryKeyWithFilterWithCriterionBlock(key objectivec.IObject, filter objectivec.IObject, block unsafe.Pointer) PLActivityCriterionEntry {
	instance := getPLActivityCriterionEntryClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withFilter:withCriterionBlock:"), key, filter, block)
	return PLActivityCriterionEntryFromID(rv)
}

func (p PLActivityCriterionEntry) ScheduleEntryListener() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("scheduleEntryListener"))
}
func (p PLActivityCriterionEntry) InitWithEntryKeyWithFilterWithCriterionBlock(key objectivec.IObject, filter objectivec.IObject, block unsafe.Pointer) PLActivityCriterionEntry {
	rv := objc.SendIfResponds[PLActivityCriterionEntry](p.ID, objc.Sel("initWithEntryKey:withFilter:withCriterionBlock:"), key, filter, block)
	return rv
}
func (p PLActivityCriterionEntry) InitWithEntryKeyWithCriterionBlock(key objectivec.IObject, block unsafe.Pointer) PLActivityCriterionEntry {
	rv := objc.SendIfResponds[PLActivityCriterionEntry](p.ID, objc.Sel("initWithEntryKey:withCriterionBlock:"), key, block)
	return rv
}

func (_PLActivityCriterionEntryClass PLActivityCriterionEntryClass) DisplayOffCriterion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityCriterionEntryClass.class), objc.Sel("displayOffCriterion"))
	return objectivec.Object{ID: rv}
}
func (_PLActivityCriterionEntryClass PLActivityCriterionEntryClass) PluggedInCriterion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityCriterionEntryClass.class), objc.Sel("pluggedInCriterion"))
	return objectivec.Object{ID: rv}
}
func (_PLActivityCriterionEntryClass PLActivityCriterionEntryClass) AudioOffCriterion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityCriterionEntryClass.class), objc.Sel("audioOffCriterion"))
	return objectivec.Object{ID: rv}
}

func (p PLActivityCriterionEntry) CriterionBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("criterionBlock"))
	return rv
}
func (p PLActivityCriterionEntry) SetCriterionBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCriterionBlock:"), value)
}
func (p PLActivityCriterionEntry) Filter() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filter"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLActivityCriterionEntry) SetFilter(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilter:"), value)
}
func (p PLActivityCriterionEntry) EntryListener() IPLEntryNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryListener"))
	return PLEntryNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLActivityCriterionEntry) SetEntryListener(value IPLEntryNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryListener:"), value)
}
func (p PLActivityCriterionEntry) EntryKey() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryKey"))
	return foundation.NSStringFromID(rv).String()
}
