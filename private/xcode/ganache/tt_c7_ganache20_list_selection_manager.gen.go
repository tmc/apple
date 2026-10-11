// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ListSelectionManager] class.
var (
	_ListSelectionManagerClass     ListSelectionManagerClass
	_ListSelectionManagerClassOnce sync.Once
)

func getListSelectionManagerClass() ListSelectionManagerClass {
	_ListSelectionManagerClassOnce.Do(func() {
		_ListSelectionManagerClass = ListSelectionManagerClass{class: objc.GetClass("_TtC7Ganache20ListSelectionManager")}
	})
	return _ListSelectionManagerClass
}

// GetListSelectionManagerClass returns the class object for _TtC7Ganache20ListSelectionManager.
func GetListSelectionManagerClass() ListSelectionManagerClass {
	return getListSelectionManagerClass()
}

type ListSelectionManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (lc ListSelectionManagerClass) Class() objc.Class {
	return lc.class
}

// Alloc allocates memory for a new instance of the class.
func (lc ListSelectionManagerClass) Alloc() ListSelectionManager {
	rv := objc.SendIfResponds[ListSelectionManager](objc.ID(lc.class), objc.Sel("alloc"))
	return rv
}

type ListSelectionManager struct {
	objectivec.Object
}

// ListSelectionManagerFromID constructs a [ListSelectionManager] from an objc.ID.
func ListSelectionManagerFromID(id objc.ID) ListSelectionManager {
	return ListSelectionManager{objectivec.Object{ID: id}}
}

// NOTE: ListSelectionManager struct embeds objectivec.Object (parent type unavailable) but
// IListSelectionManager embeds the parent interface; skip compile-time assertion.

// An interface definition for the [ListSelectionManager] class.
type IListSelectionManager interface {
	objectivec.IObject
}

// Init initializes the instance.
func (l ListSelectionManager) Init() ListSelectionManager {
	rv := objc.SendIfResponds[ListSelectionManager](l.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (l ListSelectionManager) Autorelease() ListSelectionManager {
	rv := objc.SendIfResponds[ListSelectionManager](l.ID, objc.Sel("autorelease"))
	return rv
}

// NewListSelectionManager creates a new ListSelectionManager instance.
func NewListSelectionManager() ListSelectionManager {
	class := getListSelectionManagerClass()
	rv := objc.SendIfResponds[ListSelectionManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}
