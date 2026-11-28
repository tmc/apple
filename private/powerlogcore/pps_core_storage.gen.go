// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSCoreStorage] class.
var (
	_PPSCoreStorageClass     PPSCoreStorageClass
	_PPSCoreStorageClassOnce sync.Once
)

func getPPSCoreStorageClass() PPSCoreStorageClass {
	_PPSCoreStorageClassOnce.Do(func() {
		_PPSCoreStorageClass = PPSCoreStorageClass{class: objc.GetClass("PPSCoreStorage")}
	})
	return _PPSCoreStorageClass
}

// GetPPSCoreStorageClass returns the class object for PPSCoreStorage.
func GetPPSCoreStorageClass() PPSCoreStorageClass {
	return getPPSCoreStorageClass()
}

type PPSCoreStorageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSCoreStorageClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSCoreStorageClass) Alloc() PPSCoreStorage {
	rv := objc.SendIfResponds[PPSCoreStorage](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PPSCoreStorage.FlatStorage]
//   - [PPSCoreStorage.SetFlatStorage]
//   - [PPSCoreStorage.MergePreUnlockDBFiles]
//   - [PPSCoreStorage.SetupEntryObjects]
//   - [PPSCoreStorage.SetupMetadataStorage]
//   - [PPSCoreStorage.SetupStorage]
//   - [PPSCoreStorage.SqlStorage]
//   - [PPSCoreStorage.SetSqlStorage]
//   - [PPSCoreStorage.StartAllStorage]
//   - [PPSCoreStorage.StartStorage]
//   - [PPSCoreStorage.StorageClassForKey]
//   - [PPSCoreStorage.StorageClassForType]
//   - [PPSCoreStorage.StorageMap]
//   - [PPSCoreStorage.SetStorageMap]
type PPSCoreStorage struct {
	objectivec.Object
}

// PPSCoreStorageFromID constructs a [PPSCoreStorage] from an objc.ID.
func PPSCoreStorageFromID(id objc.ID) PPSCoreStorage {
	return PPSCoreStorage{objectivec.Object{ID: id}}
}

// Ensure PPSCoreStorage implements IPPSCoreStorage.
var _ IPPSCoreStorage = PPSCoreStorage{}

// An interface definition for the [PPSCoreStorage] class.
//
// # Methods
//
//   - [IPPSCoreStorage.FlatStorage]
//   - [IPPSCoreStorage.SetFlatStorage]
//   - [IPPSCoreStorage.MergePreUnlockDBFiles]
//   - [IPPSCoreStorage.SetupEntryObjects]
//   - [IPPSCoreStorage.SetupMetadataStorage]
//   - [IPPSCoreStorage.SetupStorage]
//   - [IPPSCoreStorage.SqlStorage]
//   - [IPPSCoreStorage.SetSqlStorage]
//   - [IPPSCoreStorage.StartAllStorage]
//   - [IPPSCoreStorage.StartStorage]
//   - [IPPSCoreStorage.StorageClassForKey]
//   - [IPPSCoreStorage.StorageClassForType]
//   - [IPPSCoreStorage.StorageMap]
//   - [IPPSCoreStorage.SetStorageMap]
type IPPSCoreStorage interface {
	objectivec.IObject

	// Topic: Methods

	FlatStorage() IPPSFlatStorage
	SetFlatStorage(value IPPSFlatStorage)
	MergePreUnlockDBFiles() bool
	SetupEntryObjects()
	SetupMetadataStorage()
	SetupStorage()
	SqlStorage() IPPSSQLStorage
	SetSqlStorage(value IPPSSQLStorage)
	StartAllStorage()
	StartStorage()
	StorageClassForKey(key objectivec.IObject) objectivec.IObject
	StorageClassForType(type_ int32) objectivec.IObject
	StorageMap() foundation.INSDictionary
	SetStorageMap(value foundation.INSDictionary)
}

// Init initializes the instance.
func (p PPSCoreStorage) Init() PPSCoreStorage {
	rv := objc.SendIfResponds[PPSCoreStorage](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSCoreStorage) Autorelease() PPSCoreStorage {
	rv := objc.SendIfResponds[PPSCoreStorage](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSCoreStorage creates a new PPSCoreStorage instance.
func NewPPSCoreStorage() PPSCoreStorage {
	class := getPPSCoreStorageClass()
	rv := objc.SendIfResponds[PPSCoreStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PPSCoreStorage) MergePreUnlockDBFiles() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("mergePreUnlockDBFiles"))
	return rv
}
func (p PPSCoreStorage) SetupEntryObjects() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupEntryObjects"))
}
func (p PPSCoreStorage) SetupMetadataStorage() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupMetadataStorage"))
}
func (p PPSCoreStorage) SetupStorage() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupStorage"))
}
func (p PPSCoreStorage) StartAllStorage() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startAllStorage"))
}
func (p PPSCoreStorage) StartStorage() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startStorage"))
}
func (p PPSCoreStorage) StorageClassForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storageClassForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PPSCoreStorage) StorageClassForType(type_ int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storageClassForType:"), type_)
	return objectivec.Object{ID: rv}
}

func (_PPSCoreStorageClass PPSCoreStorageClass) SharedFlatStorage() PPSCoreStorage {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSCoreStorageClass.class), objc.Sel("sharedFlatStorage"))
	return PPSCoreStorageFromID(rv)
}
func (_PPSCoreStorageClass PPSCoreStorageClass) SharedSQLStorage() PPSCoreStorage {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSCoreStorageClass.class), objc.Sel("sharedSQLStorage"))
	return PPSCoreStorageFromID(rv)
}

func (p PPSCoreStorage) FlatStorage() IPPSFlatStorage {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("flatStorage"))
	return PPSFlatStorageFromID(objc.ID(rv))
}
func (p PPSCoreStorage) SetFlatStorage(value IPPSFlatStorage) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFlatStorage:"), value)
}
func (p PPSCoreStorage) SqlStorage() IPPSSQLStorage {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sqlStorage"))
	return PPSSQLStorageFromID(objc.ID(rv))
}
func (p PPSCoreStorage) SetSqlStorage(value IPPSSQLStorage) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSqlStorage:"), value)
}
func (p PPSCoreStorage) StorageMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("storageMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PPSCoreStorage) SetStorageMap(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStorageMap:"), value)
}
