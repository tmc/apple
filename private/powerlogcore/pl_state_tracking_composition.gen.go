// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [PLStateTrackingComposition.HandleStateChange]
//   - [PLStateTrackingComposition.InitializeState]
//   - [PLStateTrackingComposition.GetCurrState]
//   - [PLStateTrackingComposition.GetLastState]
//   - [PLStateTrackingComposition.GetStateBeforeDate]
//   - [PLStateTrackingComposition.GetStateBeforeSystemStateChange]
//   - [PLStateTrackingComposition.GetStateChangeTime]
//   - [PLStateTrackingComposition.GetSystemStateChangeTime]
//   - [PLStateTrackingComposition.RegisterForListeners]
//   - [PLStateTrackingComposition.RegisterForStatesWithOperatorWithBlock]
//   - [PLStateTrackingComposition.StateChanged]
//   - [PLStateTrackingComposition.TriggerBlocks]
//   - [PLStateTrackingComposition.WorkQueue]
//   - [PLStateTrackingComposition.SetWorkQueue]
//   - [PLStateTrackingComposition.ExecuteBlockCache]
//   - [PLStateTrackingComposition.SetExecuteBlockCache]
//   - [PLStateTrackingComposition.StateChangeNotifications]
//   - [PLStateTrackingComposition.SetStateChangeNotifications]
//   - [PLStateTrackingComposition.StateChangeMask]
//   - [PLStateTrackingComposition.SetStateChangeMask]
//   - [PLStateTrackingComposition.SystemStateChangeTime]
//   - [PLStateTrackingComposition.SetSystemStateChangeTime]
//   - [PLStateTrackingComposition.StateIDToStateMap]
//   - [PLStateTrackingComposition.SetStateIDToStateMap]
//   - [PLStateTrackingComposition.EntryKeyToStateMap]
//   - [PLStateTrackingComposition.SetEntryKeyToStateMap]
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
//   - [IPLStateTrackingComposition.HandleStateChange]
//   - [IPLStateTrackingComposition.InitializeState]
//   - [IPLStateTrackingComposition.GetCurrState]
//   - [IPLStateTrackingComposition.GetLastState]
//   - [IPLStateTrackingComposition.GetStateBeforeDate]
//   - [IPLStateTrackingComposition.GetStateBeforeSystemStateChange]
//   - [IPLStateTrackingComposition.GetStateChangeTime]
//   - [IPLStateTrackingComposition.GetSystemStateChangeTime]
//   - [IPLStateTrackingComposition.RegisterForListeners]
//   - [IPLStateTrackingComposition.RegisterForStatesWithOperatorWithBlock]
//   - [IPLStateTrackingComposition.StateChanged]
//   - [IPLStateTrackingComposition.TriggerBlocks]
//   - [IPLStateTrackingComposition.WorkQueue]
//   - [IPLStateTrackingComposition.SetWorkQueue]
//   - [IPLStateTrackingComposition.ExecuteBlockCache]
//   - [IPLStateTrackingComposition.SetExecuteBlockCache]
//   - [IPLStateTrackingComposition.StateChangeNotifications]
//   - [IPLStateTrackingComposition.SetStateChangeNotifications]
//   - [IPLStateTrackingComposition.StateChangeMask]
//   - [IPLStateTrackingComposition.SetStateChangeMask]
//   - [IPLStateTrackingComposition.SystemStateChangeTime]
//   - [IPLStateTrackingComposition.SetSystemStateChangeTime]
//   - [IPLStateTrackingComposition.StateIDToStateMap]
//   - [IPLStateTrackingComposition.SetStateIDToStateMap]
//   - [IPLStateTrackingComposition.EntryKeyToStateMap]
//   - [IPLStateTrackingComposition.SetEntryKeyToStateMap]
type IPLStateTrackingComposition interface {
	objectivec.IObject

	// Topic: Methods

	HandleStateChange(change objectivec.IObject)
	InitializeState() PLStateTrackingComposition
	GetCurrState(state uint64) objectivec.IObject
	GetLastState(state uint64) objectivec.IObject
	GetStateBeforeDate(state uint64, date objectivec.IObject) objectivec.IObject
	GetStateBeforeSystemStateChange(change uint64) objectivec.IObject
	GetStateChangeTime(time uint64) objectivec.IObject
	GetSystemStateChangeTime() objectivec.IObject
	RegisterForListeners()
	RegisterForStatesWithOperatorWithBlock(states uint64, _operator objectivec.IObject, block unsafe.Pointer)
	StateChanged(changed uint64) bool
	TriggerBlocks()
	WorkQueue() objectivec.Object
	SetWorkQueue(value objectivec.Object)
	ExecuteBlockCache() foundation.INSDictionary
	SetExecuteBlockCache(value foundation.INSDictionary)
	StateChangeNotifications() foundation.INSArray
	SetStateChangeNotifications(value foundation.INSArray)
	StateChangeMask() uint64
	SetStateChangeMask(value uint64)
	SystemStateChangeTime() foundation.NSDate
	SetSystemStateChangeTime(value foundation.NSDate)
	StateIDToStateMap() foundation.INSDictionary
	SetStateIDToStateMap(value foundation.INSDictionary)
	EntryKeyToStateMap() foundation.INSDictionary
	SetEntryKeyToStateMap(value foundation.INSDictionary)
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

func (p PLStateTrackingComposition) HandleStateChange(change objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("handleStateChange:"), change)
}
func (p PLStateTrackingComposition) InitializeState() PLStateTrackingComposition {
	rv := objc.SendIfResponds[PLStateTrackingComposition](p.ID, objc.Sel("initializeState"))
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
func (p PLStateTrackingComposition) RegisterForListeners() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("registerForListeners"))
}
func (p PLStateTrackingComposition) RegisterForStatesWithOperatorWithBlock(states uint64, _operator objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("registerForStates:withOperator:withBlock:"), states, _operator, block)
}
func (p PLStateTrackingComposition) StateChanged(changed uint64) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("stateChanged:"), changed)
	return rv
}
func (p PLStateTrackingComposition) TriggerBlocks() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("triggerBlocks"))
}

func (_PLStateTrackingCompositionClass PLStateTrackingCompositionClass) SharedInstance() PLStateTrackingComposition {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStateTrackingCompositionClass.class), objc.Sel("sharedInstance"))
	return PLStateTrackingCompositionFromID(rv)
}
func (_PLStateTrackingCompositionClass PLStateTrackingCompositionClass) RegisterState(state objectivec.Class) {
	objc.SendIfResponds[objc.ID](objc.ID(_PLStateTrackingCompositionClass.class), objc.Sel("registerState:"), state)
}

func (p PLStateTrackingComposition) WorkQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("workQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLStateTrackingComposition) SetWorkQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWorkQueue:"), value)
}
func (p PLStateTrackingComposition) ExecuteBlockCache() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("executeBlockCache"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStateTrackingComposition) SetExecuteBlockCache(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setExecuteBlockCache:"), value)
}
func (p PLStateTrackingComposition) StateChangeNotifications() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stateChangeNotifications"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLStateTrackingComposition) SetStateChangeNotifications(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStateChangeNotifications:"), value)
}
func (p PLStateTrackingComposition) StateChangeMask() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("stateChangeMask"))
	return rv
}
func (p PLStateTrackingComposition) SetStateChangeMask(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStateChangeMask:"), value)
}
func (p PLStateTrackingComposition) SystemStateChangeTime() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("systemStateChangeTime"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLStateTrackingComposition) SetSystemStateChangeTime(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSystemStateChangeTime:"), value)
}
func (p PLStateTrackingComposition) StateIDToStateMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stateIDToStateMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStateTrackingComposition) SetStateIDToStateMap(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStateIDToStateMap:"), value)
}
func (p PLStateTrackingComposition) EntryKeyToStateMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryKeyToStateMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStateTrackingComposition) SetEntryKeyToStateMap(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEntryKeyToStateMap:"), value)
}
