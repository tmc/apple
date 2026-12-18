// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLPluggedState] class.
var (
	_PLPluggedStateClass     PLPluggedStateClass
	_PLPluggedStateClassOnce sync.Once
)

func getPLPluggedStateClass() PLPluggedStateClass {
	_PLPluggedStateClassOnce.Do(func() {
		_PLPluggedStateClass = PLPluggedStateClass{class: objc.GetClass("PLPluggedState")}
	})
	return _PLPluggedStateClass
}

// GetPLPluggedStateClass returns the class object for PLPluggedState.
func GetPLPluggedStateClass() PLPluggedStateClass {
	return getPLPluggedStateClass()
}

type PLPluggedStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLPluggedStateClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLPluggedStateClass) Alloc() PLPluggedState {
	rv := objc.SendIfResponds[PLPluggedState](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLPluggedState struct {
	PLState
}

// PLPluggedStateFromID constructs a [PLPluggedState] from an objc.ID.
func PLPluggedStateFromID(id objc.ID) PLPluggedState {
	return PLPluggedState{PLState: PLStateFromID(id)}
}

// Ensure PLPluggedState implements IPLPluggedState.
var _ IPLPluggedState = PLPluggedState{}

// An interface definition for the [PLPluggedState] class.
type IPLPluggedState interface {
	IPLState
}

// Init initializes the instance.
func (p PLPluggedState) Init() PLPluggedState {
	rv := objc.SendIfResponds[PLPluggedState](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLPluggedState) Autorelease() PLPluggedState {
	rv := objc.SendIfResponds[PLPluggedState](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLPluggedState creates a new PLPluggedState instance.
func NewPLPluggedState() PLPluggedState {
	class := getPLPluggedStateClass()
	rv := objc.SendIfResponds[PLPluggedState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLPluggedStateWithStateIdEntryKeyCurrValue(id uint64, key objectivec.IObject, value objectivec.IObject) PLPluggedState {
	instance := getPLPluggedStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStateId:entryKey:currValue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLPluggedState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStateId:entryKey:currValue:"), id, key, value)
	return PLPluggedStateFromID(rv)
}
