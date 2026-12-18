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

// The class instance for the [PLOperator] class.
var (
	_PLOperatorClass     PLOperatorClass
	_PLOperatorClassOnce sync.Once
)

func getPLOperatorClass() PLOperatorClass {
	_PLOperatorClassOnce.Do(func() {
		_PLOperatorClass = PLOperatorClass{class: objc.GetClass("PLOperator")}
	})
	return _PLOperatorClass
}

// GetPLOperatorClass returns the class object for PLOperator.
func GetPLOperatorClass() PLOperatorClass {
	return getPLOperatorClass()
}

type PLOperatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLOperatorClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLOperatorClass) Alloc() PLOperator {
	rv := objc.SendIfResponds[PLOperator](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLOperator.BufferedEntries]
//   - [PLOperator.SetBufferedEntries]
//   - [PLOperator.ClassName]
//   - [PLOperator.DefaultBoolForKey]
//   - [PLOperator.DefaultDoubleForKey]
//   - [PLOperator.DefaultLongForKey]
//   - [PLOperator.DefaultObjectForKey]
//   - [PLOperator.EnableBufferFlushTimer]
//   - [PLOperator.FilterDefinitions]
//   - [PLOperator.SetFilterDefinitions]
//   - [PLOperator.FilterDeltaLastEntryIDs]
//   - [PLOperator.SetFilterDeltaLastEntryIDs]
//   - [PLOperator.FlushBuffer]
//   - [PLOperator.LastLogDateForEntryKey]
//   - [PLOperator.SetLastLogDateForEntryKey]
//   - [PLOperator.Log]
//   - [PLOperator.LogDMAEntry]
//   - [PLOperator.LogEntriesWithGroupID]
//   - [PLOperator.LogEntry]
//   - [PLOperator.LogForSubsystemCategoryData]
//   - [PLOperator.LogForSubsystemCategoryDataDate]
//   - [PLOperator.LogFromCFCallback]
//   - [PLOperator.LogProportionateAggregateEntryWithStartDateWithEndDate]
//   - [PLOperator.LogRequestNotification]
//   - [PLOperator.PostEntries]
//   - [PLOperator.PostEntriesWithGroupID]
//   - [PLOperator.PostFilteredNotificationForEntryWithFilteredDefitionWithNotificationName]
//   - [PLOperator.SetupFilterRequest]
//   - [PLOperator.ShouldWriteEntryWithDebug]
//   - [PLOperator.Storage]
//   - [PLOperator.StorageQueue]
//   - [PLOperator.StorageQueueName]
//   - [PLOperator.SubscribeNotificationsForEntries]
//   - [PLOperator.TablesToTrimConditionsForTrimDate]
//   - [PLOperator.TimeIntervalSinceLastLogForEntryKey]
//   - [PLOperator.TriggerBufferFlush]
//   - [PLOperator.SetTriggerBufferFlush]
//   - [PLOperator.TrimConditionsForEntryKeyForTrimDate]
//   - [PLOperator.UpdateEntryWithBlock]
//   - [PLOperator.WorkQueue]
//   - [PLOperator.InitForTest]
//   - [PLOperator.InitOperatorDependancies]
//   - [PLOperator.InitTaskOperatorDependancies]
type PLOperator struct {
	objectivec.Object
}

// PLOperatorFromID constructs a [PLOperator] from an objc.ID.
func PLOperatorFromID(id objc.ID) PLOperator {
	return PLOperator{objectivec.Object{ID: id}}
}

// Ensure PLOperator implements IPLOperator.
var _ IPLOperator = PLOperator{}

// An interface definition for the [PLOperator] class.
//
// # Methods
//
//   - [IPLOperator.BufferedEntries]
//   - [IPLOperator.SetBufferedEntries]
//   - [IPLOperator.ClassName]
//   - [IPLOperator.DefaultBoolForKey]
//   - [IPLOperator.DefaultDoubleForKey]
//   - [IPLOperator.DefaultLongForKey]
//   - [IPLOperator.DefaultObjectForKey]
//   - [IPLOperator.EnableBufferFlushTimer]
//   - [IPLOperator.FilterDefinitions]
//   - [IPLOperator.SetFilterDefinitions]
//   - [IPLOperator.FilterDeltaLastEntryIDs]
//   - [IPLOperator.SetFilterDeltaLastEntryIDs]
//   - [IPLOperator.FlushBuffer]
//   - [IPLOperator.LastLogDateForEntryKey]
//   - [IPLOperator.SetLastLogDateForEntryKey]
//   - [IPLOperator.Log]
//   - [IPLOperator.LogDMAEntry]
//   - [IPLOperator.LogEntriesWithGroupID]
//   - [IPLOperator.LogEntry]
//   - [IPLOperator.LogForSubsystemCategoryData]
//   - [IPLOperator.LogForSubsystemCategoryDataDate]
//   - [IPLOperator.LogFromCFCallback]
//   - [IPLOperator.LogProportionateAggregateEntryWithStartDateWithEndDate]
//   - [IPLOperator.LogRequestNotification]
//   - [IPLOperator.PostEntries]
//   - [IPLOperator.PostEntriesWithGroupID]
//   - [IPLOperator.PostFilteredNotificationForEntryWithFilteredDefitionWithNotificationName]
//   - [IPLOperator.SetupFilterRequest]
//   - [IPLOperator.ShouldWriteEntryWithDebug]
//   - [IPLOperator.Storage]
//   - [IPLOperator.StorageQueue]
//   - [IPLOperator.StorageQueueName]
//   - [IPLOperator.SubscribeNotificationsForEntries]
//   - [IPLOperator.TablesToTrimConditionsForTrimDate]
//   - [IPLOperator.TimeIntervalSinceLastLogForEntryKey]
//   - [IPLOperator.TriggerBufferFlush]
//   - [IPLOperator.SetTriggerBufferFlush]
//   - [IPLOperator.TrimConditionsForEntryKeyForTrimDate]
//   - [IPLOperator.UpdateEntryWithBlock]
//   - [IPLOperator.WorkQueue]
//   - [IPLOperator.InitForTest]
//   - [IPLOperator.InitOperatorDependancies]
//   - [IPLOperator.InitTaskOperatorDependancies]
type IPLOperator interface {
	objectivec.IObject

	// Topic: Methods

	BufferedEntries() foundation.INSArray
	SetBufferedEntries(value foundation.INSArray)
	ClassName() string
	DefaultBoolForKey(key objectivec.IObject) bool
	DefaultDoubleForKey(key objectivec.IObject) float64
	DefaultLongForKey(key objectivec.IObject) int64
	DefaultObjectForKey(key objectivec.IObject) objectivec.IObject
	EnableBufferFlushTimer(timer uint64)
	FilterDefinitions() foundation.INSDictionary
	SetFilterDefinitions(value foundation.INSDictionary)
	FilterDeltaLastEntryIDs() foundation.INSDictionary
	SetFilterDeltaLastEntryIDs(value foundation.INSDictionary)
	FlushBuffer()
	LastLogDateForEntryKey() foundation.INSDictionary
	SetLastLogDateForEntryKey(value foundation.INSDictionary)
	Log()
	LogDMAEntry(dMAEntry objectivec.IObject)
	LogEntriesWithGroupID(entries objectivec.IObject, id objectivec.IObject)
	LogEntry(entry objectivec.IObject)
	LogForSubsystemCategoryData(subsystem objectivec.IObject, category objectivec.IObject, data objectivec.IObject)
	LogForSubsystemCategoryDataDate(subsystem objectivec.IObject, category objectivec.IObject, data objectivec.IObject, date objectivec.IObject)
	LogFromCFCallback(cFCallback objectivec.IObject)
	LogProportionateAggregateEntryWithStartDateWithEndDate(entry objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject)
	LogRequestNotification(notification objectivec.IObject)
	PostEntries(entries objectivec.IObject)
	PostEntriesWithGroupID(entries objectivec.IObject, id objectivec.IObject)
	PostFilteredNotificationForEntryWithFilteredDefitionWithNotificationName(entry objectivec.IObject, defition objectivec.IObject, name objectivec.IObject) bool
	SetupFilterRequest(request objectivec.IObject)
	ShouldWriteEntryWithDebug(entry objectivec.IObject, debug bool) bool
	Storage() IPLCoreStorage
	StorageQueue() objectivec.Object
	StorageQueueName() string
	SubscribeNotificationsForEntries()
	TablesToTrimConditionsForTrimDate(date objectivec.IObject) objectivec.IObject
	TimeIntervalSinceLastLogForEntryKey(key objectivec.IObject) float64
	TriggerBufferFlush() IPLTimer
	SetTriggerBufferFlush(value IPLTimer)
	TrimConditionsForEntryKeyForTrimDate(key objectivec.IObject, date objectivec.IObject) objectivec.IObject
	UpdateEntryWithBlock(entry objectivec.IObject, block VoidHandler)
	WorkQueue() objectivec.Object
	InitForTest() PLOperator
	InitOperatorDependancies()
	InitTaskOperatorDependancies()
}

// Init initializes the instance.
func (p PLOperator) Init() PLOperator {
	rv := objc.SendIfResponds[PLOperator](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLOperator) Autorelease() PLOperator {
	rv := objc.SendIfResponds[PLOperator](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLOperator creates a new PLOperator instance.
func NewPLOperator() PLOperator {
	class := getPLOperatorClass()
	rv := objc.SendIfResponds[PLOperator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLOperatorForTest() PLOperator {
	instance := getPLOperatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForTest")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLOperator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForTest"))
	return PLOperatorFromID(rv)
}

func (p PLOperator) DefaultBoolForKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("defaultBoolForKey:"), key)
	return rv
}
func (p PLOperator) DefaultDoubleForKey(key objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("defaultDoubleForKey:"), key)
	return rv
}
func (p PLOperator) DefaultLongForKey(key objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("defaultLongForKey:"), key)
	return rv
}
func (p PLOperator) DefaultObjectForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("defaultObjectForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLOperator) EnableBufferFlushTimer(timer uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("enableBufferFlushTimer:"), timer)
}
func (p PLOperator) FlushBuffer() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("flushBuffer"))
}
func (p PLOperator) Log() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("log"))
}
func (p PLOperator) LogDMAEntry(dMAEntry objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logDMAEntry:"), dMAEntry)
}
func (p PLOperator) LogEntriesWithGroupID(entries objectivec.IObject, id objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEntries:withGroupID:"), entries, id)
}
func (p PLOperator) LogEntry(entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEntry:"), entry)
}
func (p PLOperator) LogForSubsystemCategoryData(subsystem objectivec.IObject, category objectivec.IObject, data objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logForSubsystem:category:data:"), subsystem, category, data)
}
func (p PLOperator) LogForSubsystemCategoryDataDate(subsystem objectivec.IObject, category objectivec.IObject, data objectivec.IObject, date objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logForSubsystem:category:data:date:"), subsystem, category, data, date)
}
func (p PLOperator) LogFromCFCallback(cFCallback objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logFromCFCallback:"), cFCallback)
}
func (p PLOperator) LogProportionateAggregateEntryWithStartDateWithEndDate(entry objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logProportionateAggregateEntry:withStartDate:withEndDate:"), entry, date, date2)
}
func (p PLOperator) LogRequestNotification(notification objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logRequestNotification:"), notification)
}
func (p PLOperator) PostEntries(entries objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("postEntries:"), entries)
}
func (p PLOperator) PostEntriesWithGroupID(entries objectivec.IObject, id objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("postEntries:withGroupID:"), entries, id)
}
func (p PLOperator) PostFilteredNotificationForEntryWithFilteredDefitionWithNotificationName(entry objectivec.IObject, defition objectivec.IObject, name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("postFilteredNotificationForEntry:withFilteredDefition:withNotificationName:"), entry, defition, name)
	return rv
}
func (p PLOperator) SetupFilterRequest(request objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupFilterRequest:"), request)
}
func (p PLOperator) ShouldWriteEntryWithDebug(entry objectivec.IObject, debug bool) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("shouldWriteEntry:withDebug:"), entry, debug)
	return rv
}
func (p PLOperator) SubscribeNotificationsForEntries() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("subscribeNotificationsForEntries"))
}
func (p PLOperator) TablesToTrimConditionsForTrimDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tablesToTrimConditionsForTrimDate:"), date)
	return objectivec.Object{ID: rv}
}
func (p PLOperator) TimeIntervalSinceLastLogForEntryKey(key objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("timeIntervalSinceLastLogForEntryKey:"), key)
	return rv
}
func (p PLOperator) TrimConditionsForEntryKeyForTrimDate(key objectivec.IObject, date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("trimConditionsForEntryKey:forTrimDate:"), key, date)
	return objectivec.Object{ID: rv}
}
func (p PLOperator) UpdateEntryWithBlock(entry objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("updateEntry:withBlock:"), entry, _block1)
}
func (p PLOperator) InitForTest() PLOperator {
	rv := objc.SendIfResponds[PLOperator](p.ID, objc.Sel("initForTest"))
	return rv
}
func (p PLOperator) InitOperatorDependancies() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initOperatorDependancies"))
}
func (p PLOperator) InitTaskOperatorDependancies() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initTaskOperatorDependancies"))
}

func (_PLOperatorClass PLOperatorClass) AccountingGroupDefinitions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("accountingGroupDefinitions"))
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) CreateEntriesForMetricsWithDataWithDate(metrics objectivec.IObject, data objectivec.IObject, date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("createEntriesForMetrics:withData:withDate:"), metrics, data, date)
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) DddOverrideDateInPayloadSubsystemCategory(payload objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("dddOverrideDateInPayload:subsystem:category:"), payload, subsystem, category)
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) Defaults() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("defaults"))
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) EntryAggregateDefinitions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("entryAggregateDefinitions"))
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) EntryDefinitions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("entryDefinitions"))
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) EntryEventBackwardDefinitions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("entryEventBackwardDefinitions"))
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) EntryEventForwardDefinitions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("entryEventForwardDefinitions"))
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) EntryEventIntervalDefinitions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("entryEventIntervalDefinitions"))
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) EntryEventNoneDefinitions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("entryEventNoneDefinitions"))
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) EntryEventPointDefinitions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("entryEventPointDefinitions"))
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) EntryKeyForTypeAndName(type_ objectivec.IObject, name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("entryKeyForType:andName:"), type_, name)
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) EntryKeyForTypeAndNameIsDynamic(type_ objectivec.IObject, name objectivec.IObject, dynamic bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("entryKeyForType:andName:isDynamic:"), type_, name, dynamic)
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) EntryKeys() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("entryKeys"))
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) FullMode() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLOperatorClass.class), objc.Sel("fullMode"))
	return rv
}
func (_PLOperatorClass PLOperatorClass) IsDebugEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLOperatorClass.class), objc.Sel("isDebugEnabled"))
	return rv
}
func (_PLOperatorClass PLOperatorClass) IsDebugEnabledForKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLOperatorClass.class), objc.Sel("isDebugEnabledForKey:"), key)
	return rv
}
func (_PLOperatorClass PLOperatorClass) IsEnabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLOperatorClass.class), objc.Sel("isEnabled"))
	return rv
}
func (_PLOperatorClass PLOperatorClass) Operator() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("operator"))
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) RailDefinitions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("railDefinitions"))
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) SetEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](objc.ID(_PLOperatorClass.class), objc.Sel("setEnabled:"), enabled)
}
func (_PLOperatorClass PLOperatorClass) TrimConditionsWithEntryKeyWithTrimDateWithCountWithStartDateKey(key objectivec.IObject, date objectivec.IObject, count objectivec.IObject, key2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("trimConditionsWithEntryKey:withTrimDate:withCount:withStartDateKey:"), key, date, count, key2)
	return objectivec.Object{ID: rv}
}
func (_PLOperatorClass PLOperatorClass) TrimConditionsWithEntryKeyWithTrimDateWithDurationWithStartDateKey(key objectivec.IObject, date objectivec.IObject, duration objectivec.IObject, key2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLOperatorClass.class), objc.Sel("trimConditionsWithEntryKey:withTrimDate:withDuration:withStartDateKey:"), key, date, duration, key2)
	return objectivec.Object{ID: rv}
}

func (p PLOperator) BufferedEntries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("bufferedEntries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLOperator) SetBufferedEntries(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBufferedEntries:"), value)
}
func (p PLOperator) ClassName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("className"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLOperator) FilterDefinitions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filterDefinitions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLOperator) SetFilterDefinitions(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilterDefinitions:"), value)
}
func (p PLOperator) FilterDeltaLastEntryIDs() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filterDeltaLastEntryIDs"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLOperator) SetFilterDeltaLastEntryIDs(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilterDeltaLastEntryIDs:"), value)
}
func (p PLOperator) LastLogDateForEntryKey() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastLogDateForEntryKey"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLOperator) SetLastLogDateForEntryKey(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastLogDateForEntryKey:"), value)
}
func (p PLOperator) Storage() IPLCoreStorage {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storage"))
	return PLCoreStorageFromID(objc.ID(rv))
}
func (p PLOperator) StorageQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storageQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLOperator) StorageQueueName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storageQueueName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLOperator) TriggerBufferFlush() IPLTimer {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("triggerBufferFlush"))
	return PLTimerFromID(objc.ID(rv))
}
func (p PLOperator) SetTriggerBufferFlush(value IPLTimer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTriggerBufferFlush:"), value)
}
func (p PLOperator) WorkQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// UpdateEntryWithBlockSync is a synchronous wrapper around [PLOperator.UpdateEntryWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLOperator) UpdateEntryWithBlockSync(ctx context.Context, entry objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.UpdateEntryWithBlock(entry, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
