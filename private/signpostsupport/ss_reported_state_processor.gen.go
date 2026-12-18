// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSReportedStateProcessor] class.
var (
	_SSReportedStateProcessorClass     SSReportedStateProcessorClass
	_SSReportedStateProcessorClassOnce sync.Once
)

func getSSReportedStateProcessorClass() SSReportedStateProcessorClass {
	_SSReportedStateProcessorClassOnce.Do(func() {
		_SSReportedStateProcessorClass = SSReportedStateProcessorClass{class: objc.GetClass("SSReportedStateProcessor")}
	})
	return _SSReportedStateProcessorClass
}

// GetSSReportedStateProcessorClass returns the class object for SSReportedStateProcessor.
func GetSSReportedStateProcessorClass() SSReportedStateProcessorClass {
	return getSSReportedStateProcessorClass()
}

type SSReportedStateProcessorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSReportedStateProcessorClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSReportedStateProcessorClass) Alloc() SSReportedStateProcessor {
	rv := objc.SendIfResponds[SSReportedStateProcessor](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSReportedStateProcessor._calculatedPredicate]
//   - [SSReportedStateProcessor._caresAboutVolatile]
//   - [SSReportedStateProcessor._hasRateLimitBlocks]
//   - [SSReportedStateProcessor._syncAddInFlightStartingState]
//   - [SSReportedStateProcessor._syncAddRateLimitStartPidDomain]
//   - [SSReportedStateProcessor._syncHandleHeartbeatEvent]
//   - [SSReportedStateProcessor._syncHandlePossibleRateLimitEndNameToPlaceholderDictOut]
//   - [SSReportedStateProcessor._syncHandleTransitionEvent]
//   - [SSReportedStateProcessor._syncHandleTransitionForDomainPidIsInferredMctDateStartingState]
//   - [SSReportedStateProcessor._syncHandleVolatileUpdate]
//   - [SSReportedStateProcessor._syncInFlightBeginForPIDDomain]
//   - [SSReportedStateProcessor._syncRateLimitStartEvent]
//   - [SSReportedStateProcessor._syncRateLimitStartForPIDDomain]
//   - [SSReportedStateProcessor._syncRemoveInFlightForPIDDomain]
//   - [SSReportedStateProcessor._syncRemoveRateLimitForPIDDomain]
//   - [SSReportedStateProcessor.CaresAboutSubsystemCategoryPidProcessName]
//   - [SSReportedStateProcessor.DedicatedExtractor]
//   - [SSReportedStateProcessor.DeviceRebootedOrReadingSessionFinishedLastKnownDate]
//   - [SSReportedStateProcessor.FilterPredicate]
//   - [SSReportedStateProcessor.HandleSignpostEvent]
//   - [SSReportedStateProcessor.InFlightRateLimit]
//   - [SSReportedStateProcessor.SetInFlightRateLimit]
//   - [SSReportedStateProcessor.InFlightStates]
//   - [SSReportedStateProcessor.SetInFlightStates]
//   - [SSReportedStateProcessor.MonitorHeartbeats]
//   - [SSReportedStateProcessor.SetRateLimitWindowEndBlock]
//   - [SSReportedStateProcessor.SetRateLimitWindowStartBlock]
//   - [SSReportedStateProcessor.InitWithTransitionBlockVolatileUpdateBlockRateLimitStartBlockRateLimitEndBlockStateHeartbeatBlockMonitorHeartbeatsErrorOut]
type SSReportedStateProcessor struct {
	objectivec.Object
}

// SSReportedStateProcessorFromID constructs a [SSReportedStateProcessor] from an objc.ID.
func SSReportedStateProcessorFromID(id objc.ID) SSReportedStateProcessor {
	return SSReportedStateProcessor{objectivec.Object{ID: id}}
}

// Ensure SSReportedStateProcessor implements ISSReportedStateProcessor.
var _ ISSReportedStateProcessor = SSReportedStateProcessor{}

// An interface definition for the [SSReportedStateProcessor] class.
//
// # Methods
//
//   - [ISSReportedStateProcessor._calculatedPredicate]
//   - [ISSReportedStateProcessor._caresAboutVolatile]
//   - [ISSReportedStateProcessor._hasRateLimitBlocks]
//   - [ISSReportedStateProcessor._syncAddInFlightStartingState]
//   - [ISSReportedStateProcessor._syncAddRateLimitStartPidDomain]
//   - [ISSReportedStateProcessor._syncHandleHeartbeatEvent]
//   - [ISSReportedStateProcessor._syncHandlePossibleRateLimitEndNameToPlaceholderDictOut]
//   - [ISSReportedStateProcessor._syncHandleTransitionEvent]
//   - [ISSReportedStateProcessor._syncHandleTransitionForDomainPidIsInferredMctDateStartingState]
//   - [ISSReportedStateProcessor._syncHandleVolatileUpdate]
//   - [ISSReportedStateProcessor._syncInFlightBeginForPIDDomain]
//   - [ISSReportedStateProcessor._syncRateLimitStartEvent]
//   - [ISSReportedStateProcessor._syncRateLimitStartForPIDDomain]
//   - [ISSReportedStateProcessor._syncRemoveInFlightForPIDDomain]
//   - [ISSReportedStateProcessor._syncRemoveRateLimitForPIDDomain]
//   - [ISSReportedStateProcessor.CaresAboutSubsystemCategoryPidProcessName]
//   - [ISSReportedStateProcessor.DedicatedExtractor]
//   - [ISSReportedStateProcessor.DeviceRebootedOrReadingSessionFinishedLastKnownDate]
//   - [ISSReportedStateProcessor.FilterPredicate]
//   - [ISSReportedStateProcessor.HandleSignpostEvent]
//   - [ISSReportedStateProcessor.InFlightRateLimit]
//   - [ISSReportedStateProcessor.SetInFlightRateLimit]
//   - [ISSReportedStateProcessor.InFlightStates]
//   - [ISSReportedStateProcessor.SetInFlightStates]
//   - [ISSReportedStateProcessor.MonitorHeartbeats]
//   - [ISSReportedStateProcessor.SetRateLimitWindowEndBlock]
//   - [ISSReportedStateProcessor.SetRateLimitWindowStartBlock]
//   - [ISSReportedStateProcessor.InitWithTransitionBlockVolatileUpdateBlockRateLimitStartBlockRateLimitEndBlockStateHeartbeatBlockMonitorHeartbeatsErrorOut]
type ISSReportedStateProcessor interface {
	objectivec.IObject

	// Topic: Methods

	_calculatedPredicate() objectivec.IObject
	_caresAboutVolatile() bool
	_hasRateLimitBlocks() bool
	_syncAddInFlightStartingState(state objectivec.IObject)
	_syncAddRateLimitStartPidDomain(start objectivec.IObject, pid int32, domain objectivec.IObject)
	_syncHandleHeartbeatEvent(event objectivec.IObject) bool
	_syncHandlePossibleRateLimitEndNameToPlaceholderDictOut(end objectivec.IObject, out *objc.ID) bool
	_syncHandleTransitionEvent(event objectivec.IObject) bool
	_syncHandleTransitionForDomainPidIsInferredMctDateStartingState(domain objectivec.IObject, pid int32, inferred bool, mct uint64, date objectivec.IObject, state objectivec.IObject) bool
	_syncHandleVolatileUpdate(update objectivec.IObject) bool
	_syncInFlightBeginForPIDDomain(pid int32, domain objectivec.IObject) objectivec.IObject
	_syncRateLimitStartEvent(event objectivec.IObject) bool
	_syncRateLimitStartForPIDDomain(pid int32, domain objectivec.IObject) objectivec.IObject
	_syncRemoveInFlightForPIDDomain(pid int32, domain objectivec.IObject)
	_syncRemoveRateLimitForPIDDomain(pid int32, domain objectivec.IObject)
	CaresAboutSubsystemCategoryPidProcessName(subsystem objectivec.IObject, category objectivec.IObject, pid int32, name objectivec.IObject) bool
	DedicatedExtractor() objectivec.IObject
	DeviceRebootedOrReadingSessionFinishedLastKnownDate(finished uint64, date objectivec.IObject) bool
	FilterPredicate() foundation.NSPredicate
	HandleSignpostEvent(event objectivec.IObject) bool
	InFlightRateLimit() foundation.INSDictionary
	SetInFlightRateLimit(value foundation.INSDictionary)
	InFlightStates() foundation.INSDictionary
	SetInFlightStates(value foundation.INSDictionary)
	MonitorHeartbeats() bool
	SetRateLimitWindowEndBlock(block VoidHandler)
	SetRateLimitWindowStartBlock(block VoidHandler)
	InitWithTransitionBlockVolatileUpdateBlockRateLimitStartBlockRateLimitEndBlockStateHeartbeatBlockMonitorHeartbeatsErrorOut(block VoidHandler, block2 VoidHandler, block3 VoidHandler, block4 VoidHandler, block5 VoidHandler, heartbeats bool, out *objc.ID) SSReportedStateProcessor
}

// Init initializes the instance.
func (s SSReportedStateProcessor) Init() SSReportedStateProcessor {
	rv := objc.SendIfResponds[SSReportedStateProcessor](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSReportedStateProcessor) Autorelease() SSReportedStateProcessor {
	rv := objc.SendIfResponds[SSReportedStateProcessor](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSReportedStateProcessor creates a new SSReportedStateProcessor instance.
func NewSSReportedStateProcessor() SSReportedStateProcessor {
	class := getSSReportedStateProcessorClass()
	rv := objc.SendIfResponds[SSReportedStateProcessor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSReportedStateProcessor) _calculatedPredicate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_calculatedPredicate"))
	return objectivec.Object{ID: rv}
}

// CalculatedPredicate is an exported wrapper for the private method _calculatedPredicate.
func (s SSReportedStateProcessor) CalculatedPredicate() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_calculatedPredicate")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculatedPredicate"}
		return nil, err
	}
	return s._calculatedPredicate(), nil
}

// CanCalculatedPredicate reports whether the receiver responds to the private selector _calculatedPredicate.
func (s SSReportedStateProcessor) CanCalculatedPredicate() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_calculatedPredicate"))
}
func (s SSReportedStateProcessor) _caresAboutVolatile() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_caresAboutVolatile"))
	return rv
}

// CaresAboutVolatile is an exported wrapper for the private method _caresAboutVolatile.
func (s SSReportedStateProcessor) CaresAboutVolatile() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_caresAboutVolatile")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_caresAboutVolatile"}
		return false, err
	}
	return s._caresAboutVolatile(), nil
}

// CanCaresAboutVolatile reports whether the receiver responds to the private selector _caresAboutVolatile.
func (s SSReportedStateProcessor) CanCaresAboutVolatile() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_caresAboutVolatile"))
}
func (s SSReportedStateProcessor) _hasRateLimitBlocks() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasRateLimitBlocks"))
	return rv
}

// HasRateLimitBlocks is an exported wrapper for the private method _hasRateLimitBlocks.
func (s SSReportedStateProcessor) HasRateLimitBlocks() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasRateLimitBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasRateLimitBlocks"}
		return false, err
	}
	return s._hasRateLimitBlocks(), nil
}

// CanHasRateLimitBlocks reports whether the receiver responds to the private selector _hasRateLimitBlocks.
func (s SSReportedStateProcessor) CanHasRateLimitBlocks() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasRateLimitBlocks"))
}
func (s SSReportedStateProcessor) _syncAddInFlightStartingState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_syncAddInFlightStartingState:"), state)
}

// SyncAddInFlightStartingState is an exported wrapper for the private method _syncAddInFlightStartingState.
func (s SSReportedStateProcessor) SyncAddInFlightStartingState(state objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_syncAddInFlightStartingState:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncAddInFlightStartingState:"}
		return err
	}
	s._syncAddInFlightStartingState(state)
	return nil
}

// CanSyncAddInFlightStartingState reports whether the receiver responds to the private selector _syncAddInFlightStartingState:.
func (s SSReportedStateProcessor) CanSyncAddInFlightStartingState() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_syncAddInFlightStartingState:"))
}
func (s SSReportedStateProcessor) _syncAddRateLimitStartPidDomain(start objectivec.IObject, pid int32, domain objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_syncAddRateLimitStart:pid:domain:"), start, pid, domain)
}

// SyncAddRateLimitStartPidDomain is an exported wrapper for the private method _syncAddRateLimitStartPidDomain.
func (s SSReportedStateProcessor) SyncAddRateLimitStartPidDomain(start objectivec.IObject, pid int32, domain objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_syncAddRateLimitStart:pid:domain:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncAddRateLimitStart:pid:domain:"}
		return err
	}
	s._syncAddRateLimitStartPidDomain(start, pid, domain)
	return nil
}

// CanSyncAddRateLimitStartPidDomain reports whether the receiver responds to the private selector _syncAddRateLimitStart:pid:domain:.
func (s SSReportedStateProcessor) CanSyncAddRateLimitStartPidDomain() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_syncAddRateLimitStart:pid:domain:"))
}
func (s SSReportedStateProcessor) _syncHandleHeartbeatEvent(event objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_syncHandleHeartbeatEvent:"), event)
	return rv
}

// SyncHandleHeartbeatEvent is an exported wrapper for the private method _syncHandleHeartbeatEvent.
func (s SSReportedStateProcessor) SyncHandleHeartbeatEvent(event objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_syncHandleHeartbeatEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncHandleHeartbeatEvent:"}
		return false, err
	}
	return s._syncHandleHeartbeatEvent(event), nil
}

// CanSyncHandleHeartbeatEvent reports whether the receiver responds to the private selector _syncHandleHeartbeatEvent:.
func (s SSReportedStateProcessor) CanSyncHandleHeartbeatEvent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_syncHandleHeartbeatEvent:"))
}
func (s SSReportedStateProcessor) _syncHandlePossibleRateLimitEndNameToPlaceholderDictOut(end objectivec.IObject, out *objc.ID) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_syncHandlePossibleRateLimitEnd:nameToPlaceholderDictOut:"), end, unsafe.Pointer(out))
	return rv
}

// SyncHandlePossibleRateLimitEndNameToPlaceholderDictOut is an exported wrapper for the private method _syncHandlePossibleRateLimitEndNameToPlaceholderDictOut.
func (s SSReportedStateProcessor) SyncHandlePossibleRateLimitEndNameToPlaceholderDictOut(end objectivec.IObject, out *objc.ID) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_syncHandlePossibleRateLimitEnd:nameToPlaceholderDictOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncHandlePossibleRateLimitEnd:nameToPlaceholderDictOut:"}
		return false, err
	}
	return s._syncHandlePossibleRateLimitEndNameToPlaceholderDictOut(end, out), nil
}

// CanSyncHandlePossibleRateLimitEndNameToPlaceholderDictOut reports whether the receiver responds to the private selector _syncHandlePossibleRateLimitEnd:nameToPlaceholderDictOut:.
func (s SSReportedStateProcessor) CanSyncHandlePossibleRateLimitEndNameToPlaceholderDictOut() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_syncHandlePossibleRateLimitEnd:nameToPlaceholderDictOut:"))
}
func (s SSReportedStateProcessor) _syncHandleTransitionEvent(event objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_syncHandleTransitionEvent:"), event)
	return rv
}

// SyncHandleTransitionEvent is an exported wrapper for the private method _syncHandleTransitionEvent.
func (s SSReportedStateProcessor) SyncHandleTransitionEvent(event objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_syncHandleTransitionEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncHandleTransitionEvent:"}
		return false, err
	}
	return s._syncHandleTransitionEvent(event), nil
}

// CanSyncHandleTransitionEvent reports whether the receiver responds to the private selector _syncHandleTransitionEvent:.
func (s SSReportedStateProcessor) CanSyncHandleTransitionEvent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_syncHandleTransitionEvent:"))
}
func (s SSReportedStateProcessor) _syncHandleTransitionForDomainPidIsInferredMctDateStartingState(domain objectivec.IObject, pid int32, inferred bool, mct uint64, date objectivec.IObject, state objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_syncHandleTransitionForDomain:pid:isInferred:mct:date:startingState:"), domain, pid, inferred, mct, date, state)
	return rv
}

// SyncHandleTransitionForDomainPidIsInferredMctDateStartingState is an exported wrapper for the private method _syncHandleTransitionForDomainPidIsInferredMctDateStartingState.
func (s SSReportedStateProcessor) SyncHandleTransitionForDomainPidIsInferredMctDateStartingState(domain objectivec.IObject, pid int32, inferred bool, mct uint64, date objectivec.IObject, state objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_syncHandleTransitionForDomain:pid:isInferred:mct:date:startingState:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncHandleTransitionForDomain:pid:isInferred:mct:date:startingState:"}
		return false, err
	}
	return s._syncHandleTransitionForDomainPidIsInferredMctDateStartingState(domain, pid, inferred, mct, date, state), nil
}

// CanSyncHandleTransitionForDomainPidIsInferredMctDateStartingState reports whether the receiver responds to the private selector _syncHandleTransitionForDomain:pid:isInferred:mct:date:startingState:.
func (s SSReportedStateProcessor) CanSyncHandleTransitionForDomainPidIsInferredMctDateStartingState() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_syncHandleTransitionForDomain:pid:isInferred:mct:date:startingState:"))
}
func (s SSReportedStateProcessor) _syncHandleVolatileUpdate(update objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_syncHandleVolatileUpdate:"), update)
	return rv
}

// SyncHandleVolatileUpdate is an exported wrapper for the private method _syncHandleVolatileUpdate.
func (s SSReportedStateProcessor) SyncHandleVolatileUpdate(update objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_syncHandleVolatileUpdate:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncHandleVolatileUpdate:"}
		return false, err
	}
	return s._syncHandleVolatileUpdate(update), nil
}

// CanSyncHandleVolatileUpdate reports whether the receiver responds to the private selector _syncHandleVolatileUpdate:.
func (s SSReportedStateProcessor) CanSyncHandleVolatileUpdate() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_syncHandleVolatileUpdate:"))
}
func (s SSReportedStateProcessor) _syncInFlightBeginForPIDDomain(pid int32, domain objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_syncInFlightBeginForPID:domain:"), pid, domain)
	return objectivec.Object{ID: rv}
}

// SyncInFlightBeginForPIDDomain is an exported wrapper for the private method _syncInFlightBeginForPIDDomain.
func (s SSReportedStateProcessor) SyncInFlightBeginForPIDDomain(pid int32, domain objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_syncInFlightBeginForPID:domain:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncInFlightBeginForPID:domain:"}
		return nil, err
	}
	return s._syncInFlightBeginForPIDDomain(pid, domain), nil
}

// CanSyncInFlightBeginForPIDDomain reports whether the receiver responds to the private selector _syncInFlightBeginForPID:domain:.
func (s SSReportedStateProcessor) CanSyncInFlightBeginForPIDDomain() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_syncInFlightBeginForPID:domain:"))
}
func (s SSReportedStateProcessor) _syncRateLimitStartEvent(event objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_syncRateLimitStartEvent:"), event)
	return rv
}

// SyncRateLimitStartEvent is an exported wrapper for the private method _syncRateLimitStartEvent.
func (s SSReportedStateProcessor) SyncRateLimitStartEvent(event objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_syncRateLimitStartEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncRateLimitStartEvent:"}
		return false, err
	}
	return s._syncRateLimitStartEvent(event), nil
}

// CanSyncRateLimitStartEvent reports whether the receiver responds to the private selector _syncRateLimitStartEvent:.
func (s SSReportedStateProcessor) CanSyncRateLimitStartEvent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_syncRateLimitStartEvent:"))
}
func (s SSReportedStateProcessor) _syncRateLimitStartForPIDDomain(pid int32, domain objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_syncRateLimitStartForPID:domain:"), pid, domain)
	return objectivec.Object{ID: rv}
}

// SyncRateLimitStartForPIDDomain is an exported wrapper for the private method _syncRateLimitStartForPIDDomain.
func (s SSReportedStateProcessor) SyncRateLimitStartForPIDDomain(pid int32, domain objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_syncRateLimitStartForPID:domain:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncRateLimitStartForPID:domain:"}
		return nil, err
	}
	return s._syncRateLimitStartForPIDDomain(pid, domain), nil
}

// CanSyncRateLimitStartForPIDDomain reports whether the receiver responds to the private selector _syncRateLimitStartForPID:domain:.
func (s SSReportedStateProcessor) CanSyncRateLimitStartForPIDDomain() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_syncRateLimitStartForPID:domain:"))
}
func (s SSReportedStateProcessor) _syncRemoveInFlightForPIDDomain(pid int32, domain objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_syncRemoveInFlightForPID:domain:"), pid, domain)
}

// SyncRemoveInFlightForPIDDomain is an exported wrapper for the private method _syncRemoveInFlightForPIDDomain.
func (s SSReportedStateProcessor) SyncRemoveInFlightForPIDDomain(pid int32, domain objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_syncRemoveInFlightForPID:domain:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncRemoveInFlightForPID:domain:"}
		return err
	}
	s._syncRemoveInFlightForPIDDomain(pid, domain)
	return nil
}

// CanSyncRemoveInFlightForPIDDomain reports whether the receiver responds to the private selector _syncRemoveInFlightForPID:domain:.
func (s SSReportedStateProcessor) CanSyncRemoveInFlightForPIDDomain() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_syncRemoveInFlightForPID:domain:"))
}
func (s SSReportedStateProcessor) _syncRemoveRateLimitForPIDDomain(pid int32, domain objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_syncRemoveRateLimitForPID:domain:"), pid, domain)
}

// SyncRemoveRateLimitForPIDDomain is an exported wrapper for the private method _syncRemoveRateLimitForPIDDomain.
func (s SSReportedStateProcessor) SyncRemoveRateLimitForPIDDomain(pid int32, domain objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_syncRemoveRateLimitForPID:domain:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncRemoveRateLimitForPID:domain:"}
		return err
	}
	s._syncRemoveRateLimitForPIDDomain(pid, domain)
	return nil
}

// CanSyncRemoveRateLimitForPIDDomain reports whether the receiver responds to the private selector _syncRemoveRateLimitForPID:domain:.
func (s SSReportedStateProcessor) CanSyncRemoveRateLimitForPIDDomain() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_syncRemoveRateLimitForPID:domain:"))
}
func (s SSReportedStateProcessor) CaresAboutSubsystemCategoryPidProcessName(subsystem objectivec.IObject, category objectivec.IObject, pid int32, name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("caresAboutSubsystem:category:pid:processName:"), subsystem, category, pid, name)
	return rv
}
func (s SSReportedStateProcessor) DedicatedExtractor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dedicatedExtractor"))
	return objectivec.Object{ID: rv}
}
func (s SSReportedStateProcessor) DeviceRebootedOrReadingSessionFinishedLastKnownDate(finished uint64, date objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("deviceRebootedOrReadingSessionFinished:lastKnownDate:"), finished, date)
	return rv
}
func (s SSReportedStateProcessor) HandleSignpostEvent(event objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("handleSignpostEvent:"), event)
	return rv
}

var _ssreportedstateprocessor_setratelimitwindowendblock_p0_key byte

func (s SSReportedStateProcessor) SetRateLimitWindowEndBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRateLimitWindowEndBlock:"), _block0)
}

var _ssreportedstateprocessor_setratelimitwindowstartblock_p0_key byte

func (s SSReportedStateProcessor) SetRateLimitWindowStartBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRateLimitWindowStartBlock:"), _block0)
}
func (s SSReportedStateProcessor) InitWithTransitionBlockVolatileUpdateBlockRateLimitStartBlockRateLimitEndBlockStateHeartbeatBlockMonitorHeartbeatsErrorOut(block VoidHandler, block2 VoidHandler, block3 VoidHandler, block4 VoidHandler, block5 VoidHandler, heartbeats bool, out *objc.ID) SSReportedStateProcessor {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	_block1, _cleanup1 := NewVoidBlock(block2)
	defer _cleanup1()
	_block2, _cleanup2 := NewVoidBlock(block3)
	defer _cleanup2()
	_block3, _cleanup3 := NewVoidBlock(block4)
	defer _cleanup3()
	_block4, _cleanup4 := NewVoidBlock(block5)
	defer _cleanup4()
	rv := objc.SendIfResponds[SSReportedStateProcessor](s.ID, objc.Sel("initWithTransitionBlock:volatileUpdateBlock:rateLimitStartBlock:rateLimitEndBlock:stateHeartbeatBlock:monitorHeartbeats:errorOut:"), _block0, _block1, _block2, _block3, _block4, heartbeats, out)
	return rv
}

func (s SSReportedStateProcessor) FilterPredicate() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("filterPredicate"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (s SSReportedStateProcessor) InFlightRateLimit() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightRateLimit"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSReportedStateProcessor) SetInFlightRateLimit(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInFlightRateLimit:"), value)
}
func (s SSReportedStateProcessor) InFlightStates() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightStates"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSReportedStateProcessor) SetInFlightStates(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInFlightStates:"), value)
}
func (s SSReportedStateProcessor) MonitorHeartbeats() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("monitorHeartbeats"))
	return rv
}

// SetRateLimitWindowEndBlockSync is a synchronous wrapper around [SSReportedStateProcessor.SetRateLimitWindowEndBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SSReportedStateProcessor) SetRateLimitWindowEndBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetRateLimitWindowEndBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetRateLimitWindowStartBlockSync is a synchronous wrapper around [SSReportedStateProcessor.SetRateLimitWindowStartBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SSReportedStateProcessor) SetRateLimitWindowStartBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetRateLimitWindowStartBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
