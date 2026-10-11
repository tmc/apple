// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [PLSQLiteConnection.Vacuum]
//   - [PLSQLiteConnection.DropTables]
//   - [PLSQLiteConnection.EnumerateAllTablesWithBlock]
//   - [PLSQLiteConnection.TableHasTimestampColumnWithColumn]
//   - [PLSQLiteConnection.SetSchemaVersionForTableName]
//   - [PLSQLiteConnection.DropTable]
//   - [PLSQLiteConnection.SortedSqlFormatedColumnNamesForTableInsert]
//   - [PLSQLiteConnection.HashEntryKeyKeys]
//   - [PLSQLiteConnection.LoadDynamicValuesIntoEntry]
//   - [PLSQLiteConnection.TrimAllTablesFromDateToDate]
//   - [PLSQLiteConnection.WriteEntry]
//   - [PLSQLiteConnection.EndTransaction]
//   - [PLSQLiteConnection.MergeDataFromOtherDBFile]
//   - [PLSQLiteConnection.SetAllNullValuesForEntryKeyForKeyToValueWithFilters]
//   - [PLSQLiteConnection.SqlPropertiesAsString]
//   - [PLSQLiteConnection.DeleteEntryForKeyWithRowID]
//   - [PLSQLiteConnection.CreateIndexOnTableForColumn]
//   - [PLSQLiteConnection.OpenCurrentFile]
//   - [PLSQLiteConnection.PerformStatement]
//   - [PLSQLiteConnection.EnumerateTablesWithBlock]
//   - [PLSQLiteConnection.RemoveTableNameFromMergeDB]
//   - [PLSQLiteConnection.DeleteDynamicEntriesForKeyWithRowID]
//   - [PLSQLiteConnection.BeginTransaction]
//   - [PLSQLiteConnection.CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDBWithCacheSize]
//   - [PLSQLiteConnection.CloseConnection]
//   - [PLSQLiteConnection.LoadArrayValuesIntoEntry]
//   - [PLSQLiteConnection.WriteDynamicEntriesToPPS]
//   - [PLSQLiteConnection.RowCountForTable]
//   - [PLSQLiteConnection.VersionHashForTable]
//   - [PLSQLiteConnection.FullVacuum]
//   - [PLSQLiteConnection.PassesIntegrityCheck]
//   - [PLSQLiteConnection.AttachDBWithName]
//   - [PLSQLiteConnection.BindEntryToPreparedStatementAtBindPosition]
//   - [PLSQLiteConnection.GetIntegrityCheckCriteria]
//   - [PLSQLiteConnection.WriteDynamicEntries]
//   - [PLSQLiteConnection.CopyDatabase]
//   - [PLSQLiteConnection.UpdateEntry]
//   - [PLSQLiteConnection.GetCacheSpillValue]
//   - [PLSQLiteConnection.OpenCurrentFileWithCacheSize]
//   - [PLSQLiteConnection.RemoveEmptyOldTables]
//   - [PLSQLiteConnection.CachedStatementForMetadataInsert]
//   - [PLSQLiteConnection.TableExistsForTableName]
//   - [PLSQLiteConnection.EntriesForKeyWithQuery]
//   - [PLSQLiteConnection.SchemaVersionForTable]
//   - [PLSQLiteConnection.IsIncrementalVacuumEnabled]
//   - [PLSQLiteConnection.SetVersionHashForTableName]
//   - [PLSQLiteConnection.DeleteAllEntriesForKeyWithFilters]
//   - [PLSQLiteConnection.CommonInitProcessWithFilePathWithCacheSize]
//   - [PLSQLiteConnection.CreateCompositeIndexOnTableForColumns]
//   - [PLSQLiteConnection.PrintDBStatusString]
//   - [PLSQLiteConnection.SqlFormatedColumnNamesForTableSelectWithSystemOffset]
//   - [PLSQLiteConnection.ClearTableHasTimestampColumnCache]
//   - [PLSQLiteConnection.CopyTableFromDBNameWithProperties]
//   - [PLSQLiteConnection.WriteArrayEntries]
//   - [PLSQLiteConnection.RemoveIDIndexes]
//   - [PLSQLiteConnection.CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDB]
//   - [PLSQLiteConnection.WriteMetadataForFKIDBuildNameVersion]
//   - [PLSQLiteConnection.DetachDB]
//   - [PLSQLiteConnection.SqlFormatedColumnNamesForTableInsert]
//   - [PLSQLiteConnection.RowCountForTableName]
//   - [PLSQLiteConnection.OpenCurrentFileWithCacheSizeWithFlags]
//   - [PLSQLiteConnection.TableInfo]
//   - [PLSQLiteConnection.RunTrimQuery]
//   - [PLSQLiteConnection.CheckEmptyMasterTable]
//   - [PLSQLiteConnection.FreeMetadataState]
//   - [PLSQLiteConnection.CopyDatabaseToPathFromDateToDate]
//   - [PLSQLiteConnection.ScheduleIntegrityCheck]
//   - [PLSQLiteConnection.TrimTableFromDateWithFilterWithTrimLimit]
//   - [PLSQLiteConnection.TrimAllTablesFromDateToDateWithTableFilters]
//   - [PLSQLiteConnection.IsTransactionInProgress]
//   - [PLSQLiteConnection.DeleteArrayEntriesForKeyWithRowID]
//   - [PLSQLiteConnection.SetJournalMode]
//   - [PLSQLiteConnection.EntriesForKeyWithProperties]
//   - [PLSQLiteConnection.MoveDatabaseToPath]
//   - [PLSQLiteConnection.DisplaySchema]
//   - [PLSQLiteConnection.PerformQuery]
//   - [PLSQLiteConnection.BuildColumnInsertAndValueInsertForEntry]
//   - [PLSQLiteConnection.Dealloc]
//   - [PLSQLiteConnection.TruncateDB]
//   - [PLSQLiteConnection.CopyTableFromConnectionWithDBNameWithPropertiesAndAttach]
//   - [PLSQLiteConnection.PerformQueryReturnValueReturnResult]
//   - [PLSQLiteConnection.CopyDatabaseToPath]
//   - [PLSQLiteConnection.CreateTableNameWithColumns]
//   - [PLSQLiteConnection.InitWithFilePathWithFlags]
//   - [PLSQLiteConnection.InitWithFilePath]
//   - [PLSQLiteConnection.InitWithFilePathWithCacheSize]
//   - [PLSQLiteConnection.InitWithFilePathWithCacheSizeWithFlags]
//   - [PLSQLiteConnection.DbConnection]
//   - [PLSQLiteConnection.SetDbConnection]
//   - [PLSQLiteConnection.DbSem]
//   - [PLSQLiteConnection.SetDbSem]
//   - [PLSQLiteConnection.PreparedStatements]
//   - [PLSQLiteConnection.SetPreparedStatements]
//   - [PLSQLiteConnection.PreparedUpdateStatements]
//   - [PLSQLiteConnection.SetPreparedUpdateStatements]
//   - [PLSQLiteConnection.PreparedDynamicStatements]
//   - [PLSQLiteConnection.SetPreparedDynamicStatements]
//   - [PLSQLiteConnection.TransactionInProgress]
//   - [PLSQLiteConnection.SetTransactionInProgress]
//   - [PLSQLiteConnection.TransactionLock]
//   - [PLSQLiteConnection.SetTransactionLock]
//   - [PLSQLiteConnection.CachedClassName]
//   - [PLSQLiteConnection.SetCachedClassName]
//   - [PLSQLiteConnection.EntryCacheStorageSize]
//   - [PLSQLiteConnection.SetEntryCacheStorageSize]
//   - [PLSQLiteConnection.CacheSize]
//   - [PLSQLiteConnection.SetCacheSize]
//   - [PLSQLiteConnection.MetadataStmtCreated]
//   - [PLSQLiteConnection.SetMetadataStmtCreated]
//   - [PLSQLiteConnection.MetadataStmt]
//   - [PLSQLiteConnection.SetMetadataStmt]
//   - [PLSQLiteConnection.WorkQueue]
//   - [PLSQLiteConnection.FilePath]
//   - [PLSQLiteConnection.SetFilePath]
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
//   - [IPLSQLiteConnection.Vacuum]
//   - [IPLSQLiteConnection.DropTables]
//   - [IPLSQLiteConnection.EnumerateAllTablesWithBlock]
//   - [IPLSQLiteConnection.TableHasTimestampColumnWithColumn]
//   - [IPLSQLiteConnection.SetSchemaVersionForTableName]
//   - [IPLSQLiteConnection.DropTable]
//   - [IPLSQLiteConnection.SortedSqlFormatedColumnNamesForTableInsert]
//   - [IPLSQLiteConnection.HashEntryKeyKeys]
//   - [IPLSQLiteConnection.LoadDynamicValuesIntoEntry]
//   - [IPLSQLiteConnection.TrimAllTablesFromDateToDate]
//   - [IPLSQLiteConnection.WriteEntry]
//   - [IPLSQLiteConnection.EndTransaction]
//   - [IPLSQLiteConnection.MergeDataFromOtherDBFile]
//   - [IPLSQLiteConnection.SetAllNullValuesForEntryKeyForKeyToValueWithFilters]
//   - [IPLSQLiteConnection.SqlPropertiesAsString]
//   - [IPLSQLiteConnection.DeleteEntryForKeyWithRowID]
//   - [IPLSQLiteConnection.CreateIndexOnTableForColumn]
//   - [IPLSQLiteConnection.OpenCurrentFile]
//   - [IPLSQLiteConnection.PerformStatement]
//   - [IPLSQLiteConnection.EnumerateTablesWithBlock]
//   - [IPLSQLiteConnection.RemoveTableNameFromMergeDB]
//   - [IPLSQLiteConnection.DeleteDynamicEntriesForKeyWithRowID]
//   - [IPLSQLiteConnection.BeginTransaction]
//   - [IPLSQLiteConnection.CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDBWithCacheSize]
//   - [IPLSQLiteConnection.CloseConnection]
//   - [IPLSQLiteConnection.LoadArrayValuesIntoEntry]
//   - [IPLSQLiteConnection.WriteDynamicEntriesToPPS]
//   - [IPLSQLiteConnection.RowCountForTable]
//   - [IPLSQLiteConnection.VersionHashForTable]
//   - [IPLSQLiteConnection.FullVacuum]
//   - [IPLSQLiteConnection.PassesIntegrityCheck]
//   - [IPLSQLiteConnection.AttachDBWithName]
//   - [IPLSQLiteConnection.BindEntryToPreparedStatementAtBindPosition]
//   - [IPLSQLiteConnection.GetIntegrityCheckCriteria]
//   - [IPLSQLiteConnection.WriteDynamicEntries]
//   - [IPLSQLiteConnection.CopyDatabase]
//   - [IPLSQLiteConnection.UpdateEntry]
//   - [IPLSQLiteConnection.GetCacheSpillValue]
//   - [IPLSQLiteConnection.OpenCurrentFileWithCacheSize]
//   - [IPLSQLiteConnection.RemoveEmptyOldTables]
//   - [IPLSQLiteConnection.CachedStatementForMetadataInsert]
//   - [IPLSQLiteConnection.TableExistsForTableName]
//   - [IPLSQLiteConnection.EntriesForKeyWithQuery]
//   - [IPLSQLiteConnection.SchemaVersionForTable]
//   - [IPLSQLiteConnection.IsIncrementalVacuumEnabled]
//   - [IPLSQLiteConnection.SetVersionHashForTableName]
//   - [IPLSQLiteConnection.DeleteAllEntriesForKeyWithFilters]
//   - [IPLSQLiteConnection.CommonInitProcessWithFilePathWithCacheSize]
//   - [IPLSQLiteConnection.CreateCompositeIndexOnTableForColumns]
//   - [IPLSQLiteConnection.PrintDBStatusString]
//   - [IPLSQLiteConnection.SqlFormatedColumnNamesForTableSelectWithSystemOffset]
//   - [IPLSQLiteConnection.ClearTableHasTimestampColumnCache]
//   - [IPLSQLiteConnection.CopyTableFromDBNameWithProperties]
//   - [IPLSQLiteConnection.WriteArrayEntries]
//   - [IPLSQLiteConnection.RemoveIDIndexes]
//   - [IPLSQLiteConnection.CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDB]
//   - [IPLSQLiteConnection.WriteMetadataForFKIDBuildNameVersion]
//   - [IPLSQLiteConnection.DetachDB]
//   - [IPLSQLiteConnection.SqlFormatedColumnNamesForTableInsert]
//   - [IPLSQLiteConnection.RowCountForTableName]
//   - [IPLSQLiteConnection.OpenCurrentFileWithCacheSizeWithFlags]
//   - [IPLSQLiteConnection.TableInfo]
//   - [IPLSQLiteConnection.RunTrimQuery]
//   - [IPLSQLiteConnection.CheckEmptyMasterTable]
//   - [IPLSQLiteConnection.FreeMetadataState]
//   - [IPLSQLiteConnection.CopyDatabaseToPathFromDateToDate]
//   - [IPLSQLiteConnection.ScheduleIntegrityCheck]
//   - [IPLSQLiteConnection.TrimTableFromDateWithFilterWithTrimLimit]
//   - [IPLSQLiteConnection.TrimAllTablesFromDateToDateWithTableFilters]
//   - [IPLSQLiteConnection.IsTransactionInProgress]
//   - [IPLSQLiteConnection.DeleteArrayEntriesForKeyWithRowID]
//   - [IPLSQLiteConnection.SetJournalMode]
//   - [IPLSQLiteConnection.EntriesForKeyWithProperties]
//   - [IPLSQLiteConnection.MoveDatabaseToPath]
//   - [IPLSQLiteConnection.DisplaySchema]
//   - [IPLSQLiteConnection.PerformQuery]
//   - [IPLSQLiteConnection.BuildColumnInsertAndValueInsertForEntry]
//   - [IPLSQLiteConnection.Dealloc]
//   - [IPLSQLiteConnection.TruncateDB]
//   - [IPLSQLiteConnection.CopyTableFromConnectionWithDBNameWithPropertiesAndAttach]
//   - [IPLSQLiteConnection.PerformQueryReturnValueReturnResult]
//   - [IPLSQLiteConnection.CopyDatabaseToPath]
//   - [IPLSQLiteConnection.CreateTableNameWithColumns]
//   - [IPLSQLiteConnection.InitWithFilePathWithFlags]
//   - [IPLSQLiteConnection.InitWithFilePath]
//   - [IPLSQLiteConnection.InitWithFilePathWithCacheSize]
//   - [IPLSQLiteConnection.InitWithFilePathWithCacheSizeWithFlags]
//   - [IPLSQLiteConnection.DbConnection]
//   - [IPLSQLiteConnection.SetDbConnection]
//   - [IPLSQLiteConnection.DbSem]
//   - [IPLSQLiteConnection.SetDbSem]
//   - [IPLSQLiteConnection.PreparedStatements]
//   - [IPLSQLiteConnection.SetPreparedStatements]
//   - [IPLSQLiteConnection.PreparedUpdateStatements]
//   - [IPLSQLiteConnection.SetPreparedUpdateStatements]
//   - [IPLSQLiteConnection.PreparedDynamicStatements]
//   - [IPLSQLiteConnection.SetPreparedDynamicStatements]
//   - [IPLSQLiteConnection.TransactionInProgress]
//   - [IPLSQLiteConnection.SetTransactionInProgress]
//   - [IPLSQLiteConnection.TransactionLock]
//   - [IPLSQLiteConnection.SetTransactionLock]
//   - [IPLSQLiteConnection.CachedClassName]
//   - [IPLSQLiteConnection.SetCachedClassName]
//   - [IPLSQLiteConnection.EntryCacheStorageSize]
//   - [IPLSQLiteConnection.SetEntryCacheStorageSize]
//   - [IPLSQLiteConnection.CacheSize]
//   - [IPLSQLiteConnection.SetCacheSize]
//   - [IPLSQLiteConnection.MetadataStmtCreated]
//   - [IPLSQLiteConnection.SetMetadataStmtCreated]
//   - [IPLSQLiteConnection.MetadataStmt]
//   - [IPLSQLiteConnection.SetMetadataStmt]
//   - [IPLSQLiteConnection.WorkQueue]
//   - [IPLSQLiteConnection.FilePath]
//   - [IPLSQLiteConnection.SetFilePath]
type IPLSQLiteConnection interface {
	objectivec.IObject

	// Topic: Methods

	Vacuum()
	DropTables(tables objectivec.IObject)
	EnumerateAllTablesWithBlock(block unsafe.Pointer)
	TableHasTimestampColumnWithColumn(column objectivec.IObject) bool
	SetSchemaVersionForTableName(version float64, name objectivec.IObject)
	DropTable(table objectivec.IObject)
	SortedSqlFormatedColumnNamesForTableInsert(insert objectivec.IObject) objectivec.IObject
	HashEntryKeyKeys(keys objectivec.IObject)
	LoadDynamicValuesIntoEntry(entry objectivec.IObject)
	TrimAllTablesFromDateToDate(date objectivec.IObject, date2 objectivec.IObject)
	WriteEntry(entry objectivec.IObject) int64
	EndTransaction()
	MergeDataFromOtherDBFile(dbfile objectivec.IObject) bool
	SetAllNullValuesForEntryKeyForKeyToValueWithFilters(key objectivec.IObject, key2 objectivec.IObject, value objectivec.IObject, filters objectivec.IObject)
	SqlPropertiesAsString(string_ objectivec.IObject) objectivec.IObject
	DeleteEntryForKeyWithRowID(key objectivec.IObject, id int64)
	CreateIndexOnTableForColumn(table objectivec.IObject, column objectivec.IObject)
	OpenCurrentFile() bool
	PerformStatement(statement objectivec.IObject) objectivec.IObject
	EnumerateTablesWithBlock(block unsafe.Pointer)
	RemoveTableNameFromMergeDB(db objectivec.IObject)
	DeleteDynamicEntriesForKeyWithRowID(key objectivec.IObject, id int64)
	BeginTransaction()
	CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDBWithCacheSize(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, filters objectivec.IObject, db bool, size int64) bool
	CloseConnection()
	LoadArrayValuesIntoEntry(entry objectivec.IObject)
	WriteDynamicEntriesToPPS(pps objectivec.IObject)
	RowCountForTable(table objectivec.IObject) int
	VersionHashForTable(table objectivec.IObject) objectivec.IObject
	FullVacuum()
	PassesIntegrityCheck() bool
	AttachDBWithName(db objectivec.IObject, name objectivec.IObject) bool
	BindEntryToPreparedStatementAtBindPosition(entry objectivec.IObject, statement objectivec.IObject, position int) int
	GetIntegrityCheckCriteria() objectivec.IObject
	WriteDynamicEntries(entries objectivec.IObject)
	CopyDatabase(database objectivec.IObject) bool
	UpdateEntry(entry objectivec.IObject)
	GetCacheSpillValue() int
	OpenCurrentFileWithCacheSize(size int64) bool
	RemoveEmptyOldTables()
	CachedStatementForMetadataInsert() objectivec.IObject
	TableExistsForTableName(name objectivec.IObject) bool
	EntriesForKeyWithQuery(key objectivec.IObject, query objectivec.IObject) objectivec.IObject
	SchemaVersionForTable(table objectivec.IObject) float64
	IsIncrementalVacuumEnabled() bool
	SetVersionHashForTableName(hash objectivec.IObject, name objectivec.IObject)
	DeleteAllEntriesForKeyWithFilters(key objectivec.IObject, filters objectivec.IObject)
	CommonInitProcessWithFilePathWithCacheSize(path objectivec.IObject, size int64) bool
	CreateCompositeIndexOnTableForColumns(table objectivec.IObject, columns objectivec.IObject)
	PrintDBStatusString()
	SqlFormatedColumnNamesForTableSelectWithSystemOffset(select_ objectivec.IObject, offset float64) objectivec.IObject
	ClearTableHasTimestampColumnCache()
	CopyTableFromDBNameWithProperties(table objectivec.IObject, dbname objectivec.IObject, properties objectivec.IObject) bool
	WriteArrayEntries(entries objectivec.IObject)
	RemoveIDIndexes()
	CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDB(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, filters objectivec.IObject, db bool) bool
	WriteMetadataForFKIDBuildNameVersion(metadata objectivec.IObject, fkid objectivec.IObject, build objectivec.IObject, name objectivec.IObject, version float64)
	DetachDB(db objectivec.IObject) bool
	SqlFormatedColumnNamesForTableInsert(insert objectivec.IObject) objectivec.IObject
	RowCountForTableName(name objectivec.IObject) int
	OpenCurrentFileWithCacheSizeWithFlags(size int64, flags objectivec.IObject) bool
	TableInfo(info objectivec.IObject) objectivec.IObject
	RunTrimQuery(query objectivec.IObject)
	CheckEmptyMasterTable(table objectivec.IObject) bool
	FreeMetadataState()
	CopyDatabaseToPathFromDateToDate(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject) bool
	ScheduleIntegrityCheck()
	TrimTableFromDateWithFilterWithTrimLimit(table objectivec.IObject, date objectivec.IObject, filter objectivec.IObject, limit int64)
	TrimAllTablesFromDateToDateWithTableFilters(date objectivec.IObject, date2 objectivec.IObject, filters objectivec.IObject)
	IsTransactionInProgress() bool
	DeleteArrayEntriesForKeyWithRowID(key objectivec.IObject, id int64)
	SetJournalMode(mode int16)
	EntriesForKeyWithProperties(key objectivec.IObject, properties objectivec.IObject) objectivec.IObject
	MoveDatabaseToPath(path objectivec.IObject)
	DisplaySchema(schema objectivec.IObject)
	PerformQuery(query objectivec.IObject) objectivec.IObject
	BuildColumnInsertAndValueInsertForEntry(insert []objectivec.IObject, insert2 []objectivec.IObject, entry objectivec.IObject)
	Dealloc()
	TruncateDB() bool
	CopyTableFromConnectionWithDBNameWithPropertiesAndAttach(table objectivec.IObject, connection objectivec.IObject, dbname objectivec.IObject, properties objectivec.IObject, attach bool) bool
	PerformQueryReturnValueReturnResult(query objectivec.IObject, value *int32, result bool) objectivec.IObject
	CopyDatabaseToPath(path objectivec.IObject) bool
	CreateTableNameWithColumns(name objectivec.IObject, columns objectivec.IObject)
	InitWithFilePathWithFlags(path objectivec.IObject, flags objectivec.IObject) PLSQLiteConnection
	InitWithFilePath(path objectivec.IObject) PLSQLiteConnection
	InitWithFilePathWithCacheSize(path objectivec.IObject, size int64) PLSQLiteConnection
	InitWithFilePathWithCacheSizeWithFlags(path objectivec.IObject, size int64, flags objectivec.IObject) PLSQLiteConnection
	DbConnection() unsafe.Pointer
	SetDbConnection(value unsafe.Pointer)
	DbSem() objectivec.Object
	SetDbSem(value objectivec.Object)
	PreparedStatements() foundation.INSDictionary
	SetPreparedStatements(value foundation.INSDictionary)
	PreparedUpdateStatements() foundation.INSDictionary
	SetPreparedUpdateStatements(value foundation.INSDictionary)
	PreparedDynamicStatements() foundation.INSDictionary
	SetPreparedDynamicStatements(value foundation.INSDictionary)
	TransactionInProgress() int
	SetTransactionInProgress(value int)
	TransactionLock() string
	SetTransactionLock(value string)
	CachedClassName() string
	SetCachedClassName(value string)
	EntryCacheStorageSize() int
	SetEntryCacheStorageSize(value int)
	CacheSize() int64
	SetCacheSize(value int64)
	MetadataStmtCreated() bool
	SetMetadataStmtCreated(value bool)
	MetadataStmt() IPLSQLStatement
	SetMetadataStmt(value IPLSQLStatement)
	WorkQueue() objectivec.Object
	FilePath() string
	SetFilePath(value string)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilePath:"), path)
	return PLSQLiteConnectionFromID(rv)
}

func NewPLSQLiteConnectionWithFilePathWithCacheSize(path objectivec.IObject, size int64) PLSQLiteConnection {
	instance := getPLSQLiteConnectionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilePath:withCacheSize:"), path, size)
	return PLSQLiteConnectionFromID(rv)
}

func NewPLSQLiteConnectionWithFilePathWithCacheSizeWithFlags(path objectivec.IObject, size int64, flags objectivec.IObject) PLSQLiteConnection {
	instance := getPLSQLiteConnectionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilePath:withCacheSize:withFlags:"), path, size, flags)
	return PLSQLiteConnectionFromID(rv)
}

func NewPLSQLiteConnectionWithFilePathWithFlags(path objectivec.IObject, flags objectivec.IObject) PLSQLiteConnection {
	instance := getPLSQLiteConnectionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilePath:withFlags:"), path, flags)
	return PLSQLiteConnectionFromID(rv)
}

func (p PLSQLiteConnection) Vacuum() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("vacuum"))
}
func (p PLSQLiteConnection) DropTables(tables objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dropTables:"), tables)
}
func (p PLSQLiteConnection) EnumerateAllTablesWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enumerateAllTablesWithBlock:"), block)
}
func (p PLSQLiteConnection) TableHasTimestampColumnWithColumn(column objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("tableHasTimestampColumn:"), column)
	return rv
}
func (p PLSQLiteConnection) SetSchemaVersionForTableName(version float64, name objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setSchemaVersion:forTableName:"), version, name)
}
func (p PLSQLiteConnection) DropTable(table objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dropTable:"), table)
}
func (p PLSQLiteConnection) SortedSqlFormatedColumnNamesForTableInsert(insert objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sortedSqlFormatedColumnNamesForTableInsert:"), insert)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) HashEntryKeyKeys(keys objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("hashEntryKeyKeys:"), keys)
}
func (p PLSQLiteConnection) LoadDynamicValuesIntoEntry(entry objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("loadDynamicValuesIntoEntry:"), entry)
}
func (p PLSQLiteConnection) TrimAllTablesFromDateToDate(date objectivec.IObject, date2 objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("trimAllTablesFromDate:toDate:"), date, date2)
}
func (p PLSQLiteConnection) WriteEntry(entry objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("writeEntry:"), entry)
	return rv
}
func (p PLSQLiteConnection) EndTransaction() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("endTransaction"))
}
func (p PLSQLiteConnection) MergeDataFromOtherDBFile(dbfile objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("mergeDataFromOtherDBFile:"), dbfile)
	return rv
}
func (p PLSQLiteConnection) SetAllNullValuesForEntryKeyForKeyToValueWithFilters(key objectivec.IObject, key2 objectivec.IObject, value objectivec.IObject, filters objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setAllNullValuesForEntryKey:forKey:toValue:withFilters:"), key, key2, value, filters)
}
func (p PLSQLiteConnection) SqlPropertiesAsString(string_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sqlPropertiesAsString:"), string_)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) DeleteEntryForKeyWithRowID(key objectivec.IObject, id int64) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deleteEntryForKey:withRowID:"), key, id)
}
func (p PLSQLiteConnection) CreateIndexOnTableForColumn(table objectivec.IObject, column objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("createIndexOnTable:forColumn:"), table, column)
}
func (p PLSQLiteConnection) OpenCurrentFile() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("openCurrentFile"))
	return rv
}
func (p PLSQLiteConnection) PerformStatement(statement objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("performStatement:"), statement)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) EnumerateTablesWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enumerateTablesWithBlock:"), block)
}
func (p PLSQLiteConnection) RemoveTableNameFromMergeDB(db objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeTableNameFromMergeDB:"), db)
}
func (p PLSQLiteConnection) DeleteDynamicEntriesForKeyWithRowID(key objectivec.IObject, id int64) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deleteDynamicEntriesForKey:withRowID:"), key, id)
}
func (p PLSQLiteConnection) BeginTransaction() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("beginTransaction"))
}
func (p PLSQLiteConnection) CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDBWithCacheSize(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, filters objectivec.IObject, db bool, size int64) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyDatabaseToPath:fromDate:toDate:withTableFilters:vacuumDB:withCacheSize:"), path, date, date2, filters, db, size)
	return rv
}
func (p PLSQLiteConnection) CloseConnection() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("closeConnection"))
}
func (p PLSQLiteConnection) LoadArrayValuesIntoEntry(entry objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("loadArrayValuesIntoEntry:"), entry)
}
func (p PLSQLiteConnection) WriteDynamicEntriesToPPS(pps objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("writeDynamicEntriesToPPS:"), pps)
}
func (p PLSQLiteConnection) RowCountForTable(table objectivec.IObject) int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("rowCountForTable:"), table)
	return rv
}
func (p PLSQLiteConnection) VersionHashForTable(table objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("versionHashForTable:"), table)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) FullVacuum() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fullVacuum"))
}
func (p PLSQLiteConnection) PassesIntegrityCheck() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("passesIntegrityCheck"))
	return rv
}
func (p PLSQLiteConnection) AttachDBWithName(db objectivec.IObject, name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("attachDB:withName:"), db, name)
	return rv
}
func (p PLSQLiteConnection) BindEntryToPreparedStatementAtBindPosition(entry objectivec.IObject, statement objectivec.IObject, position int) int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("bindEntry:toPreparedStatement:atBindPosition:"), entry, statement, position)
	return rv
}
func (p PLSQLiteConnection) GetIntegrityCheckCriteria() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getIntegrityCheckCriteria"))
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) WriteDynamicEntries(entries objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("writeDynamicEntries:"), entries)
}
func (p PLSQLiteConnection) CopyDatabase(database objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyDatabase:"), database)
	return rv
}
func (p PLSQLiteConnection) UpdateEntry(entry objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("updateEntry:"), entry)
}
func (p PLSQLiteConnection) GetCacheSpillValue() int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("getCacheSpillValue"))
	return rv
}
func (p PLSQLiteConnection) OpenCurrentFileWithCacheSize(size int64) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("openCurrentFileWithCacheSize:"), size)
	return rv
}
func (p PLSQLiteConnection) RemoveEmptyOldTables() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeEmptyOldTables"))
}
func (p PLSQLiteConnection) CachedStatementForMetadataInsert() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cachedStatementForMetadataInsert"))
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) TableExistsForTableName(name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("tableExistsForTableName:"), name)
	return rv
}
func (p PLSQLiteConnection) EntriesForKeyWithQuery(key objectivec.IObject, query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:withQuery:"), key, query)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) SchemaVersionForTable(table objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("schemaVersionForTable:"), table)
	return rv
}
func (p PLSQLiteConnection) IsIncrementalVacuumEnabled() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isIncrementalVacuumEnabled"))
	return rv
}
func (p PLSQLiteConnection) SetVersionHashForTableName(hash objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setVersionHash:forTableName:"), hash, name)
}
func (p PLSQLiteConnection) DeleteAllEntriesForKeyWithFilters(key objectivec.IObject, filters objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deleteAllEntriesForKey:withFilters:"), key, filters)
}
func (p PLSQLiteConnection) CommonInitProcessWithFilePathWithCacheSize(path objectivec.IObject, size int64) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("commonInitProcessWithFilePath:withCacheSize:"), path, size)
	return rv
}
func (p PLSQLiteConnection) CreateCompositeIndexOnTableForColumns(table objectivec.IObject, columns objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("createCompositeIndexOnTable:forColumns:"), table, columns)
}
func (p PLSQLiteConnection) PrintDBStatusString() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("printDBStatusString"))
}
func (p PLSQLiteConnection) SqlFormatedColumnNamesForTableSelectWithSystemOffset(select_ objectivec.IObject, offset float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sqlFormatedColumnNamesForTableSelect:withSystemOffset:"), select_, offset)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) ClearTableHasTimestampColumnCache() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("clearTableHasTimestampColumnCache"))
}
func (p PLSQLiteConnection) CopyTableFromDBNameWithProperties(table objectivec.IObject, dbname objectivec.IObject, properties objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyTable:fromDBName:withProperties:"), table, dbname, properties)
	return rv
}
func (p PLSQLiteConnection) WriteArrayEntries(entries objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("writeArrayEntries:"), entries)
}
func (p PLSQLiteConnection) RemoveIDIndexes() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeIDIndexes"))
}
func (p PLSQLiteConnection) CopyDatabaseToPathFromDateToDateWithTableFiltersVacuumDB(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, filters objectivec.IObject, db bool) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyDatabaseToPath:fromDate:toDate:withTableFilters:vacuumDB:"), path, date, date2, filters, db)
	return rv
}
func (p PLSQLiteConnection) WriteMetadataForFKIDBuildNameVersion(metadata objectivec.IObject, fkid objectivec.IObject, build objectivec.IObject, name objectivec.IObject, version float64) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("writeMetadata:forFKID:build:name:version:"), metadata, fkid, build, name, version)
}
func (p PLSQLiteConnection) DetachDB(db objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("detachDB:"), db)
	return rv
}
func (p PLSQLiteConnection) SqlFormatedColumnNamesForTableInsert(insert objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sqlFormatedColumnNamesForTableInsert:"), insert)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) RowCountForTableName(name objectivec.IObject) int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("rowCountForTableName:"), name)
	return rv
}
func (p PLSQLiteConnection) OpenCurrentFileWithCacheSizeWithFlags(size int64, flags objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("openCurrentFileWithCacheSize:withFlags:"), size, flags)
	return rv
}
func (p PLSQLiteConnection) TableInfo(info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tableInfo:"), info)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) RunTrimQuery(query objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("runTrimQuery:"), query)
}
func (p PLSQLiteConnection) CheckEmptyMasterTable(table objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("checkEmptyMasterTable:"), table)
	return rv
}
func (p PLSQLiteConnection) FreeMetadataState() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("freeMetadataState"))
}
func (p PLSQLiteConnection) CopyDatabaseToPathFromDateToDate(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyDatabaseToPath:fromDate:toDate:"), path, date, date2)
	return rv
}
func (p PLSQLiteConnection) ScheduleIntegrityCheck() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("scheduleIntegrityCheck"))
}
func (p PLSQLiteConnection) TrimTableFromDateWithFilterWithTrimLimit(table objectivec.IObject, date objectivec.IObject, filter objectivec.IObject, limit int64) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("trimTable:fromDate:withFilter:withTrimLimit:"), table, date, filter, limit)
}
func (p PLSQLiteConnection) TrimAllTablesFromDateToDateWithTableFilters(date objectivec.IObject, date2 objectivec.IObject, filters objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("trimAllTablesFromDate:toDate:withTableFilters:"), date, date2, filters)
}
func (p PLSQLiteConnection) IsTransactionInProgress() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isTransactionInProgress"))
	return rv
}
func (p PLSQLiteConnection) DeleteArrayEntriesForKeyWithRowID(key objectivec.IObject, id int64) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deleteArrayEntriesForKey:withRowID:"), key, id)
}
func (p PLSQLiteConnection) SetJournalMode(mode int16) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setJournalMode:"), mode)
}
func (p PLSQLiteConnection) EntriesForKeyWithProperties(key objectivec.IObject, properties objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entriesForKey:withProperties:"), key, properties)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) MoveDatabaseToPath(path objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("moveDatabaseToPath:"), path)
}
func (p PLSQLiteConnection) DisplaySchema(schema objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("displaySchema:"), schema)
}
func (p PLSQLiteConnection) PerformQuery(query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("performQuery:"), query)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) BuildColumnInsertAndValueInsertForEntry(insert []objectivec.IObject, insert2 []objectivec.IObject, entry objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("buildColumnInsert:andValueInsert:forEntry:"), objectivec.IObjectSliceToNSArray(insert), objectivec.IObjectSliceToNSArray(insert2), entry)
}
func (p PLSQLiteConnection) Dealloc() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dealloc"))
}
func (p PLSQLiteConnection) TruncateDB() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("truncateDB"))
	return rv
}
func (p PLSQLiteConnection) CopyTableFromConnectionWithDBNameWithPropertiesAndAttach(table objectivec.IObject, connection objectivec.IObject, dbname objectivec.IObject, properties objectivec.IObject, attach bool) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyTable:fromConnection:withDBName:withProperties:andAttach:"), table, connection, dbname, properties, attach)
	return rv
}
func (p PLSQLiteConnection) PerformQueryReturnValueReturnResult(query objectivec.IObject, value *int32, result bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("performQuery:returnValue:returnResult:"), query, value, result)
	return objectivec.Object{ID: rv}
}
func (p PLSQLiteConnection) CopyDatabaseToPath(path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyDatabaseToPath:"), path)
	return rv
}
func (p PLSQLiteConnection) CreateTableNameWithColumns(name objectivec.IObject, columns objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("createTableName:withColumns:"), name, columns)
}
func (p PLSQLiteConnection) InitWithFilePathWithFlags(path objectivec.IObject, flags objectivec.IObject) PLSQLiteConnection {
	rv := objc.SendIfResponds[PLSQLiteConnection](p.ID, objc.Sel("initWithFilePath:withFlags:"), path, flags)
	return rv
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

func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) TableHasTimestampColumnSem() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("tableHasTimestampColumnSem"))
	return objectivec.Object{ID: rv}
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) TableHasTimestampColumn() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("tableHasTimestampColumn"))
	return objectivec.Object{ID: rv}
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) RemoveDBAtFilePath(path objectivec.IObject) {
	objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("removeDBAtFilePath:"), path)
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) SharedSQLiteConnection() PLSQLiteConnection {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("sharedSQLiteConnection"))
	return PLSQLiteConnectionFromID(rv)
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) MasterTableForTableAndType(table objectivec.IObject, type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("masterTableForTable:andType:"), table, type_)
	return objectivec.Object{ID: rv}
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) RemoveAdditionalFiles(files objectivec.IObject) {
	objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("removeAdditionalFiles:"), files)
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) PeriodicIntegrityCheckInterval() float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("periodicIntegrityCheckInterval"))
	return rv
}
func (_PLSQLiteConnectionClass PLSQLiteConnectionClass) VersionForTable(table objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSQLiteConnectionClass.class), objc.Sel("versionForTable:"), table)
	return objectivec.Object{ID: rv}
}

func (p PLSQLiteConnection) DbConnection() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("dbConnection"))
	return rv
}
func (p PLSQLiteConnection) SetDbConnection(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDbConnection:"), value)
}
func (p PLSQLiteConnection) DbSem() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dbSem"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLSQLiteConnection) SetDbSem(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDbSem:"), value)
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
func (p PLSQLiteConnection) PreparedDynamicStatements() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("preparedDynamicStatements"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSQLiteConnection) SetPreparedDynamicStatements(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPreparedDynamicStatements:"), value)
}
func (p PLSQLiteConnection) TransactionInProgress() int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("transactionInProgress"))
	return rv
}
func (p PLSQLiteConnection) SetTransactionInProgress(value int) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTransactionInProgress:"), value)
}
func (p PLSQLiteConnection) TransactionLock() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("transactionLock"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSQLiteConnection) SetTransactionLock(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTransactionLock:"), objc.String(value))
}
func (p PLSQLiteConnection) CachedClassName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cachedClassName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSQLiteConnection) SetCachedClassName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCachedClassName:"), objc.String(value))
}
func (p PLSQLiteConnection) EntryCacheStorageSize() int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("entryCacheStorageSize"))
	return rv
}
func (p PLSQLiteConnection) SetEntryCacheStorageSize(value int) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryCacheStorageSize:"), value)
}
func (p PLSQLiteConnection) CacheSize() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("cacheSize"))
	return rv
}
func (p PLSQLiteConnection) SetCacheSize(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCacheSize:"), value)
}
func (p PLSQLiteConnection) MetadataStmtCreated() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("metadataStmtCreated"))
	return rv
}
func (p PLSQLiteConnection) SetMetadataStmtCreated(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMetadataStmtCreated:"), value)
}
func (p PLSQLiteConnection) MetadataStmt() IPLSQLStatement {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("metadataStmt"))
	return PLSQLStatementFromID(objc.ID(rv))
}
func (p PLSQLiteConnection) SetMetadataStmt(value IPLSQLStatement) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMetadataStmt:"), value)
}
func (p PLSQLiteConnection) WorkQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLSQLiteConnection) FilePath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filePath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSQLiteConnection) SetFilePath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilePath:"), objc.String(value))
}
