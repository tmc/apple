// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [PPSFlatStorage] class.
var (
	_PPSFlatStorageClass     PPSFlatStorageClass
	_PPSFlatStorageClassOnce sync.Once
)

func getPPSFlatStorageClass() PPSFlatStorageClass {
	_PPSFlatStorageClassOnce.Do(func() {
		_PPSFlatStorageClass = PPSFlatStorageClass{class: objc.GetClass("PPSFlatStorage")}
	})
	return _PPSFlatStorageClass
}

// GetPPSFlatStorageClass returns the class object for PPSFlatStorage.
func GetPPSFlatStorageClass() PPSFlatStorageClass {
	return getPPSFlatStorageClass()
}

type PPSFlatStorageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSFlatStorageClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSFlatStorageClass) Alloc() PPSFlatStorage {
	rv := objc.SendIfResponds[PPSFlatStorage](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PPSFlatStorage struct {
	PPSStorage
}

// PPSFlatStorageFromID constructs a [PPSFlatStorage] from an objc.ID.
func PPSFlatStorageFromID(id objc.ID) PPSFlatStorage {
	return PPSFlatStorage{PPSStorage: PPSStorageFromID(id)}
}

// Ensure PPSFlatStorage implements IPPSFlatStorage.
var _ IPPSFlatStorage = PPSFlatStorage{}

// An interface definition for the [PPSFlatStorage] class.
type IPPSFlatStorage interface {
	IPPSStorage
}

// Init initializes the instance.
func (p PPSFlatStorage) Init() PPSFlatStorage {
	rv := objc.SendIfResponds[PPSFlatStorage](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSFlatStorage) Autorelease() PPSFlatStorage {
	rv := objc.SendIfResponds[PPSFlatStorage](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSFlatStorage creates a new PPSFlatStorage instance.
func NewPPSFlatStorage() PPSFlatStorage {
	class := getPPSFlatStorageClass()
	rv := objc.SendIfResponds[PPSFlatStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}
