// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLActivityScheduler] class.
var (
	_PLActivitySchedulerClass     PLActivitySchedulerClass
	_PLActivitySchedulerClassOnce sync.Once
)

func getPLActivitySchedulerClass() PLActivitySchedulerClass {
	_PLActivitySchedulerClassOnce.Do(func() {
		_PLActivitySchedulerClass = PLActivitySchedulerClass{class: objc.GetClass("PLActivityScheduler")}
	})
	return _PLActivitySchedulerClass
}

// GetPLActivitySchedulerClass returns the class object for PLActivityScheduler.
func GetPLActivitySchedulerClass() PLActivitySchedulerClass {
	return getPLActivitySchedulerClass()
}

type PLActivitySchedulerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLActivitySchedulerClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLActivitySchedulerClass) Alloc() PLActivityScheduler {
	rv := objc.SendIfResponds[PLActivityScheduler](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLActivityScheduler.Activities]
//   - [PLActivityScheduler.SetActivities]
//   - [PLActivityScheduler.CancelActivityWithIdentifier]
//   - [PLActivityScheduler.LastCompletedDateWithIdentifier]
//   - [PLActivityScheduler.ScheduleActivityWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock]
//   - [PLActivityScheduler.WorkQueue]
//   - [PLActivityScheduler.SetWorkQueue]
type PLActivityScheduler struct {
	objectivec.Object
}

// PLActivitySchedulerFromID constructs a [PLActivityScheduler] from an objc.ID.
func PLActivitySchedulerFromID(id objc.ID) PLActivityScheduler {
	return PLActivityScheduler{objectivec.Object{ID: id}}
}

// Ensure PLActivityScheduler implements IPLActivityScheduler.
var _ IPLActivityScheduler = PLActivityScheduler{}

// An interface definition for the [PLActivityScheduler] class.
//
// # Methods
//
//   - [IPLActivityScheduler.Activities]
//   - [IPLActivityScheduler.SetActivities]
//   - [IPLActivityScheduler.CancelActivityWithIdentifier]
//   - [IPLActivityScheduler.LastCompletedDateWithIdentifier]
//   - [IPLActivityScheduler.ScheduleActivityWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock]
//   - [IPLActivityScheduler.WorkQueue]
//   - [IPLActivityScheduler.SetWorkQueue]
type IPLActivityScheduler interface {
	objectivec.IObject

	// Topic: Methods

	Activities() foundation.INSDictionary
	SetActivities(value foundation.INSDictionary)
	CancelActivityWithIdentifier(identifier objectivec.IObject)
	LastCompletedDateWithIdentifier(identifier objectivec.IObject) objectivec.IObject
	ScheduleActivityWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock(identifier objectivec.IObject, criteria objectivec.IObject, criterion objectivec.IObject, queue objectivec.IObject, block VoidHandler, block2 VoidHandler)
	WorkQueue() objectivec.Object
	SetWorkQueue(value objectivec.Object)
}

// Init initializes the instance.
func (p PLActivityScheduler) Init() PLActivityScheduler {
	rv := objc.SendIfResponds[PLActivityScheduler](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLActivityScheduler) Autorelease() PLActivityScheduler {
	rv := objc.SendIfResponds[PLActivityScheduler](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLActivityScheduler creates a new PLActivityScheduler instance.
func NewPLActivityScheduler() PLActivityScheduler {
	class := getPLActivitySchedulerClass()
	rv := objc.SendIfResponds[PLActivityScheduler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLActivityScheduler) CancelActivityWithIdentifier(identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("cancelActivityWithIdentifier:"), identifier)
}
func (p PLActivityScheduler) LastCompletedDateWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastCompletedDateWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}
func (p PLActivityScheduler) ScheduleActivityWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock(identifier objectivec.IObject, criteria objectivec.IObject, criterion objectivec.IObject, queue objectivec.IObject, block VoidHandler, block2 VoidHandler) {
	_block4, _cleanup4 := NewVoidBlock(block)
	defer _cleanup4()
	_block5, _cleanup5 := NewVoidBlock(block2)
	defer _cleanup5()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("scheduleActivityWithIdentifier:withCriteria:withMustRunCriterion:withQueue:withInterruptBlock:withActivityBlock:"), identifier, criteria, criterion, queue, _block4, _block5)
}

func (_PLActivitySchedulerClass PLActivitySchedulerClass) SharedInstance() PLActivityScheduler {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivitySchedulerClass.class), objc.Sel("sharedInstance"))
	return PLActivitySchedulerFromID(rv)
}

func (p PLActivityScheduler) Activities() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("activities"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLActivityScheduler) SetActivities(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setActivities:"), value)
}
func (p PLActivityScheduler) WorkQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLActivityScheduler) SetWorkQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWorkQueue:"), value)
}

// ScheduleActivityWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlockSync is a synchronous wrapper around [PLActivityScheduler.ScheduleActivityWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLActivityScheduler) ScheduleActivityWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlockSync(ctx context.Context, identifier objectivec.IObject, criteria objectivec.IObject, criterion objectivec.IObject, queue objectivec.IObject, block VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	p.ScheduleActivityWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock(identifier, criteria, criterion, queue, block, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
