// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLTimeManager] class.
var (
	_PLTimeManagerClass     PLTimeManagerClass
	_PLTimeManagerClassOnce sync.Once
)

func getPLTimeManagerClass() PLTimeManagerClass {
	_PLTimeManagerClassOnce.Do(func() {
		_PLTimeManagerClass = PLTimeManagerClass{class: objc.GetClass("PLTimeManager")}
	})
	return _PLTimeManagerClass
}

// GetPLTimeManagerClass returns the class object for PLTimeManager.
func GetPLTimeManagerClass() PLTimeManagerClass {
	return getPLTimeManagerClass()
}

type PLTimeManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLTimeManagerClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLTimeManagerClass) Alloc() PLTimeManager {
	rv := objc.SendIfResponds[PLTimeManager](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLTimeManager.TimeZoneHourBucketShift]
//   - [PLTimeManager.ConvertTimeFromTimeReferenceToTimeReference]
//   - [PLTimeManager.LogTimeEntry]
//   - [PLTimeManager.BucketNSDateWithBucketInterval]
//   - [PLTimeManager.GetBootSessionUUID]
//   - [PLTimeManager.StorageQueue]
//   - [PLTimeManager.BucketTimeStampForDateWithTimeReferenceWithBucketInterval]
//   - [PLTimeManager.InitialMonotonicTime]
//   - [PLTimeManager.HourBucketBaseSnapOffsetWithMonotonicTime]
//   - [PLTimeManager.InitializeTimeOffsets]
//   - [PLTimeManager.CurrentTimeFromTimeReferenceToTimeReference]
//   - [PLTimeManager.UnregisterForTimeChangedCallbackWithIdentifierForTimeReference]
//   - [PLTimeManager.HourBucketBaseSnapOffsetWithMonotonicTimeNow]
//   - [PLTimeManager.TimeOffsetForTimeReference]
//   - [PLTimeManager.RegisterForTimeChangedCallbackWithIdentifierForTimeReferenceUsingBlock]
//   - [PLTimeManager.Connection]
//   - [PLTimeManager.SetConnection]
//   - [PLTimeManager.TimeReferences]
//   - [PLTimeManager.SetTimeReferences]
//   - [PLTimeManager.NotificationsToTimeReferences]
//   - [PLTimeManager.SetNotificationsToTimeReferences]
//   - [PLTimeManager.StorageOperator]
//   - [PLTimeManager.SetStorageOperator]
//   - [PLTimeManager.Hash]
//   - [PLTimeManager.Superclass]
//   - [PLTimeManager.Description]
//   - [PLTimeManager.DebugDescription]
type PLTimeManager struct {
	objectivec.Object
}

// PLTimeManagerFromID constructs a [PLTimeManager] from an objc.ID.
func PLTimeManagerFromID(id objc.ID) PLTimeManager {
	return PLTimeManager{objectivec.Object{ID: id}}
}

// Ensure PLTimeManager implements IPLTimeManager.
var _ IPLTimeManager = PLTimeManager{}

// An interface definition for the [PLTimeManager] class.
//
// # Methods
//
//   - [IPLTimeManager.TimeZoneHourBucketShift]
//   - [IPLTimeManager.ConvertTimeFromTimeReferenceToTimeReference]
//   - [IPLTimeManager.LogTimeEntry]
//   - [IPLTimeManager.BucketNSDateWithBucketInterval]
//   - [IPLTimeManager.GetBootSessionUUID]
//   - [IPLTimeManager.StorageQueue]
//   - [IPLTimeManager.BucketTimeStampForDateWithTimeReferenceWithBucketInterval]
//   - [IPLTimeManager.InitialMonotonicTime]
//   - [IPLTimeManager.HourBucketBaseSnapOffsetWithMonotonicTime]
//   - [IPLTimeManager.InitializeTimeOffsets]
//   - [IPLTimeManager.CurrentTimeFromTimeReferenceToTimeReference]
//   - [IPLTimeManager.UnregisterForTimeChangedCallbackWithIdentifierForTimeReference]
//   - [IPLTimeManager.HourBucketBaseSnapOffsetWithMonotonicTimeNow]
//   - [IPLTimeManager.TimeOffsetForTimeReference]
//   - [IPLTimeManager.RegisterForTimeChangedCallbackWithIdentifierForTimeReferenceUsingBlock]
//   - [IPLTimeManager.Connection]
//   - [IPLTimeManager.SetConnection]
//   - [IPLTimeManager.TimeReferences]
//   - [IPLTimeManager.SetTimeReferences]
//   - [IPLTimeManager.NotificationsToTimeReferences]
//   - [IPLTimeManager.SetNotificationsToTimeReferences]
//   - [IPLTimeManager.StorageOperator]
//   - [IPLTimeManager.SetStorageOperator]
//   - [IPLTimeManager.Hash]
//   - [IPLTimeManager.Superclass]
//   - [IPLTimeManager.Description]
//   - [IPLTimeManager.DebugDescription]
type IPLTimeManager interface {
	objectivec.IObject

	// Topic: Methods

	TimeZoneHourBucketShift(shift float64) float64
	ConvertTimeFromTimeReferenceToTimeReference(time objectivec.IObject, reference int64, reference2 int64) objectivec.IObject
	LogTimeEntry()
	BucketNSDateWithBucketInterval(nsdate objectivec.IObject, interval int) objectivec.IObject
	GetBootSessionUUID()
	StorageQueue() objectivec.IObject
	BucketTimeStampForDateWithTimeReferenceWithBucketInterval(date objectivec.IObject, reference int64, interval int) int
	InitialMonotonicTime() PLTimeManager
	HourBucketBaseSnapOffsetWithMonotonicTime(time int64) float64
	InitializeTimeOffsets() PLTimeManager
	CurrentTimeFromTimeReferenceToTimeReference(reference int64, reference2 int64) objectivec.IObject
	UnregisterForTimeChangedCallbackWithIdentifierForTimeReference(identifier objectivec.IObject, reference int64)
	HourBucketBaseSnapOffsetWithMonotonicTimeNow(now int64) float64
	TimeOffsetForTimeReference(reference int64) float64
	RegisterForTimeChangedCallbackWithIdentifierForTimeReferenceUsingBlock(identifier objectivec.IObject, reference int64, block unsafe.Pointer)
	Connection() IPLSQLiteConnection
	SetConnection(value IPLSQLiteConnection)
	TimeReferences() foundation.INSDictionary
	SetTimeReferences(value foundation.INSDictionary)
	NotificationsToTimeReferences() foundation.INSDictionary
	SetNotificationsToTimeReferences(value foundation.INSDictionary)
	StorageOperator() IPLStorageOperator
	SetStorageOperator(value IPLStorageOperator)
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (p PLTimeManager) Init() PLTimeManager {
	rv := objc.SendIfResponds[PLTimeManager](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLTimeManager) Autorelease() PLTimeManager {
	rv := objc.SendIfResponds[PLTimeManager](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLTimeManager creates a new PLTimeManager instance.
func NewPLTimeManager() PLTimeManager {
	class := getPLTimeManagerClass()
	rv := objc.SendIfResponds[PLTimeManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLTimeManagerialMonotonicTime() PLTimeManager {
	instance := getPLTimeManagerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initialMonotonicTime"))
	return PLTimeManagerFromID(rv)
}

func (p PLTimeManager) TimeZoneHourBucketShift(shift float64) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("timeZoneHourBucketShift:"), shift)
	return rv
}
func (p PLTimeManager) ConvertTimeFromTimeReferenceToTimeReference(time objectivec.IObject, reference int64, reference2 int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("convertTime:fromTimeReference:toTimeReference:"), time, reference, reference2)
	return objectivec.Object{ID: rv}
}
func (p PLTimeManager) LogTimeEntry() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logTimeEntry"))
}
func (p PLTimeManager) BucketNSDateWithBucketInterval(nsdate objectivec.IObject, interval int) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("bucketNSDate:withBucketInterval:"), nsdate, interval)
	return objectivec.Object{ID: rv}
}
func (p PLTimeManager) GetBootSessionUUID() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getBootSessionUUID"))
}
func (p PLTimeManager) StorageQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storageQueue"))
	return objectivec.Object{ID: rv}
}
func (p PLTimeManager) BucketTimeStampForDateWithTimeReferenceWithBucketInterval(date objectivec.IObject, reference int64, interval int) int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("bucketTimeStampForDate:withTimeReference:withBucketInterval:"), date, reference, interval)
	return rv
}
func (p PLTimeManager) InitialMonotonicTime() PLTimeManager {
	rv := objc.SendIfResponds[PLTimeManager](p.ID, objc.Sel("initialMonotonicTime"))
	return rv
}
func (p PLTimeManager) HourBucketBaseSnapOffsetWithMonotonicTime(time int64) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("hourBucketBaseSnapOffsetWithMonotonicTime:"), time)
	return rv
}
func (p PLTimeManager) InitializeTimeOffsets() PLTimeManager {
	rv := objc.SendIfResponds[PLTimeManager](p.ID, objc.Sel("initializeTimeOffsets"))
	return rv
}
func (p PLTimeManager) CurrentTimeFromTimeReferenceToTimeReference(reference int64, reference2 int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("currentTimeFromTimeReference:toTimeReference:"), reference, reference2)
	return objectivec.Object{ID: rv}
}
func (p PLTimeManager) UnregisterForTimeChangedCallbackWithIdentifierForTimeReference(identifier objectivec.IObject, reference int64) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("unregisterForTimeChangedCallbackWithIdentifier:forTimeReference:"), identifier, reference)
}
func (p PLTimeManager) HourBucketBaseSnapOffsetWithMonotonicTimeNow(now int64) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("hourBucketBaseSnapOffsetWithMonotonicTimeNow:"), now)
	return rv
}
func (p PLTimeManager) TimeOffsetForTimeReference(reference int64) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("timeOffsetForTimeReference:"), reference)
	return rv
}
func (p PLTimeManager) RegisterForTimeChangedCallbackWithIdentifierForTimeReferenceUsingBlock(identifier objectivec.IObject, reference int64, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("registerForTimeChangedCallbackWithIdentifier:forTimeReference:usingBlock:"), identifier, reference, block)
}

func (_PLTimeManagerClass PLTimeManagerClass) SharedInstance() PLTimeManager {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLTimeManagerClass.class), objc.Sel("sharedInstance"))
	return PLTimeManagerFromID(rv)
}

func (p PLTimeManager) Connection() IPLSQLiteConnection {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connection"))
	return PLSQLiteConnectionFromID(objc.ID(rv))
}
func (p PLTimeManager) SetConnection(value IPLSQLiteConnection) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConnection:"), value)
}
func (p PLTimeManager) TimeReferences() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("timeReferences"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLTimeManager) SetTimeReferences(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTimeReferences:"), value)
}
func (p PLTimeManager) NotificationsToTimeReferences() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("notificationsToTimeReferences"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLTimeManager) SetNotificationsToTimeReferences(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setNotificationsToTimeReferences:"), value)
}
func (p PLTimeManager) StorageOperator() IPLStorageOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storageOperator"))
	return PLStorageOperatorFromID(objc.ID(rv))
}
func (p PLTimeManager) SetStorageOperator(value IPLStorageOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStorageOperator:"), value)
}
func (p PLTimeManager) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("hash"))
	return rv
}
func (p PLTimeManager) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](p.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (p PLTimeManager) Description() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLTimeManager) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
