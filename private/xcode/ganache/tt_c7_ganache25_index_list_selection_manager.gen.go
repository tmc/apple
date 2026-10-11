// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [IndexListSelectionManager] class.
var (
	_IndexListSelectionManagerClass     IndexListSelectionManagerClass
	_IndexListSelectionManagerClassOnce sync.Once
)

func getIndexListSelectionManagerClass() IndexListSelectionManagerClass {
	_IndexListSelectionManagerClassOnce.Do(func() {
		_IndexListSelectionManagerClass = IndexListSelectionManagerClass{class: objc.GetClass("_TtC7Ganache25IndexListSelectionManager")}
	})
	return _IndexListSelectionManagerClass
}

// GetIndexListSelectionManagerClass returns the class object for _TtC7Ganache25IndexListSelectionManager.
func GetIndexListSelectionManagerClass() IndexListSelectionManagerClass {
	return getIndexListSelectionManagerClass()
}

type IndexListSelectionManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ic IndexListSelectionManagerClass) Class() objc.Class {
	return ic.class
}

// Alloc allocates memory for a new instance of the class.
func (ic IndexListSelectionManagerClass) Alloc() IndexListSelectionManager {
	rv := objc.SendIfResponds[IndexListSelectionManager](objc.ID(ic.class), objc.Sel("alloc"))
	return rv
}

type IndexListSelectionManager struct {
	objectivec.Object
}

// IndexListSelectionManagerFromID constructs a [IndexListSelectionManager] from an objc.ID.
func IndexListSelectionManagerFromID(id objc.ID) IndexListSelectionManager {
	return IndexListSelectionManager{objectivec.Object{ID: id}}
}

// NOTE: IndexListSelectionManager struct embeds objectivec.Object (parent type unavailable) but
// IIndexListSelectionManager embeds the parent interface; skip compile-time assertion.

// An interface definition for the [IndexListSelectionManager] class.
type IIndexListSelectionManager interface {
	objectivec.IObject
}

// Init initializes the instance.
func (i IndexListSelectionManager) Init() IndexListSelectionManager {
	rv := objc.SendIfResponds[IndexListSelectionManager](i.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (i IndexListSelectionManager) Autorelease() IndexListSelectionManager {
	rv := objc.SendIfResponds[IndexListSelectionManager](i.ID, objc.Sel("autorelease"))
	return rv
}

// NewIndexListSelectionManager creates a new IndexListSelectionManager instance.
func NewIndexListSelectionManager() IndexListSelectionManager {
	class := getIndexListSelectionManagerClass()
	rv := objc.SendIfResponds[IndexListSelectionManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}
