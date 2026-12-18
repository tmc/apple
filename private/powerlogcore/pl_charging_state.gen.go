// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLChargingState] class.
var (
	_PLChargingStateClass     PLChargingStateClass
	_PLChargingStateClassOnce sync.Once
)

func getPLChargingStateClass() PLChargingStateClass {
	_PLChargingStateClassOnce.Do(func() {
		_PLChargingStateClass = PLChargingStateClass{class: objc.GetClass("PLChargingState")}
	})
	return _PLChargingStateClass
}

// GetPLChargingStateClass returns the class object for PLChargingState.
func GetPLChargingStateClass() PLChargingStateClass {
	return getPLChargingStateClass()
}

type PLChargingStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLChargingStateClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLChargingStateClass) Alloc() PLChargingState {
	rv := objc.SendIfResponds[PLChargingState](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLChargingState struct {
	PLState
}

// PLChargingStateFromID constructs a [PLChargingState] from an objc.ID.
func PLChargingStateFromID(id objc.ID) PLChargingState {
	return PLChargingState{PLState: PLStateFromID(id)}
}

// Ensure PLChargingState implements IPLChargingState.
var _ IPLChargingState = PLChargingState{}

// An interface definition for the [PLChargingState] class.
type IPLChargingState interface {
	IPLState
}

// Init initializes the instance.
func (p PLChargingState) Init() PLChargingState {
	rv := objc.SendIfResponds[PLChargingState](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLChargingState) Autorelease() PLChargingState {
	rv := objc.SendIfResponds[PLChargingState](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLChargingState creates a new PLChargingState instance.
func NewPLChargingState() PLChargingState {
	class := getPLChargingStateClass()
	rv := objc.SendIfResponds[PLChargingState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLChargingStateWithStateIdEntryKeyCurrValue(id uint64, key objectivec.IObject, value objectivec.IObject) PLChargingState {
	instance := getPLChargingStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStateId:entryKey:currValue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLChargingState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStateId:entryKey:currValue:"), id, key, value)
	return PLChargingStateFromID(rv)
}
