// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLDarkWakeState] class.
var (
	_PLDarkWakeStateClass     PLDarkWakeStateClass
	_PLDarkWakeStateClassOnce sync.Once
)

func getPLDarkWakeStateClass() PLDarkWakeStateClass {
	_PLDarkWakeStateClassOnce.Do(func() {
		_PLDarkWakeStateClass = PLDarkWakeStateClass{class: objc.GetClass("PLDarkWakeState")}
	})
	return _PLDarkWakeStateClass
}

// GetPLDarkWakeStateClass returns the class object for PLDarkWakeState.
func GetPLDarkWakeStateClass() PLDarkWakeStateClass {
	return getPLDarkWakeStateClass()
}

type PLDarkWakeStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLDarkWakeStateClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLDarkWakeStateClass) Alloc() PLDarkWakeState {
	rv := objc.SendIfResponds[PLDarkWakeState](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLDarkWakeState struct {
	PLState
}

// PLDarkWakeStateFromID constructs a [PLDarkWakeState] from an objc.ID.
func PLDarkWakeStateFromID(id objc.ID) PLDarkWakeState {
	return PLDarkWakeState{PLState: PLStateFromID(id)}
}

// Ensure PLDarkWakeState implements IPLDarkWakeState.
var _ IPLDarkWakeState = PLDarkWakeState{}

// An interface definition for the [PLDarkWakeState] class.
type IPLDarkWakeState interface {
	IPLState
}

// Init initializes the instance.
func (p PLDarkWakeState) Init() PLDarkWakeState {
	rv := objc.SendIfResponds[PLDarkWakeState](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLDarkWakeState) Autorelease() PLDarkWakeState {
	rv := objc.SendIfResponds[PLDarkWakeState](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLDarkWakeState creates a new PLDarkWakeState instance.
func NewPLDarkWakeState() PLDarkWakeState {
	class := getPLDarkWakeStateClass()
	rv := objc.SendIfResponds[PLDarkWakeState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLDarkWakeStateWithStateIdEntryKeyCurrValue(id uint64, key objectivec.IObject, value objectivec.IObject) PLDarkWakeState {
	instance := getPLDarkWakeStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStateId:entryKey:currValue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLDarkWakeState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStateId:entryKey:currValue:"), id, key, value)
	return PLDarkWakeStateFromID(rv)
}
