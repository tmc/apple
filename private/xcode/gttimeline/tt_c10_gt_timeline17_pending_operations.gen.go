// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PendingOperations] class.
var (
	_PendingOperationsClass     PendingOperationsClass
	_PendingOperationsClassOnce sync.Once
)

func getPendingOperationsClass() PendingOperationsClass {
	_PendingOperationsClassOnce.Do(func() {
		_PendingOperationsClass = PendingOperationsClass{class: objc.GetClass("_TtC10GTTimeline17PendingOperations")}
	})
	return _PendingOperationsClass
}

// GetPendingOperationsClass returns the class object for _TtC10GTTimeline17PendingOperations.
func GetPendingOperationsClass() PendingOperationsClass {
	return getPendingOperationsClass()
}

type PendingOperationsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PendingOperationsClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PendingOperationsClass) Alloc() PendingOperations {
	rv := objc.SendIfResponds[PendingOperations](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PendingOperations struct {
	objectivec.Object
}

// PendingOperationsFromID constructs a [PendingOperations] from an objc.ID.
func PendingOperationsFromID(id objc.ID) PendingOperations {
	return PendingOperations{objectivec.Object{ID: id}}
}

// NOTE: PendingOperations struct embeds objectivec.Object (parent type unavailable) but
// IPendingOperations embeds the parent interface; skip compile-time assertion.

// An interface definition for the [PendingOperations] class.
type IPendingOperations interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PendingOperations) Init() PendingOperations {
	rv := objc.SendIfResponds[PendingOperations](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PendingOperations) Autorelease() PendingOperations {
	rv := objc.SendIfResponds[PendingOperations](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPendingOperations creates a new PendingOperations instance.
func NewPendingOperations() PendingOperations {
	class := getPendingOperationsClass()
	rv := objc.SendIfResponds[PendingOperations](objc.ID(class.class), objc.Sel("new"))
	return rv
}
