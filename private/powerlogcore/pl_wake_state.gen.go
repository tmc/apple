// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLWakeState] class.
var (
	_PLWakeStateClass     PLWakeStateClass
	_PLWakeStateClassOnce sync.Once
)

func getPLWakeStateClass() PLWakeStateClass {
	_PLWakeStateClassOnce.Do(func() {
		_PLWakeStateClass = PLWakeStateClass{class: objc.GetClass("PLWakeState")}
	})
	return _PLWakeStateClass
}

// GetPLWakeStateClass returns the class object for PLWakeState.
func GetPLWakeStateClass() PLWakeStateClass {
	return getPLWakeStateClass()
}

type PLWakeStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLWakeStateClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLWakeStateClass) Alloc() PLWakeState {
	rv := objc.SendIfResponds[PLWakeState](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLWakeState struct {
	PLState
}

// PLWakeStateFromID constructs a [PLWakeState] from an objc.ID.
func PLWakeStateFromID(id objc.ID) PLWakeState {
	return PLWakeState{PLState: PLStateFromID(id)}
}

// Ensure PLWakeState implements IPLWakeState.
var _ IPLWakeState = PLWakeState{}

// An interface definition for the [PLWakeState] class.
type IPLWakeState interface {
	IPLState
}

// Init initializes the instance.
func (p PLWakeState) Init() PLWakeState {
	rv := objc.SendIfResponds[PLWakeState](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLWakeState) Autorelease() PLWakeState {
	rv := objc.SendIfResponds[PLWakeState](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLWakeState creates a new PLWakeState instance.
func NewPLWakeState() PLWakeState {
	class := getPLWakeStateClass()
	rv := objc.SendIfResponds[PLWakeState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLWakeStateWithStateIdEntryKeyCurrValue(id uint64, key objectivec.IObject, value objectivec.IObject) PLWakeState {
	instance := getPLWakeStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStateId:entryKey:currValue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLWakeState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStateId:entryKey:currValue:"), id, key, value)
	return PLWakeStateFromID(rv)
}
