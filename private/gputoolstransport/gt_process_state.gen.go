// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTProcessState] class.
var (
	_GTProcessStateClass     GTProcessStateClass
	_GTProcessStateClassOnce sync.Once
)

func getGTProcessStateClass() GTProcessStateClass {
	_GTProcessStateClassOnce.Do(func() {
		_GTProcessStateClass = GTProcessStateClass{class: objc.GetClass("GTProcessState")}
	})
	return _GTProcessStateClass
}

// GetGTProcessStateClass returns the class object for GTProcessState.
func GetGTProcessStateClass() GTProcessStateClass {
	return getGTProcessStateClass()
}

type GTProcessStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTProcessStateClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTProcessStateClass) Alloc() GTProcessState {
	rv := objc.SendIfResponds[GTProcessState](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTProcessState.IsSuspended]
//   - [GTProcessState.SetIsSuspended]
type GTProcessState struct {
	objectivec.Object
}

// GTProcessStateFromID constructs a [GTProcessState] from an objc.ID.
func GTProcessStateFromID(id objc.ID) GTProcessState {
	return GTProcessState{objectivec.Object{ID: id}}
}

// Ensure GTProcessState implements IGTProcessState.
var _ IGTProcessState = GTProcessState{}

// An interface definition for the [GTProcessState] class.
//
// # Methods
//
//   - [IGTProcessState.IsSuspended]
//   - [IGTProcessState.SetIsSuspended]
type IGTProcessState interface {
	objectivec.IObject

	// Topic: Methods

	IsSuspended() bool
	SetIsSuspended(value bool)
}

// Init initializes the instance.
func (g GTProcessState) Init() GTProcessState {
	rv := objc.SendIfResponds[GTProcessState](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTProcessState) Autorelease() GTProcessState {
	rv := objc.SendIfResponds[GTProcessState](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTProcessState creates a new GTProcessState instance.
func NewGTProcessState() GTProcessState {
	class := getGTProcessStateClass()
	rv := objc.SendIfResponds[GTProcessState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTProcessState) IsSuspended() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isSuspended"))
	return rv
}
func (g GTProcessState) SetIsSuspended(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIsSuspended:"), value)
}
