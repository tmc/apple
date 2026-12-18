// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLArchiveEntry] class.
var (
	_PLArchiveEntryClass     PLArchiveEntryClass
	_PLArchiveEntryClassOnce sync.Once
)

func getPLArchiveEntryClass() PLArchiveEntryClass {
	_PLArchiveEntryClassOnce.Do(func() {
		_PLArchiveEntryClass = PLArchiveEntryClass{class: objc.GetClass("PLArchiveEntry")}
	})
	return _PLArchiveEntryClass
}

// GetPLArchiveEntryClass returns the class object for PLArchiveEntry.
func GetPLArchiveEntryClass() PLArchiveEntryClass {
	return getPLArchiveEntryClass()
}

type PLArchiveEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLArchiveEntryClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLArchiveEntryClass) Alloc() PLArchiveEntry {
	rv := objc.SendIfResponds[PLArchiveEntry](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLArchiveEntry.CompressedPath]
//   - [PLArchiveEntry.CrPath]
//   - [PLArchiveEntry.EndDate]
//   - [PLArchiveEntry.FullMode]
//   - [PLArchiveEntry.Log]
//   - [PLArchiveEntry.MainDBSizeAtStart]
//   - [PLArchiveEntry.SetMainDBSizeAtStart]
//   - [PLArchiveEntry.Name]
//   - [PLArchiveEntry.NumAttempts]
//   - [PLArchiveEntry.SetNumAttempts]
//   - [PLArchiveEntry.Path]
//   - [PLArchiveEntry.Removed]
//   - [PLArchiveEntry.RemovedDate]
//   - [PLArchiveEntry.SetRemovedDate]
//   - [PLArchiveEntry.Stage]
//   - [PLArchiveEntry.SetStage]
//   - [PLArchiveEntry.StartDate]
//   - [PLArchiveEntry.SyncedOff]
//   - [PLArchiveEntry.SyncedOffDate]
//   - [PLArchiveEntry.SetSyncedOffDate]
//   - [PLArchiveEntry.SystemTimeOffset]
//   - [PLArchiveEntry.SetSystemTimeOffset]
//   - [PLArchiveEntry.SystemTimeOffsetModified]
//   - [PLArchiveEntry.Uuid]
//   - [PLArchiveEntry.InitWithMetadata]
//   - [PLArchiveEntry.InitWithStartDateEndDateAndUUID]
type PLArchiveEntry struct {
	PLEntry
}

// PLArchiveEntryFromID constructs a [PLArchiveEntry] from an objc.ID.
func PLArchiveEntryFromID(id objc.ID) PLArchiveEntry {
	return PLArchiveEntry{PLEntry: PLEntryFromID(id)}
}

// Ensure PLArchiveEntry implements IPLArchiveEntry.
var _ IPLArchiveEntry = PLArchiveEntry{}

// An interface definition for the [PLArchiveEntry] class.
//
// # Methods
//
//   - [IPLArchiveEntry.CompressedPath]
//   - [IPLArchiveEntry.CrPath]
//   - [IPLArchiveEntry.EndDate]
//   - [IPLArchiveEntry.FullMode]
//   - [IPLArchiveEntry.Log]
//   - [IPLArchiveEntry.MainDBSizeAtStart]
//   - [IPLArchiveEntry.SetMainDBSizeAtStart]
//   - [IPLArchiveEntry.Name]
//   - [IPLArchiveEntry.NumAttempts]
//   - [IPLArchiveEntry.SetNumAttempts]
//   - [IPLArchiveEntry.Path]
//   - [IPLArchiveEntry.Removed]
//   - [IPLArchiveEntry.RemovedDate]
//   - [IPLArchiveEntry.SetRemovedDate]
//   - [IPLArchiveEntry.Stage]
//   - [IPLArchiveEntry.SetStage]
//   - [IPLArchiveEntry.StartDate]
//   - [IPLArchiveEntry.SyncedOff]
//   - [IPLArchiveEntry.SyncedOffDate]
//   - [IPLArchiveEntry.SetSyncedOffDate]
//   - [IPLArchiveEntry.SystemTimeOffset]
//   - [IPLArchiveEntry.SetSystemTimeOffset]
//   - [IPLArchiveEntry.SystemTimeOffsetModified]
//   - [IPLArchiveEntry.Uuid]
//   - [IPLArchiveEntry.InitWithMetadata]
//   - [IPLArchiveEntry.InitWithStartDateEndDateAndUUID]
type IPLArchiveEntry interface {
	IPLEntry

	// Topic: Methods

	CompressedPath() string
	CrPath() string
	EndDate() foundation.NSDate
	FullMode() bool
	Log()
	MainDBSizeAtStart() int64
	SetMainDBSizeAtStart(value int64)
	Name() string
	NumAttempts() uint64
	SetNumAttempts(value uint64)
	Path() string
	Removed() bool
	RemovedDate() foundation.NSDate
	SetRemovedDate(value foundation.NSDate)
	Stage() int64
	SetStage(value int64)
	StartDate() foundation.NSDate
	SyncedOff() bool
	SyncedOffDate() foundation.NSDate
	SetSyncedOffDate(value foundation.NSDate)
	SystemTimeOffset() float64
	SetSystemTimeOffset(value float64)
	SystemTimeOffsetModified() bool
	Uuid() string
	InitWithMetadata(metadata objectivec.IObject) PLArchiveEntry
	InitWithStartDateEndDateAndUUID(date objectivec.IObject, date2 objectivec.IObject, uuid objectivec.IObject) PLArchiveEntry
}

// Init initializes the instance.
func (p PLArchiveEntry) Init() PLArchiveEntry {
	rv := objc.SendIfResponds[PLArchiveEntry](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLArchiveEntry) Autorelease() PLArchiveEntry {
	rv := objc.SendIfResponds[PLArchiveEntry](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLArchiveEntry creates a new PLArchiveEntry instance.
func NewPLArchiveEntry() PLArchiveEntry {
	class := getPLArchiveEntryClass()
	rv := objc.SendIfResponds[PLArchiveEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLArchiveEntryEntryWithData(data objectivec.IObject) PLArchiveEntry {
	instance := getPLArchiveEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initEntryWithData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLArchiveEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initEntryWithData:"), data)
	return PLArchiveEntryFromID(rv)
}

func NewPLArchiveEntryEntryWithRawData(data objectivec.IObject) PLArchiveEntry {
	instance := getPLArchiveEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initEntryWithRawData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLArchiveEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initEntryWithRawData:"), data)
	return PLArchiveEntryFromID(rv)
}

func NewPLArchiveEntryWithEntryDate(date objectivec.IObject) PLArchiveEntry {
	instance := getPLArchiveEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryDate:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLArchiveEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryDate:"), date)
	return PLArchiveEntryFromID(rv)
}

func NewPLArchiveEntryWithEntryKey(key objectivec.IObject) PLArchiveEntry {
	instance := getPLArchiveEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLArchiveEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:"), key)
	return PLArchiveEntryFromID(rv)
}

func NewPLArchiveEntryWithEntryKeyWithData(key objectivec.IObject, data objectivec.IObject) PLArchiveEntry {
	instance := getPLArchiveEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:withData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLArchiveEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withData:"), key, data)
	return PLArchiveEntryFromID(rv)
}

func NewPLArchiveEntryWithEntryKeyWithDate(key objectivec.IObject, date objectivec.IObject) PLArchiveEntry {
	instance := getPLArchiveEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:withDate:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLArchiveEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withDate:"), key, date)
	return PLArchiveEntryFromID(rv)
}

func NewPLArchiveEntryWithEntryKeyWithDateCapacity(key objectivec.IObject, date objectivec.IObject, capacity uint64) PLArchiveEntry {
	instance := getPLArchiveEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:withDate:capacity:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLArchiveEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withDate:capacity:"), key, date, capacity)
	return PLArchiveEntryFromID(rv)
}

func NewPLArchiveEntryWithEntryKeyWithRawData(key objectivec.IObject, data objectivec.IObject) PLArchiveEntry {
	instance := getPLArchiveEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEntryKey:withRawData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLArchiveEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEntryKey:withRawData:"), key, data)
	return PLArchiveEntryFromID(rv)
}

func NewPLArchiveEntryWithMetadata(metadata objectivec.IObject) PLArchiveEntry {
	instance := getPLArchiveEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMetadata:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLArchiveEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMetadata:"), metadata)
	return PLArchiveEntryFromID(rv)
}

func NewPLArchiveEntryWithStartDateEndDateAndUUID(date objectivec.IObject, date2 objectivec.IObject, uuid objectivec.IObject) PLArchiveEntry {
	instance := getPLArchiveEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartDate:endDate:andUUID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLArchiveEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartDate:endDate:andUUID:"), date, date2, uuid)
	return PLArchiveEntryFromID(rv)
}

func (p PLArchiveEntry) Log() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("log"))
}
func (p PLArchiveEntry) InitWithMetadata(metadata objectivec.IObject) PLArchiveEntry {
	rv := objc.SendIfResponds[PLArchiveEntry](p.ID, objc.Sel("initWithMetadata:"), metadata)
	return rv
}
func (p PLArchiveEntry) InitWithStartDateEndDateAndUUID(date objectivec.IObject, date2 objectivec.IObject, uuid objectivec.IObject) PLArchiveEntry {
	rv := objc.SendIfResponds[PLArchiveEntry](p.ID, objc.Sel("initWithStartDate:endDate:andUUID:"), date, date2, uuid)
	return rv
}

func (_PLArchiveEntryClass PLArchiveEntryClass) StorageQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLArchiveEntryClass.class), objc.Sel("storageQueue"))
	return objectivec.Object{ID: rv}
}

func (p PLArchiveEntry) CompressedPath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("compressedPath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLArchiveEntry) CrPath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("crPath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLArchiveEntry) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLArchiveEntry) FullMode() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("fullMode"))
	return rv
}
func (p PLArchiveEntry) MainDBSizeAtStart() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("mainDBSizeAtStart"))
	return rv
}
func (p PLArchiveEntry) SetMainDBSizeAtStart(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMainDBSizeAtStart:"), value)
}
func (p PLArchiveEntry) Name() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLArchiveEntry) NumAttempts() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("numAttempts"))
	return rv
}
func (p PLArchiveEntry) SetNumAttempts(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setNumAttempts:"), value)
}
func (p PLArchiveEntry) Path() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("path"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLArchiveEntry) Removed() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("removed"))
	return rv
}
func (p PLArchiveEntry) RemovedDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removedDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLArchiveEntry) SetRemovedDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRemovedDate:"), value)
}
func (p PLArchiveEntry) Stage() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("stage"))
	return rv
}
func (p PLArchiveEntry) SetStage(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStage:"), value)
}
func (p PLArchiveEntry) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLArchiveEntry) SyncedOff() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("syncedOff"))
	return rv
}
func (p PLArchiveEntry) SyncedOffDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("syncedOffDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLArchiveEntry) SetSyncedOffDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSyncedOffDate:"), value)
}
func (p PLArchiveEntry) SystemTimeOffset() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("systemTimeOffset"))
	return rv
}
func (p PLArchiveEntry) SetSystemTimeOffset(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSystemTimeOffset:"), value)
}
func (p PLArchiveEntry) SystemTimeOffsetModified() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("systemTimeOffsetModified"))
	return rv
}
func (p PLArchiveEntry) Uuid() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("uuid"))
	return foundation.NSStringFromID(rv).String()
}
