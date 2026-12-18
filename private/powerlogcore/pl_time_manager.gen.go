// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [PLTimeManager.BucketNSDateWithBucketInterval]
//   - [PLTimeManager.BucketTimeStampForDateWithTimeReferenceWithBucketInterval]
//   - [PLTimeManager.Connection]
//   - [PLTimeManager.SetConnection]
//   - [PLTimeManager.ConvertTimeFromTimeReferenceToTimeReference]
//   - [PLTimeManager.CurrentTimeFromTimeReferenceToTimeReference]
//   - [PLTimeManager.GetBootSessionUUID]
//   - [PLTimeManager.HourBucketBaseSnapOffsetWithMonotonicTime]
//   - [PLTimeManager.HourBucketBaseSnapOffsetWithMonotonicTimeNow]
//   - [PLTimeManager.InitialMonotonicTime]
//   - [PLTimeManager.InitializeTimeOffsets]
//   - [PLTimeManager.LogTimeEntry]
//   - [PLTimeManager.NotificationsToTimeReferences]
//   - [PLTimeManager.SetNotificationsToTimeReferences]
//   - [PLTimeManager.RegisterForTimeChangedCallbackWithIdentifierForTimeReferenceUsingBlock]
//   - [PLTimeManager.StorageOperator]
//   - [PLTimeManager.SetStorageOperator]
//   - [PLTimeManager.StorageQueue]
//   - [PLTimeManager.TimeOffsetForTimeReference]
//   - [PLTimeManager.TimeReferences]
//   - [PLTimeManager.SetTimeReferences]
//   - [PLTimeManager.TimeZoneHourBucketShift]
//   - [PLTimeManager.UnregisterForTimeChangedCallbackWithIdentifierForTimeReference]
//   - [PLTimeManager.DebugDescription]
//   - [PLTimeManager.Description]
//   - [PLTimeManager.Hash]
//   - [PLTimeManager.Superclass]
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
//   - [IPLTimeManager.BucketNSDateWithBucketInterval]
//   - [IPLTimeManager.BucketTimeStampForDateWithTimeReferenceWithBucketInterval]
//   - [IPLTimeManager.Connection]
//   - [IPLTimeManager.SetConnection]
//   - [IPLTimeManager.ConvertTimeFromTimeReferenceToTimeReference]
//   - [IPLTimeManager.CurrentTimeFromTimeReferenceToTimeReference]
//   - [IPLTimeManager.GetBootSessionUUID]
//   - [IPLTimeManager.HourBucketBaseSnapOffsetWithMonotonicTime]
//   - [IPLTimeManager.HourBucketBaseSnapOffsetWithMonotonicTimeNow]
//   - [IPLTimeManager.InitialMonotonicTime]
//   - [IPLTimeManager.InitializeTimeOffsets]
//   - [IPLTimeManager.LogTimeEntry]
//   - [IPLTimeManager.NotificationsToTimeReferences]
//   - [IPLTimeManager.SetNotificationsToTimeReferences]
//   - [IPLTimeManager.RegisterForTimeChangedCallbackWithIdentifierForTimeReferenceUsingBlock]
//   - [IPLTimeManager.StorageOperator]
//   - [IPLTimeManager.SetStorageOperator]
//   - [IPLTimeManager.StorageQueue]
//   - [IPLTimeManager.TimeOffsetForTimeReference]
//   - [IPLTimeManager.TimeReferences]
//   - [IPLTimeManager.SetTimeReferences]
//   - [IPLTimeManager.TimeZoneHourBucketShift]
//   - [IPLTimeManager.UnregisterForTimeChangedCallbackWithIdentifierForTimeReference]
//   - [IPLTimeManager.DebugDescription]
//   - [IPLTimeManager.Description]
//   - [IPLTimeManager.Hash]
//   - [IPLTimeManager.Superclass]
type IPLTimeManager interface {
	objectivec.IObject

	// Topic: Methods

	BucketNSDateWithBucketInterval(nSDate objectivec.IObject, interval int32) objectivec.IObject
	BucketTimeStampForDateWithTimeReferenceWithBucketInterval(date objectivec.IObject, reference int64, interval int32) int32
	Connection() IPLSQLiteConnection
	SetConnection(value IPLSQLiteConnection)
	ConvertTimeFromTimeReferenceToTimeReference(time objectivec.IObject, reference int64, reference2 int64) objectivec.IObject
	CurrentTimeFromTimeReferenceToTimeReference(reference int64, reference2 int64) objectivec.IObject
	GetBootSessionUUID()
	HourBucketBaseSnapOffsetWithMonotonicTime(time int64) float64
	HourBucketBaseSnapOffsetWithMonotonicTimeNow(now int64) float64
	InitialMonotonicTime() objectivec.IObject
	InitializeTimeOffsets()
	LogTimeEntry()
	NotificationsToTimeReferences() foundation.INSDictionary
	SetNotificationsToTimeReferences(value foundation.INSDictionary)
	RegisterForTimeChangedCallbackWithIdentifierForTimeReferenceUsingBlock(identifier objectivec.IObject, reference int64, block VoidHandler)
	StorageOperator() IPLStorageOperator
	SetStorageOperator(value IPLStorageOperator)
	StorageQueue() objectivec.IObject
	TimeOffsetForTimeReference(reference int64) float64
	TimeReferences() foundation.INSDictionary
	SetTimeReferences(value foundation.INSDictionary)
	TimeZoneHourBucketShift(shift float64) float64
	UnregisterForTimeChangedCallbackWithIdentifierForTimeReference(identifier objectivec.IObject, reference int64)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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

func (p PLTimeManager) BucketNSDateWithBucketInterval(nSDate objectivec.IObject, interval int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("bucketNSDate:withBucketInterval:"), nSDate, interval)
	return objectivec.Object{ID: rv}
}
func (p PLTimeManager) BucketTimeStampForDateWithTimeReferenceWithBucketInterval(date objectivec.IObject, reference int64, interval int32) int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("bucketTimeStampForDate:withTimeReference:withBucketInterval:"), date, reference, interval)
	return rv
}
func (p PLTimeManager) ConvertTimeFromTimeReferenceToTimeReference(time objectivec.IObject, reference int64, reference2 int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("convertTime:fromTimeReference:toTimeReference:"), time, reference, reference2)
	return objectivec.Object{ID: rv}
}
func (p PLTimeManager) CurrentTimeFromTimeReferenceToTimeReference(reference int64, reference2 int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("currentTimeFromTimeReference:toTimeReference:"), reference, reference2)
	return objectivec.Object{ID: rv}
}
func (p PLTimeManager) GetBootSessionUUID() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("getBootSessionUUID"))
}
func (p PLTimeManager) HourBucketBaseSnapOffsetWithMonotonicTime(time int64) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("hourBucketBaseSnapOffsetWithMonotonicTime:"), time)
	return rv
}
func (p PLTimeManager) HourBucketBaseSnapOffsetWithMonotonicTimeNow(now int64) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("hourBucketBaseSnapOffsetWithMonotonicTimeNow:"), now)
	return rv
}
func (p PLTimeManager) InitialMonotonicTime() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("initialMonotonicTime"))
	return objectivec.Object{ID: rv}
}
func (p PLTimeManager) InitializeTimeOffsets() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initializeTimeOffsets"))
}
func (p PLTimeManager) LogTimeEntry() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logTimeEntry"))
}
func (p PLTimeManager) RegisterForTimeChangedCallbackWithIdentifierForTimeReferenceUsingBlock(identifier objectivec.IObject, reference int64, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("registerForTimeChangedCallbackWithIdentifier:forTimeReference:usingBlock:"), identifier, reference, _block2)
}
func (p PLTimeManager) StorageQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storageQueue"))
	return objectivec.Object{ID: rv}
}
func (p PLTimeManager) TimeOffsetForTimeReference(reference int64) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("timeOffsetForTimeReference:"), reference)
	return rv
}
func (p PLTimeManager) TimeZoneHourBucketShift(shift float64) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("timeZoneHourBucketShift:"), shift)
	return rv
}
func (p PLTimeManager) UnregisterForTimeChangedCallbackWithIdentifierForTimeReference(identifier objectivec.IObject, reference int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("unregisterForTimeChangedCallbackWithIdentifier:forTimeReference:"), identifier, reference)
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
func (p PLTimeManager) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLTimeManager) Description() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLTimeManager) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("hash"))
	return rv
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
func (p PLTimeManager) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](p.ID, objc.Sel("superclass"))
	return rv
}
func (p PLTimeManager) TimeReferences() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("timeReferences"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLTimeManager) SetTimeReferences(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTimeReferences:"), value)
}

// RegisterForTimeChangedCallbackWithIdentifierForTimeReferenceUsingBlockSync is a synchronous wrapper around [PLTimeManager.RegisterForTimeChangedCallbackWithIdentifierForTimeReferenceUsingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLTimeManager) RegisterForTimeChangedCallbackWithIdentifierForTimeReferenceUsingBlockSync(ctx context.Context, identifier objectivec.IObject, reference int64) error {
	done := objcresult.New(func(*struct{}) {})
	p.RegisterForTimeChangedCallbackWithIdentifierForTimeReferenceUsingBlock(identifier, reference, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
