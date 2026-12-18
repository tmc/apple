// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPTriggerPMI] class.
var (
	_DTKPTriggerPMIClass     DTKPTriggerPMIClass
	_DTKPTriggerPMIClassOnce sync.Once
)

func getDTKPTriggerPMIClass() DTKPTriggerPMIClass {
	_DTKPTriggerPMIClassOnce.Do(func() {
		_DTKPTriggerPMIClass = DTKPTriggerPMIClass{class: objc.GetClass("DTKPTriggerPMI")}
	})
	return _DTKPTriggerPMIClass
}

// GetDTKPTriggerPMIClass returns the class object for DTKPTriggerPMI.
func GetDTKPTriggerPMIClass() DTKPTriggerPMIClass {
	return getDTKPTriggerPMIClass()
}

type DTKPTriggerPMIClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPTriggerPMIClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPTriggerPMIClass) Alloc() DTKPTriggerPMI {
	rv := objc.SendIfResponds[DTKPTriggerPMI](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPTriggerPMI._recordConfigWordsIntoBuffer]
//   - [DTKPTriggerPMI.PmiEventNameOrAlias]
//   - [DTKPTriggerPMI.SetPMIEventNamedThresholdError]
//   - [DTKPTriggerPMI.ThresholdCount]
type DTKPTriggerPMI struct {
	DTKPTrigger
}

// DTKPTriggerPMIFromID constructs a [DTKPTriggerPMI] from an objc.ID.
func DTKPTriggerPMIFromID(id objc.ID) DTKPTriggerPMI {
	return DTKPTriggerPMI{DTKPTrigger: DTKPTriggerFromID(id)}
}

// Ensure DTKPTriggerPMI implements IDTKPTriggerPMI.
var _ IDTKPTriggerPMI = DTKPTriggerPMI{}

// An interface definition for the [DTKPTriggerPMI] class.
//
// # Methods
//
//   - [IDTKPTriggerPMI._recordConfigWordsIntoBuffer]
//   - [IDTKPTriggerPMI.PmiEventNameOrAlias]
//   - [IDTKPTriggerPMI.SetPMIEventNamedThresholdError]
//   - [IDTKPTriggerPMI.ThresholdCount]
type IDTKPTriggerPMI interface {
	IDTKPTrigger

	// Topic: Methods

	_recordConfigWordsIntoBuffer(buffer *uint64) uint64
	PmiEventNameOrAlias() string
	SetPMIEventNamedThresholdError(named objectivec.IObject, threshold uint64) (int32, error)
	ThresholdCount() uint64
}

// Init initializes the instance.
func (d DTKPTriggerPMI) Init() DTKPTriggerPMI {
	rv := objc.SendIfResponds[DTKPTriggerPMI](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPTriggerPMI) Autorelease() DTKPTriggerPMI {
	rv := objc.SendIfResponds[DTKPTriggerPMI](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPTriggerPMI creates a new DTKPTriggerPMI instance.
func NewDTKPTriggerPMI() DTKPTriggerPMI {
	class := getDTKPTriggerPMIClass()
	rv := objc.SendIfResponds[DTKPTriggerPMI](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPTriggerPMIWithCounterAllocatorProviderRecountConfiguration(provider objectivec.IObject, configuration objectivec.IObject) DTKPTriggerPMI {
	instance := getDTKPTriggerPMIClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCounterAllocatorProvider:recountConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPTriggerPMI{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCounterAllocatorProvider:recountConfiguration:"), provider, configuration)
	return DTKPTriggerPMIFromID(rv)
}

func (d DTKPTriggerPMI) _recordConfigWordsIntoBuffer(buffer *uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("_recordConfigWordsIntoBuffer:"), unsafe.Pointer(buffer))
	return rv
}

// RecordConfigWordsIntoBuffer is an exported wrapper for the private method _recordConfigWordsIntoBuffer.
func (d DTKPTriggerPMI) RecordConfigWordsIntoBuffer(buffer *uint64) (uint64, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_recordConfigWordsIntoBuffer:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_recordConfigWordsIntoBuffer:"}
		return 0, err
	}
	return d._recordConfigWordsIntoBuffer(buffer), nil
}

// CanRecordConfigWordsIntoBuffer reports whether the receiver responds to the private selector _recordConfigWordsIntoBuffer:.
func (d DTKPTriggerPMI) CanRecordConfigWordsIntoBuffer() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_recordConfigWordsIntoBuffer:"))
}
func (d DTKPTriggerPMI) SetPMIEventNamedThresholdError(named objectivec.IObject, threshold uint64) (int32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("setPMIEventNamed:threshold:error:"), named, threshold, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

func (d DTKPTriggerPMI) PmiEventNameOrAlias() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pmiEventNameOrAlias"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPTriggerPMI) ThresholdCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("thresholdCount"))
	return rv
}
