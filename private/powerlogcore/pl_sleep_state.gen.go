// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSleepState] class.
var (
	_PLSleepStateClass     PLSleepStateClass
	_PLSleepStateClassOnce sync.Once
)

func getPLSleepStateClass() PLSleepStateClass {
	_PLSleepStateClassOnce.Do(func() {
		_PLSleepStateClass = PLSleepStateClass{class: objc.GetClass("PLSleepState")}
	})
	return _PLSleepStateClass
}

// GetPLSleepStateClass returns the class object for PLSleepState.
func GetPLSleepStateClass() PLSleepStateClass {
	return getPLSleepStateClass()
}

type PLSleepStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSleepStateClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSleepStateClass) Alloc() PLSleepState {
	rv := objc.SendIfResponds[PLSleepState](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLSleepState struct {
	PLState
}

// PLSleepStateFromID constructs a [PLSleepState] from an objc.ID.
func PLSleepStateFromID(id objc.ID) PLSleepState {
	return PLSleepState{PLState: PLStateFromID(id)}
}

// Ensure PLSleepState implements IPLSleepState.
var _ IPLSleepState = PLSleepState{}

// An interface definition for the [PLSleepState] class.
type IPLSleepState interface {
	IPLState
}

// Init initializes the instance.
func (p PLSleepState) Init() PLSleepState {
	rv := objc.SendIfResponds[PLSleepState](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSleepState) Autorelease() PLSleepState {
	rv := objc.SendIfResponds[PLSleepState](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSleepState creates a new PLSleepState instance.
func NewPLSleepState() PLSleepState {
	class := getPLSleepStateClass()
	rv := objc.SendIfResponds[PLSleepState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSleepStateWithStateIdEntryKeyCurrValue(id uint64, key objectivec.IObject, value objectivec.IObject) PLSleepState {
	instance := getPLSleepStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStateId:entryKey:currValue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSleepState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStateId:entryKey:currValue:"), id, key, value)
	return PLSleepStateFromID(rv)
}
