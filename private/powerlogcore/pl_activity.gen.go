// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLActivity] class.
var (
	_PLActivityClass     PLActivityClass
	_PLActivityClassOnce sync.Once
)

func getPLActivityClass() PLActivityClass {
	_PLActivityClassOnce.Do(func() {
		_PLActivityClass = PLActivityClass{class: objc.GetClass("PLActivity")}
	})
	return _PLActivityClass
}

// GetPLActivityClass returns the class object for PLActivity.
func GetPLActivityClass() PLActivityClass {
	return getPLActivityClass()
}

type PLActivityClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLActivityClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLActivityClass) Alloc() PLActivity {
	rv := objc.SendIfResponds[PLActivity](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLActivity.ActivityEntry]
//   - [PLActivity.SetActivityEntry]
//   - [PLActivity.AllCriteriaSatisfied]
//   - [PLActivity.Criteria]
//   - [PLActivity.SetCriteria]
//   - [PLActivity.CriteriaString]
//   - [PLActivity.DidChangeCriterion]
//   - [PLActivity.Disable]
//   - [PLActivity.Enable]
//   - [PLActivity.Enabled]
//   - [PLActivity.SetEnabled]
//   - [PLActivity.EnumerateCriteriaWithBlock]
//   - [PLActivity.Identifier]
//   - [PLActivity.InterruptActivity]
//   - [PLActivity.LastCompletedDate]
//   - [PLActivity.SetLastCompletedDate]
//   - [PLActivity.LogEntry]
//   - [PLActivity.MustRunCriterion]
//   - [PLActivity.SetMustRunCriterion]
//   - [PLActivity.MustRunCriterionSatisfied]
//   - [PLActivity.MustRunCriterionString]
//   - [PLActivity.Queue]
//   - [PLActivity.SetQueue]
//   - [PLActivity.RunActivity]
//   - [PLActivity.SetActivityBlock]
//   - [PLActivity.SetInterruptBlock]
//   - [PLActivity.State]
//   - [PLActivity.SetState]
//   - [PLActivity.SyncWithDB]
//   - [PLActivity.InitWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock]
//   - [PLActivity.DebugDescription]
//   - [PLActivity.Description]
//   - [PLActivity.Hash]
//   - [PLActivity.Superclass]
type PLActivity struct {
	objectivec.Object
}

// PLActivityFromID constructs a [PLActivity] from an objc.ID.
func PLActivityFromID(id objc.ID) PLActivity {
	return PLActivity{objectivec.Object{ID: id}}
}

// Ensure PLActivity implements IPLActivity.
var _ IPLActivity = PLActivity{}

// An interface definition for the [PLActivity] class.
//
// # Methods
//
//   - [IPLActivity.ActivityEntry]
//   - [IPLActivity.SetActivityEntry]
//   - [IPLActivity.AllCriteriaSatisfied]
//   - [IPLActivity.Criteria]
//   - [IPLActivity.SetCriteria]
//   - [IPLActivity.CriteriaString]
//   - [IPLActivity.DidChangeCriterion]
//   - [IPLActivity.Disable]
//   - [IPLActivity.Enable]
//   - [IPLActivity.Enabled]
//   - [IPLActivity.SetEnabled]
//   - [IPLActivity.EnumerateCriteriaWithBlock]
//   - [IPLActivity.Identifier]
//   - [IPLActivity.InterruptActivity]
//   - [IPLActivity.LastCompletedDate]
//   - [IPLActivity.SetLastCompletedDate]
//   - [IPLActivity.LogEntry]
//   - [IPLActivity.MustRunCriterion]
//   - [IPLActivity.SetMustRunCriterion]
//   - [IPLActivity.MustRunCriterionSatisfied]
//   - [IPLActivity.MustRunCriterionString]
//   - [IPLActivity.Queue]
//   - [IPLActivity.SetQueue]
//   - [IPLActivity.RunActivity]
//   - [IPLActivity.SetActivityBlock]
//   - [IPLActivity.SetInterruptBlock]
//   - [IPLActivity.State]
//   - [IPLActivity.SetState]
//   - [IPLActivity.SyncWithDB]
//   - [IPLActivity.InitWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock]
//   - [IPLActivity.DebugDescription]
//   - [IPLActivity.Description]
//   - [IPLActivity.Hash]
//   - [IPLActivity.Superclass]
type IPLActivity interface {
	objectivec.IObject

	// Topic: Methods

	ActivityEntry() IPLEntry
	SetActivityEntry(value IPLEntry)
	AllCriteriaSatisfied() bool
	Criteria() foundation.INSArray
	SetCriteria(value foundation.INSArray)
	CriteriaString() objectivec.IObject
	DidChangeCriterion(criterion objectivec.IObject)
	Disable()
	Enable()
	Enabled() bool
	SetEnabled(value bool)
	EnumerateCriteriaWithBlock(block VoidHandler)
	Identifier() string
	InterruptActivity()
	LastCompletedDate() foundation.NSDate
	SetLastCompletedDate(value foundation.NSDate)
	LogEntry()
	MustRunCriterion() IPLActivityCriterion
	SetMustRunCriterion(value IPLActivityCriterion)
	MustRunCriterionSatisfied() bool
	MustRunCriterionString() objectivec.IObject
	Queue() objectivec.Object
	SetQueue(value objectivec.Object)
	RunActivity()
	SetActivityBlock(block VoidHandler)
	SetInterruptBlock(block VoidHandler)
	State() int64
	SetState(value int64)
	SyncWithDB()
	InitWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock(identifier objectivec.IObject, criteria objectivec.IObject, criterion objectivec.IObject, queue objectivec.IObject, block VoidHandler, block2 VoidHandler) PLActivity
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (p PLActivity) Init() PLActivity {
	rv := objc.SendIfResponds[PLActivity](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLActivity) Autorelease() PLActivity {
	rv := objc.SendIfResponds[PLActivity](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLActivity creates a new PLActivity instance.
func NewPLActivity() PLActivity {
	class := getPLActivityClass()
	rv := objc.SendIfResponds[PLActivity](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLActivity) AllCriteriaSatisfied() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("allCriteriaSatisfied"))
	return rv
}
func (p PLActivity) CriteriaString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("criteriaString"))
	return objectivec.Object{ID: rv}
}
func (p PLActivity) DidChangeCriterion(criterion objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("didChangeCriterion:"), criterion)
}
func (p PLActivity) Disable() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("disable"))
}
func (p PLActivity) Enable() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("enable"))
}
func (p PLActivity) EnumerateCriteriaWithBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("enumerateCriteriaWithBlock:"), _block0)
}
func (p PLActivity) InterruptActivity() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("interruptActivity"))
}
func (p PLActivity) LogEntry() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("logEntry"))
}
func (p PLActivity) MustRunCriterionSatisfied() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("mustRunCriterionSatisfied"))
	return rv
}
func (p PLActivity) MustRunCriterionString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("mustRunCriterionString"))
	return objectivec.Object{ID: rv}
}
func (p PLActivity) RunActivity() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("runActivity"))
}

var _plactivity_setactivityblock_p0_key byte

func (p PLActivity) SetActivityBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setActivityBlock:"), _block0)
}

var _plactivity_setinterruptblock_p0_key byte

func (p PLActivity) SetInterruptBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInterruptBlock:"), _block0)
}
func (p PLActivity) SyncWithDB() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("syncWithDB"))
}
func (p PLActivity) InitWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock(identifier objectivec.IObject, criteria objectivec.IObject, criterion objectivec.IObject, queue objectivec.IObject, block VoidHandler, block2 VoidHandler) PLActivity {
	_block4, _ := NewVoidBlock(block)
	_block5, _ := NewVoidBlock(block2)
	rv := objc.SendIfResponds[PLActivity](p.ID, objc.Sel("initWithIdentifier:withCriteria:withMustRunCriterion:withQueue:withInterruptBlock:withActivityBlock:"), identifier, criteria, criterion, queue, _block4, _block5)
	return rv
}

func (_PLActivityClass PLActivityClass) ActivityEntryKey() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityClass.class), objc.Sel("activityEntryKey"))
	return objectivec.Object{ID: rv}
}
func (_PLActivityClass PLActivityClass) ActivityStatesEntryKey() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityClass.class), objc.Sel("activityStatesEntryKey"))
	return objectivec.Object{ID: rv}
}
func (_PLActivityClass PLActivityClass) WorkQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityClass.class), objc.Sel("workQueue"))
	return objectivec.Object{ID: rv}
}

func (p PLActivity) ActivityEntry() IPLEntry {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("activityEntry"))
	return PLEntryFromID(objc.ID(rv))
}
func (p PLActivity) SetActivityEntry(value IPLEntry) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setActivityEntry:"), value)
}
func (p PLActivity) Criteria() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("criteria"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLActivity) SetCriteria(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCriteria:"), value)
}
func (p PLActivity) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLActivity) Description() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLActivity) Enabled() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("enabled"))
	return rv
}
func (p PLActivity) SetEnabled(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEnabled:"), value)
}
func (p PLActivity) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("hash"))
	return rv
}
func (p PLActivity) Identifier() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("identifier"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLActivity) LastCompletedDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastCompletedDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLActivity) SetLastCompletedDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastCompletedDate:"), value)
}
func (p PLActivity) MustRunCriterion() IPLActivityCriterion {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("mustRunCriterion"))
	return PLActivityCriterionFromID(objc.ID(rv))
}
func (p PLActivity) SetMustRunCriterion(value IPLActivityCriterion) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMustRunCriterion:"), value)
}
func (p PLActivity) Queue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("queue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLActivity) SetQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setQueue:"), value)
}
func (p PLActivity) State() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("state"))
	return rv
}
func (p PLActivity) SetState(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setState:"), value)
}
func (p PLActivity) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](p.ID, objc.Sel("superclass"))
	return rv
}

// EnumerateCriteriaWithBlockSync is a synchronous wrapper around [PLActivity.EnumerateCriteriaWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLActivity) EnumerateCriteriaWithBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	p.EnumerateCriteriaWithBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetActivityBlockSync is a synchronous wrapper around [PLActivity.SetActivityBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLActivity) SetActivityBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	p.SetActivityBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetInterruptBlockSync is a synchronous wrapper around [PLActivity.SetInterruptBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLActivity) SetInterruptBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	p.SetInterruptBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlockSync is a synchronous wrapper around [PLActivity.InitWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLActivity) InitWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlockSync(ctx context.Context, identifier objectivec.IObject, criteria objectivec.IObject, criterion objectivec.IObject, queue objectivec.IObject, block VoidHandler) error {
	done := make(chan struct{}, 1)
	p.InitWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock(identifier, criteria, criterion, queue, block, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
