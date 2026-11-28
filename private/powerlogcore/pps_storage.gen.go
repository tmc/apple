// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSStorage] class.
var (
	_PPSStorageClass     PPSStorageClass
	_PPSStorageClassOnce sync.Once
)

func getPPSStorageClass() PPSStorageClass {
	_PPSStorageClassOnce.Do(func() {
		_PPSStorageClass = PPSStorageClass{class: objc.GetClass("PPSStorage")}
	})
	return _PPSStorageClass
}

// GetPPSStorageClass returns the class object for PPSStorage.
func GetPPSStorageClass() PPSStorageClass {
	return getPPSStorageClass()
}

type PPSStorageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSStorageClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSStorageClass) Alloc() PPSStorage {
	rv := objc.SendIfResponds[PPSStorage](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PPSStorage.SetupMetadataStorage]
//   - [PPSStorage.SetupStorageForEntryKey]
//   - [PPSStorage.StartStorage]
type PPSStorage struct {
	objectivec.Object
}

// PPSStorageFromID constructs a [PPSStorage] from an objc.ID.
func PPSStorageFromID(id objc.ID) PPSStorage {
	return PPSStorage{objectivec.Object{ID: id}}
}

// Ensure PPSStorage implements IPPSStorage.
var _ IPPSStorage = PPSStorage{}

// An interface definition for the [PPSStorage] class.
//
// # Methods
//
//   - [IPPSStorage.SetupMetadataStorage]
//   - [IPPSStorage.SetupStorageForEntryKey]
//   - [IPPSStorage.StartStorage]
type IPPSStorage interface {
	objectivec.IObject

	// Topic: Methods

	SetupMetadataStorage()
	SetupStorageForEntryKey(key objectivec.IObject)
	StartStorage()
}

// Init initializes the instance.
func (p PPSStorage) Init() PPSStorage {
	rv := objc.SendIfResponds[PPSStorage](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSStorage) Autorelease() PPSStorage {
	rv := objc.SendIfResponds[PPSStorage](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSStorage creates a new PPSStorage instance.
func NewPPSStorage() PPSStorage {
	class := getPPSStorageClass()
	rv := objc.SendIfResponds[PPSStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PPSStorage) SetupMetadataStorage() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupMetadataStorage"))
}
func (p PPSStorage) SetupStorageForEntryKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setupStorageForEntryKey:"), key)
}
func (p PPSStorage) StartStorage() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startStorage"))
}
