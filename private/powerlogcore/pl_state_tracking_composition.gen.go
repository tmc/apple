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

// The class instance for the [PLStateTrackingComposition] class.
var (
	_PLStateTrackingCompositionClass     PLStateTrackingCompositionClass
	_PLStateTrackingCompositionClassOnce sync.Once
)

func getPLStateTrackingCompositionClass() PLStateTrackingCompositionClass {
	_PLStateTrackingCompositionClassOnce.Do(func() {
		_PLStateTrackingCompositionClass = PLStateTrackingCompositionClass{class: objc.GetClass("PLStateTrackingComposition")}
	})
	return _PLStateTrackingCompositionClass
}

// GetPLStateTrackingCompositionClass returns the class object for PLStateTrackingComposition.
func GetPLStateTrackingCompositionClass() PLStateTrackingCompositionClass {
	return getPLStateTrackingCompositionClass()
}

type PLStateTrackingCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLStateTrackingCompositionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLStateTrackingCompositionClass) Alloc() PLStateTrackingComposition {
	rv := objc.SendIfResponds[PLStateTrackingComposition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLStateTrackingComposition.EntryKeyToStateMap]
//   - [PLStateTrackingComposition.SetEntryKeyToStateMap]
//   - [PLStateTrackingComposition.ExecuteBlockCache]
//   - [PLStateTrackingComposition.SetExecuteBlockCache]
//   - [PLStateTrackingComposition.GetCurrState]
//   - [PLStateTrackingComposition.GetLastState]
//   - [PLStateTrackingComposition.GetStateBeforeDate]
//   - [PLStateTrackingComposition.GetStateBeforeSystemStateChange]
//   - [PLStateTrackingComposition.GetStateChangeTime]
//   - [PLStateTrackingComposition.GetSystemStateChangeTime]
//   - [PLStateTrackingComposition.HandleStateChange]
//   - [PLStateTrackingComposition.InitializeState]
//   - [PLStateTrackingComposition.RegisterForListeners]
//   - [PLStateTrackingComposition.RegisterForStatesWithOperatorWithBlock]
//   - [PLStateTrackingComposition.StateChangeMask]
//   - [PLStateTrackingComposition.SetStateChangeMask]
//   - [PLStateTrackingComposition.StateChangeNotifications]
//   - [PLStateTrackingComposition.SetStateChangeNotifications]
//   - [PLStateTrackingComposition.StateChanged]
//   - [PLStateTrackingComposition.StateIDToStateMap]
//   - [PLStateTrackingComposition.SetStateIDToStateMap]
//   - [PLStateTrackingComposition.SystemStateChangeTime]
//   - [PLStateTrackingComposition.SetSystemStateChangeTime]
//   - [PLStateTrackingComposition.TriggerBlocks]
//   - [PLStateTrackingComposition.WorkQueue]
//   - [PLStateTrackingComposition.SetWorkQueue]
type PLStateTrackingComposition struct {
	objectivec.Object
}

// PLStateTrackingCompositionFromID constructs a [PLStateTrackingComposition] from an objc.ID.
func PLStateTrackingCompositionFromID(id objc.ID) PLStateTrackingComposition {
	return PLStateTrackingComposition{objectivec.Object{ID: id}}
}

// Ensure PLStateTrackingComposition implements IPLStateTrackingComposition.
var _ IPLStateTrackingComposition = PLStateTrackingComposition{}

// An interface definition for the [PLStateTrackingComposition] class.
//
// # Methods
//
//   - [IPLStateTrackingComposition.EntryKeyToStateMap]
//   - [IPLStateTrackingComposition.SetEntryKeyToStateMap]
//   - [IPLStateTrackingComposition.ExecuteBlockCache]
//   - [IPLStateTrackingComposition.SetExecuteBlockCache]
//   - [IPLStateTrackingComposition.GetCurrState]
//   - [IPLStateTrackingComposition.GetLastState]
//   - [IPLStateTrackingComposition.GetStateBeforeDate]
//   - [IPLStateTrackingComposition.GetStateBeforeSystemStateChange]
//   - [IPLStateTrackingComposition.GetStateChangeTime]
//   - [IPLStateTrackingComposition.GetSystemStateChangeTime]
//   - [IPLStateTrackingComposition.HandleStateChange]
//   - [IPLStateTrackingComposition.InitializeState]
//   - [IPLStateTrackingComposition.RegisterForListeners]
//   - [IPLStateTrackingComposition.RegisterForStatesWithOperatorWithBlock]
//   - [IPLStateTrackingComposition.StateChangeMask]
//   - [IPLStateTrackingComposition.SetStateChangeMask]
//   - [IPLStateTrackingComposition.StateChangeNotifications]
//   - [IPLStateTrackingComposition.SetStateChangeNotifications]
//   - [IPLStateTrackingComposition.StateChanged]
//   - [IPLStateTrackingComposition.StateIDToStateMap]
//   - [IPLStateTrackingComposition.SetStateIDToStateMap]
//   - [IPLStateTrackingComposition.SystemStateChangeTime]
//   - [IPLStateTrackingComposition.SetSystemStateChangeTime]
//   - [IPLStateTrackingComposition.TriggerBlocks]
//   - [IPLStateTrackingComposition.WorkQueue]
//   - [IPLStateTrackingComposition.SetWorkQueue]
type IPLStateTrackingComposition interface {
	objectivec.IObject

	// Topic: Methods

	EntryKeyToStateMap() foundation.INSDictionary
	SetEntryKeyToStateMap(value foundation.INSDictionary)
	ExecuteBlockCache() foundation.INSDictionary
	SetExecuteBlockCache(value foundation.INSDictionary)
	GetCurrState(state uint64) objectivec.IObject
	GetLastState(state uint64) objectivec.IObject
	GetStateBeforeDate(state uint64, date objectivec.IObject) objectivec.IObject
	GetStateBeforeSystemStateChange(change uint64) objectivec.IObject
	GetStateChangeTime(time uint64) objectivec.IObject
	GetSystemStateChangeTime() objectivec.IObject
	HandleStateChange(change objectivec.IObject)
	InitializeState()
	RegisterForListeners()
	RegisterForStatesWithOperatorWithBlock(states uint64, operator objectivec.IObject, block VoidHandler)
	StateChangeMask() uint64
	SetStateChangeMask(value uint64)
	StateChangeNotifications() foundation.INSArray
	SetStateChangeNotifications(value foundation.INSArray)
	StateChanged(changed uint64) bool
	StateIDToStateMap() foundation.INSDictionary
	SetStateIDToStateMap(value foundation.INSDictionary)
	SystemStateChangeTime() foundation.NSDate
	SetSystemStateChangeTime(value foundation.NSDate)
	TriggerBlocks()
	WorkQueue() objectivec.Object
	SetWorkQueue(value objectivec.Object)
}

// Init initializes the instance.
func (p PLStateTrackingComposition) Init() PLStateTrackingComposition {
	rv := objc.SendIfResponds[PLStateTrackingComposition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLStateTrackingComposition) Autorelease() PLStateTrackingComposition {
	rv := objc.SendIfResponds[PLStateTrackingComposition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLStateTrackingComposition creates a new PLStateTrackingComposition instance.
func NewPLStateTrackingComposition() PLStateTrackingComposition {
	class := getPLStateTrackingCompositionClass()
	rv := objc.SendIfResponds[PLStateTrackingComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLStateTrackingComposition) GetCurrState(state uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getCurrState:"), state)
	return objectivec.Object{ID: rv}
}
func (p PLStateTrackingComposition) GetLastState(state uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getLastState:"), state)
	return objectivec.Object{ID: rv}
}
func (p PLStateTrackingComposition) GetStateBeforeDate(state uint64, date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getState:beforeDate:"), state, date)
	return objectivec.Object{ID: rv}
}
func (p PLStateTrackingComposition) GetStateBeforeSystemStateChange(change uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getStateBeforeSystemStateChange:"), change)
	return objectivec.Object{ID: rv}
}
func (p PLStateTrackingComposition) GetStateChangeTime(time uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getStateChangeTime:"), time)
	return objectivec.Object{ID: rv}
}
func (p PLStateTrackingComposition) GetSystemStateChangeTime() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getSystemStateChangeTime"))
	return objectivec.Object{ID: rv}
}
func (p PLStateTrackingComposition) HandleStateChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("handleStateChange:"), change)
}
func (p PLStateTrackingComposition) InitializeState() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("initializeState"))
}
func (p PLStateTrackingComposition) RegisterForListeners() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("registerForListeners"))
}
func (p PLStateTrackingComposition) RegisterForStatesWithOperatorWithBlock(states uint64, operator objectivec.IObject, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("registerForStates:withOperator:withBlock:"), states, operator, _block2)
}
func (p PLStateTrackingComposition) StateChanged(changed uint64) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("stateChanged:"), changed)
	return rv
}
func (p PLStateTrackingComposition) TriggerBlocks() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("triggerBlocks"))
}

func (_PLStateTrackingCompositionClass PLStateTrackingCompositionClass) RegisterState(state objc.Class) {
	objc.SendIfResponds[struct{}](objc.ID(_PLStateTrackingCompositionClass.class), objc.Sel("registerState:"), state)
}
func (_PLStateTrackingCompositionClass PLStateTrackingCompositionClass) SharedInstance() PLStateTrackingComposition {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStateTrackingCompositionClass.class), objc.Sel("sharedInstance"))
	return PLStateTrackingCompositionFromID(rv)
}

func (p PLStateTrackingComposition) EntryKeyToStateMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryKeyToStateMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStateTrackingComposition) SetEntryKeyToStateMap(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryKeyToStateMap:"), value)
}
func (p PLStateTrackingComposition) ExecuteBlockCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("executeBlockCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStateTrackingComposition) SetExecuteBlockCache(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setExecuteBlockCache:"), value)
}
func (p PLStateTrackingComposition) StateChangeMask() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("stateChangeMask"))
	return rv
}
func (p PLStateTrackingComposition) SetStateChangeMask(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStateChangeMask:"), value)
}
func (p PLStateTrackingComposition) StateChangeNotifications() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stateChangeNotifications"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLStateTrackingComposition) SetStateChangeNotifications(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStateChangeNotifications:"), value)
}
func (p PLStateTrackingComposition) StateIDToStateMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stateIDToStateMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStateTrackingComposition) SetStateIDToStateMap(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStateIDToStateMap:"), value)
}
func (p PLStateTrackingComposition) SystemStateChangeTime() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("systemStateChangeTime"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLStateTrackingComposition) SetSystemStateChangeTime(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSystemStateChangeTime:"), value)
}
func (p PLStateTrackingComposition) WorkQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLStateTrackingComposition) SetWorkQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWorkQueue:"), value)
}

// RegisterForStatesWithOperatorWithBlockSync is a synchronous wrapper around [PLStateTrackingComposition.RegisterForStatesWithOperatorWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLStateTrackingComposition) RegisterForStatesWithOperatorWithBlockSync(ctx context.Context, states uint64, operator objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	p.RegisterForStatesWithOperatorWithBlock(states, operator, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
