// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchWireframe] class.
var (
	_GTReplayFetchWireframeClass     GTReplayFetchWireframeClass
	_GTReplayFetchWireframeClassOnce sync.Once
)

func getGTReplayFetchWireframeClass() GTReplayFetchWireframeClass {
	_GTReplayFetchWireframeClassOnce.Do(func() {
		_GTReplayFetchWireframeClass = GTReplayFetchWireframeClass{class: objc.GetClass("GTReplayFetchWireframe")}
	})
	return _GTReplayFetchWireframeClass
}

// GetGTReplayFetchWireframeClass returns the class object for GTReplayFetchWireframe.
func GetGTReplayFetchWireframeClass() GTReplayFetchWireframeClass {
	return getGTReplayFetchWireframeClass()
}

type GTReplayFetchWireframeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchWireframeClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchWireframeClass) Alloc() GTReplayFetchWireframe {
	rv := objc.SendIfResponds[GTReplayFetchWireframe](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchWireframe.DispatchUID]
//   - [GTReplayFetchWireframe.SetDispatchUID]
//   - [GTReplayFetchWireframe.Solid]
//   - [GTReplayFetchWireframe.SetSolid]
type GTReplayFetchWireframe struct {
	GTReplayRequest
}

// GTReplayFetchWireframeFromID constructs a [GTReplayFetchWireframe] from an objc.ID.
func GTReplayFetchWireframeFromID(id objc.ID) GTReplayFetchWireframe {
	return GTReplayFetchWireframe{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchWireframe implements IGTReplayFetchWireframe.
var _ IGTReplayFetchWireframe = GTReplayFetchWireframe{}

// An interface definition for the [GTReplayFetchWireframe] class.
//
// # Methods
//
//   - [IGTReplayFetchWireframe.DispatchUID]
//   - [IGTReplayFetchWireframe.SetDispatchUID]
//   - [IGTReplayFetchWireframe.Solid]
//   - [IGTReplayFetchWireframe.SetSolid]
type IGTReplayFetchWireframe interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	Solid() bool
	SetSolid(value bool)
}

// Init initializes the instance.
func (g GTReplayFetchWireframe) Init() GTReplayFetchWireframe {
	rv := objc.SendIfResponds[GTReplayFetchWireframe](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchWireframe) Autorelease() GTReplayFetchWireframe {
	rv := objc.SendIfResponds[GTReplayFetchWireframe](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchWireframe creates a new GTReplayFetchWireframe instance.
func NewGTReplayFetchWireframe() GTReplayFetchWireframe {
	class := getGTReplayFetchWireframeClass()
	rv := objc.SendIfResponds[GTReplayFetchWireframe](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchWireframeNoRequestID() GTReplayFetchWireframe {
	instance := getGTReplayFetchWireframeClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchWireframeFromID(rv)
}

func NewGTReplayFetchWireframeWithCoder(coder objectivec.IObject) GTReplayFetchWireframe {
	instance := getGTReplayFetchWireframeClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchWireframeFromID(rv)
}

func (g GTReplayFetchWireframe) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayFetchWireframe) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayFetchWireframe) Solid() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("solid"))
	return rv
}
func (g GTReplayFetchWireframe) SetSolid(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSolid:"), value)
}
