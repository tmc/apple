// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [UncheckedSendableDispatchSourceUserDataAdd] class.
var (
	_UncheckedSendableDispatchSourceUserDataAddClass     UncheckedSendableDispatchSourceUserDataAddClass
	_UncheckedSendableDispatchSourceUserDataAddClassOnce sync.Once
)

func getUncheckedSendableDispatchSourceUserDataAddClass() UncheckedSendableDispatchSourceUserDataAddClass {
	_UncheckedSendableDispatchSourceUserDataAddClassOnce.Do(func() {
		_UncheckedSendableDispatchSourceUserDataAddClass = UncheckedSendableDispatchSourceUserDataAddClass{class: objc.GetClass("_TtC7Ganache42UncheckedSendableDispatchSourceUserDataAdd")}
	})
	return _UncheckedSendableDispatchSourceUserDataAddClass
}

// GetUncheckedSendableDispatchSourceUserDataAddClass returns the class object for _TtC7Ganache42UncheckedSendableDispatchSourceUserDataAdd.
func GetUncheckedSendableDispatchSourceUserDataAddClass() UncheckedSendableDispatchSourceUserDataAddClass {
	return getUncheckedSendableDispatchSourceUserDataAddClass()
}

type UncheckedSendableDispatchSourceUserDataAddClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (uc UncheckedSendableDispatchSourceUserDataAddClass) Class() objc.Class {
	return uc.class
}

// Alloc allocates memory for a new instance of the class.
func (uc UncheckedSendableDispatchSourceUserDataAddClass) Alloc() UncheckedSendableDispatchSourceUserDataAdd {
	rv := objc.SendIfResponds[UncheckedSendableDispatchSourceUserDataAdd](objc.ID(uc.class), objc.Sel("alloc"))
	return rv
}

type UncheckedSendableDispatchSourceUserDataAdd struct {
	objectivec.Object
}

// UncheckedSendableDispatchSourceUserDataAddFromID constructs a [UncheckedSendableDispatchSourceUserDataAdd] from an objc.ID.
func UncheckedSendableDispatchSourceUserDataAddFromID(id objc.ID) UncheckedSendableDispatchSourceUserDataAdd {
	return UncheckedSendableDispatchSourceUserDataAdd{objectivec.Object{ID: id}}
}

// NOTE: UncheckedSendableDispatchSourceUserDataAdd struct embeds objectivec.Object (parent type unavailable) but
// IUncheckedSendableDispatchSourceUserDataAdd embeds the parent interface; skip compile-time assertion.

// An interface definition for the [UncheckedSendableDispatchSourceUserDataAdd] class.
type IUncheckedSendableDispatchSourceUserDataAdd interface {
	objectivec.IObject
}

// Init initializes the instance.
func (u UncheckedSendableDispatchSourceUserDataAdd) Init() UncheckedSendableDispatchSourceUserDataAdd {
	rv := objc.SendIfResponds[UncheckedSendableDispatchSourceUserDataAdd](u.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (u UncheckedSendableDispatchSourceUserDataAdd) Autorelease() UncheckedSendableDispatchSourceUserDataAdd {
	rv := objc.SendIfResponds[UncheckedSendableDispatchSourceUserDataAdd](u.ID, objc.Sel("autorelease"))
	return rv
}

// NewUncheckedSendableDispatchSourceUserDataAdd creates a new UncheckedSendableDispatchSourceUserDataAdd instance.
func NewUncheckedSendableDispatchSourceUserDataAdd() UncheckedSendableDispatchSourceUserDataAdd {
	class := getUncheckedSendableDispatchSourceUserDataAddClass()
	rv := objc.SendIfResponds[UncheckedSendableDispatchSourceUserDataAdd](objc.ID(class.class), objc.Sel("new"))
	return rv
}
