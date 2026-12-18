// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSReportedState] class.
var (
	_SSReportedStateClass     SSReportedStateClass
	_SSReportedStateClassOnce sync.Once
)

func getSSReportedStateClass() SSReportedStateClass {
	_SSReportedStateClassOnce.Do(func() {
		_SSReportedStateClass = SSReportedStateClass{class: objc.GetClass("SSReportedState")}
	})
	return _SSReportedStateClass
}

// GetSSReportedStateClass returns the class object for SSReportedState.
func GetSSReportedStateClass() SSReportedStateClass {
	return getSSReportedStateClass()
}

type SSReportedStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSReportedStateClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSReportedStateClass) Alloc() SSReportedState {
	rv := objc.SendIfResponds[SSReportedState](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSReportedState._addHeartbeat]
//   - [SSReportedState._addVolatileUpdate]
//   - [SSReportedState._markEndMCTEndDateIsInferred]
//   - [SSReportedState.Domain]
//   - [SSReportedState.DurationMachContinuousTime]
//   - [SSReportedState.DurationMs]
//   - [SSReportedState.DurationNanoseconds]
//   - [SSReportedState.DurationSeconds]
//   - [SSReportedState.EndEvent]
//   - [SSReportedState.EndMachContinuousTime]
//   - [SSReportedState.EndMs]
//   - [SSReportedState.EndNanoseconds]
//   - [SSReportedState.EndSeconds]
//   - [SSReportedState.Heartbeats]
//   - [SSReportedState.Label]
//   - [SSReportedState.LastKnownEvent]
//   - [SSReportedState.MutableHeartbeats]
//   - [SSReportedState.MutableVolatile]
//   - [SSReportedState.Pid]
//   - [SSReportedState.ProcessImagePath]
//   - [SSReportedState.ProcessImageUUID]
//   - [SSReportedState.ProcessName]
//   - [SSReportedState.StableMetadata]
//   - [SSReportedState.StableState]
//   - [SSReportedState.StartEvent]
//   - [SSReportedState.StartMachContinuousTime]
//   - [SSReportedState.StartMs]
//   - [SSReportedState.StartNanoseconds]
//   - [SSReportedState.StartSeconds]
//   - [SSReportedState.StateInfo]
//   - [SSReportedState.TimebaseRatio]
//   - [SSReportedState.VolatileMetadataUpdates]
//   - [SSReportedState.VolatileStateUpdates]
//   - [SSReportedState.InitWithInfoVolatileMetadataTimebaseRatioStartMCTStartDateIsInferred]
//   - [SSReportedState.InitWithSignpostEventNameToPlaceholderDict]
//   - [SSReportedState.DebugDescription]
//   - [SSReportedState.Description]
//   - [SSReportedState.Hash]
//   - [SSReportedState.Superclass]
type SSReportedState struct {
	objectivec.Object
}

// SSReportedStateFromID constructs a [SSReportedState] from an objc.ID.
func SSReportedStateFromID(id objc.ID) SSReportedState {
	return SSReportedState{objectivec.Object{ID: id}}
}

// Ensure SSReportedState implements ISSReportedState.
var _ ISSReportedState = SSReportedState{}

// An interface definition for the [SSReportedState] class.
//
// # Methods
//
//   - [ISSReportedState._addHeartbeat]
//   - [ISSReportedState._addVolatileUpdate]
//   - [ISSReportedState._markEndMCTEndDateIsInferred]
//   - [ISSReportedState.Domain]
//   - [ISSReportedState.DurationMachContinuousTime]
//   - [ISSReportedState.DurationMs]
//   - [ISSReportedState.DurationNanoseconds]
//   - [ISSReportedState.DurationSeconds]
//   - [ISSReportedState.EndEvent]
//   - [ISSReportedState.EndMachContinuousTime]
//   - [ISSReportedState.EndMs]
//   - [ISSReportedState.EndNanoseconds]
//   - [ISSReportedState.EndSeconds]
//   - [ISSReportedState.Heartbeats]
//   - [ISSReportedState.Label]
//   - [ISSReportedState.LastKnownEvent]
//   - [ISSReportedState.MutableHeartbeats]
//   - [ISSReportedState.MutableVolatile]
//   - [ISSReportedState.Pid]
//   - [ISSReportedState.ProcessImagePath]
//   - [ISSReportedState.ProcessImageUUID]
//   - [ISSReportedState.ProcessName]
//   - [ISSReportedState.StableMetadata]
//   - [ISSReportedState.StableState]
//   - [ISSReportedState.StartEvent]
//   - [ISSReportedState.StartMachContinuousTime]
//   - [ISSReportedState.StartMs]
//   - [ISSReportedState.StartNanoseconds]
//   - [ISSReportedState.StartSeconds]
//   - [ISSReportedState.StateInfo]
//   - [ISSReportedState.TimebaseRatio]
//   - [ISSReportedState.VolatileMetadataUpdates]
//   - [ISSReportedState.VolatileStateUpdates]
//   - [ISSReportedState.InitWithInfoVolatileMetadataTimebaseRatioStartMCTStartDateIsInferred]
//   - [ISSReportedState.InitWithSignpostEventNameToPlaceholderDict]
//   - [ISSReportedState.DebugDescription]
//   - [ISSReportedState.Description]
//   - [ISSReportedState.Hash]
//   - [ISSReportedState.Superclass]
type ISSReportedState interface {
	objectivec.IObject

	// Topic: Methods

	_addHeartbeat(heartbeat objectivec.IObject)
	_addVolatileUpdate(update objectivec.IObject)
	_markEndMCTEndDateIsInferred(mct uint64, date objectivec.IObject, inferred bool)
	Domain() string
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EndEvent() ISSReportedStateEvent
	EndMachContinuousTime() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	Heartbeats() foundation.INSArray
	Label() string
	LastKnownEvent() ISSReportedStateEvent
	MutableHeartbeats() foundation.INSArray
	MutableVolatile() foundation.INSArray
	Pid() int32
	ProcessImagePath() string
	ProcessImageUUID() foundation.NSUUID
	ProcessName() string
	StableMetadata() foundation.INSDictionary
	StableState() foundation.INSDictionary
	StartEvent() ISSReportedStateEvent
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	StateInfo() ISSReportedStateInfo
	TimebaseRatio() float64
	VolatileMetadataUpdates() foundation.INSArray
	VolatileStateUpdates() foundation.INSArray
	InitWithInfoVolatileMetadataTimebaseRatioStartMCTStartDateIsInferred(info objectivec.IObject, metadata objectivec.IObject, ratio float64, mct uint64, date objectivec.IObject, inferred bool) SSReportedState
	InitWithSignpostEventNameToPlaceholderDict(event objectivec.IObject, dict objectivec.IObject) SSReportedState
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSReportedState) Init() SSReportedState {
	rv := objc.SendIfResponds[SSReportedState](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSReportedState) Autorelease() SSReportedState {
	rv := objc.SendIfResponds[SSReportedState](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSReportedState creates a new SSReportedState instance.
func NewSSReportedState() SSReportedState {
	class := getSSReportedStateClass()
	rv := objc.SendIfResponds[SSReportedState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSReportedStateWithInfoVolatileMetadataTimebaseRatioStartMCTStartDateIsInferred(info objectivec.IObject, metadata objectivec.IObject, ratio float64, mct uint64, date objectivec.IObject, inferred bool) SSReportedState {
	instance := getSSReportedStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInfo:volatileMetadata:timebaseRatio:startMCT:startDate:isInferred:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSReportedState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInfo:volatileMetadata:timebaseRatio:startMCT:startDate:isInferred:"), info, metadata, ratio, mct, date, inferred)
	return SSReportedStateFromID(rv)
}

func NewSSReportedStateWithSignpostEventNameToPlaceholderDict(event objectivec.IObject, dict objectivec.IObject) SSReportedState {
	instance := getSSReportedStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSignpostEvent:nameToPlaceholderDict:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSReportedState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSignpostEvent:nameToPlaceholderDict:"), event, dict)
	return SSReportedStateFromID(rv)
}

func (s SSReportedState) _addHeartbeat(heartbeat objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addHeartbeat:"), heartbeat)
}

// AddHeartbeat is an exported wrapper for the private method _addHeartbeat.
func (s SSReportedState) AddHeartbeat(heartbeat objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addHeartbeat:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addHeartbeat:"}
		return err
	}
	s._addHeartbeat(heartbeat)
	return nil
}

// CanAddHeartbeat reports whether the receiver responds to the private selector _addHeartbeat:.
func (s SSReportedState) CanAddHeartbeat() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addHeartbeat:"))
}
func (s SSReportedState) _addVolatileUpdate(update objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addVolatileUpdate:"), update)
}

// AddVolatileUpdate is an exported wrapper for the private method _addVolatileUpdate.
func (s SSReportedState) AddVolatileUpdate(update objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addVolatileUpdate:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addVolatileUpdate:"}
		return err
	}
	s._addVolatileUpdate(update)
	return nil
}

// CanAddVolatileUpdate reports whether the receiver responds to the private selector _addVolatileUpdate:.
func (s SSReportedState) CanAddVolatileUpdate() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addVolatileUpdate:"))
}
func (s SSReportedState) _markEndMCTEndDateIsInferred(mct uint64, date objectivec.IObject, inferred bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_markEndMCT:endDate:isInferred:"), mct, date, inferred)
}

// MarkEndMCTEndDateIsInferred is an exported wrapper for the private method _markEndMCTEndDateIsInferred.
func (s SSReportedState) MarkEndMCTEndDateIsInferred(mct uint64, date objectivec.IObject, inferred bool) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_markEndMCT:endDate:isInferred:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_markEndMCT:endDate:isInferred:"}
		return err
	}
	s._markEndMCTEndDateIsInferred(mct, date, inferred)
	return nil
}

// CanMarkEndMCTEndDateIsInferred reports whether the receiver responds to the private selector _markEndMCT:endDate:isInferred:.
func (s SSReportedState) CanMarkEndMCTEndDateIsInferred() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_markEndMCT:endDate:isInferred:"))
}
func (s SSReportedState) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSReportedState) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSReportedState) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSReportedState) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSReportedState) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSReportedState) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSReportedState) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSReportedState) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSReportedState) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSReportedState) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSReportedState) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSReportedState) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSReportedState) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSReportedState) InitWithInfoVolatileMetadataTimebaseRatioStartMCTStartDateIsInferred(info objectivec.IObject, metadata objectivec.IObject, ratio float64, mct uint64, date objectivec.IObject, inferred bool) SSReportedState {
	rv := objc.SendIfResponds[SSReportedState](s.ID, objc.Sel("initWithInfo:volatileMetadata:timebaseRatio:startMCT:startDate:isInferred:"), info, metadata, ratio, mct, date, inferred)
	return rv
}
func (s SSReportedState) InitWithSignpostEventNameToPlaceholderDict(event objectivec.IObject, dict objectivec.IObject) SSReportedState {
	rv := objc.SendIfResponds[SSReportedState](s.ID, objc.Sel("initWithSignpostEvent:nameToPlaceholderDict:"), event, dict)
	return rv
}

func (s SSReportedState) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedState) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedState) Domain() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("domain"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedState) EndEvent() ISSReportedStateEvent {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endEvent"))
	return SSReportedStateEventFromID(objc.ID(rv))
}
func (s SSReportedState) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSReportedState) Heartbeats() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("heartbeats"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSReportedState) Label() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedState) LastKnownEvent() ISSReportedStateEvent {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("lastKnownEvent"))
	return SSReportedStateEventFromID(objc.ID(rv))
}
func (s SSReportedState) MutableHeartbeats() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableHeartbeats"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSReportedState) MutableVolatile() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableVolatile"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSReportedState) Pid() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("pid"))
	return rv
}
func (s SSReportedState) ProcessImagePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processImagePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedState) ProcessImageUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processImageUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SSReportedState) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedState) StableMetadata() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stableMetadata"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSReportedState) StableState() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stableState"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSReportedState) StartEvent() ISSReportedStateEvent {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startEvent"))
	return SSReportedStateEventFromID(objc.ID(rv))
}
func (s SSReportedState) StateInfo() ISSReportedStateInfo {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stateInfo"))
	return SSReportedStateInfoFromID(objc.ID(rv))
}
func (s SSReportedState) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSReportedState) VolatileMetadataUpdates() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("volatileMetadataUpdates"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSReportedState) VolatileStateUpdates() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("volatileStateUpdates"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
