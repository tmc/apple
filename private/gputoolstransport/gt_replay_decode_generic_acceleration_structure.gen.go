// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayDecodeGenericAccelerationStructure] class.
var (
	_GTReplayDecodeGenericAccelerationStructureClass     GTReplayDecodeGenericAccelerationStructureClass
	_GTReplayDecodeGenericAccelerationStructureClassOnce sync.Once
)

func getGTReplayDecodeGenericAccelerationStructureClass() GTReplayDecodeGenericAccelerationStructureClass {
	_GTReplayDecodeGenericAccelerationStructureClassOnce.Do(func() {
		_GTReplayDecodeGenericAccelerationStructureClass = GTReplayDecodeGenericAccelerationStructureClass{class: objc.GetClass("GTReplayDecodeGenericAccelerationStructure")}
	})
	return _GTReplayDecodeGenericAccelerationStructureClass
}

// GetGTReplayDecodeGenericAccelerationStructureClass returns the class object for GTReplayDecodeGenericAccelerationStructure.
func GetGTReplayDecodeGenericAccelerationStructureClass() GTReplayDecodeGenericAccelerationStructureClass {
	return getGTReplayDecodeGenericAccelerationStructureClass()
}

type GTReplayDecodeGenericAccelerationStructureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayDecodeGenericAccelerationStructureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayDecodeGenericAccelerationStructureClass) Alloc() GTReplayDecodeGenericAccelerationStructure {
	rv := objc.SendIfResponds[GTReplayDecodeGenericAccelerationStructure](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayDecodeGenericAccelerationStructure.DispatchUID]
//   - [GTReplayDecodeGenericAccelerationStructure.SetDispatchUID]
//   - [GTReplayDecodeGenericAccelerationStructure.StreamRef]
//   - [GTReplayDecodeGenericAccelerationStructure.SetStreamRef]
type GTReplayDecodeGenericAccelerationStructure struct {
	GTReplayRequest
}

// GTReplayDecodeGenericAccelerationStructureFromID constructs a [GTReplayDecodeGenericAccelerationStructure] from an objc.ID.
func GTReplayDecodeGenericAccelerationStructureFromID(id objc.ID) GTReplayDecodeGenericAccelerationStructure {
	return GTReplayDecodeGenericAccelerationStructure{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayDecodeGenericAccelerationStructure implements IGTReplayDecodeGenericAccelerationStructure.
var _ IGTReplayDecodeGenericAccelerationStructure = GTReplayDecodeGenericAccelerationStructure{}

// An interface definition for the [GTReplayDecodeGenericAccelerationStructure] class.
//
// # Methods
//
//   - [IGTReplayDecodeGenericAccelerationStructure.DispatchUID]
//   - [IGTReplayDecodeGenericAccelerationStructure.SetDispatchUID]
//   - [IGTReplayDecodeGenericAccelerationStructure.StreamRef]
//   - [IGTReplayDecodeGenericAccelerationStructure.SetStreamRef]
type IGTReplayDecodeGenericAccelerationStructure interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	StreamRef() uint64
	SetStreamRef(value uint64)
}

// Init initializes the instance.
func (g GTReplayDecodeGenericAccelerationStructure) Init() GTReplayDecodeGenericAccelerationStructure {
	rv := objc.SendIfResponds[GTReplayDecodeGenericAccelerationStructure](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayDecodeGenericAccelerationStructure) Autorelease() GTReplayDecodeGenericAccelerationStructure {
	rv := objc.SendIfResponds[GTReplayDecodeGenericAccelerationStructure](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayDecodeGenericAccelerationStructure creates a new GTReplayDecodeGenericAccelerationStructure instance.
func NewGTReplayDecodeGenericAccelerationStructure() GTReplayDecodeGenericAccelerationStructure {
	class := getGTReplayDecodeGenericAccelerationStructureClass()
	rv := objc.SendIfResponds[GTReplayDecodeGenericAccelerationStructure](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayDecodeGenericAccelerationStructureNoRequestID() GTReplayDecodeGenericAccelerationStructure {
	instance := getGTReplayDecodeGenericAccelerationStructureClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayDecodeGenericAccelerationStructureFromID(rv)
}

func NewGTReplayDecodeGenericAccelerationStructureWithCoder(coder objectivec.IObject) GTReplayDecodeGenericAccelerationStructure {
	instance := getGTReplayDecodeGenericAccelerationStructureClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayDecodeGenericAccelerationStructureFromID(rv)
}

func (g GTReplayDecodeGenericAccelerationStructure) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayDecodeGenericAccelerationStructure) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayDecodeGenericAccelerationStructure) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayDecodeGenericAccelerationStructure) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
