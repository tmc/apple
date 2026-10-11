// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchPipelineBinaries] class.
var (
	_GTReplayFetchPipelineBinariesClass     GTReplayFetchPipelineBinariesClass
	_GTReplayFetchPipelineBinariesClassOnce sync.Once
)

func getGTReplayFetchPipelineBinariesClass() GTReplayFetchPipelineBinariesClass {
	_GTReplayFetchPipelineBinariesClassOnce.Do(func() {
		_GTReplayFetchPipelineBinariesClass = GTReplayFetchPipelineBinariesClass{class: objc.GetClass("GTReplayFetchPipelineBinaries")}
	})
	return _GTReplayFetchPipelineBinariesClass
}

// GetGTReplayFetchPipelineBinariesClass returns the class object for GTReplayFetchPipelineBinaries.
func GetGTReplayFetchPipelineBinariesClass() GTReplayFetchPipelineBinariesClass {
	return getGTReplayFetchPipelineBinariesClass()
}

type GTReplayFetchPipelineBinariesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchPipelineBinariesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchPipelineBinariesClass) Alloc() GTReplayFetchPipelineBinaries {
	rv := objc.SendIfResponds[GTReplayFetchPipelineBinaries](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchPipelineBinaries.DispatchUID]
//   - [GTReplayFetchPipelineBinaries.SetDispatchUID]
//   - [GTReplayFetchPipelineBinaries.StreamRef]
//   - [GTReplayFetchPipelineBinaries.SetStreamRef]
type GTReplayFetchPipelineBinaries struct {
	GTReplayRequest
}

// GTReplayFetchPipelineBinariesFromID constructs a [GTReplayFetchPipelineBinaries] from an objc.ID.
func GTReplayFetchPipelineBinariesFromID(id objc.ID) GTReplayFetchPipelineBinaries {
	return GTReplayFetchPipelineBinaries{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchPipelineBinaries implements IGTReplayFetchPipelineBinaries.
var _ IGTReplayFetchPipelineBinaries = GTReplayFetchPipelineBinaries{}

// An interface definition for the [GTReplayFetchPipelineBinaries] class.
//
// # Methods
//
//   - [IGTReplayFetchPipelineBinaries.DispatchUID]
//   - [IGTReplayFetchPipelineBinaries.SetDispatchUID]
//   - [IGTReplayFetchPipelineBinaries.StreamRef]
//   - [IGTReplayFetchPipelineBinaries.SetStreamRef]
type IGTReplayFetchPipelineBinaries interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	StreamRef() uint64
	SetStreamRef(value uint64)
}

// Init initializes the instance.
func (g GTReplayFetchPipelineBinaries) Init() GTReplayFetchPipelineBinaries {
	rv := objc.SendIfResponds[GTReplayFetchPipelineBinaries](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchPipelineBinaries) Autorelease() GTReplayFetchPipelineBinaries {
	rv := objc.SendIfResponds[GTReplayFetchPipelineBinaries](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchPipelineBinaries creates a new GTReplayFetchPipelineBinaries instance.
func NewGTReplayFetchPipelineBinaries() GTReplayFetchPipelineBinaries {
	class := getGTReplayFetchPipelineBinariesClass()
	rv := objc.SendIfResponds[GTReplayFetchPipelineBinaries](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchPipelineBinariesNoRequestID() GTReplayFetchPipelineBinaries {
	instance := getGTReplayFetchPipelineBinariesClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchPipelineBinariesFromID(rv)
}

func NewGTReplayFetchPipelineBinariesWithCoder(coder objectivec.IObject) GTReplayFetchPipelineBinaries {
	instance := getGTReplayFetchPipelineBinariesClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchPipelineBinariesFromID(rv)
}

func (g GTReplayFetchPipelineBinaries) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayFetchPipelineBinaries) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayFetchPipelineBinaries) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayFetchPipelineBinaries) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
