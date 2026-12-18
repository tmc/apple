// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLDisplayState] class.
var (
	_PLDisplayStateClass     PLDisplayStateClass
	_PLDisplayStateClassOnce sync.Once
)

func getPLDisplayStateClass() PLDisplayStateClass {
	_PLDisplayStateClassOnce.Do(func() {
		_PLDisplayStateClass = PLDisplayStateClass{class: objc.GetClass("PLDisplayState")}
	})
	return _PLDisplayStateClass
}

// GetPLDisplayStateClass returns the class object for PLDisplayState.
func GetPLDisplayStateClass() PLDisplayStateClass {
	return getPLDisplayStateClass()
}

type PLDisplayStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLDisplayStateClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLDisplayStateClass) Alloc() PLDisplayState {
	rv := objc.SendIfResponds[PLDisplayState](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLDisplayState struct {
	PLState
}

// PLDisplayStateFromID constructs a [PLDisplayState] from an objc.ID.
func PLDisplayStateFromID(id objc.ID) PLDisplayState {
	return PLDisplayState{PLState: PLStateFromID(id)}
}

// Ensure PLDisplayState implements IPLDisplayState.
var _ IPLDisplayState = PLDisplayState{}

// An interface definition for the [PLDisplayState] class.
type IPLDisplayState interface {
	IPLState
}

// Init initializes the instance.
func (p PLDisplayState) Init() PLDisplayState {
	rv := objc.SendIfResponds[PLDisplayState](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLDisplayState) Autorelease() PLDisplayState {
	rv := objc.SendIfResponds[PLDisplayState](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLDisplayState creates a new PLDisplayState instance.
func NewPLDisplayState() PLDisplayState {
	class := getPLDisplayStateClass()
	rv := objc.SendIfResponds[PLDisplayState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLDisplayStateWithStateIdEntryKeyCurrValue(id uint64, key objectivec.IObject, value objectivec.IObject) PLDisplayState {
	instance := getPLDisplayStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStateId:entryKey:currValue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLDisplayState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStateId:entryKey:currValue:"), id, key, value)
	return PLDisplayStateFromID(rv)
}

func (_PLDisplayStateClass PLDisplayStateClass) GetDisplayBlock() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLDisplayStateClass.class), objc.Sel("getDisplayBlock"))
	return objectivec.Object{ID: rv}
}
