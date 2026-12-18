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

// The class instance for the [PLCoreStorage] class.
var (
	_PLCoreStorageClass     PLCoreStorageClass
	_PLCoreStorageClassOnce sync.Once
)

func getPLCoreStorageClass() PLCoreStorageClass {
	_PLCoreStorageClassOnce.Do(func() {
		_PLCoreStorageClass = PLCoreStorageClass{class: objc.GetClass("PLCoreStorage")}
	})
	return _PLCoreStorageClass
}

// GetPLCoreStorageClass returns the class object for PLCoreStorage.
func GetPLCoreStorageClass() PLCoreStorageClass {
	return getPLCoreStorageClass()
}

type PLCoreStorageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLCoreStorageClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLCoreStorageClass) Alloc() PLCoreStorage {
	rv := objc.SendIfResponds[PLCoreStorage](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLCoreStorage.XPCFlushCacheResponder]
//   - [PLCoreStorage.SetXPCFlushCacheResponder]
//   - [PLCoreStorage._updateEntryWithBlock]
//   - [PLCoreStorage.AddAggdModeKeys]
//   - [PLCoreStorage.AggregateEntriesForKeyWithBucketLengthInTimeIntervalRange]
//   - [PLCoreStorage.ApplyContainerPOSIXPermissions]
//   - [PLCoreStorage.ArchivesResponder]
//   - [PLCoreStorage.SetArchivesResponder]
//   - [PLCoreStorage.AttemptToSendTaskingStartNotification]
//   - [PLCoreStorage.BackgroundQueue]
//   - [PLCoreStorage.SetBackgroundQueue]
//   - [PLCoreStorage.BatteryUIPlistsResponder]
//   - [PLCoreStorage.SetBatteryUIPlistsResponder]
//   - [PLCoreStorage.BlPathResponder]
//   - [PLCoreStorage.SetBlPathResponder]
//   - [PLCoreStorage.BlockingFlushCachesCFNotification]
//   - [PLCoreStorage.SetBlockingFlushCachesCFNotification]
//   - [PLCoreStorage.BlockingFlushCachesWithReason]
//   - [PLCoreStorage.BlockingFlushCachesWithReasonTimeout]
//   - [PLCoreStorage.BlockingFlushQueuesWithTimeout]
//   - [PLCoreStorage.BlockingUpdateEntryWithBlock]
//   - [PLCoreStorage.BlockingWriteEntryWithCompletionBlock]
//   - [PLCoreStorage.CheckCacheSizeForFlush]
//   - [PLCoreStorage.CleanupQuarantine]
//   - [PLCoreStorage.CleanupTmp]
//   - [PLCoreStorage.ConfigureCacheFlush]
//   - [PLCoreStorage.Connection]
//   - [PLCoreStorage.SetConnection]
//   - [PLCoreStorage.CountOfEntriesForKey]
//   - [PLCoreStorage.DailyTaskNotification]
//   - [PLCoreStorage.SetDailyTaskNotification]
//   - [PLCoreStorage.DailyTaskTimer]
//   - [PLCoreStorage.SetDailyTaskTimer]
//   - [PLCoreStorage.DailyTasks]
//   - [PLCoreStorage.DeleteAllEntriesForKey]
//   - [PLCoreStorage.DeleteAllEntriesForKeyBeforeTimestamp]
//   - [PLCoreStorage.DeleteAllEntriesForKeyBeforeTimestampWithFilters]
//   - [PLCoreStorage.DeleteAllEntriesForKeyWithFilters]
//   - [PLCoreStorage.DeleteEntry]
//   - [PLCoreStorage.DeleteEntryForKeyWithRowID]
//   - [PLCoreStorage.DispatchAsyncForEntryKeyWithBlock]
//   - [PLCoreStorage.DispatchSyncForEntryKeyWithBlock]
//   - [PLCoreStorage.EntriesForKey]
//   - [PLCoreStorage.EntriesForKeyBeforeTimeIntervalCountWithFilters]
//   - [PLCoreStorage.EntriesForKeyInTimeRangeWithCountOfEntriesBeforeWithCountOfEntriesAfterWithFilters]
//   - [PLCoreStorage.EntriesForKeyInTimeRangeWithFilters]
//   - [PLCoreStorage.EntriesForKeyStartingFromRowIDCountWithFilters]
//   - [PLCoreStorage.EntriesForKeyWithComparisons]
//   - [PLCoreStorage.EntriesForKeyWithProperties]
//   - [PLCoreStorage.EntriesForKeyWithQuery]
//   - [PLCoreStorage.EntryForKeyWithID]
//   - [PLCoreStorage.FirstEntryForKey]
//   - [PLCoreStorage.FlushCachesCFNotification]
//   - [PLCoreStorage.SetFlushCachesCFNotification]
//   - [PLCoreStorage.FlushCachesIfRequiredForEntryKey]
//   - [PLCoreStorage.FlushCachesTimer]
//   - [PLCoreStorage.SetFlushCachesTimer]
//   - [PLCoreStorage.FlushCachesWithReason]
//   - [PLCoreStorage.GeneralEntryCacheSizeLimit]
//   - [PLCoreStorage.HandleSchemaMismatchForTableExpectedVersionSchemaMatch]
//   - [PLCoreStorage.KeybagFirstUnlockNotification]
//   - [PLCoreStorage.SetKeybagFirstUnlockNotification]
//   - [PLCoreStorage.KeybagLockStatusNotification]
//   - [PLCoreStorage.SetKeybagLockStatusNotification]
//   - [PLCoreStorage.LastEntriesForKeyCountWithFilters]
//   - [PLCoreStorage.LastEntryForKey]
//   - [PLCoreStorage.LastEntryForKeyWithComparisonsIsSingleton]
//   - [PLCoreStorage.LastEntryForKeyWithFilters]
//   - [PLCoreStorage.LastEntryForKeyWithIDLessThan]
//   - [PLCoreStorage.LastEntryForKeyWithSubEntryKey]
//   - [PLCoreStorage.LoadDynamicValuesIntoEntry]
//   - [PLCoreStorage.LogPreUnlockState]
//   - [PLCoreStorage.ProcessEntriesForKeyWithPropertiesWithBlock]
//   - [PLCoreStorage.ProcessIDEntryForPid]
//   - [PLCoreStorage.ProfileDefaultsKQueue]
//   - [PLCoreStorage.SetProfileDefaultsKQueue]
//   - [PLCoreStorage.QuarantineCopyResponder]
//   - [PLCoreStorage.SetQuarantineCopyResponder]
//   - [PLCoreStorage.QuarantineResponder]
//   - [PLCoreStorage.SetQuarantineResponder]
//   - [PLCoreStorage.RegisterDailyTasks]
//   - [PLCoreStorage.RegisterDailyTasks_XPCActivity]
//   - [PLCoreStorage.RemoveOldPowerlogFiles]
//   - [PLCoreStorage.RemoveStorageForEntryKey]
//   - [PLCoreStorage.ReportPerfStats]
//   - [PLCoreStorage.SafeCopyInProgress]
//   - [PLCoreStorage.SetSafeCopyInProgress]
//   - [PLCoreStorage.SafeFileResponder]
//   - [PLCoreStorage.SetSafeFileResponder]
//   - [PLCoreStorage.SetAllNullValuesForEntryKeyForKeyToValueWithFilters]
//   - [PLCoreStorage.SetupArrayForTableNameForColumnNamedWithValueTypeWithShouldIndexFKID]
//   - [PLCoreStorage.SetupCompositeIndexOnTableWithColumns]
//   - [PLCoreStorage.SetupStorageForEntryKey]
//   - [PLCoreStorage.SetupStorageForOperator]
//   - [PLCoreStorage.SetupStorageForOperatorClass]
//   - [PLCoreStorage.SetupStorageForOperatorName]
//   - [PLCoreStorage.SetupStorageVersions]
//   - [PLCoreStorage.SetupTableNameWithEntryKeyConfigWithKeyOrderIsDynamicWithShouldIndexFKID]
//   - [PLCoreStorage.StartStorage]
//   - [PLCoreStorage.StopStorage]
//   - [PLCoreStorage.StorageLocked]
//   - [PLCoreStorage.SetStorageLocked]
//   - [PLCoreStorage.StorageOperator]
//   - [PLCoreStorage.SetStorageOperator]
//   - [PLCoreStorage.StorageReady]
//   - [PLCoreStorage.SetStorageReady]
//   - [PLCoreStorage.UpdateEntryWithBlock]
//   - [PLCoreStorage.UtilityQueue]
//   - [PLCoreStorage.SetUtilityQueue]
//   - [PLCoreStorage.Uuid]
//   - [PLCoreStorage.SetUuid]
//   - [PLCoreStorage.VerifySchemaVersionOfTableMatchesExpectedVersion]
//   - [PLCoreStorage.WillSwitchUser]
//   - [PLCoreStorage.WriteAggregateEntry]
//   - [PLCoreStorage.WriteEntriesWithCompletionBlock]
//   - [PLCoreStorage.WriteEntry]
//   - [PLCoreStorage.WriteEntryWithCompletionBlock]
//   - [PLCoreStorage.WriteProportionateAggregateEntryWithStartDateWithEndDate]
//   - [PLCoreStorage.InitOperatorDependancies]
type PLCoreStorage struct {
	objectivec.Object
}

// PLCoreStorageFromID constructs a [PLCoreStorage] from an objc.ID.
func PLCoreStorageFromID(id objc.ID) PLCoreStorage {
	return PLCoreStorage{objectivec.Object{ID: id}}
}

// Ensure PLCoreStorage implements IPLCoreStorage.
var _ IPLCoreStorage = PLCoreStorage{}

// An interface definition for the [PLCoreStorage] class.
//
// # Methods
//
//   - [IPLCoreStorage.XPCFlushCacheResponder]
//   - [IPLCoreStorage.SetXPCFlushCacheResponder]
//   - [IPLCoreStorage._updateEntryWithBlock]
//   - [IPLCoreStorage.AddAggdModeKeys]
//   - [IPLCoreStorage.AggregateEntriesForKeyWithBucketLengthInTimeIntervalRange]
//   - [IPLCoreStorage.ApplyContainerPOSIXPermissions]
//   - [IPLCoreStorage.ArchivesResponder]
//   - [IPLCoreStorage.SetArchivesResponder]
//   - [IPLCoreStorage.AttemptToSendTaskingStartNotification]
//   - [IPLCoreStorage.BackgroundQueue]
//   - [IPLCoreStorage.SetBackgroundQueue]
//   - [IPLCoreStorage.BatteryUIPlistsResponder]
//   - [IPLCoreStorage.SetBatteryUIPlistsResponder]
//   - [IPLCoreStorage.BlPathResponder]
//   - [IPLCoreStorage.SetBlPathResponder]
//   - [IPLCoreStorage.BlockingFlushCachesCFNotification]
//   - [IPLCoreStorage.SetBlockingFlushCachesCFNotification]
//   - [IPLCoreStorage.BlockingFlushCachesWithReason]
//   - [IPLCoreStorage.BlockingFlushCachesWithReasonTimeout]
//   - [IPLCoreStorage.BlockingFlushQueuesWithTimeout]
//   - [IPLCoreStorage.BlockingUpdateEntryWithBlock]
//   - [IPLCoreStorage.BlockingWriteEntryWithCompletionBlock]
//   - [IPLCoreStorage.CheckCacheSizeForFlush]
//   - [IPLCoreStorage.CleanupQuarantine]
//   - [IPLCoreStorage.CleanupTmp]
//   - [IPLCoreStorage.ConfigureCacheFlush]
//   - [IPLCoreStorage.Connection]
//   - [IPLCoreStorage.SetConnection]
//   - [IPLCoreStorage.CountOfEntriesForKey]
//   - [IPLCoreStorage.DailyTaskNotification]
//   - [IPLCoreStorage.SetDailyTaskNotification]
//   - [IPLCoreStorage.DailyTaskTimer]
//   - [IPLCoreStorage.SetDailyTaskTimer]
//   - [IPLCoreStorage.DailyTasks]
//   - [IPLCoreStorage.DeleteAllEntriesForKey]
//   - [IPLCoreStorage.DeleteAllEntriesForKeyBeforeTimestamp]
//   - [IPLCoreStorage.DeleteAllEntriesForKeyBeforeTimestampWithFilters]
//   - [IPLCoreStorage.DeleteAllEntriesForKeyWithFilters]
//   - [IPLCoreStorage.DeleteEntry]
//   - [IPLCoreStorage.DeleteEntryForKeyWithRowID]
//   - [IPLCoreStorage.DispatchAsyncForEntryKeyWithBlock]
//   - [IPLCoreStorage.DispatchSyncForEntryKeyWithBlock]
//   - [IPLCoreStorage.EntriesForKey]
//   - [IPLCoreStorage.EntriesForKeyBeforeTimeIntervalCountWithFilters]
//   - [IPLCoreStorage.EntriesForKeyInTimeRangeWithCountOfEntriesBeforeWithCountOfEntriesAfterWithFilters]
//   - [IPLCoreStorage.EntriesForKeyInTimeRangeWithFilters]
//   - [IPLCoreStorage.EntriesForKeyStartingFromRowIDCountWithFilters]
//   - [IPLCoreStorage.EntriesForKeyWithComparisons]
//   - [IPLCoreStorage.EntriesForKeyWithProperties]
//   - [IPLCoreStorage.EntriesForKeyWithQuery]
//   - [IPLCoreStorage.EntryForKeyWithID]
//   - [IPLCoreStorage.FirstEntryForKey]
//   - [IPLCoreStorage.FlushCachesCFNotification]
//   - [IPLCoreStorage.SetFlushCachesCFNotification]
//   - [IPLCoreStorage.FlushCachesIfRequiredForEntryKey]
//   - [IPLCoreStorage.FlushCachesTimer]
//   - [IPLCoreStorage.SetFlushCachesTimer]
//   - [IPLCoreStorage.FlushCachesWithReason]
//   - [IPLCoreStorage.GeneralEntryCacheSizeLimit]
//   - [IPLCoreStorage.HandleSchemaMismatchForTableExpectedVersionSchemaMatch]
//   - [IPLCoreStorage.KeybagFirstUnlockNotification]
//   - [IPLCoreStorage.SetKeybagFirstUnlockNotification]
//   - [IPLCoreStorage.KeybagLockStatusNotification]
//   - [IPLCoreStorage.SetKeybagLockStatusNotification]
//   - [IPLCoreStorage.LastEntriesForKeyCountWithFilters]
//   - [IPLCoreStorage.LastEntryForKey]
//   - [IPLCoreStorage.LastEntryForKeyWithComparisonsIsSingleton]
//   - [IPLCoreStorage.LastEntryForKeyWithFilters]
//   - [IPLCoreStorage.LastEntryForKeyWithIDLessThan]
//   - [IPLCoreStorage.LastEntryForKeyWithSubEntryKey]
//   - [IPLCoreStorage.LoadDynamicValuesIntoEntry]
//   - [IPLCoreStorage.LogPreUnlockState]
//   - [IPLCoreStorage.ProcessEntriesForKeyWithPropertiesWithBlock]
//   - [IPLCoreStorage.ProcessIDEntryForPid]
//   - [IPLCoreStorage.ProfileDefaultsKQueue]
//   - [IPLCoreStorage.SetProfileDefaultsKQueue]
//   - [IPLCoreStorage.QuarantineCopyResponder]
//   - [IPLCoreStorage.SetQuarantineCopyResponder]
//   - [IPLCoreStorage.QuarantineResponder]
//   - [IPLCoreStorage.SetQuarantineResponder]
//   - [IPLCoreStorage.RegisterDailyTasks]
//   - [IPLCoreStorage.RegisterDailyTasks_XPCActivity]
//   - [IPLCoreStorage.RemoveOldPowerlogFiles]
//   - [IPLCoreStorage.RemoveStorageForEntryKey]
//   - [IPLCoreStorage.ReportPerfStats]
//   - [IPLCoreStorage.SafeCopyInProgress]
//   - [IPLCoreStorage.SetSafeCopyInProgress]
//   - [IPLCoreStorage.SafeFileResponder]
//   - [IPLCoreStorage.SetSafeFileResponder]
//   - [IPLCoreStorage.SetAllNullValuesForEntryKeyForKeyToValueWithFilters]
//   - [IPLCoreStorage.SetupArrayForTableNameForColumnNamedWithValueTypeWithShouldIndexFKID]
//   - [IPLCoreStorage.SetupCompositeIndexOnTableWithColumns]
//   - [IPLCoreStorage.SetupStorageForEntryKey]
//   - [IPLCoreStorage.SetupStorageForOperator]
//   - [IPLCoreStorage.SetupStorageForOperatorClass]
//   - [IPLCoreStorage.SetupStorageForOperatorName]
//   - [IPLCoreStorage.SetupStorageVersions]
//   - [IPLCoreStorage.SetupTableNameWithEntryKeyConfigWithKeyOrderIsDynamicWithShouldIndexFKID]
//   - [IPLCoreStorage.StartStorage]
//   - [IPLCoreStorage.StopStorage]
//   - [IPLCoreStorage.StorageLocked]
//   - [IPLCoreStorage.SetStorageLocked]
//   - [IPLCoreStorage.StorageOperator]
//   - [IPLCoreStorage.SetStorageOperator]
//   - [IPLCoreStorage.StorageReady]
//   - [IPLCoreStorage.SetStorageReady]
//   - [IPLCoreStorage.UpdateEntryWithBlock]
//   - [IPLCoreStorage.UtilityQueue]
//   - [IPLCoreStorage.SetUtilityQueue]
//   - [IPLCoreStorage.Uuid]
//   - [IPLCoreStorage.SetUuid]
//   - [IPLCoreStorage.VerifySchemaVersionOfTableMatchesExpectedVersion]
//   - [IPLCoreStorage.WillSwitchUser]
//   - [IPLCoreStorage.WriteAggregateEntry]
//   - [IPLCoreStorage.WriteEntriesWithCompletionBlock]
//   - [IPLCoreStorage.WriteEntry]
//   - [IPLCoreStorage.WriteEntryWithCompletionBlock]
//   - [IPLCoreStorage.WriteProportionateAggregateEntryWithStartDateWithEndDate]
//   - [IPLCoreStorage.InitOperatorDependancies]
type IPLCoreStorage interface {
	objectivec.IObject

	// Topic: Methods

	XPCFlushCacheResponder() IPLXPCResponderOperatorComposition
	SetXPCFlushCacheResponder(value IPLXPCResponderOperatorComposition)
	_updateEntryWithBlock(entry objectivec.IObject, block VoidHandler)
	AddAggdModeKeys()
	AggregateEntriesForKeyWithBucketLengthInTimeIntervalRange(key objectivec.IObject, length float64, range_ PLTimeIntervalRange) objectivec.IObject
	ApplyContainerPOSIXPermissions()
	ArchivesResponder() IPLXPCResponderOperatorComposition
	SetArchivesResponder(value IPLXPCResponderOperatorComposition)
	AttemptToSendTaskingStartNotification()
	BackgroundQueue() objectivec.Object
	SetBackgroundQueue(value objectivec.Object)
	BatteryUIPlistsResponder() IPLXPCResponderOperatorComposition
	SetBatteryUIPlistsResponder(value IPLXPCResponderOperatorComposition)
	BlPathResponder() IPLXPCResponderOperatorComposition
	SetBlPathResponder(value IPLXPCResponderOperatorComposition)
	BlockingFlushCachesCFNotification() IPLCFNotificationOperatorComposition
	SetBlockingFlushCachesCFNotification(value IPLCFNotificationOperatorComposition)
	BlockingFlushCachesWithReason(reason objectivec.IObject)
	BlockingFlushCachesWithReasonTimeout(reason objectivec.IObject, timeout int32)
	BlockingFlushQueuesWithTimeout(queues objectivec.IObject, timeout int32)
	BlockingUpdateEntryWithBlock(entry objectivec.IObject, block VoidHandler)
	BlockingWriteEntryWithCompletionBlock(entry objectivec.IObject, block VoidHandler) int64
	CheckCacheSizeForFlush()
	CleanupQuarantine()
	CleanupTmp()
	ConfigureCacheFlush()
	Connection() IPLSQLiteConnection
	SetConnection(value IPLSQLiteConnection)
	CountOfEntriesForKey(key objectivec.IObject) int64
	DailyTaskNotification() IPLNSNotificationOperatorComposition
	SetDailyTaskNotification(value IPLNSNotificationOperatorComposition)
	DailyTaskTimer() IPLTimer
	SetDailyTaskTimer(value IPLTimer)
	DailyTasks()
	DeleteAllEntriesForKey(key objectivec.IObject)
	DeleteAllEntriesForKeyBeforeTimestamp(key objectivec.IObject, timestamp objectivec.IObject)
	DeleteAllEntriesForKeyBeforeTimestampWithFilters(key objectivec.IObject, timestamp objectivec.IObject, filters objectivec.IObject)
	DeleteAllEntriesForKeyWithFilters(key objectivec.IObject, filters objectivec.IObject)
	DeleteEntry(entry objectivec.IObject)
	DeleteEntryForKeyWithRowID(key objectivec.IObject, id int64)
	DispatchAsyncForEntryKeyWithBlock(key objectivec.IObject, block VoidHandler)
	DispatchSyncForEntryKeyWithBlock(key objectivec.IObject, block VoidHandler)
	EntriesForKey(key objectivec.IObject) objectivec.IObject
	EntriesForKeyBeforeTimeIntervalCountWithFilters(key objectivec.IObject, before bool, interval float64, count int64, filters objectivec.IObject) objectivec.IObject
	EntriesForKeyInTimeRangeWithCountOfEntriesBeforeWithCountOfEntriesAfterWithFilters(key objectivec.IObject, range_ PLTimeIntervalRange, before int64, after int64, filters objectivec.IObject) objectivec.IObject
	EntriesForKeyInTimeRangeWithFilters(key objectivec.IObject, range_ PLTimeIntervalRange, filters objectivec.IObject) objectivec.IObject
	EntriesForKeyStartingFromRowIDCountWithFilters(key objectivec.IObject, id int64, count int64, filters objectivec.IObject) objectivec.IObject
	EntriesForKeyWithComparisons(key objectivec.IObject, comparisons objectivec.IObject) objectivec.IObject
	EntriesForKeyWithProperties(key objectivec.IObject, properties objectivec.IObject) objectivec.IObject
	EntriesForKeyWithQuery(key objectivec.IObject, query objectivec.IObject) objectivec.IObject
	EntryForKeyWithID(key objectivec.IObject, id int64) objectivec.IObject
	FirstEntryForKey(key objectivec.IObject) objectivec.IObject
	FlushCachesCFNotification() IPLCFNotificationOperatorComposition
	SetFlushCachesCFNotification(value IPLCFNotificationOperatorComposition)
	FlushCachesIfRequiredForEntryKey(key objectivec.IObject) bool
	FlushCachesTimer() IPLTimer
	SetFlushCachesTimer(value IPLTimer)
	FlushCachesWithReason(reason objectivec.IObject)
	GeneralEntryCacheSizeLimit() int64
	HandleSchemaMismatchForTableExpectedVersionSchemaMatch(table objectivec.IObject, version float64, match int16)
	KeybagFirstUnlockNotification() IPLCFNotificationOperatorComposition
	SetKeybagFirstUnlockNotification(value IPLCFNotificationOperatorComposition)
	KeybagLockStatusNotification() IPLCFNotificationOperatorComposition
	SetKeybagLockStatusNotification(value IPLCFNotificationOperatorComposition)
	LastEntriesForKeyCountWithFilters(key objectivec.IObject, count int64, filters objectivec.IObject) objectivec.IObject
	LastEntryForKey(key objectivec.IObject) objectivec.IObject
	LastEntryForKeyWithComparisonsIsSingleton(key objectivec.IObject, comparisons objectivec.IObject, singleton bool) objectivec.IObject
	LastEntryForKeyWithFilters(key objectivec.IObject, filters objectivec.IObject) objectivec.IObject
	LastEntryForKeyWithIDLessThan(key objectivec.IObject, than int64) objectivec.IObject
	LastEntryForKeyWithSubEntryKey(key objectivec.IObject, key2 objectivec.IObject) objectivec.IObject
	LoadDynamicValuesIntoEntry(entry objectivec.IObject)
	LogPreUnlockState(state bool)
	ProcessEntriesForKeyWithPropertiesWithBlock(key objectivec.IObject, properties objectivec.IObject, block VoidHandler)
	ProcessIDEntryForPid(pid int32) objectivec.IObject
	ProfileDefaultsKQueue() IPLKQueue
	SetProfileDefaultsKQueue(value IPLKQueue)
	QuarantineCopyResponder() IPLXPCResponderOperatorComposition
	SetQuarantineCopyResponder(value IPLXPCResponderOperatorComposition)
	QuarantineResponder() IPLXPCResponderOperatorComposition
	SetQuarantineResponder(value IPLXPCResponderOperatorComposition)
	RegisterDailyTasks() bool
	RegisterDailyTasks_XPCActivity() bool
	RemoveOldPowerlogFiles()
	RemoveStorageForEntryKey(key objectivec.IObject)
	ReportPerfStats()
	SafeCopyInProgress() foundation.INSSet
	SetSafeCopyInProgress(value foundation.INSSet)
	SafeFileResponder() IPLXPCResponderOperatorComposition
	SetSafeFileResponder(value IPLXPCResponderOperatorComposition)
	SetAllNullValuesForEntryKeyForKeyToValueWithFilters(key objectivec.IObject, key2 objectivec.IObject, value objectivec.IObject, filters objectivec.IObject)
	SetupArrayForTableNameForColumnNamedWithValueTypeWithShouldIndexFKID(name objectivec.IObject, named objectivec.IObject, type_ int16, fkid bool)
	SetupCompositeIndexOnTableWithColumns(table objectivec.IObject, columns objectivec.IObject)
	SetupStorageForEntryKey(key objectivec.IObject)
	SetupStorageForOperator(operator objectivec.IObject)
	SetupStorageForOperatorClass(class objc.Class)
	SetupStorageForOperatorName(name objectivec.IObject)
	SetupStorageVersions()
	SetupTableNameWithEntryKeyConfigWithKeyOrderIsDynamicWithShouldIndexFKID(name objectivec.IObject, config objectivec.IObject, order objectivec.IObject, dynamic bool, fkid bool)
	StartStorage()
	StopStorage()
	StorageLocked() bool
	SetStorageLocked(value bool)
	StorageOperator() IPLStorageOperator
	SetStorageOperator(value IPLStorageOperator)
	StorageReady() bool
	SetStorageReady(value bool)
	UpdateEntryWithBlock(entry objectivec.IObject, block VoidHandler)
	UtilityQueue() objectivec.Object
	SetUtilityQueue(value objectivec.Object)
	Uuid() string
	SetUuid(value string)
	VerifySchemaVersionOfTableMatchesExpectedVersion(table objectivec.IObject, version float64) int16
	WillSwitchUser()
	WriteAggregateEntry(entry objectivec.IObject)
	WriteEntriesWithCompletionBlock(entries objectivec.IObject, block VoidHandler)
	WriteEntry(entry objectivec.IObject) int64
	WriteEntryWithCompletionBlock(entry objectivec.IObject, block VoidHandler)
	WriteProportionateAggregateEntryWithStartDateWithEndDate(entry objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject)
	InitOperatorDependancies()
}

// Init initializes the instance.
func (p PLCoreStorage) Init() PLCoreStorage {
	rv := objc.SendIfResponds[PLCoreStorage](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLCoreStorage) Autorelease() PLCoreStorage {
	rv := objc.SendIfResponds[PLCoreStorage](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLCoreStorage creates a new PLCoreStorage instance.
func NewPLCoreStorage() PLCoreStorage {
	class := getPLCoreStorageClass()
	rv := objc.SendIfResponds[PLCoreStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLCoreStorage) _updateEntryWithBlock(entry objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("_updateEntry:withBlock:"), entry, _block1)
}
func (p PLCoreStorage) AddAggdModeKeys() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addAggdModeKeys"))
}
func (p PLCoreStorage) AggregateEntriesForKeyWithBucketLengthInTimeIntervalRange(key objectivec.IObject, length float64, range_ PLTimeIntervalRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("aggregateEntriesForKey:withBucketLength:inTimeIntervalRange:"), key, length, range_)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) ApplyContainerPOSIXPermissions() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("applyContainerPOSIXPermissions"))
}
func (p PLCoreStorage) AttemptToSendTaskingStartNotification() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("attemptToSendTaskingStartNotification"))
}
func (p PLCoreStorage) BlockingFlushCachesWithReason(reason objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("blockingFlushCachesWithReason:"), reason)
}
func (p PLCoreStorage) BlockingFlushCachesWithReasonTimeout(reason objectivec.IObject, timeout int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("blockingFlushCachesWithReason:timeout:"), reason, timeout)
}
func (p PLCoreStorage) BlockingFlushQueuesWithTimeout(queues objectivec.IObject, timeout int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("blockingFlushQueues:withTimeout:"), queues, timeout)
}
func (p PLCoreStorage) BlockingUpdateEntryWithBlock(entry objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("blockingUpdateEntry:withBlock:"), entry, _block1)
}
func (p PLCoreStorage) BlockingWriteEntryWithCompletionBlock(entry objectivec.IObject, block VoidHandler) int64 {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("blockingWriteEntry:withCompletionBlock:"), entry, _block1)
	return rv
}
func (p PLCoreStorage) CheckCacheSizeForFlush() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("checkCacheSizeForFlush"))
}
func (p PLCoreStorage) CleanupQuarantine() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("cleanupQuarantine"))
}
func (p PLCoreStorage) CleanupTmp() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("cleanupTmp"))
}
func (p PLCoreStorage) ConfigureCacheFlush() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("configureCacheFlush"))
}
func (p PLCoreStorage) CountOfEntriesForKey(key objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("countOfEntriesForKey:"), key)
	return rv
}
func (p PLCoreStorage) DailyTasks() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("dailyTasks"))
}
func (p PLCoreStorage) DeleteAllEntriesForKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deleteAllEntriesForKey:"), key)
}
func (p PLCoreStorage) DeleteAllEntriesForKeyBeforeTimestamp(key objectivec.IObject, timestamp objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deleteAllEntriesForKey:beforeTimestamp:"), key, timestamp)
}
func (p PLCoreStorage) DeleteAllEntriesForKeyBeforeTimestampWithFilters(key objectivec.IObject, timestamp objectivec.IObject, filters objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deleteAllEntriesForKey:beforeTimestamp:withFilters:"), key, timestamp, filters)
}
func (p PLCoreStorage) DeleteAllEntriesForKeyWithFilters(key objectivec.IObject, filters objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deleteAllEntriesForKey:withFilters:"), key, filters)
}
func (p PLCoreStorage) DeleteEntry(entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deleteEntry:"), entry)
}
func (p PLCoreStorage) DeleteEntryForKeyWithRowID(key objectivec.IObject, id int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deleteEntryForKey:WithRowID:"), key, id)
}
func (p PLCoreStorage) DispatchAsyncForEntryKeyWithBlock(key objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("dispatchAsyncForEntryKey:withBlock:"), key, _block1)
}
func (p PLCoreStorage) DispatchSyncForEntryKeyWithBlock(key objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("dispatchSyncForEntryKey:withBlock:"), key, _block1)
}
func (p PLCoreStorage) EntriesForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) EntriesForKeyBeforeTimeIntervalCountWithFilters(key objectivec.IObject, before bool, interval float64, count int64, filters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:before:timeInterval:count:withFilters:"), key, before, interval, count, filters)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) EntriesForKeyInTimeRangeWithCountOfEntriesBeforeWithCountOfEntriesAfterWithFilters(key objectivec.IObject, range_ PLTimeIntervalRange, before int64, after int64, filters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:inTimeRange:withCountOfEntriesBefore:withCountOfEntriesAfter:withFilters:"), key, range_, before, after, filters)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) EntriesForKeyInTimeRangeWithFilters(key objectivec.IObject, range_ PLTimeIntervalRange, filters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:inTimeRange:withFilters:"), key, range_, filters)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) EntriesForKeyStartingFromRowIDCountWithFilters(key objectivec.IObject, id int64, count int64, filters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:startingFromRowID:count:withFilters:"), key, id, count, filters)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) EntriesForKeyWithComparisons(key objectivec.IObject, comparisons objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:withComparisons:"), key, comparisons)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) EntriesForKeyWithProperties(key objectivec.IObject, properties objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:withProperties:"), key, properties)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) EntriesForKeyWithQuery(key objectivec.IObject, query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:withQuery:"), key, query)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) EntryForKeyWithID(key objectivec.IObject, id int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryForKey:withID:"), key, id)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) FirstEntryForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("firstEntryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) FlushCachesIfRequiredForEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("flushCachesIfRequiredForEntryKey:"), key)
	return rv
}
func (p PLCoreStorage) FlushCachesWithReason(reason objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("flushCachesWithReason:"), reason)
}
func (p PLCoreStorage) GeneralEntryCacheSizeLimit() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("generalEntryCacheSizeLimit"))
	return rv
}
func (p PLCoreStorage) HandleSchemaMismatchForTableExpectedVersionSchemaMatch(table objectivec.IObject, version float64, match int16) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("handleSchemaMismatchForTable:expectedVersion:schemaMatch:"), table, version, match)
}
func (p PLCoreStorage) LastEntriesForKeyCountWithFilters(key objectivec.IObject, count int64, filters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntriesForKey:count:withFilters:"), key, count, filters)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) LastEntryForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) LastEntryForKeyWithComparisonsIsSingleton(key objectivec.IObject, comparisons objectivec.IObject, singleton bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryForKey:withComparisons:isSingleton:"), key, comparisons, singleton)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) LastEntryForKeyWithFilters(key objectivec.IObject, filters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryForKey:withFilters:"), key, filters)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) LastEntryForKeyWithIDLessThan(key objectivec.IObject, than int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryForKey:withIDLessThan:"), key, than)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) LastEntryForKeyWithSubEntryKey(key objectivec.IObject, key2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryForKey:withSubEntryKey:"), key, key2)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) LoadDynamicValuesIntoEntry(entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("loadDynamicValuesIntoEntry:"), entry)
}
func (p PLCoreStorage) LogPreUnlockState(state bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logPreUnlockState:"), state)
}
func (p PLCoreStorage) ProcessEntriesForKeyWithPropertiesWithBlock(key objectivec.IObject, properties objectivec.IObject, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("processEntriesForKey:withProperties:withBlock:"), key, properties, _block2)
}
func (p PLCoreStorage) ProcessIDEntryForPid(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("processIDEntryForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) RegisterDailyTasks() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("registerDailyTasks"))
	return rv
}
func (p PLCoreStorage) RegisterDailyTasks_XPCActivity() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("registerDailyTasks_XPCActivity"))
	return rv
}
func (p PLCoreStorage) RemoveOldPowerlogFiles() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("removeOldPowerlogFiles"))
}
func (p PLCoreStorage) RemoveStorageForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("removeStorageForEntryKey:"), key)
}
func (p PLCoreStorage) ReportPerfStats() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("reportPerfStats"))
}
func (p PLCoreStorage) SetAllNullValuesForEntryKeyForKeyToValueWithFilters(key objectivec.IObject, key2 objectivec.IObject, value objectivec.IObject, filters objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setAllNullValuesForEntryKey:forKey:toValue:withFilters:"), key, key2, value, filters)
}
func (p PLCoreStorage) SetupArrayForTableNameForColumnNamedWithValueTypeWithShouldIndexFKID(name objectivec.IObject, named objectivec.IObject, type_ int16, fkid bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupArrayForTableName:forColumnNamed:withValueType:withShouldIndexFKID:"), name, named, type_, fkid)
}
func (p PLCoreStorage) SetupCompositeIndexOnTableWithColumns(table objectivec.IObject, columns objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupCompositeIndexOnTable:withColumns:"), table, columns)
}
func (p PLCoreStorage) SetupStorageForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupStorageForEntryKey:"), key)
}
func (p PLCoreStorage) SetupStorageForOperator(operator objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupStorageForOperator:"), operator)
}
func (p PLCoreStorage) SetupStorageForOperatorClass(class objc.Class) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupStorageForOperatorClass:"), class)
}
func (p PLCoreStorage) SetupStorageForOperatorName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupStorageForOperatorName:"), name)
}
func (p PLCoreStorage) SetupStorageVersions() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupStorageVersions"))
}
func (p PLCoreStorage) SetupTableNameWithEntryKeyConfigWithKeyOrderIsDynamicWithShouldIndexFKID(name objectivec.IObject, config objectivec.IObject, order objectivec.IObject, dynamic bool, fkid bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupTableName:withEntryKeyConfig:withKeyOrder:isDynamic:withShouldIndexFKID:"), name, config, order, dynamic, fkid)
}
func (p PLCoreStorage) StartStorage() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startStorage"))
}
func (p PLCoreStorage) StopStorage() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("stopStorage"))
}
func (p PLCoreStorage) UpdateEntryWithBlock(entry objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("updateEntry:withBlock:"), entry, _block1)
}
func (p PLCoreStorage) VerifySchemaVersionOfTableMatchesExpectedVersion(table objectivec.IObject, version float64) int16 {
	rv := objc.SendIfResponds[int16](p.ID, objc.Sel("verifySchemaVersionOfTable:matchesExpectedVersion:"), table, version)
	return rv
}
func (p PLCoreStorage) WillSwitchUser() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("willSwitchUser"))
}
func (p PLCoreStorage) WriteAggregateEntry(entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("writeAggregateEntry:"), entry)
}
func (p PLCoreStorage) WriteEntriesWithCompletionBlock(entries objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("writeEntries:withCompletionBlock:"), entries, _block1)
}
func (p PLCoreStorage) WriteEntry(entry objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("writeEntry:"), entry)
	return rv
}
func (p PLCoreStorage) WriteEntryWithCompletionBlock(entry objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("writeEntry:withCompletionBlock:"), entry, _block1)
}
func (p PLCoreStorage) WriteProportionateAggregateEntryWithStartDateWithEndDate(entry objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("writeProportionateAggregateEntry:withStartDate:withEndDate:"), entry, date, date2)
}
func (p PLCoreStorage) InitOperatorDependancies() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initOperatorDependancies"))
}

func (_PLCoreStorageClass PLCoreStorageClass) AdditionalTables() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLCoreStorageClass.class), objc.Sel("additionalTables"))
	return objectivec.Object{ID: rv}
}
func (_PLCoreStorageClass PLCoreStorageClass) AllOperatorTablesToTrimConditionsForTrimDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLCoreStorageClass.class), objc.Sel("allOperatorTablesToTrimConditionsForTrimDate:"), date)
	return objectivec.Object{ID: rv}
}
func (_PLCoreStorageClass PLCoreStorageClass) LogMessageFromFileFromFunctionFromLineNumber(message objectivec.IObject, file objectivec.IObject, function objectivec.IObject, number int64) {
	objc.SendIfResponds[struct{}](objc.ID(_PLCoreStorageClass.class), objc.Sel("logMessage:fromFile:fromFunction:fromLineNumber:"), message, file, function, number)
}
func (_PLCoreStorageClass PLCoreStorageClass) StorageQueueNameForClass(class objc.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLCoreStorageClass.class), objc.Sel("storageQueueNameForClass:"), class)
	return objectivec.Object{ID: rv}
}
func (_PLCoreStorageClass PLCoreStorageClass) StorageQueueNameForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLCoreStorageClass.class), objc.Sel("storageQueueNameForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}

func (p PLCoreStorage) XPCFlushCacheResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("XPCFlushCacheResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetXPCFlushCacheResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setXPCFlushCacheResponder:"), value)
}
func (p PLCoreStorage) ArchivesResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("archivesResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetArchivesResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setArchivesResponder:"), value)
}
func (p PLCoreStorage) BackgroundQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("backgroundQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetBackgroundQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBackgroundQueue:"), value)
}
func (p PLCoreStorage) BatteryUIPlistsResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("batteryUIPlistsResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetBatteryUIPlistsResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBatteryUIPlistsResponder:"), value)
}
func (p PLCoreStorage) BlPathResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("blPathResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetBlPathResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBlPathResponder:"), value)
}
func (p PLCoreStorage) BlockingFlushCachesCFNotification() IPLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("blockingFlushCachesCFNotification"))
	return PLCFNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetBlockingFlushCachesCFNotification(value IPLCFNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBlockingFlushCachesCFNotification:"), value)
}
func (p PLCoreStorage) Connection() IPLSQLiteConnection {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connection"))
	return PLSQLiteConnectionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetConnection(value IPLSQLiteConnection) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConnection:"), value)
}
func (p PLCoreStorage) DailyTaskNotification() IPLNSNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dailyTaskNotification"))
	return PLNSNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetDailyTaskNotification(value IPLNSNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDailyTaskNotification:"), value)
}
func (p PLCoreStorage) DailyTaskTimer() IPLTimer {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dailyTaskTimer"))
	return PLTimerFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetDailyTaskTimer(value IPLTimer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDailyTaskTimer:"), value)
}
func (p PLCoreStorage) FlushCachesCFNotification() IPLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("flushCachesCFNotification"))
	return PLCFNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetFlushCachesCFNotification(value IPLCFNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFlushCachesCFNotification:"), value)
}
func (p PLCoreStorage) FlushCachesTimer() IPLTimer {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("flushCachesTimer"))
	return PLTimerFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetFlushCachesTimer(value IPLTimer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFlushCachesTimer:"), value)
}
func (p PLCoreStorage) KeybagFirstUnlockNotification() IPLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("keybagFirstUnlockNotification"))
	return PLCFNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetKeybagFirstUnlockNotification(value IPLCFNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKeybagFirstUnlockNotification:"), value)
}
func (p PLCoreStorage) KeybagLockStatusNotification() IPLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("keybagLockStatusNotification"))
	return PLCFNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetKeybagLockStatusNotification(value IPLCFNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKeybagLockStatusNotification:"), value)
}
func (p PLCoreStorage) ProfileDefaultsKQueue() IPLKQueue {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("profileDefaultsKQueue"))
	return PLKQueueFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetProfileDefaultsKQueue(value IPLKQueue) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setProfileDefaultsKQueue:"), value)
}
func (p PLCoreStorage) QuarantineCopyResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("quarantineCopyResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetQuarantineCopyResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setQuarantineCopyResponder:"), value)
}
func (p PLCoreStorage) QuarantineResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("quarantineResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetQuarantineResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setQuarantineResponder:"), value)
}
func (p PLCoreStorage) SafeCopyInProgress() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("safeCopyInProgress"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetSafeCopyInProgress(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSafeCopyInProgress:"), value)
}
func (p PLCoreStorage) SafeFileResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("safeFileResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetSafeFileResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSafeFileResponder:"), value)
}
func (p PLCoreStorage) StorageLocked() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("storageLocked"))
	return rv
}
func (p PLCoreStorage) SetStorageLocked(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStorageLocked:"), value)
}
func (p PLCoreStorage) StorageOperator() IPLStorageOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storageOperator"))
	return PLStorageOperatorFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetStorageOperator(value IPLStorageOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStorageOperator:"), value)
}
func (p PLCoreStorage) StorageReady() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("storageReady"))
	return rv
}
func (p PLCoreStorage) SetStorageReady(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStorageReady:"), value)
}
func (p PLCoreStorage) UtilityQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("utilityQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetUtilityQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setUtilityQueue:"), value)
}
func (p PLCoreStorage) Uuid() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("uuid"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLCoreStorage) SetUuid(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setUuid:"), objc.String(value))
}

// _updateEntryWithBlockSync is a synchronous wrapper around [PLCoreStorage._updateEntryWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCoreStorage) _updateEntryWithBlockSync(ctx context.Context, entry objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p._updateEntryWithBlock(entry, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// BlockingUpdateEntryWithBlockSync is a synchronous wrapper around [PLCoreStorage.BlockingUpdateEntryWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCoreStorage) BlockingUpdateEntryWithBlockSync(ctx context.Context, entry objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.BlockingUpdateEntryWithBlock(entry, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// BlockingWriteEntryWithCompletionBlockSync is a synchronous wrapper around [PLCoreStorage.BlockingWriteEntryWithCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCoreStorage) BlockingWriteEntryWithCompletionBlockSync(ctx context.Context, entry objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.BlockingWriteEntryWithCompletionBlock(entry, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// DispatchAsyncForEntryKeyWithBlockSync is a synchronous wrapper around [PLCoreStorage.DispatchAsyncForEntryKeyWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCoreStorage) DispatchAsyncForEntryKeyWithBlockSync(ctx context.Context, key objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.DispatchAsyncForEntryKeyWithBlock(key, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// DispatchSyncForEntryKeyWithBlockSync is a synchronous wrapper around [PLCoreStorage.DispatchSyncForEntryKeyWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCoreStorage) DispatchSyncForEntryKeyWithBlockSync(ctx context.Context, key objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.DispatchSyncForEntryKeyWithBlock(key, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// ProcessEntriesForKeyWithPropertiesWithBlockSync is a synchronous wrapper around [PLCoreStorage.ProcessEntriesForKeyWithPropertiesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCoreStorage) ProcessEntriesForKeyWithPropertiesWithBlockSync(ctx context.Context, key objectivec.IObject, properties objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.ProcessEntriesForKeyWithPropertiesWithBlock(key, properties, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// UpdateEntryWithBlockSync is a synchronous wrapper around [PLCoreStorage.UpdateEntryWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCoreStorage) UpdateEntryWithBlockSync(ctx context.Context, entry objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.UpdateEntryWithBlock(entry, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WriteEntriesWithCompletionBlockSync is a synchronous wrapper around [PLCoreStorage.WriteEntriesWithCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCoreStorage) WriteEntriesWithCompletionBlockSync(ctx context.Context, entries objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.WriteEntriesWithCompletionBlock(entries, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WriteEntryWithCompletionBlockSync is a synchronous wrapper around [PLCoreStorage.WriteEntryWithCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLCoreStorage) WriteEntryWithCompletionBlockSync(ctx context.Context, entry objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.WriteEntryWithCompletionBlock(entry, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
