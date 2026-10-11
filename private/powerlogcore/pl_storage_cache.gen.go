// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLStorageCache] class.
var (
	_PLStorageCacheClass     PLStorageCacheClass
	_PLStorageCacheClassOnce sync.Once
)

func getPLStorageCacheClass() PLStorageCacheClass {
	_PLStorageCacheClassOnce.Do(func() {
		_PLStorageCacheClass = PLStorageCacheClass{class: objc.GetClass("PLStorageCache")}
	})
	return _PLStorageCacheClass
}

// GetPLStorageCacheClass returns the class object for PLStorageCache.
func GetPLStorageCacheClass() PLStorageCacheClass {
	return getPLStorageCacheClass()
}

type PLStorageCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLStorageCacheClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLStorageCacheClass) Alloc() PLStorageCache {
	rv := objc.SendIfResponds[PLStorageCache](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLStorageCache.ClearLastEntryCacheForEntryKey]
//   - [PLStorageCache.MatchingPairs]
//   - [PLStorageCache.SetNextEntryIDForEntryKeyToEntryID]
//   - [PLStorageCache.AddToStagingEntryCache]
//   - [PLStorageCache.CachedEntryForEntryKeyWithEntryID]
//   - [PLStorageCache.StagingEntryCacheSizeForEntryKey]
//   - [PLStorageCache.GetEntryFromDBForEntryKeyWithMatchingKeyToValue]
//   - [PLStorageCache.UpdateStagingEntryCacheWithEntryWithBlock]
//   - [PLStorageCache.DumpEntryCache]
//   - [PLStorageCache.AddToLastEntryCache]
//   - [PLStorageCache.AddToLastEntryCacheSubKey]
//   - [PLStorageCache.StagingEntryCacheForEntryKeyWithComparisonsIsSingleton]
//   - [PLStorageCache.StagingEntryCacheForEntryKeyWithID]
//   - [PLStorageCache.GetQueryForAggregateEntryKeyWithMatchingKeyToValue]
//   - [PLStorageCache.StagingEntryCacheForEntryKeyWithIDLessThan]
//   - [PLStorageCache.LogSizeOfStagingEntryCache]
//   - [PLStorageCache.FlushStagingAggregateEntryCacheToDatabase]
//   - [PLStorageCache.LogStagingEntryCacheForEntryKey]
//   - [PLStorageCache.LastEntryCacheForEntryKeyWithSubEntryKey]
//   - [PLStorageCache.LimitOfTypeForEntryKey]
//   - [PLStorageCache.LogFullLastEntryCacheForEntryKey]
//   - [PLStorageCache.InsertIntoStagingEntryCache]
//   - [PLStorageCache.LogSizeOfLastEntryCache]
//   - [PLStorageCache.LastEntryCachePruneToDate]
//   - [PLStorageCache.EnumerateStagingEntryCacheForEntryKeyWithBlock]
//   - [PLStorageCache.StagingEntryCacheForEntryKey]
//   - [PLStorageCache.DumpStagingEntryCache]
//   - [PLStorageCache.StagingEntryCacheIDsForEntryKey]
//   - [PLStorageCache.DumpLastEntryCache]
//   - [PLStorageCache.AddToStagingAggregateEntryCache]
//   - [PLStorageCache.ConnectionForKey]
//   - [PLStorageCache.LogSizeOfEntryCache]
//   - [PLStorageCache.LastEntryCacheForEntryKey]
//   - [PLStorageCache.EnumerateStagingEntryCacheWithBlock]
//   - [PLStorageCache.EntryIDForNewEntry]
//   - [PLStorageCache.EnumerateEntryCacheWithBlock]
//   - [PLStorageCache.FlushStagingEntryCacheToDatabase]
//   - [PLStorageCache.LastEntryCache]
//   - [PLStorageCache.SetLastEntryCache]
//   - [PLStorageCache.StagingEntryCache]
//   - [PLStorageCache.SetStagingEntryCache]
//   - [PLStorageCache.StagingAggregateEntryCache]
//   - [PLStorageCache.SetStagingAggregateEntryCache]
//   - [PLStorageCache.LastCacheFlushDate]
//   - [PLStorageCache.SetLastCacheFlushDate]
//   - [PLStorageCache.CountWarnings]
//   - [PLStorageCache.SetCountWarnings]
//   - [PLStorageCache.CountSafetyDrop]
//   - [PLStorageCache.SetCountSafetyDrop]
//   - [PLStorageCache.LastEntryCacheSize]
//   - [PLStorageCache.SetLastEntryCacheSize]
//   - [PLStorageCache.StagingEntryCacheSize]
//   - [PLStorageCache.SetStagingEntryCacheSize]
//   - [PLStorageCache.CacheContent]
//   - [PLStorageCache.SetCacheContent]
type PLStorageCache struct {
	objectivec.Object
}

// PLStorageCacheFromID constructs a [PLStorageCache] from an objc.ID.
func PLStorageCacheFromID(id objc.ID) PLStorageCache {
	return PLStorageCache{objectivec.Object{ID: id}}
}

// Ensure PLStorageCache implements IPLStorageCache.
var _ IPLStorageCache = PLStorageCache{}

// An interface definition for the [PLStorageCache] class.
//
// # Methods
//
//   - [IPLStorageCache.ClearLastEntryCacheForEntryKey]
//   - [IPLStorageCache.MatchingPairs]
//   - [IPLStorageCache.SetNextEntryIDForEntryKeyToEntryID]
//   - [IPLStorageCache.AddToStagingEntryCache]
//   - [IPLStorageCache.CachedEntryForEntryKeyWithEntryID]
//   - [IPLStorageCache.StagingEntryCacheSizeForEntryKey]
//   - [IPLStorageCache.GetEntryFromDBForEntryKeyWithMatchingKeyToValue]
//   - [IPLStorageCache.UpdateStagingEntryCacheWithEntryWithBlock]
//   - [IPLStorageCache.DumpEntryCache]
//   - [IPLStorageCache.AddToLastEntryCache]
//   - [IPLStorageCache.AddToLastEntryCacheSubKey]
//   - [IPLStorageCache.StagingEntryCacheForEntryKeyWithComparisonsIsSingleton]
//   - [IPLStorageCache.StagingEntryCacheForEntryKeyWithID]
//   - [IPLStorageCache.GetQueryForAggregateEntryKeyWithMatchingKeyToValue]
//   - [IPLStorageCache.StagingEntryCacheForEntryKeyWithIDLessThan]
//   - [IPLStorageCache.LogSizeOfStagingEntryCache]
//   - [IPLStorageCache.FlushStagingAggregateEntryCacheToDatabase]
//   - [IPLStorageCache.LogStagingEntryCacheForEntryKey]
//   - [IPLStorageCache.LastEntryCacheForEntryKeyWithSubEntryKey]
//   - [IPLStorageCache.LimitOfTypeForEntryKey]
//   - [IPLStorageCache.LogFullLastEntryCacheForEntryKey]
//   - [IPLStorageCache.InsertIntoStagingEntryCache]
//   - [IPLStorageCache.LogSizeOfLastEntryCache]
//   - [IPLStorageCache.LastEntryCachePruneToDate]
//   - [IPLStorageCache.EnumerateStagingEntryCacheForEntryKeyWithBlock]
//   - [IPLStorageCache.StagingEntryCacheForEntryKey]
//   - [IPLStorageCache.DumpStagingEntryCache]
//   - [IPLStorageCache.StagingEntryCacheIDsForEntryKey]
//   - [IPLStorageCache.DumpLastEntryCache]
//   - [IPLStorageCache.AddToStagingAggregateEntryCache]
//   - [IPLStorageCache.ConnectionForKey]
//   - [IPLStorageCache.LogSizeOfEntryCache]
//   - [IPLStorageCache.LastEntryCacheForEntryKey]
//   - [IPLStorageCache.EnumerateStagingEntryCacheWithBlock]
//   - [IPLStorageCache.EntryIDForNewEntry]
//   - [IPLStorageCache.EnumerateEntryCacheWithBlock]
//   - [IPLStorageCache.FlushStagingEntryCacheToDatabase]
//   - [IPLStorageCache.LastEntryCache]
//   - [IPLStorageCache.SetLastEntryCache]
//   - [IPLStorageCache.StagingEntryCache]
//   - [IPLStorageCache.SetStagingEntryCache]
//   - [IPLStorageCache.StagingAggregateEntryCache]
//   - [IPLStorageCache.SetStagingAggregateEntryCache]
//   - [IPLStorageCache.LastCacheFlushDate]
//   - [IPLStorageCache.SetLastCacheFlushDate]
//   - [IPLStorageCache.CountWarnings]
//   - [IPLStorageCache.SetCountWarnings]
//   - [IPLStorageCache.CountSafetyDrop]
//   - [IPLStorageCache.SetCountSafetyDrop]
//   - [IPLStorageCache.LastEntryCacheSize]
//   - [IPLStorageCache.SetLastEntryCacheSize]
//   - [IPLStorageCache.StagingEntryCacheSize]
//   - [IPLStorageCache.SetStagingEntryCacheSize]
//   - [IPLStorageCache.CacheContent]
//   - [IPLStorageCache.SetCacheContent]
type IPLStorageCache interface {
	objectivec.IObject

	// Topic: Methods

	ClearLastEntryCacheForEntryKey(key objectivec.IObject)
	MatchingPairs(pairs objectivec.IObject) objectivec.IObject
	SetNextEntryIDForEntryKeyToEntryID(key objectivec.IObject, id int64)
	AddToStagingEntryCache(cache objectivec.IObject) int64
	CachedEntryForEntryKeyWithEntryID(key objectivec.IObject, id int64) objectivec.IObject
	StagingEntryCacheSizeForEntryKey(key objectivec.IObject) int64
	GetEntryFromDBForEntryKeyWithMatchingKeyToValue(key objectivec.IObject, value objectivec.IObject) objectivec.IObject
	UpdateStagingEntryCacheWithEntryWithBlock(entry objectivec.IObject, block unsafe.Pointer)
	DumpEntryCache(cache objectivec.IObject)
	AddToLastEntryCache(cache objectivec.IObject)
	AddToLastEntryCacheSubKey(key objectivec.IObject)
	StagingEntryCacheForEntryKeyWithComparisonsIsSingleton(key objectivec.IObject, comparisons objectivec.IObject, singleton bool) objectivec.IObject
	StagingEntryCacheForEntryKeyWithID(key objectivec.IObject, id int64) objectivec.IObject
	GetQueryForAggregateEntryKeyWithMatchingKeyToValue(key objectivec.IObject, value objectivec.IObject) objectivec.IObject
	StagingEntryCacheForEntryKeyWithIDLessThan(key objectivec.IObject, than int64) objectivec.IObject
	LogSizeOfStagingEntryCache()
	FlushStagingAggregateEntryCacheToDatabase()
	LogStagingEntryCacheForEntryKey(key objectivec.IObject)
	LastEntryCacheForEntryKeyWithSubEntryKey(key objectivec.IObject, key2 objectivec.IObject) objectivec.IObject
	LimitOfTypeForEntryKey(type_ objectivec.IObject, key objectivec.IObject) int
	LogFullLastEntryCacheForEntryKey(key objectivec.IObject)
	InsertIntoStagingEntryCache(cache objectivec.IObject)
	LogSizeOfLastEntryCache()
	LastEntryCachePruneToDate(date objectivec.IObject)
	EnumerateStagingEntryCacheForEntryKeyWithBlock(key objectivec.IObject, block unsafe.Pointer)
	StagingEntryCacheForEntryKey(key objectivec.IObject) objectivec.IObject
	DumpStagingEntryCache()
	StagingEntryCacheIDsForEntryKey(key objectivec.IObject) objectivec.IObject
	DumpLastEntryCache()
	AddToStagingAggregateEntryCache(cache objectivec.IObject)
	ConnectionForKey(key objectivec.IObject) objectivec.IObject
	LogSizeOfEntryCache(cache objectivec.IObject)
	LastEntryCacheForEntryKey(key objectivec.IObject) objectivec.IObject
	EnumerateStagingEntryCacheWithBlock(block unsafe.Pointer)
	EntryIDForNewEntry(entry objectivec.IObject) int64
	EnumerateEntryCacheWithBlock(cache objectivec.IObject, block unsafe.Pointer)
	FlushStagingEntryCacheToDatabase()
	LastEntryCache() foundation.INSDictionary
	SetLastEntryCache(value foundation.INSDictionary)
	StagingEntryCache() foundation.INSDictionary
	SetStagingEntryCache(value foundation.INSDictionary)
	StagingAggregateEntryCache() foundation.INSDictionary
	SetStagingAggregateEntryCache(value foundation.INSDictionary)
	LastCacheFlushDate() foundation.NSDate
	SetLastCacheFlushDate(value foundation.NSDate)
	CountWarnings() foundation.INSDictionary
	SetCountWarnings(value foundation.INSDictionary)
	CountSafetyDrop() foundation.INSDictionary
	SetCountSafetyDrop(value foundation.INSDictionary)
	LastEntryCacheSize() int64
	SetLastEntryCacheSize(value int64)
	StagingEntryCacheSize() int64
	SetStagingEntryCacheSize(value int64)
	CacheContent() foundation.INSDictionary
	SetCacheContent(value foundation.INSDictionary)
}

// Init initializes the instance.
func (p PLStorageCache) Init() PLStorageCache {
	rv := objc.SendIfResponds[PLStorageCache](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLStorageCache) Autorelease() PLStorageCache {
	rv := objc.SendIfResponds[PLStorageCache](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLStorageCache creates a new PLStorageCache instance.
func NewPLStorageCache() PLStorageCache {
	class := getPLStorageCacheClass()
	rv := objc.SendIfResponds[PLStorageCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLStorageCache) ClearLastEntryCacheForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("clearLastEntryCacheForEntryKey:"), key)
}
func (p PLStorageCache) MatchingPairs(pairs objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("matchingPairs:"), pairs)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) SetNextEntryIDForEntryKeyToEntryID(key objectivec.IObject, id int64) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setNextEntryIDForEntryKey:toEntryID:"), key, id)
}
func (p PLStorageCache) AddToStagingEntryCache(cache objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("addToStagingEntryCache:"), cache)
	return rv
}
func (p PLStorageCache) CachedEntryForEntryKeyWithEntryID(key objectivec.IObject, id int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cachedEntryForEntryKey:withEntryID:"), key, id)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) StagingEntryCacheSizeForEntryKey(key objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("stagingEntryCacheSizeForEntryKey:"), key)
	return rv
}
func (p PLStorageCache) GetEntryFromDBForEntryKeyWithMatchingKeyToValue(key objectivec.IObject, value objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getEntryFromDBForEntryKey:withMatchingKeyToValue:"), key, value)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) UpdateStagingEntryCacheWithEntryWithBlock(entry objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateStagingEntryCacheWithEntry:withBlock:"), entry, block)
}
func (p PLStorageCache) DumpEntryCache(cache objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dumpEntryCache:"), cache)
}
func (p PLStorageCache) AddToLastEntryCache(cache objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("addToLastEntryCache:"), cache)
}
func (p PLStorageCache) AddToLastEntryCacheSubKey(key objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("addToLastEntryCacheSubKey:"), key)
}
func (p PLStorageCache) StagingEntryCacheForEntryKeyWithComparisonsIsSingleton(key objectivec.IObject, comparisons objectivec.IObject, singleton bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingEntryCacheForEntryKey:withComparisons:isSingleton:"), key, comparisons, singleton)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) StagingEntryCacheForEntryKeyWithID(key objectivec.IObject, id int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingEntryCacheForEntryKey:withID:"), key, id)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) GetQueryForAggregateEntryKeyWithMatchingKeyToValue(key objectivec.IObject, value objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getQueryForAggregateEntryKey:withMatchingKeyToValue:"), key, value)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) StagingEntryCacheForEntryKeyWithIDLessThan(key objectivec.IObject, than int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingEntryCacheForEntryKey:withIDLessThan:"), key, than)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) LogSizeOfStagingEntryCache() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logSizeOfStagingEntryCache"))
}
func (p PLStorageCache) FlushStagingAggregateEntryCacheToDatabase() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("flushStagingAggregateEntryCacheToDatabase"))
}
func (p PLStorageCache) LogStagingEntryCacheForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logStagingEntryCacheForEntryKey:"), key)
}
func (p PLStorageCache) LastEntryCacheForEntryKeyWithSubEntryKey(key objectivec.IObject, key2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryCacheForEntryKey:withSubEntryKey:"), key, key2)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) LimitOfTypeForEntryKey(type_ objectivec.IObject, key objectivec.IObject) int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("limitOfType:forEntryKey:"), type_, key)
	return rv
}
func (p PLStorageCache) LogFullLastEntryCacheForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logFullLastEntryCacheForEntryKey:"), key)
}
func (p PLStorageCache) InsertIntoStagingEntryCache(cache objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("insertIntoStagingEntryCache:"), cache)
}
func (p PLStorageCache) LogSizeOfLastEntryCache() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logSizeOfLastEntryCache"))
}
func (p PLStorageCache) LastEntryCachePruneToDate(date objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryCachePruneToDate:"), date)
}
func (p PLStorageCache) EnumerateStagingEntryCacheForEntryKeyWithBlock(key objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enumerateStagingEntryCacheForEntryKey:withBlock:"), key, block)
}
func (p PLStorageCache) StagingEntryCacheForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingEntryCacheForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) DumpStagingEntryCache() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dumpStagingEntryCache"))
}
func (p PLStorageCache) StagingEntryCacheIDsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingEntryCacheIDsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) DumpLastEntryCache() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dumpLastEntryCache"))
}
func (p PLStorageCache) AddToStagingAggregateEntryCache(cache objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("addToStagingAggregateEntryCache:"), cache)
}
func (p PLStorageCache) ConnectionForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connectionForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) LogSizeOfEntryCache(cache objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logSizeOfEntryCache:"), cache)
}
func (p PLStorageCache) LastEntryCacheForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryCacheForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) EnumerateStagingEntryCacheWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enumerateStagingEntryCacheWithBlock:"), block)
}
func (p PLStorageCache) EntryIDForNewEntry(entry objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("entryIDForNewEntry:"), entry)
	return rv
}
func (p PLStorageCache) EnumerateEntryCacheWithBlock(cache objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enumerateEntryCache:withBlock:"), cache, block)
}
func (p PLStorageCache) FlushStagingEntryCacheToDatabase() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("flushStagingEntryCacheToDatabase"))
}

func (_PLStorageCacheClass PLStorageCacheClass) SharedStorageCache() PLStorageCache {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageCacheClass.class), objc.Sel("sharedStorageCache"))
	return PLStorageCacheFromID(rv)
}
func (_PLStorageCacheClass PLStorageCacheClass) SyncAndDispatchForEntryCacheForEntryKeyWithBlock(cache objectivec.IObject, key objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](objc.ID(_PLStorageCacheClass.class), objc.Sel("syncAndDispatchForEntryCache:forEntryKey:withBlock:"), cache, key, block)
}

func (p PLStorageCache) LastEntryCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetLastEntryCache(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastEntryCache:"), value)
}
func (p PLStorageCache) StagingEntryCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingEntryCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetStagingEntryCache(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStagingEntryCache:"), value)
}
func (p PLStorageCache) StagingAggregateEntryCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingAggregateEntryCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetStagingAggregateEntryCache(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStagingAggregateEntryCache:"), value)
}
func (p PLStorageCache) LastCacheFlushDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastCacheFlushDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLStorageCache) SetLastCacheFlushDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastCacheFlushDate:"), value)
}
func (p PLStorageCache) CountWarnings() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("countWarnings"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetCountWarnings(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCountWarnings:"), value)
}
func (p PLStorageCache) CountSafetyDrop() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("countSafetyDrop"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetCountSafetyDrop(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCountSafetyDrop:"), value)
}
func (p PLStorageCache) LastEntryCacheSize() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("lastEntryCacheSize"))
	return rv
}
func (p PLStorageCache) SetLastEntryCacheSize(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastEntryCacheSize:"), value)
}
func (p PLStorageCache) StagingEntryCacheSize() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("stagingEntryCacheSize"))
	return rv
}
func (p PLStorageCache) SetStagingEntryCacheSize(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStagingEntryCacheSize:"), value)
}
func (p PLStorageCache) CacheContent() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cacheContent"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetCacheContent(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCacheContent:"), value)
}
