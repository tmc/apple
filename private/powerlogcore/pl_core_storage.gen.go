// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [PLCoreStorage.FirstEntryForKey]
//   - [PLCoreStorage.CheckCacheSizeForFlush]
//   - [PLCoreStorage.VerifySchemaVersionOfTableMatchesExpectedVersion]
//   - [PLCoreStorage.RegisterDailyTasks]
//   - [PLCoreStorage.LoadDynamicValuesIntoEntry]
//   - [PLCoreStorage.WriteEntry]
//   - [PLCoreStorage.SetupStorageForOperatorName]
//   - [PLCoreStorage.SetAllNullValuesForEntryKeyForKeyToValueWithFilters]
//   - [PLCoreStorage.BlockingFlushCachesWithReasonTimeout]
//   - [PLCoreStorage.LastEntryForKeyWithFilters]
//   - [PLCoreStorage.ReportPerfStats]
//   - [PLCoreStorage.WriteEntryWithCompletionBlock]
//   - [PLCoreStorage.AggregateEntriesForKeyWithBucketLengthInTimeIntervalRange]
//   - [PLCoreStorage.SetupStorageForOperator]
//   - [PLCoreStorage.ConfigureCacheFlush]
//   - [PLCoreStorage.DailyTasks]
//   - [PLCoreStorage.AttemptToSendTaskingStartNotification]
//   - [PLCoreStorage.WriteEntriesWithCompletionBlock]
//   - [PLCoreStorage.WillSwitchUser]
//   - [PLCoreStorage.EntriesForKeyWithComparisons]
//   - [PLCoreStorage.LastEntryForKeyWithSubEntryKey]
//   - [PLCoreStorage.GeneralEntryCacheSizeLimit]
//   - [PLCoreStorage.RemoveOldPowerlogFiles]
//   - [PLCoreStorage.ProcessEntriesForKeyWithPropertiesWithBlock]
//   - [PLCoreStorage.BlockingWriteEntryWithCompletionBlock]
//   - [PLCoreStorage.DeleteAllEntriesForKeyBeforeTimestamp]
//   - [PLCoreStorage.SetupTableNameWithEntryKeyConfigWithKeyOrderIsDynamicWithShouldIndexFKID]
//   - [PLCoreStorage.CountOfEntriesForKey]
//   - [PLCoreStorage.EntriesForKeyInTimeRangeWithCountOfEntriesBeforeWithCountOfEntriesAfterWithFilters]
//   - [PLCoreStorage.HandleSchemaMismatchForTableExpectedVersionSchemaMatch]
//   - [PLCoreStorage.LogPreUnlockState]
//   - [PLCoreStorage.EntriesForKeyWithQuery]
//   - [PLCoreStorage.ApplyContainerPOSIXPermissions]
//   - [PLCoreStorage.BlockingFlushCachesWithReason]
//   - [PLCoreStorage.LastEntryForKey]
//   - [PLCoreStorage.SetupCompositeIndexOnTableWithColumns]
//   - [PLCoreStorage._updateEntryWithBlock]
//   - [PLCoreStorage.StartStorage]
//   - [PLCoreStorage.SetupArrayForTableNameForColumnNamedWithValueTypeWithShouldIndexFKID]
//   - [PLCoreStorage.DispatchSyncForEntryKeyWithBlock]
//   - [PLCoreStorage.DeleteAllEntriesForKeyWithFilters]
//   - [PLCoreStorage.RegisterDailyTasks_XPCActivity]
//   - [PLCoreStorage.AddAggdModeKeys]
//   - [PLCoreStorage.ProcessIDEntryForPid]
//   - [PLCoreStorage.DeleteAllEntriesForKey]
//   - [PLCoreStorage.EntriesForKeyInTimeRangeWithFilters]
//   - [PLCoreStorage.StopStorage]
//   - [PLCoreStorage.CleanupTmp]
//   - [PLCoreStorage.WriteAggregateEntry]
//   - [PLCoreStorage.CleanupQuarantine]
//   - [PLCoreStorage.EntriesForKeyBeforeTimeIntervalCountWithFilters]
//   - [PLCoreStorage.SetupStorageVersions]
//   - [PLCoreStorage.WriteProportionateAggregateEntryWithStartDateWithEndDate]
//   - [PLCoreStorage.BlockingUpdateEntryWithBlock]
//   - [PLCoreStorage.EntryForKeyWithID]
//   - [PLCoreStorage.UpdateEntryWithBlock]
//   - [PLCoreStorage.SetupStorageForEntryKey]
//   - [PLCoreStorage.LastEntryForKeyWithComparisonsIsSingleton]
//   - [PLCoreStorage.BlockingFlushQueuesWithTimeout]
//   - [PLCoreStorage.SetupStorageForOperatorClass]
//   - [PLCoreStorage.DeleteEntry]
//   - [PLCoreStorage.EntriesForKeyWithProperties]
//   - [PLCoreStorage.FlushCachesWithReason]
//   - [PLCoreStorage.EntriesForKey]
//   - [PLCoreStorage.DispatchAsyncForEntryKeyWithBlock]
//   - [PLCoreStorage.DeleteEntryForKeyWithRowID]
//   - [PLCoreStorage.RemoveStorageForEntryKey]
//   - [PLCoreStorage.LastEntriesForKeyCountWithFilters]
//   - [PLCoreStorage.Dealloc]
//   - [PLCoreStorage.DeleteAllEntriesForKeyBeforeTimestampWithFilters]
//   - [PLCoreStorage.LastEntryForKeyWithIDLessThan]
//   - [PLCoreStorage.FlushCachesIfRequiredForEntryKey]
//   - [PLCoreStorage.EntriesForKeyStartingFromRowIDCountWithFilters]
//   - [PLCoreStorage.InitOperatorDependancies]
//   - [PLCoreStorage.StorageLocked]
//   - [PLCoreStorage.SetStorageLocked]
//   - [PLCoreStorage.ProfileDefaultsKQueue]
//   - [PLCoreStorage.SetProfileDefaultsKQueue]
//   - [PLCoreStorage.DailyTaskTimer]
//   - [PLCoreStorage.SetDailyTaskTimer]
//   - [PLCoreStorage.FlushCachesTimer]
//   - [PLCoreStorage.SetFlushCachesTimer]
//   - [PLCoreStorage.DailyTaskNotification]
//   - [PLCoreStorage.SetDailyTaskNotification]
//   - [PLCoreStorage.FlushCachesCFNotification]
//   - [PLCoreStorage.SetFlushCachesCFNotification]
//   - [PLCoreStorage.BlockingFlushCachesCFNotification]
//   - [PLCoreStorage.SetBlockingFlushCachesCFNotification]
//   - [PLCoreStorage.KeybagFirstUnlockNotification]
//   - [PLCoreStorage.SetKeybagFirstUnlockNotification]
//   - [PLCoreStorage.KeybagLockStatusNotification]
//   - [PLCoreStorage.SetKeybagLockStatusNotification]
//   - [PLCoreStorage.SafeFileResponder]
//   - [PLCoreStorage.SetSafeFileResponder]
//   - [PLCoreStorage.XPCFlushCacheResponder]
//   - [PLCoreStorage.SetXPCFlushCacheResponder]
//   - [PLCoreStorage.BlPathResponder]
//   - [PLCoreStorage.SetBlPathResponder]
//   - [PLCoreStorage.ArchivesResponder]
//   - [PLCoreStorage.SetArchivesResponder]
//   - [PLCoreStorage.QuarantineResponder]
//   - [PLCoreStorage.SetQuarantineResponder]
//   - [PLCoreStorage.QuarantineCopyResponder]
//   - [PLCoreStorage.SetQuarantineCopyResponder]
//   - [PLCoreStorage.BatteryUIPlistsResponder]
//   - [PLCoreStorage.SetBatteryUIPlistsResponder]
//   - [PLCoreStorage.StorageOperator]
//   - [PLCoreStorage.SetStorageOperator]
//   - [PLCoreStorage.SafeCopyInProgress]
//   - [PLCoreStorage.SetSafeCopyInProgress]
//   - [PLCoreStorage.BackgroundQueue]
//   - [PLCoreStorage.SetBackgroundQueue]
//   - [PLCoreStorage.UtilityQueue]
//   - [PLCoreStorage.SetUtilityQueue]
//   - [PLCoreStorage.Connection]
//   - [PLCoreStorage.SetConnection]
//   - [PLCoreStorage.StorageReady]
//   - [PLCoreStorage.SetStorageReady]
//   - [PLCoreStorage.Uuid]
//   - [PLCoreStorage.SetUuid]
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
//   - [IPLCoreStorage.FirstEntryForKey]
//   - [IPLCoreStorage.CheckCacheSizeForFlush]
//   - [IPLCoreStorage.VerifySchemaVersionOfTableMatchesExpectedVersion]
//   - [IPLCoreStorage.RegisterDailyTasks]
//   - [IPLCoreStorage.LoadDynamicValuesIntoEntry]
//   - [IPLCoreStorage.WriteEntry]
//   - [IPLCoreStorage.SetupStorageForOperatorName]
//   - [IPLCoreStorage.SetAllNullValuesForEntryKeyForKeyToValueWithFilters]
//   - [IPLCoreStorage.BlockingFlushCachesWithReasonTimeout]
//   - [IPLCoreStorage.LastEntryForKeyWithFilters]
//   - [IPLCoreStorage.ReportPerfStats]
//   - [IPLCoreStorage.WriteEntryWithCompletionBlock]
//   - [IPLCoreStorage.AggregateEntriesForKeyWithBucketLengthInTimeIntervalRange]
//   - [IPLCoreStorage.SetupStorageForOperator]
//   - [IPLCoreStorage.ConfigureCacheFlush]
//   - [IPLCoreStorage.DailyTasks]
//   - [IPLCoreStorage.AttemptToSendTaskingStartNotification]
//   - [IPLCoreStorage.WriteEntriesWithCompletionBlock]
//   - [IPLCoreStorage.WillSwitchUser]
//   - [IPLCoreStorage.EntriesForKeyWithComparisons]
//   - [IPLCoreStorage.LastEntryForKeyWithSubEntryKey]
//   - [IPLCoreStorage.GeneralEntryCacheSizeLimit]
//   - [IPLCoreStorage.RemoveOldPowerlogFiles]
//   - [IPLCoreStorage.ProcessEntriesForKeyWithPropertiesWithBlock]
//   - [IPLCoreStorage.BlockingWriteEntryWithCompletionBlock]
//   - [IPLCoreStorage.DeleteAllEntriesForKeyBeforeTimestamp]
//   - [IPLCoreStorage.SetupTableNameWithEntryKeyConfigWithKeyOrderIsDynamicWithShouldIndexFKID]
//   - [IPLCoreStorage.CountOfEntriesForKey]
//   - [IPLCoreStorage.EntriesForKeyInTimeRangeWithCountOfEntriesBeforeWithCountOfEntriesAfterWithFilters]
//   - [IPLCoreStorage.HandleSchemaMismatchForTableExpectedVersionSchemaMatch]
//   - [IPLCoreStorage.LogPreUnlockState]
//   - [IPLCoreStorage.EntriesForKeyWithQuery]
//   - [IPLCoreStorage.ApplyContainerPOSIXPermissions]
//   - [IPLCoreStorage.BlockingFlushCachesWithReason]
//   - [IPLCoreStorage.LastEntryForKey]
//   - [IPLCoreStorage.SetupCompositeIndexOnTableWithColumns]
//   - [IPLCoreStorage._updateEntryWithBlock]
//   - [IPLCoreStorage.StartStorage]
//   - [IPLCoreStorage.SetupArrayForTableNameForColumnNamedWithValueTypeWithShouldIndexFKID]
//   - [IPLCoreStorage.DispatchSyncForEntryKeyWithBlock]
//   - [IPLCoreStorage.DeleteAllEntriesForKeyWithFilters]
//   - [IPLCoreStorage.RegisterDailyTasks_XPCActivity]
//   - [IPLCoreStorage.AddAggdModeKeys]
//   - [IPLCoreStorage.ProcessIDEntryForPid]
//   - [IPLCoreStorage.DeleteAllEntriesForKey]
//   - [IPLCoreStorage.EntriesForKeyInTimeRangeWithFilters]
//   - [IPLCoreStorage.StopStorage]
//   - [IPLCoreStorage.CleanupTmp]
//   - [IPLCoreStorage.WriteAggregateEntry]
//   - [IPLCoreStorage.CleanupQuarantine]
//   - [IPLCoreStorage.EntriesForKeyBeforeTimeIntervalCountWithFilters]
//   - [IPLCoreStorage.SetupStorageVersions]
//   - [IPLCoreStorage.WriteProportionateAggregateEntryWithStartDateWithEndDate]
//   - [IPLCoreStorage.BlockingUpdateEntryWithBlock]
//   - [IPLCoreStorage.EntryForKeyWithID]
//   - [IPLCoreStorage.UpdateEntryWithBlock]
//   - [IPLCoreStorage.SetupStorageForEntryKey]
//   - [IPLCoreStorage.LastEntryForKeyWithComparisonsIsSingleton]
//   - [IPLCoreStorage.BlockingFlushQueuesWithTimeout]
//   - [IPLCoreStorage.SetupStorageForOperatorClass]
//   - [IPLCoreStorage.DeleteEntry]
//   - [IPLCoreStorage.EntriesForKeyWithProperties]
//   - [IPLCoreStorage.FlushCachesWithReason]
//   - [IPLCoreStorage.EntriesForKey]
//   - [IPLCoreStorage.DispatchAsyncForEntryKeyWithBlock]
//   - [IPLCoreStorage.DeleteEntryForKeyWithRowID]
//   - [IPLCoreStorage.RemoveStorageForEntryKey]
//   - [IPLCoreStorage.LastEntriesForKeyCountWithFilters]
//   - [IPLCoreStorage.Dealloc]
//   - [IPLCoreStorage.DeleteAllEntriesForKeyBeforeTimestampWithFilters]
//   - [IPLCoreStorage.LastEntryForKeyWithIDLessThan]
//   - [IPLCoreStorage.FlushCachesIfRequiredForEntryKey]
//   - [IPLCoreStorage.EntriesForKeyStartingFromRowIDCountWithFilters]
//   - [IPLCoreStorage.InitOperatorDependancies]
//   - [IPLCoreStorage.StorageLocked]
//   - [IPLCoreStorage.SetStorageLocked]
//   - [IPLCoreStorage.ProfileDefaultsKQueue]
//   - [IPLCoreStorage.SetProfileDefaultsKQueue]
//   - [IPLCoreStorage.DailyTaskTimer]
//   - [IPLCoreStorage.SetDailyTaskTimer]
//   - [IPLCoreStorage.FlushCachesTimer]
//   - [IPLCoreStorage.SetFlushCachesTimer]
//   - [IPLCoreStorage.DailyTaskNotification]
//   - [IPLCoreStorage.SetDailyTaskNotification]
//   - [IPLCoreStorage.FlushCachesCFNotification]
//   - [IPLCoreStorage.SetFlushCachesCFNotification]
//   - [IPLCoreStorage.BlockingFlushCachesCFNotification]
//   - [IPLCoreStorage.SetBlockingFlushCachesCFNotification]
//   - [IPLCoreStorage.KeybagFirstUnlockNotification]
//   - [IPLCoreStorage.SetKeybagFirstUnlockNotification]
//   - [IPLCoreStorage.KeybagLockStatusNotification]
//   - [IPLCoreStorage.SetKeybagLockStatusNotification]
//   - [IPLCoreStorage.SafeFileResponder]
//   - [IPLCoreStorage.SetSafeFileResponder]
//   - [IPLCoreStorage.XPCFlushCacheResponder]
//   - [IPLCoreStorage.SetXPCFlushCacheResponder]
//   - [IPLCoreStorage.BlPathResponder]
//   - [IPLCoreStorage.SetBlPathResponder]
//   - [IPLCoreStorage.ArchivesResponder]
//   - [IPLCoreStorage.SetArchivesResponder]
//   - [IPLCoreStorage.QuarantineResponder]
//   - [IPLCoreStorage.SetQuarantineResponder]
//   - [IPLCoreStorage.QuarantineCopyResponder]
//   - [IPLCoreStorage.SetQuarantineCopyResponder]
//   - [IPLCoreStorage.BatteryUIPlistsResponder]
//   - [IPLCoreStorage.SetBatteryUIPlistsResponder]
//   - [IPLCoreStorage.StorageOperator]
//   - [IPLCoreStorage.SetStorageOperator]
//   - [IPLCoreStorage.SafeCopyInProgress]
//   - [IPLCoreStorage.SetSafeCopyInProgress]
//   - [IPLCoreStorage.BackgroundQueue]
//   - [IPLCoreStorage.SetBackgroundQueue]
//   - [IPLCoreStorage.UtilityQueue]
//   - [IPLCoreStorage.SetUtilityQueue]
//   - [IPLCoreStorage.Connection]
//   - [IPLCoreStorage.SetConnection]
//   - [IPLCoreStorage.StorageReady]
//   - [IPLCoreStorage.SetStorageReady]
//   - [IPLCoreStorage.Uuid]
//   - [IPLCoreStorage.SetUuid]
type IPLCoreStorage interface {
	objectivec.IObject

	// Topic: Methods

	FirstEntryForKey(key objectivec.IObject) objectivec.IObject
	CheckCacheSizeForFlush()
	VerifySchemaVersionOfTableMatchesExpectedVersion(table objectivec.IObject, version float64) int16
	RegisterDailyTasks() bool
	LoadDynamicValuesIntoEntry(entry objectivec.IObject)
	WriteEntry(entry objectivec.IObject) int64
	SetupStorageForOperatorName(name objectivec.IObject)
	SetAllNullValuesForEntryKeyForKeyToValueWithFilters(key objectivec.IObject, key2 objectivec.IObject, value objectivec.IObject, filters objectivec.IObject)
	BlockingFlushCachesWithReasonTimeout(reason objectivec.IObject, timeout int)
	LastEntryForKeyWithFilters(key objectivec.IObject, filters objectivec.IObject) objectivec.IObject
	ReportPerfStats()
	WriteEntryWithCompletionBlock(entry objectivec.IObject, block unsafe.Pointer)
	AggregateEntriesForKeyWithBucketLengthInTimeIntervalRange(key objectivec.IObject, length float64, range_ unsafe.Pointer) objectivec.IObject
	SetupStorageForOperator(_operator objectivec.IObject)
	ConfigureCacheFlush()
	DailyTasks()
	AttemptToSendTaskingStartNotification()
	WriteEntriesWithCompletionBlock(entries objectivec.IObject, block unsafe.Pointer)
	WillSwitchUser()
	EntriesForKeyWithComparisons(key objectivec.IObject, comparisons objectivec.IObject) objectivec.IObject
	LastEntryForKeyWithSubEntryKey(key objectivec.IObject, key2 objectivec.IObject) objectivec.IObject
	GeneralEntryCacheSizeLimit() int64
	RemoveOldPowerlogFiles()
	ProcessEntriesForKeyWithPropertiesWithBlock(key objectivec.IObject, properties objectivec.IObject, block unsafe.Pointer)
	BlockingWriteEntryWithCompletionBlock(entry objectivec.IObject, block unsafe.Pointer) int64
	DeleteAllEntriesForKeyBeforeTimestamp(key objectivec.IObject, timestamp objectivec.IObject)
	SetupTableNameWithEntryKeyConfigWithKeyOrderIsDynamicWithShouldIndexFKID(name objectivec.IObject, config objectivec.IObject, order objectivec.IObject, dynamic bool, fkid bool)
	CountOfEntriesForKey(key objectivec.IObject) int64
	EntriesForKeyInTimeRangeWithCountOfEntriesBeforeWithCountOfEntriesAfterWithFilters(key objectivec.IObject, range_ unsafe.Pointer, before int64, after int64, filters objectivec.IObject) objectivec.IObject
	HandleSchemaMismatchForTableExpectedVersionSchemaMatch(table objectivec.IObject, version float64, match int16)
	LogPreUnlockState(state bool)
	EntriesForKeyWithQuery(key objectivec.IObject, query objectivec.IObject) objectivec.IObject
	ApplyContainerPOSIXPermissions()
	BlockingFlushCachesWithReason(reason objectivec.IObject)
	LastEntryForKey(key objectivec.IObject) objectivec.IObject
	SetupCompositeIndexOnTableWithColumns(table objectivec.IObject, columns objectivec.IObject)
	_updateEntryWithBlock(entry objectivec.IObject, block unsafe.Pointer)
	StartStorage()
	SetupArrayForTableNameForColumnNamedWithValueTypeWithShouldIndexFKID(name objectivec.IObject, named objectivec.IObject, type_ int16, fkid bool)
	DispatchSyncForEntryKeyWithBlock(key objectivec.IObject, block unsafe.Pointer)
	DeleteAllEntriesForKeyWithFilters(key objectivec.IObject, filters objectivec.IObject)
	RegisterDailyTasks_XPCActivity() bool
	AddAggdModeKeys()
	ProcessIDEntryForPid(pid int) objectivec.IObject
	DeleteAllEntriesForKey(key objectivec.IObject)
	EntriesForKeyInTimeRangeWithFilters(key objectivec.IObject, range_ unsafe.Pointer, filters objectivec.IObject) objectivec.IObject
	StopStorage()
	CleanupTmp()
	WriteAggregateEntry(entry objectivec.IObject)
	CleanupQuarantine()
	EntriesForKeyBeforeTimeIntervalCountWithFilters(key objectivec.IObject, before bool, interval float64, count int64, filters objectivec.IObject) objectivec.IObject
	SetupStorageVersions()
	WriteProportionateAggregateEntryWithStartDateWithEndDate(entry objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject)
	BlockingUpdateEntryWithBlock(entry objectivec.IObject, block unsafe.Pointer)
	EntryForKeyWithID(key objectivec.IObject, id int64) objectivec.IObject
	UpdateEntryWithBlock(entry objectivec.IObject, block unsafe.Pointer)
	SetupStorageForEntryKey(key objectivec.IObject)
	LastEntryForKeyWithComparisonsIsSingleton(key objectivec.IObject, comparisons objectivec.IObject, singleton bool) objectivec.IObject
	BlockingFlushQueuesWithTimeout(queues objectivec.IObject, timeout int)
	SetupStorageForOperatorClass(_class objectivec.Class)
	DeleteEntry(entry objectivec.IObject)
	EntriesForKeyWithProperties(key objectivec.IObject, properties objectivec.IObject) objectivec.IObject
	FlushCachesWithReason(reason objectivec.IObject)
	EntriesForKey(key objectivec.IObject) objectivec.IObject
	DispatchAsyncForEntryKeyWithBlock(key objectivec.IObject, block unsafe.Pointer)
	DeleteEntryForKeyWithRowID(key objectivec.IObject, id int64)
	RemoveStorageForEntryKey(key objectivec.IObject)
	LastEntriesForKeyCountWithFilters(key objectivec.IObject, count int64, filters objectivec.IObject) objectivec.IObject
	Dealloc()
	DeleteAllEntriesForKeyBeforeTimestampWithFilters(key objectivec.IObject, timestamp objectivec.IObject, filters objectivec.IObject)
	LastEntryForKeyWithIDLessThan(key objectivec.IObject, than int64) objectivec.IObject
	FlushCachesIfRequiredForEntryKey(key objectivec.IObject) bool
	EntriesForKeyStartingFromRowIDCountWithFilters(key objectivec.IObject, id int64, count int64, filters objectivec.IObject) objectivec.IObject
	InitOperatorDependancies() PLCoreStorage
	StorageLocked() bool
	SetStorageLocked(value bool)
	ProfileDefaultsKQueue() IPLKQueue
	SetProfileDefaultsKQueue(value IPLKQueue)
	DailyTaskTimer() IPLTimer
	SetDailyTaskTimer(value IPLTimer)
	FlushCachesTimer() IPLTimer
	SetFlushCachesTimer(value IPLTimer)
	DailyTaskNotification() IPLNSNotificationOperatorComposition
	SetDailyTaskNotification(value IPLNSNotificationOperatorComposition)
	FlushCachesCFNotification() IPLCFNotificationOperatorComposition
	SetFlushCachesCFNotification(value IPLCFNotificationOperatorComposition)
	BlockingFlushCachesCFNotification() IPLCFNotificationOperatorComposition
	SetBlockingFlushCachesCFNotification(value IPLCFNotificationOperatorComposition)
	KeybagFirstUnlockNotification() IPLCFNotificationOperatorComposition
	SetKeybagFirstUnlockNotification(value IPLCFNotificationOperatorComposition)
	KeybagLockStatusNotification() IPLCFNotificationOperatorComposition
	SetKeybagLockStatusNotification(value IPLCFNotificationOperatorComposition)
	SafeFileResponder() IPLXPCResponderOperatorComposition
	SetSafeFileResponder(value IPLXPCResponderOperatorComposition)
	XPCFlushCacheResponder() IPLXPCResponderOperatorComposition
	SetXPCFlushCacheResponder(value IPLXPCResponderOperatorComposition)
	BlPathResponder() IPLXPCResponderOperatorComposition
	SetBlPathResponder(value IPLXPCResponderOperatorComposition)
	ArchivesResponder() IPLXPCResponderOperatorComposition
	SetArchivesResponder(value IPLXPCResponderOperatorComposition)
	QuarantineResponder() IPLXPCResponderOperatorComposition
	SetQuarantineResponder(value IPLXPCResponderOperatorComposition)
	QuarantineCopyResponder() IPLXPCResponderOperatorComposition
	SetQuarantineCopyResponder(value IPLXPCResponderOperatorComposition)
	BatteryUIPlistsResponder() IPLXPCResponderOperatorComposition
	SetBatteryUIPlistsResponder(value IPLXPCResponderOperatorComposition)
	StorageOperator() IPLStorageOperator
	SetStorageOperator(value IPLStorageOperator)
	SafeCopyInProgress() foundation.INSSet
	SetSafeCopyInProgress(value foundation.INSSet)
	BackgroundQueue() objectivec.Object
	SetBackgroundQueue(value objectivec.Object)
	UtilityQueue() objectivec.Object
	SetUtilityQueue(value objectivec.Object)
	Connection() IPLSQLiteConnection
	SetConnection(value IPLSQLiteConnection)
	StorageReady() bool
	SetStorageReady(value bool)
	Uuid() string
	SetUuid(value string)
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

func (p PLCoreStorage) FirstEntryForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("firstEntryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) CheckCacheSizeForFlush() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("checkCacheSizeForFlush"))
}
func (p PLCoreStorage) VerifySchemaVersionOfTableMatchesExpectedVersion(table objectivec.IObject, version float64) int16 {
	rv := objc.SendIfResponds[int16](p.ID, objc.Sel("verifySchemaVersionOfTable:matchesExpectedVersion:"), table, version)
	return rv
}
func (p PLCoreStorage) RegisterDailyTasks() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("registerDailyTasks"))
	return rv
}
func (p PLCoreStorage) LoadDynamicValuesIntoEntry(entry objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("loadDynamicValuesIntoEntry:"), entry)
}
func (p PLCoreStorage) WriteEntry(entry objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("writeEntry:"), entry)
	return rv
}
func (p PLCoreStorage) SetupStorageForOperatorName(name objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setupStorageForOperatorName:"), name)
}
func (p PLCoreStorage) SetAllNullValuesForEntryKeyForKeyToValueWithFilters(key objectivec.IObject, key2 objectivec.IObject, value objectivec.IObject, filters objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setAllNullValuesForEntryKey:forKey:toValue:withFilters:"), key, key2, value, filters)
}
func (p PLCoreStorage) BlockingFlushCachesWithReasonTimeout(reason objectivec.IObject, timeout int) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("blockingFlushCachesWithReason:timeout:"), reason, timeout)
}
func (p PLCoreStorage) LastEntryForKeyWithFilters(key objectivec.IObject, filters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryForKey:withFilters:"), key, filters)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) ReportPerfStats() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("reportPerfStats"))
}
func (p PLCoreStorage) WriteEntryWithCompletionBlock(entry objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("writeEntry:withCompletionBlock:"), entry, block)
}
func (p PLCoreStorage) AggregateEntriesForKeyWithBucketLengthInTimeIntervalRange(key objectivec.IObject, length float64, range_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("aggregateEntriesForKey:withBucketLength:inTimeIntervalRange:"), key, length, range_)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) SetupStorageForOperator(_operator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setupStorageForOperator:"), _operator)
}
func (p PLCoreStorage) ConfigureCacheFlush() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configureCacheFlush"))
}
func (p PLCoreStorage) DailyTasks() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dailyTasks"))
}
func (p PLCoreStorage) AttemptToSendTaskingStartNotification() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("attemptToSendTaskingStartNotification"))
}
func (p PLCoreStorage) WriteEntriesWithCompletionBlock(entries objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("writeEntries:withCompletionBlock:"), entries, block)
}
func (p PLCoreStorage) WillSwitchUser() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("willSwitchUser"))
}
func (p PLCoreStorage) EntriesForKeyWithComparisons(key objectivec.IObject, comparisons objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:withComparisons:"), key, comparisons)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) LastEntryForKeyWithSubEntryKey(key objectivec.IObject, key2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryForKey:withSubEntryKey:"), key, key2)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) GeneralEntryCacheSizeLimit() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("generalEntryCacheSizeLimit"))
	return rv
}
func (p PLCoreStorage) RemoveOldPowerlogFiles() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeOldPowerlogFiles"))
}
func (p PLCoreStorage) ProcessEntriesForKeyWithPropertiesWithBlock(key objectivec.IObject, properties objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("processEntriesForKey:withProperties:withBlock:"), key, properties, block)
}
func (p PLCoreStorage) BlockingWriteEntryWithCompletionBlock(entry objectivec.IObject, block unsafe.Pointer) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("blockingWriteEntry:withCompletionBlock:"), entry, block)
	return rv
}
func (p PLCoreStorage) DeleteAllEntriesForKeyBeforeTimestamp(key objectivec.IObject, timestamp objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deleteAllEntriesForKey:beforeTimestamp:"), key, timestamp)
}
func (p PLCoreStorage) SetupTableNameWithEntryKeyConfigWithKeyOrderIsDynamicWithShouldIndexFKID(name objectivec.IObject, config objectivec.IObject, order objectivec.IObject, dynamic bool, fkid bool) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setupTableName:withEntryKeyConfig:withKeyOrder:isDynamic:withShouldIndexFKID:"), name, config, order, dynamic, fkid)
}
func (p PLCoreStorage) CountOfEntriesForKey(key objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("countOfEntriesForKey:"), key)
	return rv
}
func (p PLCoreStorage) EntriesForKeyInTimeRangeWithCountOfEntriesBeforeWithCountOfEntriesAfterWithFilters(key objectivec.IObject, range_ unsafe.Pointer, before int64, after int64, filters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:inTimeRange:withCountOfEntriesBefore:withCountOfEntriesAfter:withFilters:"), key, range_, before, after, filters)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) HandleSchemaMismatchForTableExpectedVersionSchemaMatch(table objectivec.IObject, version float64, match int16) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("handleSchemaMismatchForTable:expectedVersion:schemaMatch:"), table, version, match)
}
func (p PLCoreStorage) LogPreUnlockState(state bool) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logPreUnlockState:"), state)
}
func (p PLCoreStorage) EntriesForKeyWithQuery(key objectivec.IObject, query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:withQuery:"), key, query)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) ApplyContainerPOSIXPermissions() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("applyContainerPOSIXPermissions"))
}
func (p PLCoreStorage) BlockingFlushCachesWithReason(reason objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("blockingFlushCachesWithReason:"), reason)
}
func (p PLCoreStorage) LastEntryForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) SetupCompositeIndexOnTableWithColumns(table objectivec.IObject, columns objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setupCompositeIndexOnTable:withColumns:"), table, columns)
}
func (p PLCoreStorage) _updateEntryWithBlock(entry objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("_updateEntry:withBlock:"), entry, block)
}
func (p PLCoreStorage) StartStorage() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startStorage"))
}
func (p PLCoreStorage) SetupArrayForTableNameForColumnNamedWithValueTypeWithShouldIndexFKID(name objectivec.IObject, named objectivec.IObject, type_ int16, fkid bool) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setupArrayForTableName:forColumnNamed:withValueType:withShouldIndexFKID:"), name, named, type_, fkid)
}
func (p PLCoreStorage) DispatchSyncForEntryKeyWithBlock(key objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dispatchSyncForEntryKey:withBlock:"), key, block)
}
func (p PLCoreStorage) DeleteAllEntriesForKeyWithFilters(key objectivec.IObject, filters objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deleteAllEntriesForKey:withFilters:"), key, filters)
}
func (p PLCoreStorage) RegisterDailyTasks_XPCActivity() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("registerDailyTasks_XPCActivity"))
	return rv
}
func (p PLCoreStorage) AddAggdModeKeys() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("addAggdModeKeys"))
}
func (p PLCoreStorage) ProcessIDEntryForPid(pid int) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("processIDEntryForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) DeleteAllEntriesForKey(key objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deleteAllEntriesForKey:"), key)
}
func (p PLCoreStorage) EntriesForKeyInTimeRangeWithFilters(key objectivec.IObject, range_ unsafe.Pointer, filters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:inTimeRange:withFilters:"), key, range_, filters)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) StopStorage() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stopStorage"))
}
func (p PLCoreStorage) CleanupTmp() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cleanupTmp"))
}
func (p PLCoreStorage) WriteAggregateEntry(entry objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("writeAggregateEntry:"), entry)
}
func (p PLCoreStorage) CleanupQuarantine() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cleanupQuarantine"))
}
func (p PLCoreStorage) EntriesForKeyBeforeTimeIntervalCountWithFilters(key objectivec.IObject, before bool, interval float64, count int64, filters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:before:timeInterval:count:withFilters:"), key, before, interval, count, filters)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) SetupStorageVersions() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setupStorageVersions"))
}
func (p PLCoreStorage) WriteProportionateAggregateEntryWithStartDateWithEndDate(entry objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("writeProportionateAggregateEntry:withStartDate:withEndDate:"), entry, date, date2)
}
func (p PLCoreStorage) BlockingUpdateEntryWithBlock(entry objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("blockingUpdateEntry:withBlock:"), entry, block)
}
func (p PLCoreStorage) EntryForKeyWithID(key objectivec.IObject, id int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryForKey:withID:"), key, id)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) UpdateEntryWithBlock(entry objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateEntry:withBlock:"), entry, block)
}
func (p PLCoreStorage) SetupStorageForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setupStorageForEntryKey:"), key)
}
func (p PLCoreStorage) LastEntryForKeyWithComparisonsIsSingleton(key objectivec.IObject, comparisons objectivec.IObject, singleton bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryForKey:withComparisons:isSingleton:"), key, comparisons, singleton)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) BlockingFlushQueuesWithTimeout(queues objectivec.IObject, timeout int) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("blockingFlushQueues:withTimeout:"), queues, timeout)
}
func (p PLCoreStorage) SetupStorageForOperatorClass(_class objectivec.Class) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setupStorageForOperatorClass:"), _class)
}
func (p PLCoreStorage) DeleteEntry(entry objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deleteEntry:"), entry)
}
func (p PLCoreStorage) EntriesForKeyWithProperties(key objectivec.IObject, properties objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:withProperties:"), key, properties)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) FlushCachesWithReason(reason objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("flushCachesWithReason:"), reason)
}
func (p PLCoreStorage) EntriesForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) DispatchAsyncForEntryKeyWithBlock(key objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dispatchAsyncForEntryKey:withBlock:"), key, block)
}
func (p PLCoreStorage) DeleteEntryForKeyWithRowID(key objectivec.IObject, id int64) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deleteEntryForKey:WithRowID:"), key, id)
}
func (p PLCoreStorage) RemoveStorageForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeStorageForEntryKey:"), key)
}
func (p PLCoreStorage) LastEntriesForKeyCountWithFilters(key objectivec.IObject, count int64, filters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntriesForKey:count:withFilters:"), key, count, filters)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) Dealloc() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dealloc"))
}
func (p PLCoreStorage) DeleteAllEntriesForKeyBeforeTimestampWithFilters(key objectivec.IObject, timestamp objectivec.IObject, filters objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deleteAllEntriesForKey:beforeTimestamp:withFilters:"), key, timestamp, filters)
}
func (p PLCoreStorage) LastEntryForKeyWithIDLessThan(key objectivec.IObject, than int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryForKey:withIDLessThan:"), key, than)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) FlushCachesIfRequiredForEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("flushCachesIfRequiredForEntryKey:"), key)
	return rv
}
func (p PLCoreStorage) EntriesForKeyStartingFromRowIDCountWithFilters(key objectivec.IObject, id int64, count int64, filters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:startingFromRowID:count:withFilters:"), key, id, count, filters)
	return objectivec.Object{ID: rv}
}
func (p PLCoreStorage) InitOperatorDependancies() PLCoreStorage {
	rv := objc.SendIfResponds[PLCoreStorage](p.ID, objc.Sel("initOperatorDependancies"))
	return rv
}

func (_PLCoreStorageClass PLCoreStorageClass) StorageQueueNameForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLCoreStorageClass.class), objc.Sel("storageQueueNameForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (_PLCoreStorageClass PLCoreStorageClass) LogMessageFromFileFromFunctionFromLineNumber(message objectivec.IObject, file objectivec.IObject, function objectivec.IObject, number int64) {
	objc.SendIfResponds[objc.ID](objc.ID(_PLCoreStorageClass.class), objc.Sel("logMessage:fromFile:fromFunction:fromLineNumber:"), message, file, function, number)
}
func (_PLCoreStorageClass PLCoreStorageClass) AdditionalTables() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLCoreStorageClass.class), objc.Sel("additionalTables"))
	return objectivec.Object{ID: rv}
}
func (_PLCoreStorageClass PLCoreStorageClass) AllOperatorTablesToTrimConditionsForTrimDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLCoreStorageClass.class), objc.Sel("allOperatorTablesToTrimConditionsForTrimDate:"), date)
	return objectivec.Object{ID: rv}
}
func (_PLCoreStorageClass PLCoreStorageClass) StorageQueueNameForClass(_class objectivec.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLCoreStorageClass.class), objc.Sel("storageQueueNameForClass:"), _class)
	return objectivec.Object{ID: rv}
}

func (p PLCoreStorage) StorageLocked() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("storageLocked"))
	return rv
}
func (p PLCoreStorage) SetStorageLocked(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStorageLocked:"), value)
}
func (p PLCoreStorage) ProfileDefaultsKQueue() IPLKQueue {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("profileDefaultsKQueue"))
	return PLKQueueFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetProfileDefaultsKQueue(value IPLKQueue) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setProfileDefaultsKQueue:"), value)
}
func (p PLCoreStorage) DailyTaskTimer() IPLTimer {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dailyTaskTimer"))
	return PLTimerFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetDailyTaskTimer(value IPLTimer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDailyTaskTimer:"), value)
}
func (p PLCoreStorage) FlushCachesTimer() IPLTimer {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("flushCachesTimer"))
	return PLTimerFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetFlushCachesTimer(value IPLTimer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFlushCachesTimer:"), value)
}
func (p PLCoreStorage) DailyTaskNotification() IPLNSNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dailyTaskNotification"))
	return PLNSNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetDailyTaskNotification(value IPLNSNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDailyTaskNotification:"), value)
}
func (p PLCoreStorage) FlushCachesCFNotification() IPLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("flushCachesCFNotification"))
	return PLCFNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetFlushCachesCFNotification(value IPLCFNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFlushCachesCFNotification:"), value)
}
func (p PLCoreStorage) BlockingFlushCachesCFNotification() IPLCFNotificationOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("blockingFlushCachesCFNotification"))
	return PLCFNotificationOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetBlockingFlushCachesCFNotification(value IPLCFNotificationOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBlockingFlushCachesCFNotification:"), value)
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
func (p PLCoreStorage) SafeFileResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("safeFileResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetSafeFileResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSafeFileResponder:"), value)
}
func (p PLCoreStorage) XPCFlushCacheResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("XPCFlushCacheResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetXPCFlushCacheResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setXPCFlushCacheResponder:"), value)
}
func (p PLCoreStorage) BlPathResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("blPathResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetBlPathResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBlPathResponder:"), value)
}
func (p PLCoreStorage) ArchivesResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("archivesResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetArchivesResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setArchivesResponder:"), value)
}
func (p PLCoreStorage) QuarantineResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("quarantineResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetQuarantineResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setQuarantineResponder:"), value)
}
func (p PLCoreStorage) QuarantineCopyResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("quarantineCopyResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetQuarantineCopyResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setQuarantineCopyResponder:"), value)
}
func (p PLCoreStorage) BatteryUIPlistsResponder() IPLXPCResponderOperatorComposition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("batteryUIPlistsResponder"))
	return PLXPCResponderOperatorCompositionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetBatteryUIPlistsResponder(value IPLXPCResponderOperatorComposition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBatteryUIPlistsResponder:"), value)
}
func (p PLCoreStorage) StorageOperator() IPLStorageOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storageOperator"))
	return PLStorageOperatorFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetStorageOperator(value IPLStorageOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStorageOperator:"), value)
}
func (p PLCoreStorage) SafeCopyInProgress() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("safeCopyInProgress"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetSafeCopyInProgress(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSafeCopyInProgress:"), value)
}
func (p PLCoreStorage) BackgroundQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("backgroundQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetBackgroundQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBackgroundQueue:"), value)
}
func (p PLCoreStorage) UtilityQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("utilityQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetUtilityQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setUtilityQueue:"), value)
}
func (p PLCoreStorage) Connection() IPLSQLiteConnection {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connection"))
	return PLSQLiteConnectionFromID(objc.ID(rv))
}
func (p PLCoreStorage) SetConnection(value IPLSQLiteConnection) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConnection:"), value)
}
func (p PLCoreStorage) StorageReady() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("storageReady"))
	return rv
}
func (p PLCoreStorage) SetStorageReady(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStorageReady:"), value)
}
func (p PLCoreStorage) Uuid() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("uuid"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLCoreStorage) SetUuid(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setUuid:"), objc.String(value))
}
