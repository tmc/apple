// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelinePendingOperations] class.
var (
	_GTTimelinePendingOperationsClass     GTTimelinePendingOperationsClass
	_GTTimelinePendingOperationsClassOnce sync.Once
)

func getGTTimelinePendingOperationsClass() GTTimelinePendingOperationsClass {
	_GTTimelinePendingOperationsClassOnce.Do(func() {
		_GTTimelinePendingOperationsClass = GTTimelinePendingOperationsClass{class: objc.GetClass("GTTimeline.PendingOperations")}
	})
	return _GTTimelinePendingOperationsClass
}

// GetGTTimelinePendingOperationsClass returns the class object for GTTimeline.PendingOperations.
func GetGTTimelinePendingOperationsClass() GTTimelinePendingOperationsClass {
	return getGTTimelinePendingOperationsClass()
}

type GTTimelinePendingOperationsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelinePendingOperationsClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelinePendingOperationsClass) Alloc() GTTimelinePendingOperations {
	rv := objc.SendIfResponds[GTTimelinePendingOperations](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelinePendingOperations struct {
	objectivec.Object
}

// GTTimelinePendingOperationsFromID constructs a [GTTimelinePendingOperations] from an objc.ID.
func GTTimelinePendingOperationsFromID(id objc.ID) GTTimelinePendingOperations {
	return GTTimelinePendingOperations{objectivec.Object{ID: id}}
}

// Ensure GTTimelinePendingOperations implements IGTTimelinePendingOperations.
var _ IGTTimelinePendingOperations = GTTimelinePendingOperations{}

// An interface definition for the [GTTimelinePendingOperations] class.
type IGTTimelinePendingOperations interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelinePendingOperations) Autorelease() GTTimelinePendingOperations {
	rv := objc.SendIfResponds[GTTimelinePendingOperations](g.ID, objc.Sel("autorelease"))
	return rv
}
