// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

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
//   - [PLActivity.Disable]
//   - [PLActivity.Enable]
//   - [PLActivity.InterruptActivity]
//   - [PLActivity.MustRunCriterionString]
//   - [PLActivity.EnumerateCriteriaWithBlock]
//   - [PLActivity.DidChangeCriterion]
//   - [PLActivity.SyncWithDB]
//   - [PLActivity.CriteriaString]
//   - [PLActivity.RunActivity]
//   - [PLActivity.AllCriteriaSatisfied]
//   - [PLActivity.LogEntry]
//   - [PLActivity.MustRunCriterionSatisfied]
//   - [PLActivity.InitWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock]
//   - [PLActivity.State]
//   - [PLActivity.SetState]
//   - [PLActivity.Queue]
//   - [PLActivity.SetQueue]
//   - [PLActivity.ActivityBlock]
//   - [PLActivity.SetActivityBlock]
//   - [PLActivity.InterruptBlock]
//   - [PLActivity.SetInterruptBlock]
//   - [PLActivity.Criteria]
//   - [PLActivity.SetCriteria]
//   - [PLActivity.MustRunCriterion]
//   - [PLActivity.SetMustRunCriterion]
//   - [PLActivity.ActivityEntry]
//   - [PLActivity.SetActivityEntry]
//   - [PLActivity.LastCompletedDate]
//   - [PLActivity.SetLastCompletedDate]
//   - [PLActivity.Identifier]
//   - [PLActivity.Enabled]
//   - [PLActivity.SetEnabled]
//   - [PLActivity.Hash]
//   - [PLActivity.Superclass]
//   - [PLActivity.Description]
//   - [PLActivity.DebugDescription]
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
//   - [IPLActivity.Disable]
//   - [IPLActivity.Enable]
//   - [IPLActivity.InterruptActivity]
//   - [IPLActivity.MustRunCriterionString]
//   - [IPLActivity.EnumerateCriteriaWithBlock]
//   - [IPLActivity.DidChangeCriterion]
//   - [IPLActivity.SyncWithDB]
//   - [IPLActivity.CriteriaString]
//   - [IPLActivity.RunActivity]
//   - [IPLActivity.AllCriteriaSatisfied]
//   - [IPLActivity.LogEntry]
//   - [IPLActivity.MustRunCriterionSatisfied]
//   - [IPLActivity.InitWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock]
//   - [IPLActivity.State]
//   - [IPLActivity.SetState]
//   - [IPLActivity.Queue]
//   - [IPLActivity.SetQueue]
//   - [IPLActivity.ActivityBlock]
//   - [IPLActivity.SetActivityBlock]
//   - [IPLActivity.InterruptBlock]
//   - [IPLActivity.SetInterruptBlock]
//   - [IPLActivity.Criteria]
//   - [IPLActivity.SetCriteria]
//   - [IPLActivity.MustRunCriterion]
//   - [IPLActivity.SetMustRunCriterion]
//   - [IPLActivity.ActivityEntry]
//   - [IPLActivity.SetActivityEntry]
//   - [IPLActivity.LastCompletedDate]
//   - [IPLActivity.SetLastCompletedDate]
//   - [IPLActivity.Identifier]
//   - [IPLActivity.Enabled]
//   - [IPLActivity.SetEnabled]
//   - [IPLActivity.Hash]
//   - [IPLActivity.Superclass]
//   - [IPLActivity.Description]
//   - [IPLActivity.DebugDescription]
type IPLActivity interface {
	objectivec.IObject

	// Topic: Methods

	Disable()
	Enable()
	InterruptActivity()
	MustRunCriterionString() objectivec.IObject
	EnumerateCriteriaWithBlock(block unsafe.Pointer)
	DidChangeCriterion(criterion objectivec.IObject)
	SyncWithDB()
	CriteriaString() objectivec.IObject
	RunActivity()
	AllCriteriaSatisfied() bool
	LogEntry()
	MustRunCriterionSatisfied() bool
	InitWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock(identifier objectivec.IObject, criteria objectivec.IObject, criterion objectivec.IObject, queue objectivec.IObject, block unsafe.Pointer, block2 unsafe.Pointer) PLActivity
	State() int64
	SetState(value int64)
	Queue() objectivec.Object
	SetQueue(value objectivec.Object)
	ActivityBlock() unsafe.Pointer
	SetActivityBlock(value unsafe.Pointer)
	InterruptBlock() unsafe.Pointer
	SetInterruptBlock(value unsafe.Pointer)
	Criteria() foundation.INSArray
	SetCriteria(value foundation.INSArray)
	MustRunCriterion() IPLActivityCriterion
	SetMustRunCriterion(value IPLActivityCriterion)
	ActivityEntry() IPLEntry
	SetActivityEntry(value IPLEntry)
	LastCompletedDate() foundation.NSDate
	SetLastCompletedDate(value foundation.NSDate)
	Identifier() string
	Enabled() bool
	SetEnabled(value bool)
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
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

func NewPLActivityWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock(identifier objectivec.IObject, criteria objectivec.IObject, criterion objectivec.IObject, queue objectivec.IObject, block unsafe.Pointer, block2 unsafe.Pointer) PLActivity {
	instance := getPLActivityClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIdentifier:withCriteria:withMustRunCriterion:withQueue:withInterruptBlock:withActivityBlock:"), identifier, criteria, criterion, queue, block, block2)
	return PLActivityFromID(rv)
}

func (p PLActivity) Disable() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("disable"))
}
func (p PLActivity) Enable() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enable"))
}
func (p PLActivity) InterruptActivity() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("interruptActivity"))
}
func (p PLActivity) MustRunCriterionString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("mustRunCriterionString"))
	return objectivec.Object{ID: rv}
}
func (p PLActivity) EnumerateCriteriaWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("enumerateCriteriaWithBlock:"), block)
}
func (p PLActivity) DidChangeCriterion(criterion objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("didChangeCriterion:"), criterion)
}
func (p PLActivity) SyncWithDB() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("syncWithDB"))
}
func (p PLActivity) CriteriaString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("criteriaString"))
	return objectivec.Object{ID: rv}
}
func (p PLActivity) RunActivity() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("runActivity"))
}
func (p PLActivity) AllCriteriaSatisfied() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("allCriteriaSatisfied"))
	return rv
}
func (p PLActivity) LogEntry() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logEntry"))
}
func (p PLActivity) MustRunCriterionSatisfied() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("mustRunCriterionSatisfied"))
	return rv
}
func (p PLActivity) InitWithIdentifierWithCriteriaWithMustRunCriterionWithQueueWithInterruptBlockWithActivityBlock(identifier objectivec.IObject, criteria objectivec.IObject, criterion objectivec.IObject, queue objectivec.IObject, block unsafe.Pointer, block2 unsafe.Pointer) PLActivity {
	rv := objc.SendIfResponds[PLActivity](p.ID, objc.Sel("initWithIdentifier:withCriteria:withMustRunCriterion:withQueue:withInterruptBlock:withActivityBlock:"), identifier, criteria, criterion, queue, block, block2)
	return rv
}

func (_PLActivityClass PLActivityClass) WorkQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityClass.class), objc.Sel("workQueue"))
	return objectivec.Object{ID: rv}
}
func (_PLActivityClass PLActivityClass) ActivityStatesEntryKey() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityClass.class), objc.Sel("activityStatesEntryKey"))
	return objectivec.Object{ID: rv}
}
func (_PLActivityClass PLActivityClass) ActivityEntryKey() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityClass.class), objc.Sel("activityEntryKey"))
	return objectivec.Object{ID: rv}
}

func (p PLActivity) State() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("state"))
	return rv
}
func (p PLActivity) SetState(value int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setState:"), value)
}
func (p PLActivity) Queue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("queue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLActivity) SetQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setQueue:"), value)
}
func (p PLActivity) ActivityBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("activityBlock"))
	return rv
}
func (p PLActivity) SetActivityBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setActivityBlock:"), value)
}
func (p PLActivity) InterruptBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("interruptBlock"))
	return rv
}
func (p PLActivity) SetInterruptBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInterruptBlock:"), value)
}
func (p PLActivity) Criteria() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("criteria"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLActivity) SetCriteria(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCriteria:"), value)
}
func (p PLActivity) MustRunCriterion() IPLActivityCriterion {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("mustRunCriterion"))
	return PLActivityCriterionFromID(objc.ID(rv))
}
func (p PLActivity) SetMustRunCriterion(value IPLActivityCriterion) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMustRunCriterion:"), value)
}
func (p PLActivity) ActivityEntry() IPLEntry {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("activityEntry"))
	return PLEntryFromID(objc.ID(rv))
}
func (p PLActivity) SetActivityEntry(value IPLEntry) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setActivityEntry:"), value)
}
func (p PLActivity) LastCompletedDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastCompletedDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLActivity) SetLastCompletedDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastCompletedDate:"), value)
}
func (p PLActivity) Identifier() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("identifier"))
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
func (p PLActivity) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](p.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (p PLActivity) Description() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLActivity) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
