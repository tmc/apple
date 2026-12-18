// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLState] class.
var (
	_PLStateClass     PLStateClass
	_PLStateClassOnce sync.Once
)

func getPLStateClass() PLStateClass {
	_PLStateClassOnce.Do(func() {
		_PLStateClass = PLStateClass{class: objc.GetClass("PLState")}
	})
	return _PLStateClass
}

// GetPLStateClass returns the class object for PLState.
func GetPLStateClass() PLStateClass {
	return getPLStateClass()
}

type PLStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLStateClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLStateClass) Alloc() PLState {
	rv := objc.SendIfResponds[PLState](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLState.CurrValue]
//   - [PLState.SetCurrValue]
//   - [PLState.EntryKey]
//   - [PLState.LastValue]
//   - [PLState.SetLastValue]
//   - [PLState.StateChangeTime]
//   - [PLState.SetStateChangeTime]
//   - [PLState.StateId]
//   - [PLState.UpdateWithEntry]
//   - [PLState.UpdateWithLastEntry]
//   - [PLState.UpdateWithValue]
//   - [PLState.InitWithStateIdEntryKeyCurrValue]
type PLState struct {
	objectivec.Object
}

// PLStateFromID constructs a [PLState] from an objc.ID.
func PLStateFromID(id objc.ID) PLState {
	return PLState{objectivec.Object{ID: id}}
}

// Ensure PLState implements IPLState.
var _ IPLState = PLState{}

// An interface definition for the [PLState] class.
//
// # Methods
//
//   - [IPLState.CurrValue]
//   - [IPLState.SetCurrValue]
//   - [IPLState.EntryKey]
//   - [IPLState.LastValue]
//   - [IPLState.SetLastValue]
//   - [IPLState.StateChangeTime]
//   - [IPLState.SetStateChangeTime]
//   - [IPLState.StateId]
//   - [IPLState.UpdateWithEntry]
//   - [IPLState.UpdateWithLastEntry]
//   - [IPLState.UpdateWithValue]
//   - [IPLState.InitWithStateIdEntryKeyCurrValue]
type IPLState interface {
	objectivec.IObject

	// Topic: Methods

	CurrValue() objectivec.IObject
	SetCurrValue(value objectivec.IObject)
	EntryKey() string
	LastValue() objectivec.IObject
	SetLastValue(value objectivec.IObject)
	StateChangeTime() foundation.NSDate
	SetStateChangeTime(value foundation.NSDate)
	StateId() uint64
	UpdateWithEntry(entry objectivec.IObject) bool
	UpdateWithLastEntry()
	UpdateWithValue(value objectivec.IObject) bool
	InitWithStateIdEntryKeyCurrValue(id uint64, key objectivec.IObject, value objectivec.IObject) PLState
}

// Init initializes the instance.
func (p PLState) Init() PLState {
	rv := objc.SendIfResponds[PLState](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLState) Autorelease() PLState {
	rv := objc.SendIfResponds[PLState](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLState creates a new PLState instance.
func NewPLState() PLState {
	class := getPLStateClass()
	rv := objc.SendIfResponds[PLState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLStateWithStateIdEntryKeyCurrValue(id uint64, key objectivec.IObject, value objectivec.IObject) PLState {
	instance := getPLStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStateId:entryKey:currValue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStateId:entryKey:currValue:"), id, key, value)
	return PLStateFromID(rv)
}

func (p PLState) UpdateWithEntry(entry objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("updateWithEntry:"), entry)
	return rv
}
func (p PLState) UpdateWithLastEntry() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("updateWithLastEntry"))
}
func (p PLState) UpdateWithValue(value objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("updateWithValue:"), value)
	return rv
}
func (p PLState) InitWithStateIdEntryKeyCurrValue(id uint64, key objectivec.IObject, value objectivec.IObject) PLState {
	rv := objc.SendIfResponds[PLState](p.ID, objc.Sel("initWithStateId:entryKey:currValue:"), id, key, value)
	return rv
}

func (p PLState) CurrValue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("currValue"))
	return objectivec.Object{ID: rv}
}
func (p PLState) SetCurrValue(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCurrValue:"), value)
}
func (p PLState) EntryKey() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("entryKey"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLState) LastValue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastValue"))
	return objectivec.Object{ID: rv}
}
func (p PLState) SetLastValue(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastValue:"), value)
}
func (p PLState) StateChangeTime() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stateChangeTime"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLState) SetStateChangeTime(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStateChangeTime:"), value)
}
func (p PLState) StateId() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("stateId"))
	return rv
}
