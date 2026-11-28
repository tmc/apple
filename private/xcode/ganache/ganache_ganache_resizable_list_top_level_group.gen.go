// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheResizableListTopLevelGroup] class.
var (
	_GanacheGanacheResizableListTopLevelGroupClass     GanacheGanacheResizableListTopLevelGroupClass
	_GanacheGanacheResizableListTopLevelGroupClassOnce sync.Once
)

func getGanacheGanacheResizableListTopLevelGroupClass() GanacheGanacheResizableListTopLevelGroupClass {
	_GanacheGanacheResizableListTopLevelGroupClassOnce.Do(func() {
		_GanacheGanacheResizableListTopLevelGroupClass = GanacheGanacheResizableListTopLevelGroupClass{class: objc.GetClass("Ganache.GanacheResizableListTopLevelGroup")}
	})
	return _GanacheGanacheResizableListTopLevelGroupClass
}

// GetGanacheGanacheResizableListTopLevelGroupClass returns the class object for Ganache.GanacheResizableListTopLevelGroup.
func GetGanacheGanacheResizableListTopLevelGroupClass() GanacheGanacheResizableListTopLevelGroupClass {
	return getGanacheGanacheResizableListTopLevelGroupClass()
}

type GanacheGanacheResizableListTopLevelGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheResizableListTopLevelGroupClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheResizableListTopLevelGroupClass) Alloc() GanacheGanacheResizableListTopLevelGroup {
	rv := objc.SendIfResponds[GanacheGanacheResizableListTopLevelGroup](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheResizableListTopLevelGroup struct {
	objectivec.Object
}

// GanacheGanacheResizableListTopLevelGroupFromID constructs a [GanacheGanacheResizableListTopLevelGroup] from an objc.ID.
func GanacheGanacheResizableListTopLevelGroupFromID(id objc.ID) GanacheGanacheResizableListTopLevelGroup {
	return GanacheGanacheResizableListTopLevelGroup{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheResizableListTopLevelGroup implements IGanacheGanacheResizableListTopLevelGroup.
var _ IGanacheGanacheResizableListTopLevelGroup = GanacheGanacheResizableListTopLevelGroup{}

// An interface definition for the [GanacheGanacheResizableListTopLevelGroup] class.
type IGanacheGanacheResizableListTopLevelGroup interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheResizableListTopLevelGroup) Autorelease() GanacheGanacheResizableListTopLevelGroup {
	rv := objc.SendIfResponds[GanacheGanacheResizableListTopLevelGroup](g.ID, objc.Sel("autorelease"))
	return rv
}
