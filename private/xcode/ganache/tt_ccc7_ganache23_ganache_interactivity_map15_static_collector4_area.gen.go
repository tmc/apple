// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [StaticCollectorArea] class.
var (
	_StaticCollectorAreaClass     StaticCollectorAreaClass
	_StaticCollectorAreaClassOnce sync.Once
)

func getStaticCollectorAreaClass() StaticCollectorAreaClass {
	_StaticCollectorAreaClassOnce.Do(func() {
		_StaticCollectorAreaClass = StaticCollectorAreaClass{class: objc.GetClass("_TtCCC7Ganache23GanacheInteractivityMap15StaticCollector4Area")}
	})
	return _StaticCollectorAreaClass
}

// GetStaticCollectorAreaClass returns the class object for _TtCCC7Ganache23GanacheInteractivityMap15StaticCollector4Area.
func GetStaticCollectorAreaClass() StaticCollectorAreaClass {
	return getStaticCollectorAreaClass()
}

type StaticCollectorAreaClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc StaticCollectorAreaClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc StaticCollectorAreaClass) Alloc() StaticCollectorArea {
	rv := objc.SendIfResponds[StaticCollectorArea](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type StaticCollectorArea struct {
	objectivec.Object
}

// StaticCollectorAreaFromID constructs a [StaticCollectorArea] from an objc.ID.
func StaticCollectorAreaFromID(id objc.ID) StaticCollectorArea {
	return StaticCollectorArea{objectivec.Object{ID: id}}
}

// Ensure StaticCollectorArea implements IStaticCollectorArea.
var _ IStaticCollectorArea = StaticCollectorArea{}

// An interface definition for the [StaticCollectorArea] class.
type IStaticCollectorArea interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (s StaticCollectorArea) Autorelease() StaticCollectorArea {
	rv := objc.SendIfResponds[StaticCollectorArea](s.ID, objc.Sel("autorelease"))
	return rv
}
