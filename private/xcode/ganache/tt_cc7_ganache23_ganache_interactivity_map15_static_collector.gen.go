// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [StaticCollector] class.
var (
	_StaticCollectorClass     StaticCollectorClass
	_StaticCollectorClassOnce sync.Once
)

func getStaticCollectorClass() StaticCollectorClass {
	_StaticCollectorClassOnce.Do(func() {
		_StaticCollectorClass = StaticCollectorClass{class: objc.GetClass("_TtCC7Ganache23GanacheInteractivityMap15StaticCollector")}
	})
	return _StaticCollectorClass
}

// GetStaticCollectorClass returns the class object for _TtCC7Ganache23GanacheInteractivityMap15StaticCollector.
func GetStaticCollectorClass() StaticCollectorClass {
	return getStaticCollectorClass()
}

type StaticCollectorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc StaticCollectorClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc StaticCollectorClass) Alloc() StaticCollector {
	rv := objc.SendIfResponds[StaticCollector](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type StaticCollector struct {
	objectivec.Object
}

// StaticCollectorFromID constructs a [StaticCollector] from an objc.ID.
func StaticCollectorFromID(id objc.ID) StaticCollector {
	return StaticCollector{objectivec.Object{ID: id}}
}

// Ensure StaticCollector implements IStaticCollector.
var _ IStaticCollector = StaticCollector{}

// An interface definition for the [StaticCollector] class.
type IStaticCollector interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (s StaticCollector) Autorelease() StaticCollector {
	rv := objc.SendIfResponds[StaticCollector](s.ID, objc.Sel("autorelease"))
	return rv
}
