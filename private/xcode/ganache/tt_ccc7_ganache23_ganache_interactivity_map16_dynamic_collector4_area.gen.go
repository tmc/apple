// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DynamicCollectorArea] class.
var (
	_DynamicCollectorAreaClass     DynamicCollectorAreaClass
	_DynamicCollectorAreaClassOnce sync.Once
)

func getDynamicCollectorAreaClass() DynamicCollectorAreaClass {
	_DynamicCollectorAreaClassOnce.Do(func() {
		_DynamicCollectorAreaClass = DynamicCollectorAreaClass{class: objc.GetClass("_TtCCC7Ganache23GanacheInteractivityMap16DynamicCollector4Area")}
	})
	return _DynamicCollectorAreaClass
}

// GetDynamicCollectorAreaClass returns the class object for _TtCCC7Ganache23GanacheInteractivityMap16DynamicCollector4Area.
func GetDynamicCollectorAreaClass() DynamicCollectorAreaClass {
	return getDynamicCollectorAreaClass()
}

type DynamicCollectorAreaClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DynamicCollectorAreaClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DynamicCollectorAreaClass) Alloc() DynamicCollectorArea {
	rv := objc.SendIfResponds[DynamicCollectorArea](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DynamicCollectorArea struct {
	objectivec.Object
}

// DynamicCollectorAreaFromID constructs a [DynamicCollectorArea] from an objc.ID.
func DynamicCollectorAreaFromID(id objc.ID) DynamicCollectorArea {
	return DynamicCollectorArea{objectivec.Object{ID: id}}
}

// Ensure DynamicCollectorArea implements IDynamicCollectorArea.
var _ IDynamicCollectorArea = DynamicCollectorArea{}

// An interface definition for the [DynamicCollectorArea] class.
type IDynamicCollectorArea interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DynamicCollectorArea) Autorelease() DynamicCollectorArea {
	rv := objc.SendIfResponds[DynamicCollectorArea](d.ID, objc.Sel("autorelease"))
	return rv
}
