// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheListSelectionManager] class.
var (
	_GanacheListSelectionManagerClass     GanacheListSelectionManagerClass
	_GanacheListSelectionManagerClassOnce sync.Once
)

func getGanacheListSelectionManagerClass() GanacheListSelectionManagerClass {
	_GanacheListSelectionManagerClassOnce.Do(func() {
		_GanacheListSelectionManagerClass = GanacheListSelectionManagerClass{class: objc.GetClass("Ganache.ListSelectionManager")}
	})
	return _GanacheListSelectionManagerClass
}

// GetGanacheListSelectionManagerClass returns the class object for Ganache.ListSelectionManager.
func GetGanacheListSelectionManagerClass() GanacheListSelectionManagerClass {
	return getGanacheListSelectionManagerClass()
}

type GanacheListSelectionManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheListSelectionManagerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheListSelectionManagerClass) Alloc() GanacheListSelectionManager {
	rv := objc.SendIfResponds[GanacheListSelectionManager](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheListSelectionManager struct {
	objectivec.Object
}

// GanacheListSelectionManagerFromID constructs a [GanacheListSelectionManager] from an objc.ID.
func GanacheListSelectionManagerFromID(id objc.ID) GanacheListSelectionManager {
	return GanacheListSelectionManager{objectivec.Object{ID: id}}
}

// Ensure GanacheListSelectionManager implements IGanacheListSelectionManager.
var _ IGanacheListSelectionManager = GanacheListSelectionManager{}

// An interface definition for the [GanacheListSelectionManager] class.
type IGanacheListSelectionManager interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheListSelectionManager) Autorelease() GanacheListSelectionManager {
	rv := objc.SendIfResponds[GanacheListSelectionManager](g.ID, objc.Sel("autorelease"))
	return rv
}
