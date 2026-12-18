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
//   - [PLStorageCache.AddToBGSQLStagingCache]
//   - [PLStorageCache.AddToLastEntryCache]
//   - [PLStorageCache.AddToLastEntryCacheSubKey]
//   - [PLStorageCache.AddToStagingAggregateEntryCache]
//   - [PLStorageCache.AddToStagingEntryCache]
//   - [PLStorageCache.BgsqlDedicatedCacheEnabled]
//   - [PLStorageCache.BgsqlFlushCountThisWindow]
//   - [PLStorageCache.SetBgsqlFlushCountThisWindow]
//   - [PLStorageCache.BgsqlFlushWindowStart]
//   - [PLStorageCache.SetBgsqlFlushWindowStart]
//   - [PLStorageCache.BgsqlStagingCache]
//   - [PLStorageCache.SetBgsqlStagingCache]
//   - [PLStorageCache.BgsqlStagingCacheSize]
//   - [PLStorageCache.CacheContent]
//   - [PLStorageCache.SetCacheContent]
//   - [PLStorageCache.CachedEntryForEntryKeyWithEntryID]
//   - [PLStorageCache.ClearLastEntryCacheForEntryKey]
//   - [PLStorageCache.ConnectionForKey]
//   - [PLStorageCache.CountSafetyDrop]
//   - [PLStorageCache.SetCountSafetyDrop]
//   - [PLStorageCache.CountWarnings]
//   - [PLStorageCache.SetCountWarnings]
//   - [PLStorageCache.DumpEntryCache]
//   - [PLStorageCache.DumpLastEntryCache]
//   - [PLStorageCache.DumpStagingEntryCache]
//   - [PLStorageCache.EntryIDForNewEntry]
//   - [PLStorageCache.EnumerateEntryCacheWithBlock]
//   - [PLStorageCache.EnumerateStagingEntryCacheForEntryKeyWithBlock]
//   - [PLStorageCache.EnumerateStagingEntryCacheWithBlock]
//   - [PLStorageCache.FlushBGSQLStagingCacheToDatabase]
//   - [PLStorageCache.FlushStagingAggregateEntryCacheToDatabase]
//   - [PLStorageCache.FlushStagingEntryCacheToDatabase]
//   - [PLStorageCache.GetEntryFromDBForEntryKeyWithMatchingKeyToValue]
//   - [PLStorageCache.GetQueryForAggregateEntryKeyWithMatchingKeyToValue]
//   - [PLStorageCache.InsertIntoStagingEntryCache]
//   - [PLStorageCache.LastCacheFlushDate]
//   - [PLStorageCache.SetLastCacheFlushDate]
//   - [PLStorageCache.LastEntryCache]
//   - [PLStorageCache.SetLastEntryCache]
//   - [PLStorageCache.LastEntryCacheForEntryKey]
//   - [PLStorageCache.LastEntryCacheForEntryKeyWithSubEntryKey]
//   - [PLStorageCache.LastEntryCachePruneToDate]
//   - [PLStorageCache.LastEntryCacheSize]
//   - [PLStorageCache.SetLastEntryCacheSize]
//   - [PLStorageCache.LimitOfTypeForEntryKey]
//   - [PLStorageCache.LogBGSQLCacheSizeWithInsertCountUpdateCountFlushDate]
//   - [PLStorageCache.LogFullLastEntryCacheForEntryKey]
//   - [PLStorageCache.LogSizeOfEntryCache]
//   - [PLStorageCache.LogSizeOfLastEntryCache]
//   - [PLStorageCache.LogSizeOfStagingEntryCache]
//   - [PLStorageCache.LogStagingEntryCacheForEntryKey]
//   - [PLStorageCache.MatchingPairs]
//   - [PLStorageCache.SetNextEntryIDForEntryKeyToEntryID]
//   - [PLStorageCache.StagingAggregateEntryCache]
//   - [PLStorageCache.SetStagingAggregateEntryCache]
//   - [PLStorageCache.StagingEntryCache]
//   - [PLStorageCache.SetStagingEntryCache]
//   - [PLStorageCache.StagingEntryCacheForEntryKey]
//   - [PLStorageCache.StagingEntryCacheForEntryKeyWithComparisonsIsSingleton]
//   - [PLStorageCache.StagingEntryCacheForEntryKeyWithID]
//   - [PLStorageCache.StagingEntryCacheForEntryKeyWithIDLessThan]
//   - [PLStorageCache.StagingEntryCacheIDsForEntryKey]
//   - [PLStorageCache.StagingEntryCacheSize]
//   - [PLStorageCache.SetStagingEntryCacheSize]
//   - [PLStorageCache.StagingEntryCacheSizeForEntryKey]
//   - [PLStorageCache.TrackBGSQLFlushFrequencyWithDate]
//   - [PLStorageCache.UpdateStagingEntryCacheWithEntryWithBlock]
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
//   - [IPLStorageCache.AddToBGSQLStagingCache]
//   - [IPLStorageCache.AddToLastEntryCache]
//   - [IPLStorageCache.AddToLastEntryCacheSubKey]
//   - [IPLStorageCache.AddToStagingAggregateEntryCache]
//   - [IPLStorageCache.AddToStagingEntryCache]
//   - [IPLStorageCache.BgsqlDedicatedCacheEnabled]
//   - [IPLStorageCache.BgsqlFlushCountThisWindow]
//   - [IPLStorageCache.SetBgsqlFlushCountThisWindow]
//   - [IPLStorageCache.BgsqlFlushWindowStart]
//   - [IPLStorageCache.SetBgsqlFlushWindowStart]
//   - [IPLStorageCache.BgsqlStagingCache]
//   - [IPLStorageCache.SetBgsqlStagingCache]
//   - [IPLStorageCache.BgsqlStagingCacheSize]
//   - [IPLStorageCache.CacheContent]
//   - [IPLStorageCache.SetCacheContent]
//   - [IPLStorageCache.CachedEntryForEntryKeyWithEntryID]
//   - [IPLStorageCache.ClearLastEntryCacheForEntryKey]
//   - [IPLStorageCache.ConnectionForKey]
//   - [IPLStorageCache.CountSafetyDrop]
//   - [IPLStorageCache.SetCountSafetyDrop]
//   - [IPLStorageCache.CountWarnings]
//   - [IPLStorageCache.SetCountWarnings]
//   - [IPLStorageCache.DumpEntryCache]
//   - [IPLStorageCache.DumpLastEntryCache]
//   - [IPLStorageCache.DumpStagingEntryCache]
//   - [IPLStorageCache.EntryIDForNewEntry]
//   - [IPLStorageCache.EnumerateEntryCacheWithBlock]
//   - [IPLStorageCache.EnumerateStagingEntryCacheForEntryKeyWithBlock]
//   - [IPLStorageCache.EnumerateStagingEntryCacheWithBlock]
//   - [IPLStorageCache.FlushBGSQLStagingCacheToDatabase]
//   - [IPLStorageCache.FlushStagingAggregateEntryCacheToDatabase]
//   - [IPLStorageCache.FlushStagingEntryCacheToDatabase]
//   - [IPLStorageCache.GetEntryFromDBForEntryKeyWithMatchingKeyToValue]
//   - [IPLStorageCache.GetQueryForAggregateEntryKeyWithMatchingKeyToValue]
//   - [IPLStorageCache.InsertIntoStagingEntryCache]
//   - [IPLStorageCache.LastCacheFlushDate]
//   - [IPLStorageCache.SetLastCacheFlushDate]
//   - [IPLStorageCache.LastEntryCache]
//   - [IPLStorageCache.SetLastEntryCache]
//   - [IPLStorageCache.LastEntryCacheForEntryKey]
//   - [IPLStorageCache.LastEntryCacheForEntryKeyWithSubEntryKey]
//   - [IPLStorageCache.LastEntryCachePruneToDate]
//   - [IPLStorageCache.LastEntryCacheSize]
//   - [IPLStorageCache.SetLastEntryCacheSize]
//   - [IPLStorageCache.LimitOfTypeForEntryKey]
//   - [IPLStorageCache.LogBGSQLCacheSizeWithInsertCountUpdateCountFlushDate]
//   - [IPLStorageCache.LogFullLastEntryCacheForEntryKey]
//   - [IPLStorageCache.LogSizeOfEntryCache]
//   - [IPLStorageCache.LogSizeOfLastEntryCache]
//   - [IPLStorageCache.LogSizeOfStagingEntryCache]
//   - [IPLStorageCache.LogStagingEntryCacheForEntryKey]
//   - [IPLStorageCache.MatchingPairs]
//   - [IPLStorageCache.SetNextEntryIDForEntryKeyToEntryID]
//   - [IPLStorageCache.StagingAggregateEntryCache]
//   - [IPLStorageCache.SetStagingAggregateEntryCache]
//   - [IPLStorageCache.StagingEntryCache]
//   - [IPLStorageCache.SetStagingEntryCache]
//   - [IPLStorageCache.StagingEntryCacheForEntryKey]
//   - [IPLStorageCache.StagingEntryCacheForEntryKeyWithComparisonsIsSingleton]
//   - [IPLStorageCache.StagingEntryCacheForEntryKeyWithID]
//   - [IPLStorageCache.StagingEntryCacheForEntryKeyWithIDLessThan]
//   - [IPLStorageCache.StagingEntryCacheIDsForEntryKey]
//   - [IPLStorageCache.StagingEntryCacheSize]
//   - [IPLStorageCache.SetStagingEntryCacheSize]
//   - [IPLStorageCache.StagingEntryCacheSizeForEntryKey]
//   - [IPLStorageCache.TrackBGSQLFlushFrequencyWithDate]
//   - [IPLStorageCache.UpdateStagingEntryCacheWithEntryWithBlock]
type IPLStorageCache interface {
	objectivec.IObject

	// Topic: Methods

	AddToBGSQLStagingCache(cache objectivec.IObject) int64
	AddToLastEntryCache(cache objectivec.IObject)
	AddToLastEntryCacheSubKey(key objectivec.IObject)
	AddToStagingAggregateEntryCache(cache objectivec.IObject)
	AddToStagingEntryCache(cache objectivec.IObject) int64
	BgsqlDedicatedCacheEnabled() bool
	BgsqlFlushCountThisWindow() uint64
	SetBgsqlFlushCountThisWindow(value uint64)
	BgsqlFlushWindowStart() foundation.NSDate
	SetBgsqlFlushWindowStart(value foundation.NSDate)
	BgsqlStagingCache() foundation.INSDictionary
	SetBgsqlStagingCache(value foundation.INSDictionary)
	BgsqlStagingCacheSize() uint64
	CacheContent() foundation.INSDictionary
	SetCacheContent(value foundation.INSDictionary)
	CachedEntryForEntryKeyWithEntryID(key objectivec.IObject, id int64) objectivec.IObject
	ClearLastEntryCacheForEntryKey(key objectivec.IObject)
	ConnectionForKey(key objectivec.IObject) objectivec.IObject
	CountSafetyDrop() foundation.INSDictionary
	SetCountSafetyDrop(value foundation.INSDictionary)
	CountWarnings() foundation.INSDictionary
	SetCountWarnings(value foundation.INSDictionary)
	DumpEntryCache(cache objectivec.IObject)
	DumpLastEntryCache()
	DumpStagingEntryCache()
	EntryIDForNewEntry(entry objectivec.IObject) int64
	EnumerateEntryCacheWithBlock(cache objectivec.IObject, block VoidHandler)
	EnumerateStagingEntryCacheForEntryKeyWithBlock(key objectivec.IObject, block VoidHandler)
	EnumerateStagingEntryCacheWithBlock(block VoidHandler)
	FlushBGSQLStagingCacheToDatabase()
	FlushStagingAggregateEntryCacheToDatabase()
	FlushStagingEntryCacheToDatabase()
	GetEntryFromDBForEntryKeyWithMatchingKeyToValue(key objectivec.IObject, value objectivec.IObject) objectivec.IObject
	GetQueryForAggregateEntryKeyWithMatchingKeyToValue(key objectivec.IObject, value objectivec.IObject) objectivec.IObject
	InsertIntoStagingEntryCache(cache objectivec.IObject)
	LastCacheFlushDate() foundation.NSDate
	SetLastCacheFlushDate(value foundation.NSDate)
	LastEntryCache() foundation.INSDictionary
	SetLastEntryCache(value foundation.INSDictionary)
	LastEntryCacheForEntryKey(key objectivec.IObject) objectivec.IObject
	LastEntryCacheForEntryKeyWithSubEntryKey(key objectivec.IObject, key2 objectivec.IObject) objectivec.IObject
	LastEntryCachePruneToDate(date objectivec.IObject)
	LastEntryCacheSize() int64
	SetLastEntryCacheSize(value int64)
	LimitOfTypeForEntryKey(type_ objectivec.IObject, key objectivec.IObject) int32
	LogBGSQLCacheSizeWithInsertCountUpdateCountFlushDate(count uint64, count2 uint64, date objectivec.IObject)
	LogFullLastEntryCacheForEntryKey(key objectivec.IObject)
	LogSizeOfEntryCache(cache objectivec.IObject)
	LogSizeOfLastEntryCache()
	LogSizeOfStagingEntryCache()
	LogStagingEntryCacheForEntryKey(key objectivec.IObject)
	MatchingPairs(pairs objectivec.IObject) objectivec.IObject
	SetNextEntryIDForEntryKeyToEntryID(key objectivec.IObject, id int64)
	StagingAggregateEntryCache() foundation.INSDictionary
	SetStagingAggregateEntryCache(value foundation.INSDictionary)
	StagingEntryCache() foundation.INSDictionary
	SetStagingEntryCache(value foundation.INSDictionary)
	StagingEntryCacheForEntryKey(key objectivec.IObject) objectivec.IObject
	StagingEntryCacheForEntryKeyWithComparisonsIsSingleton(key objectivec.IObject, comparisons objectivec.IObject, singleton bool) objectivec.IObject
	StagingEntryCacheForEntryKeyWithID(key objectivec.IObject, id int64) objectivec.IObject
	StagingEntryCacheForEntryKeyWithIDLessThan(key objectivec.IObject, than int64) objectivec.IObject
	StagingEntryCacheIDsForEntryKey(key objectivec.IObject) objectivec.IObject
	StagingEntryCacheSize() int64
	SetStagingEntryCacheSize(value int64)
	StagingEntryCacheSizeForEntryKey(key objectivec.IObject) int64
	TrackBGSQLFlushFrequencyWithDate(date objectivec.IObject)
	UpdateStagingEntryCacheWithEntryWithBlock(entry objectivec.IObject, block VoidHandler)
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

func (p PLStorageCache) AddToBGSQLStagingCache(cache objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("addToBGSQLStagingCache:"), cache)
	return rv
}
func (p PLStorageCache) AddToLastEntryCache(cache objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addToLastEntryCache:"), cache)
}
func (p PLStorageCache) AddToLastEntryCacheSubKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addToLastEntryCacheSubKey:"), key)
}
func (p PLStorageCache) AddToStagingAggregateEntryCache(cache objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addToStagingAggregateEntryCache:"), cache)
}
func (p PLStorageCache) AddToStagingEntryCache(cache objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("addToStagingEntryCache:"), cache)
	return rv
}
func (p PLStorageCache) BgsqlStagingCacheSize() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("bgsqlStagingCacheSize"))
	return rv
}
func (p PLStorageCache) CachedEntryForEntryKeyWithEntryID(key objectivec.IObject, id int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cachedEntryForEntryKey:withEntryID:"), key, id)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) ClearLastEntryCacheForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("clearLastEntryCacheForEntryKey:"), key)
}
func (p PLStorageCache) ConnectionForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connectionForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) DumpEntryCache(cache objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("dumpEntryCache:"), cache)
}
func (p PLStorageCache) DumpLastEntryCache() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("dumpLastEntryCache"))
}
func (p PLStorageCache) DumpStagingEntryCache() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("dumpStagingEntryCache"))
}
func (p PLStorageCache) EntryIDForNewEntry(entry objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("entryIDForNewEntry:"), entry)
	return rv
}
func (p PLStorageCache) EnumerateEntryCacheWithBlock(cache objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("enumerateEntryCache:withBlock:"), cache, _block1)
}
func (p PLStorageCache) EnumerateStagingEntryCacheForEntryKeyWithBlock(key objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("enumerateStagingEntryCacheForEntryKey:withBlock:"), key, _block1)
}
func (p PLStorageCache) EnumerateStagingEntryCacheWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("enumerateStagingEntryCacheWithBlock:"), _block0)
}
func (p PLStorageCache) FlushBGSQLStagingCacheToDatabase() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("flushBGSQLStagingCacheToDatabase"))
}
func (p PLStorageCache) FlushStagingAggregateEntryCacheToDatabase() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("flushStagingAggregateEntryCacheToDatabase"))
}
func (p PLStorageCache) FlushStagingEntryCacheToDatabase() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("flushStagingEntryCacheToDatabase"))
}
func (p PLStorageCache) GetEntryFromDBForEntryKeyWithMatchingKeyToValue(key objectivec.IObject, value objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getEntryFromDBForEntryKey:withMatchingKeyToValue:"), key, value)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) GetQueryForAggregateEntryKeyWithMatchingKeyToValue(key objectivec.IObject, value objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getQueryForAggregateEntryKey:withMatchingKeyToValue:"), key, value)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) InsertIntoStagingEntryCache(cache objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("insertIntoStagingEntryCache:"), cache)
}
func (p PLStorageCache) LastEntryCacheForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryCacheForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) LastEntryCacheForEntryKeyWithSubEntryKey(key objectivec.IObject, key2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryCacheForEntryKey:withSubEntryKey:"), key, key2)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) LastEntryCachePruneToDate(date objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("lastEntryCachePruneToDate:"), date)
}
func (p PLStorageCache) LimitOfTypeForEntryKey(type_ objectivec.IObject, key objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("limitOfType:forEntryKey:"), type_, key)
	return rv
}
func (p PLStorageCache) LogBGSQLCacheSizeWithInsertCountUpdateCountFlushDate(count uint64, count2 uint64, date objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logBGSQLCacheSizeWithInsertCount:updateCount:flushDate:"), count, count2, date)
}
func (p PLStorageCache) LogFullLastEntryCacheForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logFullLastEntryCacheForEntryKey:"), key)
}
func (p PLStorageCache) LogSizeOfEntryCache(cache objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logSizeOfEntryCache:"), cache)
}
func (p PLStorageCache) LogSizeOfLastEntryCache() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logSizeOfLastEntryCache"))
}
func (p PLStorageCache) LogSizeOfStagingEntryCache() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logSizeOfStagingEntryCache"))
}
func (p PLStorageCache) LogStagingEntryCacheForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logStagingEntryCacheForEntryKey:"), key)
}
func (p PLStorageCache) MatchingPairs(pairs objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("matchingPairs:"), pairs)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) SetNextEntryIDForEntryKeyToEntryID(key objectivec.IObject, id int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setNextEntryIDForEntryKey:toEntryID:"), key, id)
}
func (p PLStorageCache) StagingEntryCacheForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingEntryCacheForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) StagingEntryCacheForEntryKeyWithComparisonsIsSingleton(key objectivec.IObject, comparisons objectivec.IObject, singleton bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingEntryCacheForEntryKey:withComparisons:isSingleton:"), key, comparisons, singleton)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) StagingEntryCacheForEntryKeyWithID(key objectivec.IObject, id int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingEntryCacheForEntryKey:withID:"), key, id)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) StagingEntryCacheForEntryKeyWithIDLessThan(key objectivec.IObject, than int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingEntryCacheForEntryKey:withIDLessThan:"), key, than)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) StagingEntryCacheIDsForEntryKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingEntryCacheIDsForEntryKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLStorageCache) StagingEntryCacheSizeForEntryKey(key objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("stagingEntryCacheSizeForEntryKey:"), key)
	return rv
}
func (p PLStorageCache) TrackBGSQLFlushFrequencyWithDate(date objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("trackBGSQLFlushFrequencyWithDate:"), date)
}
func (p PLStorageCache) UpdateStagingEntryCacheWithEntryWithBlock(entry objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("updateStagingEntryCacheWithEntry:withBlock:"), entry, _block1)
}

func (_PLStorageCacheClass PLStorageCacheClass) BgsqlCacheLimit() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_PLStorageCacheClass.class), objc.Sel("bgsqlCacheLimit"))
	return rv
}
func (_PLStorageCacheClass PLStorageCacheClass) IsBGSQLEntryKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLStorageCacheClass.class), objc.Sel("isBGSQLEntryKey:"), key)
	return rv
}
func (_PLStorageCacheClass PLStorageCacheClass) SharedStorageCache() PLStorageCache {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStorageCacheClass.class), objc.Sel("sharedStorageCache"))
	return PLStorageCacheFromID(rv)
}
func (_PLStorageCacheClass PLStorageCacheClass) SyncAndDispatchForEntryCacheForEntryKeyWithBlock(cache objectivec.IObject, key objectivec.IObject, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](objc.ID(_PLStorageCacheClass.class), objc.Sel("syncAndDispatchForEntryCache:forEntryKey:withBlock:"), cache, key, _block2)
}

func (p PLStorageCache) BgsqlDedicatedCacheEnabled() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("bgsqlDedicatedCacheEnabled"))
	return rv
}
func (p PLStorageCache) BgsqlFlushCountThisWindow() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("bgsqlFlushCountThisWindow"))
	return rv
}
func (p PLStorageCache) SetBgsqlFlushCountThisWindow(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBgsqlFlushCountThisWindow:"), value)
}
func (p PLStorageCache) BgsqlFlushWindowStart() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("bgsqlFlushWindowStart"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLStorageCache) SetBgsqlFlushWindowStart(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBgsqlFlushWindowStart:"), value)
}
func (p PLStorageCache) BgsqlStagingCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("bgsqlStagingCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetBgsqlStagingCache(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setBgsqlStagingCache:"), value)
}
func (p PLStorageCache) CacheContent() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cacheContent"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetCacheContent(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCacheContent:"), value)
}
func (p PLStorageCache) CountSafetyDrop() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("countSafetyDrop"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetCountSafetyDrop(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCountSafetyDrop:"), value)
}
func (p PLStorageCache) CountWarnings() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("countWarnings"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetCountWarnings(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCountWarnings:"), value)
}
func (p PLStorageCache) LastCacheFlushDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastCacheFlushDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLStorageCache) SetLastCacheFlushDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastCacheFlushDate:"), value)
}
func (p PLStorageCache) LastEntryCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastEntryCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetLastEntryCache(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastEntryCache:"), value)
}
func (p PLStorageCache) LastEntryCacheSize() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("lastEntryCacheSize"))
	return rv
}
func (p PLStorageCache) SetLastEntryCacheSize(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastEntryCacheSize:"), value)
}
func (p PLStorageCache) StagingAggregateEntryCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingAggregateEntryCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetStagingAggregateEntryCache(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStagingAggregateEntryCache:"), value)
}
func (p PLStorageCache) StagingEntryCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stagingEntryCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStorageCache) SetStagingEntryCache(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStagingEntryCache:"), value)
}
func (p PLStorageCache) StagingEntryCacheSize() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("stagingEntryCacheSize"))
	return rv
}
func (p PLStorageCache) SetStagingEntryCacheSize(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStagingEntryCacheSize:"), value)
}

// EnumerateEntryCacheWithBlockSync is a synchronous wrapper around [PLStorageCache.EnumerateEntryCacheWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLStorageCache) EnumerateEntryCacheWithBlockSync(ctx context.Context, cache objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.EnumerateEntryCacheWithBlock(cache, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateStagingEntryCacheForEntryKeyWithBlockSync is a synchronous wrapper around [PLStorageCache.EnumerateStagingEntryCacheForEntryKeyWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLStorageCache) EnumerateStagingEntryCacheForEntryKeyWithBlockSync(ctx context.Context, key objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.EnumerateStagingEntryCacheForEntryKeyWithBlock(key, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateStagingEntryCacheWithBlockSync is a synchronous wrapper around [PLStorageCache.EnumerateStagingEntryCacheWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLStorageCache) EnumerateStagingEntryCacheWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	p.EnumerateStagingEntryCacheWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// UpdateStagingEntryCacheWithEntryWithBlockSync is a synchronous wrapper around [PLStorageCache.UpdateStagingEntryCacheWithEntryWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLStorageCache) UpdateStagingEntryCacheWithEntryWithBlockSync(ctx context.Context, entry objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.UpdateStagingEntryCacheWithEntryWithBlock(entry, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SyncAndDispatchForEntryCacheForEntryKeyWithBlockSync is a synchronous wrapper around [PLStorageCache.SyncAndDispatchForEntryCacheForEntryKeyWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (pc PLStorageCacheClass) SyncAndDispatchForEntryCacheForEntryKeyWithBlockSync(ctx context.Context, cache objectivec.IObject, key objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	pc.SyncAndDispatchForEntryCacheForEntryKeyWithBlock(cache, key, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
