// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPCPUCounterAllocator] class.
var (
	_DTKPCPUCounterAllocatorClass     DTKPCPUCounterAllocatorClass
	_DTKPCPUCounterAllocatorClassOnce sync.Once
)

func getDTKPCPUCounterAllocatorClass() DTKPCPUCounterAllocatorClass {
	_DTKPCPUCounterAllocatorClassOnce.Do(func() {
		_DTKPCPUCounterAllocatorClass = DTKPCPUCounterAllocatorClass{class: objc.GetClass("DTKPCPUCounterAllocator")}
	})
	return _DTKPCPUCounterAllocatorClass
}

// GetDTKPCPUCounterAllocatorClass returns the class object for DTKPCPUCounterAllocator.
func GetDTKPCPUCounterAllocatorClass() DTKPCPUCounterAllocatorClass {
	return getDTKPCPUCounterAllocatorClass()
}

type DTKPCPUCounterAllocatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPCPUCounterAllocatorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPCPUCounterAllocatorClass) Alloc() DTKPCPUCounterAllocator {
	rv := objc.SendIfResponds[DTKPCPUCounterAllocator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPCPUCounterAllocator._counterIndexForEventAbsoluteError]
//   - [DTKPCPUCounterAllocator._counterNameForEventError]
//   - [DTKPCPUCounterAllocator._enumerateAllocatedPMCsWithIndex]
//   - [DTKPCPUCounterAllocator._eventExistsEventOut]
//   - [DTKPCPUCounterAllocator._getCurrentClasses]
//   - [DTKPCPUCounterAllocator._hardwareEventCount]
//   - [DTKPCPUCounterAllocator._matchesPMIEvent]
//   - [DTKPCPUCounterAllocator._setErrorFromKpepErrorEventNameError]
//   - [DTKPCPUCounterAllocator.AddPMCEventNameError]
//   - [DTKPCPUCounterAllocator.AllocatedPMIRecord]
//   - [DTKPCPUCounterAllocator.ConfigureHardwareCounters]
//   - [DTKPCPUCounterAllocator.ConfigureHardwarePMIPeriods]
//   - [DTKPCPUCounterAllocator.ConfigurePMIActionIDError]
//   - [DTKPCPUCounterAllocator.Cpu]
//   - [DTKPCPUCounterAllocator.EnumerateAllocatedPMCs]
//   - [DTKPCPUCounterAllocator.ForceCounters]
//   - [DTKPCPUCounterAllocator.KpcClasses]
//   - [DTKPCPUCounterAllocator.PmcEventCount]
//   - [DTKPCPUCounterAllocator.PmiEnabled]
//   - [DTKPCPUCounterAllocator.PmiThreshold]
//   - [DTKPCPUCounterAllocator.RecordConfigWordsIntoBuffer]
//   - [DTKPCPUCounterAllocator.SetPMIEventNamePmiThresholdError]
//   - [DTKPCPUCounterAllocator.StartHardwareCounters]
//   - [DTKPCPUCounterAllocator.StopHardwareCounters]
//   - [DTKPCPUCounterAllocator.UnforceCounters]
//   - [DTKPCPUCounterAllocator.InitWithCPUError]
type DTKPCPUCounterAllocator struct {
	objectivec.Object
}

// DTKPCPUCounterAllocatorFromID constructs a [DTKPCPUCounterAllocator] from an objc.ID.
func DTKPCPUCounterAllocatorFromID(id objc.ID) DTKPCPUCounterAllocator {
	return DTKPCPUCounterAllocator{objectivec.Object{ID: id}}
}

// Ensure DTKPCPUCounterAllocator implements IDTKPCPUCounterAllocator.
var _ IDTKPCPUCounterAllocator = DTKPCPUCounterAllocator{}

// An interface definition for the [DTKPCPUCounterAllocator] class.
//
// # Methods
//
//   - [IDTKPCPUCounterAllocator._counterIndexForEventAbsoluteError]
//   - [IDTKPCPUCounterAllocator._counterNameForEventError]
//   - [IDTKPCPUCounterAllocator._enumerateAllocatedPMCsWithIndex]
//   - [IDTKPCPUCounterAllocator._eventExistsEventOut]
//   - [IDTKPCPUCounterAllocator._getCurrentClasses]
//   - [IDTKPCPUCounterAllocator._hardwareEventCount]
//   - [IDTKPCPUCounterAllocator._matchesPMIEvent]
//   - [IDTKPCPUCounterAllocator._setErrorFromKpepErrorEventNameError]
//   - [IDTKPCPUCounterAllocator.AddPMCEventNameError]
//   - [IDTKPCPUCounterAllocator.AllocatedPMIRecord]
//   - [IDTKPCPUCounterAllocator.ConfigureHardwareCounters]
//   - [IDTKPCPUCounterAllocator.ConfigureHardwarePMIPeriods]
//   - [IDTKPCPUCounterAllocator.ConfigurePMIActionIDError]
//   - [IDTKPCPUCounterAllocator.Cpu]
//   - [IDTKPCPUCounterAllocator.EnumerateAllocatedPMCs]
//   - [IDTKPCPUCounterAllocator.ForceCounters]
//   - [IDTKPCPUCounterAllocator.KpcClasses]
//   - [IDTKPCPUCounterAllocator.PmcEventCount]
//   - [IDTKPCPUCounterAllocator.PmiEnabled]
//   - [IDTKPCPUCounterAllocator.PmiThreshold]
//   - [IDTKPCPUCounterAllocator.RecordConfigWordsIntoBuffer]
//   - [IDTKPCPUCounterAllocator.SetPMIEventNamePmiThresholdError]
//   - [IDTKPCPUCounterAllocator.StartHardwareCounters]
//   - [IDTKPCPUCounterAllocator.StopHardwareCounters]
//   - [IDTKPCPUCounterAllocator.UnforceCounters]
//   - [IDTKPCPUCounterAllocator.InitWithCPUError]
type IDTKPCPUCounterAllocator interface {
	objectivec.IObject

	// Topic: Methods

	_counterIndexForEventAbsoluteError(event objectivec.IObject, absolute bool) (uint64, error)
	_counterNameForEventError(event objectivec.IObject) (objectivec.IObject, error)
	_enumerateAllocatedPMCsWithIndex(index VoidHandler)
	_eventExistsEventOut(exists objectivec.IObject, out []objectivec.IObject) bool
	_getCurrentClasses(classes []objectivec.IObject) uint32
	_hardwareEventCount() uint64
	_matchesPMIEvent(pMIEvent objectivec.IObject) bool
	_setErrorFromKpepErrorEventNameError(kpepError int32, name objectivec.IObject) (int32, error)
	AddPMCEventNameError(name objectivec.IObject) (int32, error)
	AllocatedPMIRecord() IDTKPCPUCounterAllocatorRecord
	ConfigureHardwareCounters(counters []objectivec.IObject) int32
	ConfigureHardwarePMIPeriods(pMIPeriods []objectivec.IObject) int32
	ConfigurePMIActionIDError(id uint32) (int32, error)
	Cpu() IDTKPCPU
	EnumerateAllocatedPMCs(pMCs VoidHandler)
	ForceCounters(counters []objectivec.IObject) int32
	KpcClasses() uint32
	PmcEventCount() uint64
	PmiEnabled() bool
	PmiThreshold() uint64
	RecordConfigWordsIntoBuffer(buffer *uint64) uint64
	SetPMIEventNamePmiThresholdError(name objectivec.IObject, threshold uint64) (int32, error)
	StartHardwareCounters(counters []objectivec.IObject) int32
	StopHardwareCounters(counters []objectivec.IObject) int32
	UnforceCounters(counters []objectivec.IObject) int32
	InitWithCPUError(cpu objectivec.IObject) (DTKPCPUCounterAllocator, error)
}

// Init initializes the instance.
func (d DTKPCPUCounterAllocator) Init() DTKPCPUCounterAllocator {
	rv := objc.SendIfResponds[DTKPCPUCounterAllocator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPCPUCounterAllocator) Autorelease() DTKPCPUCounterAllocator {
	rv := objc.SendIfResponds[DTKPCPUCounterAllocator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPCPUCounterAllocator creates a new DTKPCPUCounterAllocator instance.
func NewDTKPCPUCounterAllocator() DTKPCPUCounterAllocator {
	class := getDTKPCPUCounterAllocatorClass()
	rv := objc.SendIfResponds[DTKPCPUCounterAllocator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPCPUCounterAllocatorWithCPUError(cpu objectivec.IObject) (DTKPCPUCounterAllocator, error) {
	var errorPtr objc.ID
	instance := getDTKPCPUCounterAllocatorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCPU:error:"), cpu, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DTKPCPUCounterAllocator{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DTKPCPUCounterAllocator{}, objc.ErrInitFailed
	}
	return DTKPCPUCounterAllocatorFromID(rv), nil
}

func (d DTKPCPUCounterAllocator) _counterIndexForEventAbsoluteError(event objectivec.IObject, absolute bool) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("_counterIndexForEvent:absolute:error:"), event, absolute, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// CounterIndexForEventAbsoluteError is an exported wrapper for the private method _counterIndexForEventAbsoluteError.
func (d DTKPCPUCounterAllocator) CounterIndexForEventAbsoluteError(event objectivec.IObject, absolute bool) (uint64, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_counterIndexForEvent:absolute:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_counterIndexForEvent:absolute:error:"}
		return 0, err
	}
	return d._counterIndexForEventAbsoluteError(event, absolute)
}

// CanCounterIndexForEventAbsoluteError reports whether the receiver responds to the private selector _counterIndexForEvent:absolute:error:.
func (d DTKPCPUCounterAllocator) CanCounterIndexForEventAbsoluteError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_counterIndexForEvent:absolute:error:"))
}
func (d DTKPCPUCounterAllocator) _counterNameForEventError(event objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_counterNameForEvent:error:"), event, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// CounterNameForEventError is an exported wrapper for the private method _counterNameForEventError.
func (d DTKPCPUCounterAllocator) CounterNameForEventError(event objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_counterNameForEvent:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_counterNameForEvent:error:"}
		return nil, err
	}
	return d._counterNameForEventError(event)
}

// CanCounterNameForEventError reports whether the receiver responds to the private selector _counterNameForEvent:error:.
func (d DTKPCPUCounterAllocator) CanCounterNameForEventError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_counterNameForEvent:error:"))
}
func (d DTKPCPUCounterAllocator) _enumerateAllocatedPMCsWithIndex(index VoidHandler) {
	_block0, _ := NewVoidBlock(index)
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_enumerateAllocatedPMCsWithIndex:"), _block0)
}

// EnumerateAllocatedPMCsWithIndex is an exported wrapper for the private method _enumerateAllocatedPMCsWithIndex.
func (d DTKPCPUCounterAllocator) EnumerateAllocatedPMCsWithIndex(index VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_enumerateAllocatedPMCsWithIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_enumerateAllocatedPMCsWithIndex:"}
		return err
	}
	d._enumerateAllocatedPMCsWithIndex(index)
	return nil
}

// CanEnumerateAllocatedPMCsWithIndex reports whether the receiver responds to the private selector _enumerateAllocatedPMCsWithIndex:.
func (d DTKPCPUCounterAllocator) CanEnumerateAllocatedPMCsWithIndex() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_enumerateAllocatedPMCsWithIndex:"))
}
func (d DTKPCPUCounterAllocator) _eventExistsEventOut(exists objectivec.IObject, out []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_eventExists:eventOut:"), exists, objectivec.IObjectSliceToNSArray(out))
	return rv
}

// EventExistsEventOut is an exported wrapper for the private method _eventExistsEventOut.
func (d DTKPCPUCounterAllocator) EventExistsEventOut(exists objectivec.IObject, out []objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_eventExists:eventOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_eventExists:eventOut:"}
		return false, err
	}
	return d._eventExistsEventOut(exists, out), nil
}

// CanEventExistsEventOut reports whether the receiver responds to the private selector _eventExists:eventOut:.
func (d DTKPCPUCounterAllocator) CanEventExistsEventOut() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_eventExists:eventOut:"))
}
func (d DTKPCPUCounterAllocator) _getCurrentClasses(classes []objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_getCurrentClasses:"), objectivec.IObjectSliceToNSArray(classes))
	return rv
}

// GetCurrentClasses is an exported wrapper for the private method _getCurrentClasses.
func (d DTKPCPUCounterAllocator) GetCurrentClasses(classes []objectivec.IObject) (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_getCurrentClasses:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getCurrentClasses:"}
		return 0, err
	}
	return d._getCurrentClasses(classes), nil
}

// CanGetCurrentClasses reports whether the receiver responds to the private selector _getCurrentClasses:.
func (d DTKPCPUCounterAllocator) CanGetCurrentClasses() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_getCurrentClasses:"))
}
func (d DTKPCPUCounterAllocator) _hardwareEventCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("_hardwareEventCount"))
	return rv
}

// HardwareEventCount is an exported wrapper for the private method _hardwareEventCount.
func (d DTKPCPUCounterAllocator) HardwareEventCount() (uint64, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_hardwareEventCount")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hardwareEventCount"}
		return 0, err
	}
	return d._hardwareEventCount(), nil
}

// CanHardwareEventCount reports whether the receiver responds to the private selector _hardwareEventCount.
func (d DTKPCPUCounterAllocator) CanHardwareEventCount() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_hardwareEventCount"))
}
func (d DTKPCPUCounterAllocator) _matchesPMIEvent(pMIEvent objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_matchesPMIEvent:"), pMIEvent)
	return rv
}

// MatchesPMIEvent is an exported wrapper for the private method _matchesPMIEvent.
func (d DTKPCPUCounterAllocator) MatchesPMIEvent(pMIEvent objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_matchesPMIEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_matchesPMIEvent:"}
		return false, err
	}
	return d._matchesPMIEvent(pMIEvent), nil
}

// CanMatchesPMIEvent reports whether the receiver responds to the private selector _matchesPMIEvent:.
func (d DTKPCPUCounterAllocator) CanMatchesPMIEvent() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_matchesPMIEvent:"))
}
func (d DTKPCPUCounterAllocator) _setErrorFromKpepErrorEventNameError(kpepError int32, name objectivec.IObject) (int32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("_setErrorFromKpepError:eventName:error:"), kpepError, name, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SetErrorFromKpepErrorEventNameError is an exported wrapper for the private method _setErrorFromKpepErrorEventNameError.
func (d DTKPCPUCounterAllocator) SetErrorFromKpepErrorEventNameError(kpepError int32, name objectivec.IObject) (int32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setErrorFromKpepError:eventName:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setErrorFromKpepError:eventName:error:"}
		return 0, err
	}
	return d._setErrorFromKpepErrorEventNameError(kpepError, name)
}

// CanSetErrorFromKpepErrorEventNameError reports whether the receiver responds to the private selector _setErrorFromKpepError:eventName:error:.
func (d DTKPCPUCounterAllocator) CanSetErrorFromKpepErrorEventNameError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setErrorFromKpepError:eventName:error:"))
}
func (d DTKPCPUCounterAllocator) AddPMCEventNameError(name objectivec.IObject) (int32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("addPMCEventName:error:"), name, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (d DTKPCPUCounterAllocator) ConfigureHardwareCounters(counters []objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("configureHardwareCounters:"), objectivec.IObjectSliceToNSArray(counters))
	return rv
}
func (d DTKPCPUCounterAllocator) ConfigureHardwarePMIPeriods(pMIPeriods []objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("configureHardwarePMIPeriods:"), objectivec.IObjectSliceToNSArray(pMIPeriods))
	return rv
}
func (d DTKPCPUCounterAllocator) ConfigurePMIActionIDError(id uint32) (int32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("configurePMIActionID:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (d DTKPCPUCounterAllocator) EnumerateAllocatedPMCs(pMCs VoidHandler) {
	_block0, _ := NewVoidBlock(pMCs)
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("enumerateAllocatedPMCs:"), _block0)
}
func (d DTKPCPUCounterAllocator) ForceCounters(counters []objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("forceCounters:"), objectivec.IObjectSliceToNSArray(counters))
	return rv
}
func (d DTKPCPUCounterAllocator) RecordConfigWordsIntoBuffer(buffer *uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("recordConfigWordsIntoBuffer:"), buffer)
	return rv
}
func (d DTKPCPUCounterAllocator) SetPMIEventNamePmiThresholdError(name objectivec.IObject, threshold uint64) (int32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("setPMIEventName:pmiThreshold:error:"), name, threshold, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (d DTKPCPUCounterAllocator) StartHardwareCounters(counters []objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("startHardwareCounters:"), objectivec.IObjectSliceToNSArray(counters))
	return rv
}
func (d DTKPCPUCounterAllocator) StopHardwareCounters(counters []objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("stopHardwareCounters:"), objectivec.IObjectSliceToNSArray(counters))
	return rv
}
func (d DTKPCPUCounterAllocator) UnforceCounters(counters []objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("unforceCounters:"), objectivec.IObjectSliceToNSArray(counters))
	return rv
}
func (d DTKPCPUCounterAllocator) InitWithCPUError(cpu objectivec.IObject) (DTKPCPUCounterAllocator, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithCPU:error:"), cpu, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DTKPCPUCounterAllocator{}, foundation.NSErrorFrom(errorPtr)
	}
	return DTKPCPUCounterAllocatorFromID(rv), nil

}

func (d DTKPCPUCounterAllocator) AllocatedPMIRecord() IDTKPCPUCounterAllocatorRecord {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allocatedPMIRecord"))
	return DTKPCPUCounterAllocatorRecordFromID(objc.ID(rv))
}
func (d DTKPCPUCounterAllocator) Cpu() IDTKPCPU {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("cpu"))
	return DTKPCPUFromID(objc.ID(rv))
}
func (d DTKPCPUCounterAllocator) KpcClasses() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("kpcClasses"))
	return rv
}
func (d DTKPCPUCounterAllocator) PmcEventCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("pmcEventCount"))
	return rv
}
func (d DTKPCPUCounterAllocator) PmiEnabled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("pmiEnabled"))
	return rv
}
func (d DTKPCPUCounterAllocator) PmiThreshold() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("pmiThreshold"))
	return rv
}

// _enumerateAllocatedPMCsWithIndexSync is a synchronous wrapper around [DTKPCPUCounterAllocator._enumerateAllocatedPMCsWithIndex].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTKPCPUCounterAllocator) _enumerateAllocatedPMCsWithIndexSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	d._enumerateAllocatedPMCsWithIndex(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateAllocatedPMCsSync is a synchronous wrapper around [DTKPCPUCounterAllocator.EnumerateAllocatedPMCs].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTKPCPUCounterAllocator) EnumerateAllocatedPMCsSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	d.EnumerateAllocatedPMCs(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
