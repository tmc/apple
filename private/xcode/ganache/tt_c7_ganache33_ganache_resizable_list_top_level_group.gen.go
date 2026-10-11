// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheResizableListTopLevelGroup] class.
var (
	_GanacheResizableListTopLevelGroupClass     GanacheResizableListTopLevelGroupClass
	_GanacheResizableListTopLevelGroupClassOnce sync.Once
)

func getGanacheResizableListTopLevelGroupClass() GanacheResizableListTopLevelGroupClass {
	_GanacheResizableListTopLevelGroupClassOnce.Do(func() {
		_GanacheResizableListTopLevelGroupClass = GanacheResizableListTopLevelGroupClass{class: objc.GetClass("_TtC7Ganache33GanacheResizableListTopLevelGroup")}
	})
	return _GanacheResizableListTopLevelGroupClass
}

// GetGanacheResizableListTopLevelGroupClass returns the class object for _TtC7Ganache33GanacheResizableListTopLevelGroup.
func GetGanacheResizableListTopLevelGroupClass() GanacheResizableListTopLevelGroupClass {
	return getGanacheResizableListTopLevelGroupClass()
}

type GanacheResizableListTopLevelGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheResizableListTopLevelGroupClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheResizableListTopLevelGroupClass) Alloc() GanacheResizableListTopLevelGroup {
	rv := objc.SendIfResponds[GanacheResizableListTopLevelGroup](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheResizableListTopLevelGroup struct {
	objectivec.Object
}

// GanacheResizableListTopLevelGroupFromID constructs a [GanacheResizableListTopLevelGroup] from an objc.ID.
func GanacheResizableListTopLevelGroupFromID(id objc.ID) GanacheResizableListTopLevelGroup {
	return GanacheResizableListTopLevelGroup{objectivec.Object{ID: id}}
}

// NOTE: GanacheResizableListTopLevelGroup struct embeds objectivec.Object (parent type unavailable) but
// IGanacheResizableListTopLevelGroup embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheResizableListTopLevelGroup] class.
type IGanacheResizableListTopLevelGroup interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheResizableListTopLevelGroup) Init() GanacheResizableListTopLevelGroup {
	rv := objc.SendIfResponds[GanacheResizableListTopLevelGroup](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheResizableListTopLevelGroup) Autorelease() GanacheResizableListTopLevelGroup {
	rv := objc.SendIfResponds[GanacheResizableListTopLevelGroup](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheResizableListTopLevelGroup creates a new GanacheResizableListTopLevelGroup instance.
func NewGanacheResizableListTopLevelGroup() GanacheResizableListTopLevelGroup {
	class := getGanacheResizableListTopLevelGroupClass()
	rv := objc.SendIfResponds[GanacheResizableListTopLevelGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}
