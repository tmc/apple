// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTInstrumentsFoundationCoreMLPerfCoordinator] class.
var (
	_DVTInstrumentsFoundationCoreMLPerfCoordinatorClass     DVTInstrumentsFoundationCoreMLPerfCoordinatorClass
	_DVTInstrumentsFoundationCoreMLPerfCoordinatorClassOnce sync.Once
)

func getDVTInstrumentsFoundationCoreMLPerfCoordinatorClass() DVTInstrumentsFoundationCoreMLPerfCoordinatorClass {
	_DVTInstrumentsFoundationCoreMLPerfCoordinatorClassOnce.Do(func() {
		_DVTInstrumentsFoundationCoreMLPerfCoordinatorClass = DVTInstrumentsFoundationCoreMLPerfCoordinatorClass{class: objc.GetClass("DVTInstrumentsFoundation.CoreMLPerfCoordinator")}
	})
	return _DVTInstrumentsFoundationCoreMLPerfCoordinatorClass
}

// GetDVTInstrumentsFoundationCoreMLPerfCoordinatorClass returns the class object for DVTInstrumentsFoundation.CoreMLPerfCoordinator.
func GetDVTInstrumentsFoundationCoreMLPerfCoordinatorClass() DVTInstrumentsFoundationCoreMLPerfCoordinatorClass {
	return getDVTInstrumentsFoundationCoreMLPerfCoordinatorClass()
}

type DVTInstrumentsFoundationCoreMLPerfCoordinatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTInstrumentsFoundationCoreMLPerfCoordinatorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTInstrumentsFoundationCoreMLPerfCoordinatorClass) Alloc() DVTInstrumentsFoundationCoreMLPerfCoordinator {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLPerfCoordinator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DVTInstrumentsFoundationCoreMLPerfCoordinator struct {
	objectivec.Object
}

// DVTInstrumentsFoundationCoreMLPerfCoordinatorFromID constructs a [DVTInstrumentsFoundationCoreMLPerfCoordinator] from an objc.ID.
func DVTInstrumentsFoundationCoreMLPerfCoordinatorFromID(id objc.ID) DVTInstrumentsFoundationCoreMLPerfCoordinator {
	return DVTInstrumentsFoundationCoreMLPerfCoordinator{objectivec.Object{ID: id}}
}

// Ensure DVTInstrumentsFoundationCoreMLPerfCoordinator implements IDVTInstrumentsFoundationCoreMLPerfCoordinator.
var _ IDVTInstrumentsFoundationCoreMLPerfCoordinator = DVTInstrumentsFoundationCoreMLPerfCoordinator{}

// An interface definition for the [DVTInstrumentsFoundationCoreMLPerfCoordinator] class.
type IDVTInstrumentsFoundationCoreMLPerfCoordinator interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTInstrumentsFoundationCoreMLPerfCoordinator) Autorelease() DVTInstrumentsFoundationCoreMLPerfCoordinator {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLPerfCoordinator](d.ID, objc.Sel("autorelease"))
	return rv
}
