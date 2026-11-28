// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTDeviceProcessorTraceState] class.
var (
	_DTDeviceProcessorTraceStateClass     DTDeviceProcessorTraceStateClass
	_DTDeviceProcessorTraceStateClassOnce sync.Once
)

func getDTDeviceProcessorTraceStateClass() DTDeviceProcessorTraceStateClass {
	_DTDeviceProcessorTraceStateClassOnce.Do(func() {
		_DTDeviceProcessorTraceStateClass = DTDeviceProcessorTraceStateClass{class: objc.GetClass("DTDeviceProcessorTraceState")}
	})
	return _DTDeviceProcessorTraceStateClass
}

// GetDTDeviceProcessorTraceStateClass returns the class object for DTDeviceProcessorTraceState.
func GetDTDeviceProcessorTraceStateClass() DTDeviceProcessorTraceStateClass {
	return getDTDeviceProcessorTraceStateClass()
}

type DTDeviceProcessorTraceStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTDeviceProcessorTraceStateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTDeviceProcessorTraceStateClass) Alloc() DTDeviceProcessorTraceState {
	rv := objc.SendIfResponds[DTDeviceProcessorTraceState](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTDeviceProcessorTraceState.AllocatedBufferSize]
//   - [DTDeviceProcessorTraceState.Capabilities]
//   - [DTDeviceProcessorTraceState.DictionaryRepresentation]
//   - [DTDeviceProcessorTraceState.HardwareConfigured]
//   - [DTDeviceProcessorTraceState.RequestedBufferSize]
//   - [DTDeviceProcessorTraceState.SupportsDevTrace]
//   - [DTDeviceProcessorTraceState.SupportsHardware]
//   - [DTDeviceProcessorTraceState.SupportsProdTrace]
//   - [DTDeviceProcessorTraceState.SupportsResume]
//   - [DTDeviceProcessorTraceState.SupportsStreaming]
type DTDeviceProcessorTraceState struct {
	objectivec.Object
}

// DTDeviceProcessorTraceStateFromID constructs a [DTDeviceProcessorTraceState] from an objc.ID.
func DTDeviceProcessorTraceStateFromID(id objc.ID) DTDeviceProcessorTraceState {
	return DTDeviceProcessorTraceState{objectivec.Object{ID: id}}
}

// Ensure DTDeviceProcessorTraceState implements IDTDeviceProcessorTraceState.
var _ IDTDeviceProcessorTraceState = DTDeviceProcessorTraceState{}

// An interface definition for the [DTDeviceProcessorTraceState] class.
//
// # Methods
//
//   - [IDTDeviceProcessorTraceState.AllocatedBufferSize]
//   - [IDTDeviceProcessorTraceState.Capabilities]
//   - [IDTDeviceProcessorTraceState.DictionaryRepresentation]
//   - [IDTDeviceProcessorTraceState.HardwareConfigured]
//   - [IDTDeviceProcessorTraceState.RequestedBufferSize]
//   - [IDTDeviceProcessorTraceState.SupportsDevTrace]
//   - [IDTDeviceProcessorTraceState.SupportsHardware]
//   - [IDTDeviceProcessorTraceState.SupportsProdTrace]
//   - [IDTDeviceProcessorTraceState.SupportsResume]
//   - [IDTDeviceProcessorTraceState.SupportsStreaming]
type IDTDeviceProcessorTraceState interface {
	objectivec.IObject

	// Topic: Methods

	AllocatedBufferSize() foundation.NSNumber
	Capabilities() objectivec.IObject
	DictionaryRepresentation() objectivec.IObject
	HardwareConfigured() bool
	RequestedBufferSize() foundation.NSNumber
	SupportsDevTrace() bool
	SupportsHardware() bool
	SupportsProdTrace() bool
	SupportsResume() bool
	SupportsStreaming() bool
}

// Init initializes the instance.
func (d DTDeviceProcessorTraceState) Init() DTDeviceProcessorTraceState {
	rv := objc.SendIfResponds[DTDeviceProcessorTraceState](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTDeviceProcessorTraceState) Autorelease() DTDeviceProcessorTraceState {
	rv := objc.SendIfResponds[DTDeviceProcessorTraceState](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTDeviceProcessorTraceState creates a new DTDeviceProcessorTraceState instance.
func NewDTDeviceProcessorTraceState() DTDeviceProcessorTraceState {
	class := getDTDeviceProcessorTraceStateClass()
	rv := objc.SendIfResponds[DTDeviceProcessorTraceState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTDeviceProcessorTraceState) Capabilities() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("capabilities"))
	return objectivec.Object{ID: rv}
}
func (d DTDeviceProcessorTraceState) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}

func (d DTDeviceProcessorTraceState) AllocatedBufferSize() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allocatedBufferSize"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (d DTDeviceProcessorTraceState) HardwareConfigured() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hardwareConfigured"))
	return rv
}
func (d DTDeviceProcessorTraceState) RequestedBufferSize() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("requestedBufferSize"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (d DTDeviceProcessorTraceState) SupportsDevTrace() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("supportsDevTrace"))
	return rv
}
func (d DTDeviceProcessorTraceState) SupportsHardware() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("supportsHardware"))
	return rv
}
func (d DTDeviceProcessorTraceState) SupportsProdTrace() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("supportsProdTrace"))
	return rv
}
func (d DTDeviceProcessorTraceState) SupportsResume() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("supportsResume"))
	return rv
}
func (d DTDeviceProcessorTraceState) SupportsStreaming() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("supportsStreaming"))
	return rv
}
