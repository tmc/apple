// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSQLiteConnection] class.
var (
	_PLSQLiteConnectionClass     PLSQLiteConnectionClass
	_PLSQLiteConnectionClassOnce sync.Once
)

func getPLSQLiteConnectionClass() PLSQLiteConnectionClass {
	_PLSQLiteConnectionClassOnce.Do(func() {
		_PLSQLiteConnectionClass = PLSQLiteConnectionClass{class: objc.GetClass("PLSQLiteConnection")}
	})
	return _PLSQLiteConnectionClass
}

// GetPLSQLiteConnectionClass returns the class object for PLSQLiteConnection.
func GetPLSQLiteConnectionClass() PLSQLiteConnectionClass {
	return getPLSQLiteConnectionClass()
}

type PLSQLiteConnectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSQLiteConnectionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSQLiteConnectionClass) Alloc() PLSQLiteConnection {
	rv := objc.SendIfResponds[PLSQLiteConnection](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSQLiteConnection.AttachDBWithName]
//   - [PLSQLiteConnection.BeginTransaction]
//   - [PLSQLiteConnection.BindEntryToPreparedStatementAtBindPosition]
//   - [PLSQLiteConnection.BuildColumnInsertAndValueInsertForEntry]
//   - [PLSQLiteConnection.CacheSize]
//   - [PLSQLiteConnection.SetCacheSize]
//   - [PLSQLiteConnection.CachedClassName]
//   - [PLSQLiteConnection.SetCachedClassName]
//   - [PLSQLiteConnection.CachedStatementForMetadataInsert]
//   - [PLSQLiteConnection.CheckEmptyMasterTable]
//   - [PLSQLiteConnection.ClearTableColumnPresenceCache]
//   - [PLSQLiteConnection.ClearTableHasTimestampColumnCache]
//   - [PLSQLiteConnection.CloseConnection]
//   - [PLSQLiteConnection.CommonInitProcessWithFilePathWithCacheSize]
//   - [PLSQLiteConnection.CopyDatabase]
//   - [PLSQLiteConnection.CopyDatabaseToPath]
//   - [PLSQLiteConnection.CopyDatabaseToPathFromDateToDate]
//   - [PLSQLiteConnection.CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDB]
//   - [PLSQLiteConnection.CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDBWithCacheSize]
//   - [PLSQLiteConnection.CopyTableFromConnectionWithDBNameWithPropertiesAndAttach]
//   - [PLSQLiteConnection.CopyTableFromDBNameWithProperties]
//   - [PLSQLiteConnection.CreateCompositeIndexOnTableForColumns]
//   - [PLSQLiteConnection.CreateIndexOnTableForColumn]
//   - [PLSQLiteConnection.CreateTableNameWithColumns]
//   - [PLSQLiteConnection.DbConnection]
//   - [PLSQLiteConnection.SetDbConnection]
//   - [PLSQLiteConnection.DbSem]
//   - [PLSQLiteConnection.SetDbSem]
//   - [PLSQLiteConnection.DeleteAllEntriesForKeyWithFilters]
//   - [PLSQLiteConnection.DeleteArrayEntriesForKeyWithRowID]
//   - [PLSQLiteConnection.DeleteDynamicEntriesForKeyWithRowID]
//   - [PLSQLiteConnection.DeleteEntryForKeyWithRowID]
//   - [PLSQLiteConnection.DetachDB]
//   - [PLSQLiteConnection.DisplaySchema]
//   - [PLSQLiteConnection.DropTable]
//   - [PLSQLiteConnection.DropTables]
//   - [PLSQLiteConnection.EndTransaction]
//   - [PLSQLiteConnection.EntriesForKeyWithProperties]
//   - [PLSQLiteConnection.EntriesForKeyWithQuery]
//   - [PLSQLiteConnection.EntryCacheStorageSize]
//   - [PLSQLiteConnection.SetEntryCacheStorageSize]
//   - [PLSQLiteConnection.EnumerateAllTablesWithBlock]
//   - [PLSQLiteConnection.EnumerateTablesWithBlock]
//   - [PLSQLiteConnection.FilePath]
//   - [PLSQLiteConnection.SetFilePath]
//   - [PLSQLiteConnection.FreeMetadataState]
//   - [PLSQLiteConnection.FullVacuum]
//   - [PLSQLiteConnection.GetCacheSpillValue]
//   - [PLSQLiteConnection.GetIntegrityCheckCriteria]
//   - [PLSQLiteConnection.HashEntryKeyKeys]
//   - [PLSQLiteConnection.IsIncrementalVacuumEnabled]
//   - [PLSQLiteConnection.IsTransactionInProgress]
//   - [PLSQLiteConnection.LoadArrayValuesIntoEntry]
//   - [PLSQLiteConnection.LoadDynamicValuesIntoEntry]
//   - [PLSQLiteConnection.MergeDataFromOtherDBFile]
//   - [PLSQLiteConnection.MetadataStmt]
//   - [PLSQLiteConnection.SetMetadataStmt]
//   - [PLSQLiteConnection.MetadataStmtCreated]
//   - [PLSQLiteConnection.SetMetadataStmtCreated]
//   - [PLSQLiteConnection.MoveDatabaseToPath]
//   - [PLSQLiteConnection.OpenCurrentFile]
//   - [PLSQLiteConnection.OpenCurrentFileWithCacheSize]
//   - [PLSQLiteConnection.OpenCurrentFileWithCacheSizeWithFlags]
//   - [PLSQLiteConnection.PassesIntegrityCheck]
//   - [PLSQLiteConnection.PerformQuery]
//   - [PLSQLiteConnection.PerformQueryReturnValueReturnResult]
//   - [PLSQLiteConnection.PerformStatement]
//   - [PLSQLiteConnection.PreparedDynamicStatements]
//   - [PLSQLiteConnection.SetPreparedDynamicStatements]
//   - [PLSQLiteConnection.PreparedStatements]
//   - [PLSQLiteConnection.SetPreparedStatements]
//   - [PLSQLiteConnection.PreparedUpdateStatements]
//   - [PLSQLiteConnection.SetPreparedUpdateStatements]
//   - [PLSQLiteConnection.PrintDBStatusString]
//   - [PLSQLiteConnection.RemoveEmptyOldTables]
//   - [PLSQLiteConnection.RemoveIDIndexes]
//   - [PLSQLiteConnection.RemoveTableNameFromMergeDB]
//   - [PLSQLiteConnection.RowCountForTable]
//   - [PLSQLiteConnection.RowCountForTableName]
//   - [PLSQLiteConnection.RunTrimQuery]
//   - [PLSQLiteConnection.ScheduleIntegrityCheck]
//   - [PLSQLiteConnection.SchemaVersionForTable]
//   - [PLSQLiteConnection.SetAllNullValuesForEntryKeyForKeyToValueWithFilters]
//   - [PLSQLiteConnection.SetJournalMode]
//   - [PLSQLiteConnection.SetSchemaVersionForTableName]
//   - [PLSQLiteConnection.SetVersionHashForTableName]
//   - [PLSQLiteConnection.SortedSqlFormatedColumnNamesForTableInsert]
//   - [PLSQLiteConnection.SqlFormatedColumnNamesForTableInsert]
//   - [PLSQLiteConnection.SqlFormatedColumnNamesForTableSelectWithSystemOffset]
//   - [PLSQLiteConnection.SqlPropertiesAsString]
//   - [PLSQLiteConnection.TableExistsForTableName]
//   - [PLSQLiteConnection.TableHasColumnInTable]
//   - [PLSQLiteConnection.TableHasTimestampColumnWithColumn]
//   - [PLSQLiteConnection.TableInfo]
//   - [PLSQLiteConnection.TransactionInProgress]
//   - [PLSQLiteConnection.SetTransactionInProgress]
//   - [PLSQLiteConnection.TransactionLock]
//   - [PLSQLiteConnection.SetTransactionLock]
//   - [PLSQLiteConnection.TrimAllTablesFromDateToDate]
//   - [PLSQLiteConnection.TrimAllTablesFromDateToDateWithTableFilters]
//   - [PLSQLiteConnection.TrimTableFromDateWithFilterWithTrimLimit]
//   - [PLSQLiteConnection.TruncateDB]
//   - [PLSQLiteConnection.UpdateEntry]
//   - [PLSQLiteConnection.Vacuum]
//   - [PLSQLiteConnection.VersionHashForTable]
//   - [PLSQLiteConnection.WorkQueue]
//   - [PLSQLiteConnection.WriteArrayEntries]
//   - [PLSQLiteConnection.WriteDynamicEntries]
//   - [PLSQLiteConnection.WriteDynamicEntriesToPPS]
//   - [PLSQLiteConnection.WriteEntry]
//   - [PLSQLiteConnection.WriteMetadataForFKIDBuildNameVersion]
//   - [PLSQLiteConnection.InitWithFilePath]
//   - [PLSQLiteConnection.InitWithFilePathWithCacheSize]
//   - [PLSQLiteConnection.InitWithFilePathWithCacheSizeWithFlags]
//   - [PLSQLiteConnection.InitWithFilePathWithFlags]
type PLSQLiteConnection struct {
	objectivec.Object
}

// PLSQLiteConnectionFromID constructs a [PLSQLiteConnection] from an objc.ID.
func PLSQLiteConnectionFromID(id objc.ID) PLSQLiteConnection {
	return PLSQLiteConnection{objectivec.Object{ID: id}}
}

// Ensure PLSQLiteConnection implements IPLSQLiteConnection.
var _ IPLSQLiteConnection = PLSQLiteConnection{}

// An interface definition for the [PLSQLiteConnection] class.
//
// # Methods
//
//   - [IPLSQLiteConnection.AttachDBWithName]
//   - [IPLSQLiteConnection.BeginTransaction]
//   - [IPLSQLiteConnection.BindEntryToPreparedStatementAtBindPosition]
//   - [IPLSQLiteConnection.BuildColumnInsertAndValueInsertForEntry]
//   - [IPLSQLiteConnection.CacheSize]
//   - [IPLSQLiteConnection.SetCacheSize]
//   - [IPLSQLiteConnection.CachedClassName]
//   - [IPLSQLiteConnection.SetCachedClassName]
//   - [IPLSQLiteConnection.CachedStatementForMetadataInsert]
//   - [IPLSQLiteConnection.CheckEmptyMasterTable]
//   - [IPLSQLiteConnection.ClearTableColumnPresenceCache]
//   - [IPLSQLiteConnection.ClearTableHasTimestampColumnCache]
//   - [IPLSQLiteConnection.CloseConnection]
//   - [IPLSQLiteConnection.CommonInitProcessWithFilePathWithCacheSize]
//   - [IPLSQLiteConnection.CopyDatabase]
//   - [IPLSQLiteConnection.CopyDatabaseToPath]
//   - [IPLSQLiteConnection.CopyDatabaseToPathFromDateToDate]
//   - [IPLSQLiteConnection.CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDB]
//   - [IPLSQLiteConnection.CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDBWithCacheSize]
//   - [IPLSQLiteConnection.CopyTableFromConnectionWithDBNameWithPropertiesAndAttach]
//   - [IPLSQLiteConnection.CopyTableFromDBNameWithProperties]
//   - [IPLSQLiteConnection.CreateCompositeIndexOnTableForColumns]
//   - [IPLSQLiteConnection.CreateIndexOnTableForColumn]
//   - [IPLSQLiteConnection.CreateTableNameWithColumns]
//   - [IPLSQLiteConnection.DbConnection]
//   - [IPLSQLiteConnection.SetDbConnection]
//   - [IPLSQLiteConnection.DbSem]
//   - [IPLSQLiteConnection.SetDbSem]
//   - [IPLSQLiteConnection.DeleteAllEntriesForKeyWithFilters]
//   - [IPLSQLiteConnection.DeleteArrayEntriesForKeyWithRowID]
//   - [IPLSQLiteConnection.DeleteDynamicEntriesForKeyWithRowID]
//   - [IPLSQLiteConnection.DeleteEntryForKeyWithRowID]
//   - [IPLSQLiteConnection.DetachDB]
//   - [IPLSQLiteConnection.DisplaySchema]
//   - [IPLSQLiteConnection.DropTable]
//   - [IPLSQLiteConnection.DropTables]
//   - [IPLSQLiteConnection.EndTransaction]
//   - [IPLSQLiteConnection.EntriesForKeyWithProperties]
//   - [IPLSQLiteConnection.EntriesForKeyWithQuery]
//   - [IPLSQLiteConnection.EntryCacheStorageSize]
//   - [IPLSQLiteConnection.SetEntryCacheStorageSize]
//   - [IPLSQLiteConnection.EnumerateAllTablesWithBlock]
//   - [IPLSQLiteConnection.EnumerateTablesWithBlock]
//   - [IPLSQLiteConnection.FilePath]
//   - [IPLSQLiteConnection.SetFilePath]
//   - [IPLSQLiteConnection.FreeMetadataState]
//   - [IPLSQLiteConnection.FullVacuum]
//   - [IPLSQLiteConnection.GetCacheSpillValue]
//   - [IPLSQLiteConnection.GetIntegrityCheckCriteria]
//   - [IPLSQLiteConnection.HashEntryKeyKeys]
//   - [IPLSQLiteConnection.IsIncrementalVacuumEnabled]
//   - [IPLSQLiteConnection.IsTransactionInProgress]
//   - [IPLSQLiteConnection.LoadArrayValuesIntoEntry]
//   - [IPLSQLiteConnection.LoadDynamicValuesIntoEntry]
//   - [IPLSQLiteConnection.MergeDataFromOtherDBFile]
//   - [IPLSQLiteConnection.MetadataStmt]
//   - [IPLSQLiteConnection.SetMetadataStmt]
//   - [IPLSQLiteConnection.MetadataStmtCreated]
//   - [IPLSQLiteConnection.SetMetadataStmtCreated]
//   - [IPLSQLiteConnection.MoveDatabaseToPath]
//   - [IPLSQLiteConnection.OpenCurrentFile]
//   - [IPLSQLiteConnection.OpenCurrentFileWithCacheSize]
//   - [IPLSQLiteConnection.OpenCurrentFileWithCacheSizeWithFlags]
//   - [IPLSQLiteConnection.PassesIntegrityCheck]
//   - [IPLSQLiteConnection.PerformQuery]
//   - [IPLSQLiteConnection.PerformQueryReturnValueReturnResult]
//   - [IPLSQLiteConnection.PerformStatement]
//   - [IPLSQLiteConnection.PreparedDynamicStatements]
//   - [IPLSQLiteConnection.SetPreparedDynamicStatements]
//   - [IPLSQLiteConnection.PreparedStatements]
//   - [IPLSQLiteConnection.SetPreparedStatements]
//   - [IPLSQLiteConnection.PreparedUpdateStatements]
//   - [IPLSQLiteConnection.SetPreparedUpdateStatements]
//   - [IPLSQLiteConnection.PrintDBStatusString]
//   - [IPLSQLiteConnection.RemoveEmptyOldTables]
//   - [IPLSQLiteConnection.RemoveIDIndexes]
//   - [IPLSQLiteConnection.RemoveTableNameFromMergeDB]
//   - [IPLSQLiteConnection.RowCountForTable]
//   - [IPLSQLiteConnection.RowCountForTableName]
//   - [IPLSQLiteConnection.RunTrimQuery]
//   - [IPLSQLiteConnection.ScheduleIntegrityCheck]
//   - [IPLSQLiteConnection.SchemaVersionForTable]
//   - [IPLSQLiteConnection.SetAllNullValuesForEntryKeyForKeyToValueWithFilters]
//   - [IPLSQLiteConnection.SetJournalMode]
//   - [IPLSQLiteConnection.SetSchemaVersionForTableName]
//   - [IPLSQLiteConnection.SetVersionHashForTableName]
//   - [IPLSQLiteConnection.SortedSqlFormatedColumnNamesForTableInsert]
//   - [IPLSQLiteConnection.SqlFormatedColumnNamesForTableInsert]
//   - [IPLSQLiteConnection.SqlFormatedColumnNamesForTableSelectWithSystemOffset]
//   - [IPLSQLiteConnection.SqlPropertiesAsString]
//   - [IPLSQLiteConnection.TableExistsForTableName]
//   - [IPLSQLiteConnection.TableHasColumnInTable]
//   - [IPLSQLiteConnection.TableHasTimestampColumnWithColumn]
//   - [IPLSQLiteConnection.TableInfo]
//   - [IPLSQLiteConnection.TransactionInProgress]
//   - [IPLSQLiteConnection.SetTransactionInProgress]
//   - [IPLSQLiteConnection.TransactionLock]
//   - [IPLSQLiteConnection.SetTransactionLock]
//   - [IPLSQLiteConnection.TrimAllTablesFromDateToDate]
//   - [IPLSQLiteConnection.TrimAllTablesFromDateToDateWithTableFilters]
//   - [IPLSQLiteConnection.TrimTableFromDateWithFilterWithTrimLimit]
//   - [IPLSQLiteConnection.TruncateDB]
//   - [IPLSQLiteConnection.UpdateEntry]
//   - [IPLSQLiteConnection.Vacuum]
//   - [IPLSQLiteConnection.VersionHashForTable]
//   - [IPLSQLiteConnection.WorkQueue]
//   - [IPLSQLiteConnection.WriteArrayEntries]
//   - [IPLSQLiteConnection.WriteDynamicEntries]
//   - [IPLSQLiteConnection.WriteDynamicEntriesToPPS]
//   - [IPLSQLiteConnection.WriteEntry]
//   - [IPLSQLiteConnection.WriteMetadataForFKIDBuildNameVersion]
//   - [IPLSQLiteConnection.InitWithFilePath]
//   - [IPLSQLiteConnection.InitWithFilePathWithCacheSize]
//   - [IPLSQLiteConnection.InitWithFilePathWithCacheSizeWithFlags]
//   - [IPLSQLiteConnection.InitWithFilePathWithFlags]
type IPLSQLiteConnection interface {
	objectivec.IObject

	// Topic: Methods

	AttachDBWithName(db objectivec.IObject, name objectivec.IObject) bool
	BeginTransaction()
	BindEntryToPreparedStatementAtBindPosition(entry objectivec.IObject, statement objectivec.IObject, position int32) int32
	BuildColumnInsertAndValueInsertForEntry(insert *objc.ID, insert2 *objc.ID, entry objectivec.IObject)
	CacheSize() int64
	SetCacheSize(value int64)
	CachedClassName() string
	SetCachedClassName(value string)
	CachedStatementForMetadataInsert() objectivec.IObject
	CheckEmptyMasterTable(table objectivec.IObject) bool
	ClearTableColumnPresenceCache()
	ClearTableHasTimestampColumnCache()
	CloseConnection()
	CommonInitProcessWithFilePathWithCacheSize(path objectivec.IObject, size int64) bool
	CopyDatabase(database objectivec.IObject) bool
	CopyDatabaseToPath(path objectivec.IObject) bool
	CopyDatabaseToPathFromDateToDate(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject) bool
	CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDB(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, filters objectivec.IObject, db bool) bool
	CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDBWithCacheSize(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, filters objectivec.IObject, db bool, size int64) bool
	CopyTableFromConnectionWithDBNameWithPropertiesAndAttach(table objectivec.IObject, connection objectivec.IObject, dBName objectivec.IObject, properties objectivec.IObject, attach bool) bool
	CopyTableFromDBNameWithProperties(table objectivec.IObject, dBName objectivec.IObject, properties objectivec.IObject) bool
	CreateCompositeIndexOnTableForColumns(table objectivec.IObject, columns objectivec.IObject)
	CreateIndexOnTableForColumn(table objectivec.IObject, column objectivec.IObject)
	CreateTableNameWithColumns(name objectivec.IObject, columns objectivec.IObject)
	DbConnection() Sqlite3Ref
	SetDbConnection(value Sqlite3Ref)
	DbSem() objectivec.Object
	SetDbSem(value objectivec.Object)
	DeleteAllEntriesForKeyWithFilters(key objectivec.IObject, filters objectivec.IObject)
	DeleteArrayEntriesForKeyWithRowID(key objectivec.IObject, id int64)
	DeleteDynamicEntriesForKeyWithRowID(key objectivec.IObject, id int64)
	DeleteEntryForKeyWithRowID(key objectivec.IObject, id int64)
	DetachDB(db objectivec.IObject) bool
	DisplaySchema(schema objectivec.IObject)
	DropTable(table objectivec.IObject)
	DropTables(tables objectivec.IObject)
	EndTransaction()
	EntriesForKeyWithProperties(key objectivec.IObject, properties objectivec.IObject) objectivec.IObject
	EntriesForKeyWithQuery(key objectivec.IObject, query objectivec.IObject) objectivec.IObject
	EntryCacheStorageSize() int32
	SetEntryCacheStorageSize(value int32)
	EnumerateAllTablesWithBlock(block VoidHandler)
	EnumerateTablesWithBlock(block VoidHandler)
	FilePath() string
	SetFilePath(value string)
	FreeMetadataState()
	FullVacuum()
	GetCacheSpillValue() int32
	GetIntegrityCheckCriteria() objectivec.IObject
	HashEntryKeyKeys(keys objectivec.IObject)
	IsIncrementalVacuumEnabled() bool
	IsTransactionInProgress() bool
	LoadArrayValuesIntoEntry(entry objectivec.IObject)
	LoadDynamicValuesIntoEntry(entry objectivec.IObject)
	MergeDataFromOtherDBFile(dBFile objectivec.IObject) bool
	MetadataStmt() IPLSQLStatement
	SetMetadataStmt(value IPLSQLStatement)
	MetadataStmtCreated() bool
	SetMetadataStmtCreated(value bool)
	MoveDatabaseToPath(path objectivec.IObject)
	OpenCurrentFile() bool
	OpenCurrentFileWithCacheSize(size int64) bool
	OpenCurrentFileWithCacheSizeWithFlags(size int64, flags objectivec.IObject) bool
	PassesIntegrityCheck() bool
	PerformQuery(query objectivec.IObject) objectivec.IObject
	PerformQueryReturnValueReturnResult(query objectivec.IObject, value *int32, result bool) objectivec.IObject
	PerformStatement(statement objectivec.IObject) objectivec.IObject
	PreparedDynamicStatements() foundation.INSDictionary
	SetPreparedDynamicStatements(value foundation.INSDictionary)
	PreparedStatements() foundation.INSDictionary
	SetPreparedStatements(value foundation.INSDictionary)
	PreparedUpdateStatements() foundation.INSDictionary
	SetPreparedUpdateStatements(value foundation.INSDictionary)
	PrintDBStatusString()
	RemoveEmptyOldTables()
	RemoveIDIndexes()
	RemoveTableNameFromMergeDB(db objectivec.IObject)
	RowCountForTable(table objectivec.IObject) int32
	RowCountForTableName(name objectivec.IObject) int32
	RunTrimQuery(query objectivec.IObject)
	ScheduleIntegrityCheck()
	SchemaVersionForTable(table objectivec.IObject) float64
	SetAllNullValuesForEntryKeyForKeyToValueWithFilters(key objectivec.IObject, key2 objectivec.IObject, value objectivec.IObject, filters objectivec.IObject)
	SetJournalMode(mode int16)
	SetSchemaVersionForTableName(version float64, name objectivec.IObject)
	SetVersionHashForTableName(hash objectivec.IObject, name objectivec.IObject)
	SortedSqlFormatedColumnNamesForTableInsert(insert objectivec.IObject) objectivec.IObject
	SqlFormatedColumnNamesForTableInsert(insert objectivec.IObject) objectivec.IObject
	SqlFormatedColumnNamesForTableSelectWithSystemOffset(select_ objectivec.IObject, offset float64) objectivec.IObject
	SqlPropertiesAsString(string_ objectivec.IObject) objectivec.IObject
	TableExistsForTableName(name objectivec.IObject) bool
	TableHasColumnInTable(column objectivec.IObject, table objectivec.IObject) bool
	TableHasTimestampColumnWithColumn(column objectivec.IObject) bool
	TableInfo(info objectivec.IObject) objectivec.IObject
	TransactionInProgress() int32
	SetTransactionInProgress(value int32)
	TransactionLock() string
	SetTransactionLock(value string)
	TrimAllTablesFromDateToDate(date objectivec.IObject, date2 objectivec.IObject)
	TrimAllTablesFromDateToDateWithTableFilters(date objectivec.IObject, date2 objectivec.IObject, filters objectivec.IObject)
	TrimTableFromDateWithFilterWithTrimLimit(table objectivec.IObject, date objectivec.IObject, filter objectivec.IObject, limit int64)
	TruncateDB() bool
	UpdateEntry(entry objectivec.IObject)
	Vacuum()
	VersionHashForTable(table objectivec.IObject) objectivec.IObject
	WorkQueue() objectivec.Object
	WriteArrayEntries(entries objectivec.IObject)
	WriteDynamicEntries(entries objectivec.IObject)
	WriteDynamicEntriesToPPS(pps objectivec.IObject)
	WriteEntry(entry objectivec.IObject) int64
	WriteMetadataForFKIDBuildNameVersion(metadata objectivec.IObject, fkid objectivec.IObject, build objectivec.IObject, name objectivec.IObject, version float64)
	InitWithFilePath(path objectivec.IObject) PLSQLiteConnection
	InitWithFilePathWithCacheSize(path objectivec.IObject, size int64) PLSQLiteConnection
	InitWithFilePathWithCacheSizeWithFlags(path objectivec.IObject, size int64, flags objectivec.IObject) PLSQLiteConnection
	InitWithFilePathWithFlags(path objectivec.IObject, flags objectivec.IObject) PLSQLiteConnection
}

// Init initializes the instance.
func (p PLSQLiteConnection) Init() PLSQLiteConnection {
	rv := objc.SendIfResponds[PLSQLiteConnection](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSQLiteConnection) Autorelease() PLSQLiteConnection {
	rv := objc.SendIfResponds[PLSQLiteConnection](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSQLiteConnection creates a new PLSQLiteConnection instance.
func NewPLSQLiteConnection() PLSQLiteConnection {
	class := getPLSQLiteConnectionClass()
	rv := objc.SendIfResponds[PLSQLiteConnection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSQLiteConnectionWithFilePath(path objectivec.IObject) PLSQLiteConnection {
	instance := getPLSQLiteConnectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFilePath:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSQLiteConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilePath:"), path)
	return PLSQLiteConnectionFromID(rv)
}

func NewPLSQLiteConnectionWithFilePathWithCacheSize(path objectivec.IObject, size int64) PLSQLiteConnection {
	instance := getPLSQLiteConnectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFilePath:withCacheSize:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSQLiteConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilePath:withCacheSize:"), path, size)
	return PLSQLiteConnectionFromID(rv)
}

func NewPLSQLiteConnectionWithFilePathWithCacheSizeWithFlags(path objectivec.IObject, size int64, flags objectivec.IObject) PLSQLiteConnection {
	instance := getPLSQLiteConnectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFilePath:withCacheSize:withFlags:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSQLiteConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilePath:withCacheSize:withFlags:"), path, size, flags)
	return PLSQLiteConnectionFromID(rv)
}

func NewPLSQLiteConnectionWithFilePathWithFlags(path objectivec.IObject, flags objectivec.IObject) PLSQLiteConnection {
	instance := getPLSQLiteConnectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFilePath:withFlags:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSQLiteConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilePath:withFlags:"), path, flags)
	return PLSQLiteConnectionFromID(rv)
}

func (p PLSQLiteConnection) AttachDBWithName(db objectivec.IObject, name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("attachDB:withName:"), db, name)
	return rv
}
func (p PLSQLiteConnection) BeginTransaction() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("beginTransaction"))
}
func (p PLSQLiteConnection) BindEntryToPreparedStatementAtBindPosition(entry objectivec.IObject, statement objectivec.IObject, position int32) int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("bindEntry:toPreparedStatement:atBindPosition:"), entry, statement, position)
	return rv
}
func (p PLSQLiteConnection) BuildColumnInsertAndValueInsertForEntry(insert *objc.ID, insert2 *objc.ID, entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("buildColumnInsert:andValueInsert:forEntry:"), unsafe.Pointer(insert), unsafe.Pointer(insert2), entry)
}
func (p PLSQLiteConnection) CachedStatementForMetadataInsert() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cachedStatementForMetadataInsert"))
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) CheckEmptyMasterTable(table objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("checkEmptyMasterTable:"), table)
	return rv
}
func (p PLSQLiteConnection) ClearTableColumnPresenceCache() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("clearTableColumnPresenceCache"))
}
func (p PLSQLiteConnection) ClearTableHasTimestampColumnCache() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("clearTableHasTimestampColumnCache"))
}
func (p PLSQLiteConnection) CloseConnection() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("closeConnection"))
}
func (p PLSQLiteConnection) CommonInitProcessWithFilePathWithCacheSize(path objectivec.IObject, size int64) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("commonInitProcessWithFilePath:withCacheSize:"), path, size)
	return rv
}
func (p PLSQLiteConnection) CopyDatabase(database objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyDatabase:"), database)
	return rv
}
func (p PLSQLiteConnection) CopyDatabaseToPath(path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyDatabaseToPath:"), path)
	return rv
}
func (p PLSQLiteConnection) CopyDatabaseToPathFromDateToDate(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyDatabaseToPath:fromDate:toDate:"), path, date, date2)
	return rv
}
func (p PLSQLiteConnection) CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDB(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, filters objectivec.IObject, db bool) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyDatabaseToPath:fromDate:toDate:withTableFilters:vacuumDB:"), path, date, date2, filters, db)
	return rv
}
func (p PLSQLiteConnection) CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDBWithCacheSize(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, filters objectivec.IObject, db bool, size int64) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyDatabaseToPath:fromDate:toDate:withTableFilters:vacuumDB:withCacheSize:"), path, date, date2, filters, db, size)
	return rv
}
func (p PLSQLiteConnection) CopyTableFromConnectionWithDBNameWithPropertiesAndAttach(table objectivec.IObject, connection objectivec.IObject, dBName objectivec.IObject, properties objectivec.IObject, attach bool) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyTable:fromConnection:withDBName:withProperties:andAttach:"), table, connection, dBName, properties, attach)
	return rv
}
func (p PLSQLiteConnection) CopyTableFromDBNameWithProperties(table objectivec.IObject, dBName objectivec.IObject, properties objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyTable:fromDBName:withProperties:"), table, dBName, properties)
	return rv
}
func (p PLSQLiteConnection) CreateCompositeIndexOnTableForColumns(table objectivec.IObject, columns objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("createCompositeIndexOnTable:forColumns:"), table, columns)
}
func (p PLSQLiteConnection) CreateIndexOnTableForColumn(table objectivec.IObject, column objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("createIndexOnTable:forColumn:"), table, column)
}
func (p PLSQLiteConnection) CreateTableNameWithColumns(name objectivec.IObject, columns objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("createTableName:withColumns:"), name, columns)
}
func (p PLSQLiteConnection) DeleteAllEntriesForKeyWithFilters(key objectivec.IObject, filters objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deleteAllEntriesForKey:withFilters:"), key, filters)
}
func (p PLSQLiteConnection) DeleteArrayEntriesForKeyWithRowID(key objectivec.IObject, id int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deleteArrayEntriesForKey:withRowID:"), key, id)
}
func (p PLSQLiteConnection) DeleteDynamicEntriesForKeyWithRowID(key objectivec.IObject, id int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deleteDynamicEntriesForKey:withRowID:"), key, id)
}
func (p PLSQLiteConnection) DeleteEntryForKeyWithRowID(key objectivec.IObject, id int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deleteEntryForKey:withRowID:"), key, id)
}
func (p PLSQLiteConnection) DetachDB(db objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("detachDB:"), db)
	return rv
}
func (p PLSQLiteConnection) DisplaySchema(schema objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("displaySchema:"), schema)
}
func (p PLSQLiteConnection) DropTable(table objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("dropTable:"), table)
}
func (p PLSQLiteConnection) DropTables(tables objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("dropTables:"), tables)
}
func (p PLSQLiteConnection) EndTransaction() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("endTransaction"))
}
func (p PLSQLiteConnection) EntriesForKeyWithProperties(key objectivec.IObject, properties objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:withProperties:"), key, properties)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) EntriesForKeyWithQuery(key objectivec.IObject, query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:withQuery:"), key, query)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) EnumerateAllTablesWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("enumerateAllTablesWithBlock:"), _block0)
}
func (p PLSQLiteConnection) EnumerateTablesWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("enumerateTablesWithBlock:"), _block0)
}
func (p PLSQLiteConnection) FreeMetadataState() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("freeMetadataState"))
}
func (p PLSQLiteConnection) FullVacuum() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("fullVacuum"))
}
func (p PLSQLiteConnection) GetCacheSpillValue() int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("getCacheSpillValue"))
	return rv
}
func (p PLSQLiteConnection) GetIntegrityCheckCriteria() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getIntegrityCheckCriteria"))
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) HashEntryKeyKeys(keys objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("hashEntryKeyKeys:"), keys)
}
func (p PLSQLiteConnection) IsIncrementalVacuumEnabled() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isIncrementalVacuumEnabled"))
	return rv
}
func (p PLSQLiteConnection) IsTransactionInProgress() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isTransactionInProgress"))
	return rv
}
func (p PLSQLiteConnection) LoadArrayValuesIntoEntry(entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("loadArrayValuesIntoEntry:"), entry)
}
func (p PLSQLiteConnection) LoadDynamicValuesIntoEntry(entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("loadDynamicValuesIntoEntry:"), entry)
}
func (p PLSQLiteConnection) MergeDataFromOtherDBFile(dBFile objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("mergeDataFromOtherDBFile:"), dBFile)
	return rv
}
func (p PLSQLiteConnection) MoveDatabaseToPath(path objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("moveDatabaseToPath:"), path)
}
func (p PLSQLiteConnection) OpenCurrentFile() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("openCurrentFile"))
	return rv
}
func (p PLSQLiteConnection) OpenCurrentFileWithCacheSize(size int64) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("openCurrentFileWithCacheSize:"), size)
	return rv
}
func (p PLSQLiteConnection) OpenCurrentFileWithCacheSizeWithFlags(size int64, flags objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("openCurrentFileWithCacheSize:withFlags:"), size, flags)
	return rv
}
func (p PLSQLiteConnection) PassesIntegrityCheck() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("passesIntegrityCheck"))
	return rv
}
func (p PLSQLiteConnection) PerformQuery(query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("performQuery:"), query)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) PerformQueryReturnValueReturnResult(query objectivec.IObject, value *int32, result bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("performQuery:returnValue:returnResult:"), query, value, result)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) PerformStatement(statement objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("performStatement:"), statement)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) PrintDBStatusString() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("printDBStatusString"))
}
func (p PLSQLiteConnection) RemoveEmptyOldTables() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("removeEmptyOldTables"))
}
func (p PLSQLiteConnection) RemoveIDIndexes() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("removeIDIndexes"))
}
func (p PLSQLiteConnection) RemoveTableNameFromMergeDB(db objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("removeTableNameFromMergeDB:"), db)
}
func (p PLSQLiteConnection) RowCountForTable(table objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("rowCountForTable:"), table)
	return rv
}
func (p PLSQLiteConnection) RowCountForTableName(name objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("rowCountForTableName:"), name)
	return rv
}
func (p PLSQLiteConnection) RunTrimQuery(query objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("runTrimQuery:"), query)
}
func (p PLSQLiteConnection) ScheduleIntegrityCheck() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("scheduleIntegrityCheck"))
}
func (p PLSQLiteConnection) SchemaVersionForTable(table objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("schemaVersionForTable:"), table)
	return rv
}
func (p PLSQLiteConnection) SetAllNullValuesForEntryKeyForKeyToValueWithFilters(key objectivec.IObject, key2 objectivec.IObject, value objectivec.IObject, filters objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setAllNullValuesForEntryKey:forKey:toValue:withFilters:"), key, key2, value, filters)
}
func (p PLSQLiteConnection) SetJournalMode(mode int16) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setJournalMode:"), mode)
}
func (p PLSQLiteConnection) SetSchemaVersionForTableName(version float64, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSchemaVersion:forTableName:"), version, name)
}
func (p PLSQLiteConnection) SetVersionHashForTableName(hash objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setVersionHash:forTableName:"), hash, name)
}
func (p PLSQLiteConnection) SortedSqlFormatedColumnNamesForTableInsert(insert objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sortedSqlFormatedColumnNamesForTableInsert:"), insert)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) SqlFormatedColumnNamesForTableInsert(insert objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sqlFormatedColumnNamesForTableInsert:"), insert)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) SqlFormatedColumnNamesForTableSelectWithSystemOffset(select_ objectivec.IObject, offset float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sqlFormatedColumnNamesForTableSelect:withSystemOffset:"), select_, offset)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) SqlPropertiesAsString(string_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sqlPropertiesAsString:"), string_)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) TableExistsForTableName(name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("tableExistsForTableName:"), name)
	return rv
}
func (p PLSQLiteConnection) TableHasColumnInTable(column objectivec.IObject, table objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("tableHasColumn:inTable:"), column, table)
	return rv
}
func (p PLSQLiteConnection) TableHasTimestampColumnWithColumn(column objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("tableHasTimestampColumn:"), column)
	return rv
}
func (p PLSQLiteConnection) TableInfo(info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tableInfo:"), info)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) TrimAllTablesFromDateToDate(date objectivec.IObject, date2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("trimAllTablesFromDate:toDate:"), date, date2)
}
func (p PLSQLiteConnection) TrimAllTablesFromDateToDateWithTableFilters(date objectivec.IObject, date2 objectivec.IObject, filters objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("trimAllTablesFromDate:toDate:withTableFilters:"), date, date2, filters)
}
func (p PLSQLiteConnection) TrimTableFromDateWithFilterWithTrimLimit(table objectivec.IObject, date objectivec.IObject, filter objectivec.IObject, limit int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("trimTable:fromDate:withFilter:withTrimLimit:"), table, date, filter, limit)
}
func (p PLSQLiteConnection) TruncateDB() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("truncateDB"))
	return rv
}
func (p PLSQLiteConnection) UpdateEntry(entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("updateEntry:"), entry)
}
func (p PLSQLiteConnection) Vacuum() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("vacuum"))
}
func (p PLSQLiteConnection) VersionHashForTable(table objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("versionHashForTable:"), table)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) WriteArrayEntries(entries objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("writeArrayEntries:"), entries)
}
func (p PLSQLiteConnection) WriteDynamicEntries(entries objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("writeDynamicEntries:"), entries)
}
func (p PLSQLiteConnection) WriteDynamicEntriesToPPS(pps objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("writeDynamicEntriesToPPS:"), pps)
}
func (p PLSQLiteConnection) WriteEntry(entry objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("writeEntry:"), entry)
	return rv
}
func (p PLSQLiteConnection) WriteMetadataForFKIDBuildNameVersion(metadata objectivec.IObject, fkid objectivec.IObject, build objectivec.IObject, name objectivec.IObject, version float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("writeMetadata:forFKID:build:name:version:"), metadata, fkid, build, name, version)
}
func (p PLSQLiteConnection) InitWithFilePath(path objectivec.IObject) PLSQLiteConnection {
	rv := objc.SendIfResponds[PLSQLiteConnection](p.ID, objc.Sel("initWithFilePath:"), path)
	return rv
}
func (p PLSQLiteConnection) InitWithFilePathWithCacheSize(path objectivec.IObject, size int64) PLSQLiteConnection {
	rv := objc.SendIfResponds[PLSQLiteConnection](p.ID, objc.Sel("initWithFilePath:withCacheSize:"), path, size)
	return rv
}
func (p PLSQLiteConnection) InitWithFilePathWithCacheSizeWithFlags(path objectivec.IObject, size int64, flags objectivec.IObject) PLSQLiteConnection {
	rv := objc.SendIfResponds[PLSQLiteConnection](p.ID, objc.Sel("initWithFilePath:withCacheSize:withFlags:"), path, size, flags)
	return rv
}
func (p PLSQLiteConnection) InitWithFilePathWithFlags(path objectivec.IObject, flags objectivec.IObject) PLSQLiteConnection {
	rv := objc.SendIfResponds[PLSQLiteConnection](p.ID, objc.Sel("initWithFilePath:withFlags:"), path, flags)
	return rv
}

func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) MasterTableForTableAndType(table objectivec.IObject, type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("masterTableForTable:andType:"), table, type_)
	return objectivec.Object{ID: rv}
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) PeriodicIntegrityCheckInterval() float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("periodicIntegrityCheckInterval"))
	return rv
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) RemoveAdditionalFiles(files objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("removeAdditionalFiles:"), files)
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) RemoveDBAtFilePath(path objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("removeDBAtFilePath:"), path)
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) SharedSQLiteConnection() PLSQLiteConnection {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("sharedSQLiteConnection"))
	return PLSQLiteConnectionFromID(rv)
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) TableColumnPresenceCache() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("tableColumnPresenceCache"))
	return objectivec.Object{ID: rv}
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) TableColumnPresenceCacheSem() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("tableColumnPresenceCacheSem"))
	return objectivec.Object{ID: rv}
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) TableHasTimestampColumn() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("tableHasTimestampColumn"))
	return objectivec.Object{ID: rv}
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) TableHasTimestampColumnSem() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("tableHasTimestampColumnSem"))
	return objectivec.Object{ID: rv}
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) VersionForTable(table objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("versionForTable:"), table)
	return objectivec.Object{ID: rv}
}

func (p PLSQLiteConnection) CacheSize() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("cacheSize"))
	return rv
}
func (p PLSQLiteConnection) SetCacheSize(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCacheSize:"), value)
}
func (p PLSQLiteConnection) CachedClassName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cachedClassName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSQLiteConnection) SetCachedClassName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCachedClassName:"), objc.String(value))
}
func (p PLSQLiteConnection) DbConnection() Sqlite3Ref {
	rv := objc.SendIfResponds[Sqlite3Ref](p.ID, objc.Sel("dbConnection"))
	return Sqlite3Ref(rv)
}
func (p PLSQLiteConnection) SetDbConnection(value Sqlite3Ref) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDbConnection:"), value)
}
func (p PLSQLiteConnection) DbSem() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dbSem"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLSQLiteConnection) SetDbSem(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDbSem:"), value)
}
func (p PLSQLiteConnection) EntryCacheStorageSize() int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("entryCacheStorageSize"))
	return rv
}
func (p PLSQLiteConnection) SetEntryCacheStorageSize(value int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryCacheStorageSize:"), value)
}
func (p PLSQLiteConnection) FilePath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filePath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSQLiteConnection) SetFilePath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilePath:"), objc.String(value))
}
func (p PLSQLiteConnection) MetadataStmt() IPLSQLStatement {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("metadataStmt"))
	return PLSQLStatementFromID(objc.ID(rv))
}
func (p PLSQLiteConnection) SetMetadataStmt(value IPLSQLStatement) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMetadataStmt:"), value)
}
func (p PLSQLiteConnection) MetadataStmtCreated() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("metadataStmtCreated"))
	return rv
}
func (p PLSQLiteConnection) SetMetadataStmtCreated(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMetadataStmtCreated:"), value)
}
func (p PLSQLiteConnection) PreparedDynamicStatements() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("preparedDynamicStatements"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSQLiteConnection) SetPreparedDynamicStatements(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPreparedDynamicStatements:"), value)
}
func (p PLSQLiteConnection) PreparedStatements() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("preparedStatements"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSQLiteConnection) SetPreparedStatements(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPreparedStatements:"), value)
}
func (p PLSQLiteConnection) PreparedUpdateStatements() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("preparedUpdateStatements"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSQLiteConnection) SetPreparedUpdateStatements(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPreparedUpdateStatements:"), value)
}
func (p PLSQLiteConnection) TransactionInProgress() int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("transactionInProgress"))
	return rv
}
func (p PLSQLiteConnection) SetTransactionInProgress(value int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTransactionInProgress:"), value)
}
func (p PLSQLiteConnection) TransactionLock() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("transactionLock"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSQLiteConnection) SetTransactionLock(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTransactionLock:"), objc.String(value))
}
func (p PLSQLiteConnection) WorkQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// EnumerateAllTablesWithBlockSync is a synchronous wrapper around [PLSQLiteConnection.EnumerateAllTablesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLSQLiteConnection) EnumerateAllTablesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	p.EnumerateAllTablesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateTablesWithBlockSync is a synchronous wrapper around [PLSQLiteConnection.EnumerateTablesWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLSQLiteConnection) EnumerateTablesWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	p.EnumerateTablesWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
