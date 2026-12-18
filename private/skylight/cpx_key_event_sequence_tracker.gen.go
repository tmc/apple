// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CPXKeyEventSequenceTracker] class.
var (
	_CPXKeyEventSequenceTrackerClass     CPXKeyEventSequenceTrackerClass
	_CPXKeyEventSequenceTrackerClassOnce sync.Once
)

func getCPXKeyEventSequenceTrackerClass() CPXKeyEventSequenceTrackerClass {
	_CPXKeyEventSequenceTrackerClassOnce.Do(func() {
		_CPXKeyEventSequenceTrackerClass = CPXKeyEventSequenceTrackerClass{class: objc.GetClass("CPXKeyEventSequenceTracker")}
	})
	return _CPXKeyEventSequenceTrackerClass
}

// GetCPXKeyEventSequenceTrackerClass returns the class object for CPXKeyEventSequenceTracker.
func GetCPXKeyEventSequenceTrackerClass() CPXKeyEventSequenceTrackerClass {
	return getCPXKeyEventSequenceTrackerClass()
}

type CPXKeyEventSequenceTrackerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CPXKeyEventSequenceTrackerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CPXKeyEventSequenceTrackerClass) Alloc() CPXKeyEventSequenceTracker {
	rv := objc.SendIfResponds[CPXKeyEventSequenceTracker](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CPXKeyEventSequenceTracker.Count]
//   - [CPXKeyEventSequenceTracker.DestinationForEventExtras]
//   - [CPXKeyEventSequenceTracker.NoteKeyEventProcessedDestination]
//   - [CPXKeyEventSequenceTracker.InitWithProvider]
type CPXKeyEventSequenceTracker struct {
	objectivec.Object
}

// CPXKeyEventSequenceTrackerFromID constructs a [CPXKeyEventSequenceTracker] from an objc.ID.
func CPXKeyEventSequenceTrackerFromID(id objc.ID) CPXKeyEventSequenceTracker {
	return CPXKeyEventSequenceTracker{objectivec.Object{ID: id}}
}

// Ensure CPXKeyEventSequenceTracker implements ICPXKeyEventSequenceTracker.
var _ ICPXKeyEventSequenceTracker = CPXKeyEventSequenceTracker{}

// An interface definition for the [CPXKeyEventSequenceTracker] class.
//
// # Methods
//
//   - [ICPXKeyEventSequenceTracker.Count]
//   - [ICPXKeyEventSequenceTracker.DestinationForEventExtras]
//   - [ICPXKeyEventSequenceTracker.NoteKeyEventProcessedDestination]
//   - [ICPXKeyEventSequenceTracker.InitWithProvider]
type ICPXKeyEventSequenceTracker interface {
	objectivec.IObject

	// Topic: Methods

	Count() uint64
	DestinationForEventExtras(event *SLSEventRecord, extras *objc.ID) objectivec.IObject
	NoteKeyEventProcessedDestination(processed *SLSEventRecord, destination objectivec.IObject) bool
	InitWithProvider(provider objectivec.IObject) CPXKeyEventSequenceTracker
}

// Init initializes the instance.
func (c CPXKeyEventSequenceTracker) Init() CPXKeyEventSequenceTracker {
	rv := objc.SendIfResponds[CPXKeyEventSequenceTracker](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CPXKeyEventSequenceTracker) Autorelease() CPXKeyEventSequenceTracker {
	rv := objc.SendIfResponds[CPXKeyEventSequenceTracker](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCPXKeyEventSequenceTracker creates a new CPXKeyEventSequenceTracker instance.
func NewCPXKeyEventSequenceTracker() CPXKeyEventSequenceTracker {
	class := getCPXKeyEventSequenceTrackerClass()
	rv := objc.SendIfResponds[CPXKeyEventSequenceTracker](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCPXKeyEventSequenceTrackerWithProvider(provider objectivec.IObject) CPXKeyEventSequenceTracker {
	instance := getCPXKeyEventSequenceTrackerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProvider:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CPXKeyEventSequenceTracker{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProvider:"), provider)
	return CPXKeyEventSequenceTrackerFromID(rv)
}

func (c CPXKeyEventSequenceTracker) Count() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("count"))
	return rv
}
func (c CPXKeyEventSequenceTracker) DestinationForEventExtras(event *SLSEventRecord, extras *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("destinationForEvent:extras:"), unsafe.Pointer(event), unsafe.Pointer(extras))
	return objectivec.Object{ID: rv}
}
func (c CPXKeyEventSequenceTracker) NoteKeyEventProcessedDestination(processed *SLSEventRecord, destination objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("noteKeyEventProcessed:destination:"), unsafe.Pointer(processed), destination)
	return rv
}
func (c CPXKeyEventSequenceTracker) InitWithProvider(provider objectivec.IObject) CPXKeyEventSequenceTracker {
	rv := objc.SendIfResponds[CPXKeyEventSequenceTracker](c.ID, objc.Sel("initWithProvider:"), provider)
	return rv
}
