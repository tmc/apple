// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DynamicCollector] class.
var (
	_DynamicCollectorClass     DynamicCollectorClass
	_DynamicCollectorClassOnce sync.Once
)

func getDynamicCollectorClass() DynamicCollectorClass {
	_DynamicCollectorClassOnce.Do(func() {
		_DynamicCollectorClass = DynamicCollectorClass{class: objc.GetClass("_TtCC7Ganache23GanacheInteractivityMap16DynamicCollector")}
	})
	return _DynamicCollectorClass
}

// GetDynamicCollectorClass returns the class object for _TtCC7Ganache23GanacheInteractivityMap16DynamicCollector.
func GetDynamicCollectorClass() DynamicCollectorClass {
	return getDynamicCollectorClass()
}

type DynamicCollectorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DynamicCollectorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DynamicCollectorClass) Alloc() DynamicCollector {
	rv := objc.SendIfResponds[DynamicCollector](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DynamicCollector struct {
	objectivec.Object
}

// DynamicCollectorFromID constructs a [DynamicCollector] from an objc.ID.
func DynamicCollectorFromID(id objc.ID) DynamicCollector {
	return DynamicCollector{objectivec.Object{ID: id}}
}

// Ensure DynamicCollector implements IDynamicCollector.
var _ IDynamicCollector = DynamicCollector{}

// An interface definition for the [DynamicCollector] class.
type IDynamicCollector interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DynamicCollector) Autorelease() DynamicCollector {
	rv := objc.SendIfResponds[DynamicCollector](d.ID, objc.Sel("autorelease"))
	return rv
}
