// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLUserIdleState] class.
var (
	_PLUserIdleStateClass     PLUserIdleStateClass
	_PLUserIdleStateClassOnce sync.Once
)

func getPLUserIdleStateClass() PLUserIdleStateClass {
	_PLUserIdleStateClassOnce.Do(func() {
		_PLUserIdleStateClass = PLUserIdleStateClass{class: objc.GetClass("PLUserIdleState")}
	})
	return _PLUserIdleStateClass
}

// GetPLUserIdleStateClass returns the class object for PLUserIdleState.
func GetPLUserIdleStateClass() PLUserIdleStateClass {
	return getPLUserIdleStateClass()
}

type PLUserIdleStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLUserIdleStateClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLUserIdleStateClass) Alloc() PLUserIdleState {
	rv := objc.SendIfResponds[PLUserIdleState](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLUserIdleState struct {
	PLState
}

// PLUserIdleStateFromID constructs a [PLUserIdleState] from an objc.ID.
func PLUserIdleStateFromID(id objc.ID) PLUserIdleState {
	return PLUserIdleState{PLState: PLStateFromID(id)}
}

// Ensure PLUserIdleState implements IPLUserIdleState.
var _ IPLUserIdleState = PLUserIdleState{}

// An interface definition for the [PLUserIdleState] class.
type IPLUserIdleState interface {
	IPLState
}

// Init initializes the instance.
func (p PLUserIdleState) Init() PLUserIdleState {
	rv := objc.SendIfResponds[PLUserIdleState](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLUserIdleState) Autorelease() PLUserIdleState {
	rv := objc.SendIfResponds[PLUserIdleState](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLUserIdleState creates a new PLUserIdleState instance.
func NewPLUserIdleState() PLUserIdleState {
	class := getPLUserIdleStateClass()
	rv := objc.SendIfResponds[PLUserIdleState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLUserIdleStateWithStateIdEntryKeyCurrValue(id uint64, key objectivec.IObject, value objectivec.IObject) PLUserIdleState {
	instance := getPLUserIdleStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStateId:entryKey:currValue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLUserIdleState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStateId:entryKey:currValue:"), id, key, value)
	return PLUserIdleStateFromID(rv)
}
