// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheUncheckedSendableDispatchSourceUserDataAdd] class.
var (
	_GanacheUncheckedSendableDispatchSourceUserDataAddClass     GanacheUncheckedSendableDispatchSourceUserDataAddClass
	_GanacheUncheckedSendableDispatchSourceUserDataAddClassOnce sync.Once
)

func getGanacheUncheckedSendableDispatchSourceUserDataAddClass() GanacheUncheckedSendableDispatchSourceUserDataAddClass {
	_GanacheUncheckedSendableDispatchSourceUserDataAddClassOnce.Do(func() {
		_GanacheUncheckedSendableDispatchSourceUserDataAddClass = GanacheUncheckedSendableDispatchSourceUserDataAddClass{class: objc.GetClass("Ganache.UncheckedSendableDispatchSourceUserDataAdd")}
	})
	return _GanacheUncheckedSendableDispatchSourceUserDataAddClass
}

// GetGanacheUncheckedSendableDispatchSourceUserDataAddClass returns the class object for Ganache.UncheckedSendableDispatchSourceUserDataAdd.
func GetGanacheUncheckedSendableDispatchSourceUserDataAddClass() GanacheUncheckedSendableDispatchSourceUserDataAddClass {
	return getGanacheUncheckedSendableDispatchSourceUserDataAddClass()
}

type GanacheUncheckedSendableDispatchSourceUserDataAddClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheUncheckedSendableDispatchSourceUserDataAddClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheUncheckedSendableDispatchSourceUserDataAddClass) Alloc() GanacheUncheckedSendableDispatchSourceUserDataAdd {
	rv := objc.SendIfResponds[GanacheUncheckedSendableDispatchSourceUserDataAdd](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheUncheckedSendableDispatchSourceUserDataAdd struct {
	objectivec.Object
}

// GanacheUncheckedSendableDispatchSourceUserDataAddFromID constructs a [GanacheUncheckedSendableDispatchSourceUserDataAdd] from an objc.ID.
func GanacheUncheckedSendableDispatchSourceUserDataAddFromID(id objc.ID) GanacheUncheckedSendableDispatchSourceUserDataAdd {
	return GanacheUncheckedSendableDispatchSourceUserDataAdd{objectivec.Object{ID: id}}
}

// Ensure GanacheUncheckedSendableDispatchSourceUserDataAdd implements IGanacheUncheckedSendableDispatchSourceUserDataAdd.
var _ IGanacheUncheckedSendableDispatchSourceUserDataAdd = GanacheUncheckedSendableDispatchSourceUserDataAdd{}

// An interface definition for the [GanacheUncheckedSendableDispatchSourceUserDataAdd] class.
type IGanacheUncheckedSendableDispatchSourceUserDataAdd interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheUncheckedSendableDispatchSourceUserDataAdd) Autorelease() GanacheUncheckedSendableDispatchSourceUserDataAdd {
	rv := objc.SendIfResponds[GanacheUncheckedSendableDispatchSourceUserDataAdd](g.ID, objc.Sel("autorelease"))
	return rv
}
