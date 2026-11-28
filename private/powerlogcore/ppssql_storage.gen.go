// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSSQLStorage] class.
var (
	_PPSSQLStorageClass     PPSSQLStorageClass
	_PPSSQLStorageClassOnce sync.Once
)

func getPPSSQLStorageClass() PPSSQLStorageClass {
	_PPSSQLStorageClassOnce.Do(func() {
		_PPSSQLStorageClass = PPSSQLStorageClass{class: objc.GetClass("PPSSQLStorage")}
	})
	return _PPSSQLStorageClass
}

// GetPPSSQLStorageClass returns the class object for PPSSQLStorage.
func GetPPSSQLStorageClass() PPSSQLStorageClass {
	return getPPSSQLStorageClass()
}

type PPSSQLStorageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSSQLStorageClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSSQLStorageClass) Alloc() PPSSQLStorage {
	rv := objc.SendIfResponds[PPSSQLStorage](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PPSSQLStorage.BGSQLConnection]
//   - [PPSSQLStorage.CESQLConnection]
//   - [PPSSQLStorage.EPSQLConnection]
//   - [PPSSQLStorage.PLSQLConnection]
//   - [PPSSQLStorage.PreUnlockEPSQLConnection]
//   - [PPSSQLStorage.XCSQLConnection]
//   - [PPSSQLStorage.CloseAllConnections]
//   - [PPSSQLStorage.ConnectionByStorage]
//   - [PPSSQLStorage.SetConnectionByStorage]
//   - [PPSSQLStorage.ConnectionForKey]
//   - [PPSSQLStorage.CreateMetadataTable]
//   - [PPSSQLStorage.DeleteOldMetadataStore]
//   - [PPSSQLStorage.EntryKeysToSetup]
//   - [PPSSQLStorage.SetEntryKeysToSetup]
//   - [PPSSQLStorage.HandleMetadataVersionChange]
//   - [PPSSQLStorage.HandleSchemaMismatchForTable]
//   - [PPSSQLStorage.MetricsToAddForStorageProcessedMetrics]
//   - [PPSSQLStorage.MetricsToUpdateForStorageProcessedMetrics]
//   - [PPSSQLStorage.PersistMetadata]
//   - [PPSSQLStorage.SetupArrayTableForEntryKeyWithNameWithConnection]
//   - [PPSSQLStorage.SetupDBConnectionAtPath]
//   - [PPSSQLStorage.SetupDBConnections]
//   - [PPSSQLStorage.SetupDynamicTableForEntryKeyWithNameWithConnection]
//   - [PPSSQLStorage.SetupFolders]
//   - [PPSSQLStorage.SetupTableForEntryKey]
//   - [PPSSQLStorage.SetupTableForEntryKeyWithName]
//   - [PPSSQLStorage.StorageForConnection]
//   - [PPSSQLStorage.StorageStarted]
//   - [PPSSQLStorage.SetStorageStarted]
//   - [PPSSQLStorage.UpdateMetadataUpdateMetricsAddMetrics]
//   - [PPSSQLStorage.UpdateTableTransferDataForKeys]
type PPSSQLStorage struct {
	PPSStorage
}

// PPSSQLStorageFromID constructs a [PPSSQLStorage] from an objc.ID.
func PPSSQLStorageFromID(id objc.ID) PPSSQLStorage {
	return PPSSQLStorage{PPSStorage: PPSStorageFromID(id)}
}

// Ensure PPSSQLStorage implements IPPSSQLStorage.
var _ IPPSSQLStorage = PPSSQLStorage{}

// An interface definition for the [PPSSQLStorage] class.
//
// # Methods
//
//   - [IPPSSQLStorage.BGSQLConnection]
//   - [IPPSSQLStorage.CESQLConnection]
//   - [IPPSSQLStorage.EPSQLConnection]
//   - [IPPSSQLStorage.PLSQLConnection]
//   - [IPPSSQLStorage.PreUnlockEPSQLConnection]
//   - [IPPSSQLStorage.XCSQLConnection]
//   - [IPPSSQLStorage.CloseAllConnections]
//   - [IPPSSQLStorage.ConnectionByStorage]
//   - [IPPSSQLStorage.SetConnectionByStorage]
//   - [IPPSSQLStorage.ConnectionForKey]
//   - [IPPSSQLStorage.CreateMetadataTable]
//   - [IPPSSQLStorage.DeleteOldMetadataStore]
//   - [IPPSSQLStorage.EntryKeysToSetup]
//   - [IPPSSQLStorage.SetEntryKeysToSetup]
//   - [IPPSSQLStorage.HandleMetadataVersionChange]
//   - [IPPSSQLStorage.HandleSchemaMismatchForTable]
//   - [IPPSSQLStorage.MetricsToAddForStorageProcessedMetrics]
//   - [IPPSSQLStorage.MetricsToUpdateForStorageProcessedMetrics]
//   - [IPPSSQLStorage.PersistMetadata]
//   - [IPPSSQLStorage.SetupArrayTableForEntryKeyWithNameWithConnection]
//   - [IPPSSQLStorage.SetupDBConnectionAtPath]
//   - [IPPSSQLStorage.SetupDBConnections]
//   - [IPPSSQLStorage.SetupDynamicTableForEntryKeyWithNameWithConnection]
//   - [IPPSSQLStorage.SetupFolders]
//   - [IPPSSQLStorage.SetupTableForEntryKey]
//   - [IPPSSQLStorage.SetupTableForEntryKeyWithName]
//   - [IPPSSQLStorage.StorageForConnection]
//   - [IPPSSQLStorage.StorageStarted]
//   - [IPPSSQLStorage.SetStorageStarted]
//   - [IPPSSQLStorage.UpdateMetadataUpdateMetricsAddMetrics]
//   - [IPPSSQLStorage.UpdateTableTransferDataForKeys]
type IPPSSQLStorage interface {
	IPPSStorage

	// Topic: Methods

	BGSQLConnection() objectivec.IObject
	CESQLConnection() objectivec.IObject
	EPSQLConnection() objectivec.IObject
	PLSQLConnection() objectivec.IObject
	PreUnlockEPSQLConnection() objectivec.IObject
	XCSQLConnection() objectivec.IObject
	CloseAllConnections()
	ConnectionByStorage() foundation.INSDictionary
	SetConnectionByStorage(value foundation.INSDictionary)
	ConnectionForKey(key objectivec.IObject) objectivec.IObject
	CreateMetadataTable()
	DeleteOldMetadataStore()
	EntryKeysToSetup() foundation.INSSet
	SetEntryKeysToSetup(value foundation.INSSet)
	HandleMetadataVersionChange()
	HandleSchemaMismatchForTable(table objectivec.IObject)
	MetricsToAddForStorageProcessedMetrics(storage objectivec.IObject, metrics objectivec.IObject) objectivec.IObject
	MetricsToUpdateForStorageProcessedMetrics(storage objectivec.IObject, metrics objectivec.IObject) objectivec.IObject
	PersistMetadata()
	SetupArrayTableForEntryKeyWithNameWithConnection(key objectivec.IObject, name objectivec.IObject, connection objectivec.IObject)
	SetupDBConnectionAtPath(path objectivec.IObject) objectivec.IObject
	SetupDBConnections()
	SetupDynamicTableForEntryKeyWithNameWithConnection(key objectivec.IObject, name objectivec.IObject, connection objectivec.IObject)
	SetupFolders()
	SetupTableForEntryKey(key objectivec.IObject)
	SetupTableForEntryKeyWithName(key objectivec.IObject, name objectivec.IObject)
	StorageForConnection(connection objectivec.IObject) int32
	StorageStarted() bool
	SetStorageStarted(value bool)
	UpdateMetadataUpdateMetricsAddMetrics(metadata objectivec.IObject, metrics objectivec.IObject, metrics2 objectivec.IObject)
	UpdateTableTransferDataForKeys(table objectivec.IObject, keys objectivec.IObject) bool
}

// Init initializes the instance.
func (p PPSSQLStorage) Init() PPSSQLStorage {
	rv := objc.SendIfResponds[PPSSQLStorage](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSSQLStorage) Autorelease() PPSSQLStorage {
	rv := objc.SendIfResponds[PPSSQLStorage](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSSQLStorage creates a new PPSSQLStorage instance.
func NewPPSSQLStorage() PPSSQLStorage {
	class := getPPSSQLStorageClass()
	rv := objc.SendIfResponds[PPSSQLStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PPSSQLStorage) BGSQLConnection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("BGSQLConnection"))
	return objectivec.Object{ID: rv}
}
func (p PPSSQLStorage) CESQLConnection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("CESQLConnection"))
	return objectivec.Object{ID: rv}
}
func (p PPSSQLStorage) EPSQLConnection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("EPSQLConnection"))
	return objectivec.Object{ID: rv}
}
func (p PPSSQLStorage) PLSQLConnection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("PLSQLConnection"))
	return objectivec.Object{ID: rv}
}
func (p PPSSQLStorage) PreUnlockEPSQLConnection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("PreUnlockEPSQLConnection"))
	return objectivec.Object{ID: rv}
}
func (p PPSSQLStorage) XCSQLConnection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("XCSQLConnection"))
	return objectivec.Object{ID: rv}
}
func (p PPSSQLStorage) CloseAllConnections() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("closeAllConnections"))
}
func (p PPSSQLStorage) ConnectionForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connectionForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PPSSQLStorage) CreateMetadataTable() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("createMetadataTable"))
}
func (p PPSSQLStorage) DeleteOldMetadataStore() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("deleteOldMetadataStore"))
}
func (p PPSSQLStorage) HandleMetadataVersionChange() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("handleMetadataVersionChange"))
}
func (p PPSSQLStorage) HandleSchemaMismatchForTable(table objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("handleSchemaMismatchForTable:"), table)
}
func (p PPSSQLStorage) MetricsToAddForStorageProcessedMetrics(storage objectivec.IObject, metrics objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("metricsToAddForStorage:processedMetrics:"), storage, metrics)
	return objectivec.Object{ID: rv}
}
func (p PPSSQLStorage) MetricsToUpdateForStorageProcessedMetrics(storage objectivec.IObject, metrics objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("metricsToUpdateForStorage:processedMetrics:"), storage, metrics)
	return objectivec.Object{ID: rv}
}
func (p PPSSQLStorage) PersistMetadata() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("persistMetadata"))
}
func (p PPSSQLStorage) SetupArrayTableForEntryKeyWithNameWithConnection(key objectivec.IObject, name objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupArrayTableForEntryKey:withName:withConnection:"), key, name, connection)
}
func (p PPSSQLStorage) SetupDBConnectionAtPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setupDBConnectionAtPath:"), path)
	return objectivec.Object{ID: rv}
}
func (p PPSSQLStorage) SetupDBConnections() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupDBConnections"))
}
func (p PPSSQLStorage) SetupDynamicTableForEntryKeyWithNameWithConnection(key objectivec.IObject, name objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupDynamicTableForEntryKey:withName:withConnection:"), key, name, connection)
}
func (p PPSSQLStorage) SetupFolders() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupFolders"))
}
func (p PPSSQLStorage) SetupTableForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupTableForEntryKey:"), key)
}
func (p PPSSQLStorage) SetupTableForEntryKeyWithName(key objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupTableForEntryKey:withName:"), key, name)
}
func (p PPSSQLStorage) StorageForConnection(connection objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("storageForConnection:"), connection)
	return rv
}
func (p PPSSQLStorage) UpdateMetadataUpdateMetricsAddMetrics(metadata objectivec.IObject, metrics objectivec.IObject, metrics2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("updateMetadata:updateMetrics:addMetrics:"), metadata, metrics, metrics2)
}
func (p PPSSQLStorage) UpdateTableTransferDataForKeys(table objectivec.IObject, keys objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("updateTable:transferDataForKeys:"), table, keys)
	return rv
}

func (_PPSSQLStorageClass PPSSQLStorageClass) TrimConditionsForBGSQLWithTrimDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSSQLStorageClass.class), objc.Sel("trimConditionsForBGSQLWithTrimDate:"), date)
	return objectivec.Object{ID: rv}
}
func (_PPSSQLStorageClass PPSSQLStorageClass) TrimConditionsForCESQLWithTrimDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSSQLStorageClass.class), objc.Sel("trimConditionsForCESQLWithTrimDate:"), date)
	return objectivec.Object{ID: rv}
}
func (_PPSSQLStorageClass PPSSQLStorageClass) TrimConditionsForEPSQLWithTrimDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSSQLStorageClass.class), objc.Sel("trimConditionsForEPSQLWithTrimDate:"), date)
	return objectivec.Object{ID: rv}
}
func (_PPSSQLStorageClass PPSSQLStorageClass) TrimConditionsForEntryKeyTrimDateCurrDate(key objectivec.IObject, date float64, date2 float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSSQLStorageClass.class), objc.Sel("trimConditionsForEntryKey:trimDate:currDate:"), key, date, date2)
	return objectivec.Object{ID: rv}
}
func (_PPSSQLStorageClass PPSSQLStorageClass) TrimConditionsForPLSQLWithTrimDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSSQLStorageClass.class), objc.Sel("trimConditionsForPLSQLWithTrimDate:"), date)
	return objectivec.Object{ID: rv}
}
func (_PPSSQLStorageClass PPSSQLStorageClass) TrimConditionsForStorageTrimDate(storage int32, date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSSQLStorageClass.class), objc.Sel("trimConditionsForStorage:trimDate:"), storage, date)
	return objectivec.Object{ID: rv}
}
func (_PPSSQLStorageClass PPSSQLStorageClass) TrimConditionsForXCSQLWithTrimDate(date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSSQLStorageClass.class), objc.Sel("trimConditionsForXCSQLWithTrimDate:"), date)
	return objectivec.Object{ID: rv}
}

func (p PPSSQLStorage) ConnectionByStorage() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connectionByStorage"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PPSSQLStorage) SetConnectionByStorage(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConnectionByStorage:"), value)
}
func (p PPSSQLStorage) EntryKeysToSetup() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryKeysToSetup"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (p PPSSQLStorage) SetEntryKeysToSetup(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryKeysToSetup:"), value)
}
func (p PPSSQLStorage) StorageStarted() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("storageStarted"))
	return rv
}
func (p PPSSQLStorage) SetStorageStarted(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStorageStarted:"), value)
}
