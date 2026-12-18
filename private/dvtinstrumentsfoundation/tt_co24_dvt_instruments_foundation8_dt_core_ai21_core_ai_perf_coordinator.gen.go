// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreAIPerfCoordinator] class.
var (
	_CoreAIPerfCoordinatorClass     CoreAIPerfCoordinatorClass
	_CoreAIPerfCoordinatorClassOnce sync.Once
)

func getCoreAIPerfCoordinatorClass() CoreAIPerfCoordinatorClass {
	_CoreAIPerfCoordinatorClassOnce.Do(func() {
		_CoreAIPerfCoordinatorClass = CoreAIPerfCoordinatorClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreAI21CoreAIPerfCoordinator")}
	})
	return _CoreAIPerfCoordinatorClass
}

// GetCoreAIPerfCoordinatorClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreAI21CoreAIPerfCoordinator.
func GetCoreAIPerfCoordinatorClass() CoreAIPerfCoordinatorClass {
	return getCoreAIPerfCoordinatorClass()
}

type CoreAIPerfCoordinatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CoreAIPerfCoordinatorClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CoreAIPerfCoordinatorClass) Alloc() CoreAIPerfCoordinator {
	rv := objc.SendIfResponds[CoreAIPerfCoordinator](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CoreAIPerfCoordinator struct {
	objectivec.Object
}

// CoreAIPerfCoordinatorFromID constructs a [CoreAIPerfCoordinator] from an objc.ID.
func CoreAIPerfCoordinatorFromID(id objc.ID) CoreAIPerfCoordinator {
	return CoreAIPerfCoordinator{objectivec.Object{ID: id}}
}

// Ensure CoreAIPerfCoordinator implements ICoreAIPerfCoordinator.
var _ ICoreAIPerfCoordinator = CoreAIPerfCoordinator{}

// An interface definition for the [CoreAIPerfCoordinator] class.
type ICoreAIPerfCoordinator interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CoreAIPerfCoordinator) Autorelease() CoreAIPerfCoordinator {
	rv := objc.SendIfResponds[CoreAIPerfCoordinator](c.ID, objc.Sel("autorelease"))
	return rv
}
