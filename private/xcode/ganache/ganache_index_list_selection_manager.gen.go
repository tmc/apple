// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheIndexListSelectionManager] class.
var (
	_GanacheIndexListSelectionManagerClass     GanacheIndexListSelectionManagerClass
	_GanacheIndexListSelectionManagerClassOnce sync.Once
)

func getGanacheIndexListSelectionManagerClass() GanacheIndexListSelectionManagerClass {
	_GanacheIndexListSelectionManagerClassOnce.Do(func() {
		_GanacheIndexListSelectionManagerClass = GanacheIndexListSelectionManagerClass{class: objc.GetClass("Ganache.IndexListSelectionManager")}
	})
	return _GanacheIndexListSelectionManagerClass
}

// GetGanacheIndexListSelectionManagerClass returns the class object for Ganache.IndexListSelectionManager.
func GetGanacheIndexListSelectionManagerClass() GanacheIndexListSelectionManagerClass {
	return getGanacheIndexListSelectionManagerClass()
}

type GanacheIndexListSelectionManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheIndexListSelectionManagerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheIndexListSelectionManagerClass) Alloc() GanacheIndexListSelectionManager {
	rv := objc.SendIfResponds[GanacheIndexListSelectionManager](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheIndexListSelectionManager struct {
	objectivec.Object
}

// GanacheIndexListSelectionManagerFromID constructs a [GanacheIndexListSelectionManager] from an objc.ID.
func GanacheIndexListSelectionManagerFromID(id objc.ID) GanacheIndexListSelectionManager {
	return GanacheIndexListSelectionManager{objectivec.Object{ID: id}}
}

// Ensure GanacheIndexListSelectionManager implements IGanacheIndexListSelectionManager.
var _ IGanacheIndexListSelectionManager = GanacheIndexListSelectionManager{}

// An interface definition for the [GanacheIndexListSelectionManager] class.
type IGanacheIndexListSelectionManager interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheIndexListSelectionManager) Autorelease() GanacheIndexListSelectionManager {
	rv := objc.SendIfResponds[GanacheIndexListSelectionManager](g.ID, objc.Sel("autorelease"))
	return rv
}
