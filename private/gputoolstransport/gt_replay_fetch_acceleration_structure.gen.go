// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchAccelerationStructure] class.
var (
	_GTReplayFetchAccelerationStructureClass     GTReplayFetchAccelerationStructureClass
	_GTReplayFetchAccelerationStructureClassOnce sync.Once
)

func getGTReplayFetchAccelerationStructureClass() GTReplayFetchAccelerationStructureClass {
	_GTReplayFetchAccelerationStructureClassOnce.Do(func() {
		_GTReplayFetchAccelerationStructureClass = GTReplayFetchAccelerationStructureClass{class: objc.GetClass("GTReplayFetchAccelerationStructure")}
	})
	return _GTReplayFetchAccelerationStructureClass
}

// GetGTReplayFetchAccelerationStructureClass returns the class object for GTReplayFetchAccelerationStructure.
func GetGTReplayFetchAccelerationStructureClass() GTReplayFetchAccelerationStructureClass {
	return getGTReplayFetchAccelerationStructureClass()
}

type GTReplayFetchAccelerationStructureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchAccelerationStructureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchAccelerationStructureClass) Alloc() GTReplayFetchAccelerationStructure {
	rv := objc.SendIfResponds[GTReplayFetchAccelerationStructure](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchAccelerationStructure.StreamRef]
//   - [GTReplayFetchAccelerationStructure.SetStreamRef]
type GTReplayFetchAccelerationStructure struct {
	GTReplayRequest
}

// GTReplayFetchAccelerationStructureFromID constructs a [GTReplayFetchAccelerationStructure] from an objc.ID.
func GTReplayFetchAccelerationStructureFromID(id objc.ID) GTReplayFetchAccelerationStructure {
	return GTReplayFetchAccelerationStructure{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchAccelerationStructure implements IGTReplayFetchAccelerationStructure.
var _ IGTReplayFetchAccelerationStructure = GTReplayFetchAccelerationStructure{}

// An interface definition for the [GTReplayFetchAccelerationStructure] class.
//
// # Methods
//
//   - [IGTReplayFetchAccelerationStructure.StreamRef]
//   - [IGTReplayFetchAccelerationStructure.SetStreamRef]
type IGTReplayFetchAccelerationStructure interface {
	IGTReplayRequest

	// Topic: Methods

	StreamRef() uint64
	SetStreamRef(value uint64)
}

// Init initializes the instance.
func (g GTReplayFetchAccelerationStructure) Init() GTReplayFetchAccelerationStructure {
	rv := objc.SendIfResponds[GTReplayFetchAccelerationStructure](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchAccelerationStructure) Autorelease() GTReplayFetchAccelerationStructure {
	rv := objc.SendIfResponds[GTReplayFetchAccelerationStructure](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchAccelerationStructure creates a new GTReplayFetchAccelerationStructure instance.
func NewGTReplayFetchAccelerationStructure() GTReplayFetchAccelerationStructure {
	class := getGTReplayFetchAccelerationStructureClass()
	rv := objc.SendIfResponds[GTReplayFetchAccelerationStructure](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchAccelerationStructureNoRequestID() GTReplayFetchAccelerationStructure {
	instance := getGTReplayFetchAccelerationStructureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchAccelerationStructure{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchAccelerationStructureFromID(rv)
}

func NewGTReplayFetchAccelerationStructureWithCoder(coder objectivec.IObject) GTReplayFetchAccelerationStructure {
	instance := getGTReplayFetchAccelerationStructureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchAccelerationStructure{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchAccelerationStructureFromID(rv)
}

func (g GTReplayFetchAccelerationStructure) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayFetchAccelerationStructure) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
