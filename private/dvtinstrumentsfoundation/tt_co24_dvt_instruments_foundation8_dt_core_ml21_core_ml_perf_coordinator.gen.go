// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLPerfCoordinator] class.
var (
	_CoreMLPerfCoordinatorClass     CoreMLPerfCoordinatorClass
	_CoreMLPerfCoordinatorClassOnce sync.Once
)

func getCoreMLPerfCoordinatorClass() CoreMLPerfCoordinatorClass {
	_CoreMLPerfCoordinatorClassOnce.Do(func() {
		_CoreMLPerfCoordinatorClass = CoreMLPerfCoordinatorClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreML21CoreMLPerfCoordinator")}
	})
	return _CoreMLPerfCoordinatorClass
}

// GetCoreMLPerfCoordinatorClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreML21CoreMLPerfCoordinator.
func GetCoreMLPerfCoordinatorClass() CoreMLPerfCoordinatorClass {
	return getCoreMLPerfCoordinatorClass()
}

type CoreMLPerfCoordinatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CoreMLPerfCoordinatorClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CoreMLPerfCoordinatorClass) Alloc() CoreMLPerfCoordinator {
	rv := objc.SendIfResponds[CoreMLPerfCoordinator](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CoreMLPerfCoordinator struct {
	objectivec.Object
}

// CoreMLPerfCoordinatorFromID constructs a [CoreMLPerfCoordinator] from an objc.ID.
func CoreMLPerfCoordinatorFromID(id objc.ID) CoreMLPerfCoordinator {
	return CoreMLPerfCoordinator{objectivec.Object{ID: id}}
}

// Ensure CoreMLPerfCoordinator implements ICoreMLPerfCoordinator.
var _ ICoreMLPerfCoordinator = CoreMLPerfCoordinator{}

// An interface definition for the [CoreMLPerfCoordinator] class.
type ICoreMLPerfCoordinator interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLPerfCoordinator) Autorelease() CoreMLPerfCoordinator {
	rv := objc.SendIfResponds[CoreMLPerfCoordinator](c.ID, objc.Sel("autorelease"))
	return rv
}
