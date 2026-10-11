// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostCAInstrumentationProcessor] class.
var (
	_SignpostCAInstrumentationProcessorClass     SignpostCAInstrumentationProcessorClass
	_SignpostCAInstrumentationProcessorClassOnce sync.Once
)

func getSignpostCAInstrumentationProcessorClass() SignpostCAInstrumentationProcessorClass {
	_SignpostCAInstrumentationProcessorClassOnce.Do(func() {
		_SignpostCAInstrumentationProcessorClass = SignpostCAInstrumentationProcessorClass{class: objc.GetClass("SignpostCAInstrumentationProcessor")}
	})
	return _SignpostCAInstrumentationProcessorClass
}

// GetSignpostCAInstrumentationProcessorClass returns the class object for SignpostCAInstrumentationProcessor.
func GetSignpostCAInstrumentationProcessorClass() SignpostCAInstrumentationProcessorClass {
	return getSignpostCAInstrumentationProcessorClass()
}

type SignpostCAInstrumentationProcessorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostCAInstrumentationProcessorClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostCAInstrumentationProcessorClass) Alloc() SignpostCAInstrumentationProcessor {
	rv := objc.SendIfResponds[SignpostCAInstrumentationProcessor](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostCAInstrumentationProcessor.HandleSignpostInterval]
//   - [SignpostCAInstrumentationProcessor._handleClientDrawableInterval]
//   - [SignpostCAInstrumentationProcessor._updatesMatchingFrameLifetime]
//   - [SignpostCAInstrumentationProcessor._handleUpdateSequenceInterval]
//   - [SignpostCAInstrumentationProcessor.HandleDeviceReboot]
//   - [SignpostCAInstrumentationProcessor._cleanupStateWithSeed]
//   - [SignpostCAInstrumentationProcessor._removeOrphansFromQueuePreceedingMCTTimebaseRatio]
//   - [SignpostCAInstrumentationProcessor._handleContextInfo]
//   - [SignpostCAInstrumentationProcessor._handleRenderInterval]
//   - [SignpostCAInstrumentationProcessor._handleFrameLifetimeInterval]
//   - [SignpostCAInstrumentationProcessor._handleFrameLifetimeBeginIsLong]
//   - [SignpostCAInstrumentationProcessor.HandleSignpostEvent]
//   - [SignpostCAInstrumentationProcessor._handleFrameLatencyInterval]
//   - [SignpostCAInstrumentationProcessor._handleCommitInterval]
//   - [SignpostCAInstrumentationProcessor._handleImageQueueSampleEvent]
//   - [SignpostCAInstrumentationProcessor._stateForFrameSeed]
//   - [SignpostCAInstrumentationProcessor.HandleSignpostIntervalBegin]
//   - [SignpostCAInstrumentationProcessor.NewConfiguredExtractor]
//   - [SignpostCAInstrumentationProcessor._renderStateForFrameSeed]
//   - [SignpostCAInstrumentationProcessor.FrameSeedToAccumulatedStateDict]
//   - [SignpostCAInstrumentationProcessor.FrameSeedToAccumulatedRenderStateDict]
//   - [SignpostCAInstrumentationProcessor.QueueIDToSurfaceIDToClientDrawableIntervalDict]
//   - [SignpostCAInstrumentationProcessor.QueueCommitIntervals]
//   - [SignpostCAInstrumentationProcessor.QueueUpdateIntervals]
//   - [SignpostCAInstrumentationProcessor.PreviousFrameLifetime]
//   - [SignpostCAInstrumentationProcessor.SetPreviousFrameLifetime]
//   - [SignpostCAInstrumentationProcessor.CurLongFrameLifetimeBegin]
//   - [SignpostCAInstrumentationProcessor.SetCurLongFrameLifetimeBegin]
//   - [SignpostCAInstrumentationProcessor.CurFrameLifetimeBegin]
//   - [SignpostCAInstrumentationProcessor.SetCurFrameLifetimeBegin]
//   - [SignpostCAInstrumentationProcessor.CurFrameSeed]
//   - [SignpostCAInstrumentationProcessor.SetCurFrameSeed]
//   - [SignpostCAInstrumentationProcessor.IsConciseFormat]
//   - [SignpostCAInstrumentationProcessor.SetIsConciseFormat]
//   - [SignpostCAInstrumentationProcessor.UpdateIntervalBlock]
//   - [SignpostCAInstrumentationProcessor.SetUpdateIntervalBlock]
//   - [SignpostCAInstrumentationProcessor.CommitIntervalBlock]
//   - [SignpostCAInstrumentationProcessor.SetCommitIntervalBlock]
//   - [SignpostCAInstrumentationProcessor.ClientDrawableIntervalBlock]
//   - [SignpostCAInstrumentationProcessor.SetClientDrawableIntervalBlock]
//   - [SignpostCAInstrumentationProcessor.TransactionLifetimeBlock]
//   - [SignpostCAInstrumentationProcessor.SetTransactionLifetimeBlock]
//   - [SignpostCAInstrumentationProcessor.FrameLatencyBlock]
//   - [SignpostCAInstrumentationProcessor.SetFrameLatencyBlock]
//   - [SignpostCAInstrumentationProcessor.HidLatencyBlock]
//   - [SignpostCAInstrumentationProcessor.SetHidLatencyBlock]
//   - [SignpostCAInstrumentationProcessor.RenderBlock]
//   - [SignpostCAInstrumentationProcessor.SetRenderBlock]
//   - [SignpostCAInstrumentationProcessor.GpuBlock]
//   - [SignpostCAInstrumentationProcessor.SetGpuBlock]
//   - [SignpostCAInstrumentationProcessor.FrameLifetimeBlock]
//   - [SignpostCAInstrumentationProcessor.SetFrameLifetimeBlock]
//   - [SignpostCAInstrumentationProcessor.ContextInfoBlock]
//   - [SignpostCAInstrumentationProcessor.SetContextInfoBlock]
//   - [SignpostCAInstrumentationProcessor.ImageQueueSampleEventBlock]
//   - [SignpostCAInstrumentationProcessor.SetImageQueueSampleEventBlock]
type SignpostCAInstrumentationProcessor struct {
	objectivec.Object
}

// SignpostCAInstrumentationProcessorFromID constructs a [SignpostCAInstrumentationProcessor] from an objc.ID.
func SignpostCAInstrumentationProcessorFromID(id objc.ID) SignpostCAInstrumentationProcessor {
	return SignpostCAInstrumentationProcessor{objectivec.Object{ID: id}}
}

// Ensure SignpostCAInstrumentationProcessor implements ISignpostCAInstrumentationProcessor.
var _ ISignpostCAInstrumentationProcessor = SignpostCAInstrumentationProcessor{}

// An interface definition for the [SignpostCAInstrumentationProcessor] class.
//
// # Methods
//
//   - [ISignpostCAInstrumentationProcessor.HandleSignpostInterval]
//   - [ISignpostCAInstrumentationProcessor._handleClientDrawableInterval]
//   - [ISignpostCAInstrumentationProcessor._updatesMatchingFrameLifetime]
//   - [ISignpostCAInstrumentationProcessor._handleUpdateSequenceInterval]
//   - [ISignpostCAInstrumentationProcessor.HandleDeviceReboot]
//   - [ISignpostCAInstrumentationProcessor._cleanupStateWithSeed]
//   - [ISignpostCAInstrumentationProcessor._removeOrphansFromQueuePreceedingMCTTimebaseRatio]
//   - [ISignpostCAInstrumentationProcessor._handleContextInfo]
//   - [ISignpostCAInstrumentationProcessor._handleRenderInterval]
//   - [ISignpostCAInstrumentationProcessor._handleFrameLifetimeInterval]
//   - [ISignpostCAInstrumentationProcessor._handleFrameLifetimeBeginIsLong]
//   - [ISignpostCAInstrumentationProcessor.HandleSignpostEvent]
//   - [ISignpostCAInstrumentationProcessor._handleFrameLatencyInterval]
//   - [ISignpostCAInstrumentationProcessor._handleCommitInterval]
//   - [ISignpostCAInstrumentationProcessor._handleImageQueueSampleEvent]
//   - [ISignpostCAInstrumentationProcessor._stateForFrameSeed]
//   - [ISignpostCAInstrumentationProcessor.HandleSignpostIntervalBegin]
//   - [ISignpostCAInstrumentationProcessor.NewConfiguredExtractor]
//   - [ISignpostCAInstrumentationProcessor._renderStateForFrameSeed]
//   - [ISignpostCAInstrumentationProcessor.FrameSeedToAccumulatedStateDict]
//   - [ISignpostCAInstrumentationProcessor.FrameSeedToAccumulatedRenderStateDict]
//   - [ISignpostCAInstrumentationProcessor.QueueIDToSurfaceIDToClientDrawableIntervalDict]
//   - [ISignpostCAInstrumentationProcessor.QueueCommitIntervals]
//   - [ISignpostCAInstrumentationProcessor.QueueUpdateIntervals]
//   - [ISignpostCAInstrumentationProcessor.PreviousFrameLifetime]
//   - [ISignpostCAInstrumentationProcessor.SetPreviousFrameLifetime]
//   - [ISignpostCAInstrumentationProcessor.CurLongFrameLifetimeBegin]
//   - [ISignpostCAInstrumentationProcessor.SetCurLongFrameLifetimeBegin]
//   - [ISignpostCAInstrumentationProcessor.CurFrameLifetimeBegin]
//   - [ISignpostCAInstrumentationProcessor.SetCurFrameLifetimeBegin]
//   - [ISignpostCAInstrumentationProcessor.CurFrameSeed]
//   - [ISignpostCAInstrumentationProcessor.SetCurFrameSeed]
//   - [ISignpostCAInstrumentationProcessor.IsConciseFormat]
//   - [ISignpostCAInstrumentationProcessor.SetIsConciseFormat]
//   - [ISignpostCAInstrumentationProcessor.UpdateIntervalBlock]
//   - [ISignpostCAInstrumentationProcessor.SetUpdateIntervalBlock]
//   - [ISignpostCAInstrumentationProcessor.CommitIntervalBlock]
//   - [ISignpostCAInstrumentationProcessor.SetCommitIntervalBlock]
//   - [ISignpostCAInstrumentationProcessor.ClientDrawableIntervalBlock]
//   - [ISignpostCAInstrumentationProcessor.SetClientDrawableIntervalBlock]
//   - [ISignpostCAInstrumentationProcessor.TransactionLifetimeBlock]
//   - [ISignpostCAInstrumentationProcessor.SetTransactionLifetimeBlock]
//   - [ISignpostCAInstrumentationProcessor.FrameLatencyBlock]
//   - [ISignpostCAInstrumentationProcessor.SetFrameLatencyBlock]
//   - [ISignpostCAInstrumentationProcessor.HidLatencyBlock]
//   - [ISignpostCAInstrumentationProcessor.SetHidLatencyBlock]
//   - [ISignpostCAInstrumentationProcessor.RenderBlock]
//   - [ISignpostCAInstrumentationProcessor.SetRenderBlock]
//   - [ISignpostCAInstrumentationProcessor.GpuBlock]
//   - [ISignpostCAInstrumentationProcessor.SetGpuBlock]
//   - [ISignpostCAInstrumentationProcessor.FrameLifetimeBlock]
//   - [ISignpostCAInstrumentationProcessor.SetFrameLifetimeBlock]
//   - [ISignpostCAInstrumentationProcessor.ContextInfoBlock]
//   - [ISignpostCAInstrumentationProcessor.SetContextInfoBlock]
//   - [ISignpostCAInstrumentationProcessor.ImageQueueSampleEventBlock]
//   - [ISignpostCAInstrumentationProcessor.SetImageQueueSampleEventBlock]
type ISignpostCAInstrumentationProcessor interface {
	objectivec.IObject

	// Topic: Methods

	HandleSignpostInterval(interval objectivec.IObject) bool
	_handleClientDrawableInterval(interval objectivec.IObject)
	_updatesMatchingFrameLifetime(lifetime objectivec.IObject) objectivec.IObject
	_handleUpdateSequenceInterval(interval objectivec.IObject)
	HandleDeviceReboot()
	_cleanupStateWithSeed(seed uint32)
	_removeOrphansFromQueuePreceedingMCTTimebaseRatio(queue objectivec.IObject, mct uint64, ratio float64)
	_handleContextInfo(info objectivec.IObject)
	_handleRenderInterval(interval objectivec.IObject)
	_handleFrameLifetimeInterval(interval objectivec.IObject)
	_handleFrameLifetimeBeginIsLong(begin objectivec.IObject, _long bool)
	HandleSignpostEvent(event objectivec.IObject) bool
	_handleFrameLatencyInterval(interval objectivec.IObject)
	_handleCommitInterval(interval objectivec.IObject)
	_handleImageQueueSampleEvent(event objectivec.IObject)
	_stateForFrameSeed(seed uint32) objectivec.IObject
	HandleSignpostIntervalBegin(begin objectivec.IObject)
	NewConfiguredExtractor() objectivec.IObject
	_renderStateForFrameSeed(seed uint32) objectivec.IObject
	FrameSeedToAccumulatedStateDict() foundation.INSDictionary
	FrameSeedToAccumulatedRenderStateDict() foundation.INSDictionary
	QueueIDToSurfaceIDToClientDrawableIntervalDict() foundation.INSDictionary
	QueueCommitIntervals() foundation.INSArray
	QueueUpdateIntervals() foundation.INSArray
	PreviousFrameLifetime() ISignpostFrameLifetimeInterval
	SetPreviousFrameLifetime(value ISignpostFrameLifetimeInterval)
	CurLongFrameLifetimeBegin() ISignpostEvent
	SetCurLongFrameLifetimeBegin(value ISignpostEvent)
	CurFrameLifetimeBegin() ISignpostEvent
	SetCurFrameLifetimeBegin(value ISignpostEvent)
	CurFrameSeed() uint32
	SetCurFrameSeed(value uint32)
	IsConciseFormat() bool
	SetIsConciseFormat(value bool)
	UpdateIntervalBlock() unsafe.Pointer
	SetUpdateIntervalBlock(value unsafe.Pointer)
	CommitIntervalBlock() unsafe.Pointer
	SetCommitIntervalBlock(value unsafe.Pointer)
	ClientDrawableIntervalBlock() unsafe.Pointer
	SetClientDrawableIntervalBlock(value unsafe.Pointer)
	TransactionLifetimeBlock() unsafe.Pointer
	SetTransactionLifetimeBlock(value unsafe.Pointer)
	FrameLatencyBlock() unsafe.Pointer
	SetFrameLatencyBlock(value unsafe.Pointer)
	HidLatencyBlock() unsafe.Pointer
	SetHidLatencyBlock(value unsafe.Pointer)
	RenderBlock() unsafe.Pointer
	SetRenderBlock(value unsafe.Pointer)
	GpuBlock() unsafe.Pointer
	SetGpuBlock(value unsafe.Pointer)
	FrameLifetimeBlock() unsafe.Pointer
	SetFrameLifetimeBlock(value unsafe.Pointer)
	ContextInfoBlock() unsafe.Pointer
	SetContextInfoBlock(value unsafe.Pointer)
	ImageQueueSampleEventBlock() unsafe.Pointer
	SetImageQueueSampleEventBlock(value unsafe.Pointer)
}

// Init initializes the instance.
func (s SignpostCAInstrumentationProcessor) Init() SignpostCAInstrumentationProcessor {
	rv := objc.SendIfResponds[SignpostCAInstrumentationProcessor](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostCAInstrumentationProcessor) Autorelease() SignpostCAInstrumentationProcessor {
	rv := objc.SendIfResponds[SignpostCAInstrumentationProcessor](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostCAInstrumentationProcessor creates a new SignpostCAInstrumentationProcessor instance.
func NewSignpostCAInstrumentationProcessor() SignpostCAInstrumentationProcessor {
	class := getSignpostCAInstrumentationProcessorClass()
	rv := objc.SendIfResponds[SignpostCAInstrumentationProcessor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostCAInstrumentationProcessor) HandleSignpostInterval(interval objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("handleSignpostInterval:"), interval)
	return rv
}
func (s SignpostCAInstrumentationProcessor) _handleClientDrawableInterval(interval objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_handleClientDrawableInterval:"), interval)
}

// HandleClientDrawableInterval is an exported wrapper for the private method _handleClientDrawableInterval.
func (s SignpostCAInstrumentationProcessor) HandleClientDrawableInterval(interval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleClientDrawableInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleClientDrawableInterval:"}
		return err
	}
	s._handleClientDrawableInterval(interval)
	return nil
}

// CanHandleClientDrawableInterval reports whether the receiver responds to the private selector _handleClientDrawableInterval:.
func (s SignpostCAInstrumentationProcessor) CanHandleClientDrawableInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleClientDrawableInterval:"))
}
func (s SignpostCAInstrumentationProcessor) _updatesMatchingFrameLifetime(lifetime objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_updatesMatchingFrameLifetime:"), lifetime)
	return objectivec.Object{ID: rv}
}

// UpdatesMatchingFrameLifetime is an exported wrapper for the private method _updatesMatchingFrameLifetime.
func (s SignpostCAInstrumentationProcessor) UpdatesMatchingFrameLifetime(lifetime objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_updatesMatchingFrameLifetime:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updatesMatchingFrameLifetime:"}
		return nil, err
	}
	return s._updatesMatchingFrameLifetime(lifetime), nil
}

// CanUpdatesMatchingFrameLifetime reports whether the receiver responds to the private selector _updatesMatchingFrameLifetime:.
func (s SignpostCAInstrumentationProcessor) CanUpdatesMatchingFrameLifetime() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_updatesMatchingFrameLifetime:"))
}
func (s SignpostCAInstrumentationProcessor) _handleUpdateSequenceInterval(interval objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_handleUpdateSequenceInterval:"), interval)
}

// HandleUpdateSequenceInterval is an exported wrapper for the private method _handleUpdateSequenceInterval.
func (s SignpostCAInstrumentationProcessor) HandleUpdateSequenceInterval(interval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleUpdateSequenceInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleUpdateSequenceInterval:"}
		return err
	}
	s._handleUpdateSequenceInterval(interval)
	return nil
}

// CanHandleUpdateSequenceInterval reports whether the receiver responds to the private selector _handleUpdateSequenceInterval:.
func (s SignpostCAInstrumentationProcessor) CanHandleUpdateSequenceInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleUpdateSequenceInterval:"))
}
func (s SignpostCAInstrumentationProcessor) HandleDeviceReboot() {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("handleDeviceReboot"))
}
func (s SignpostCAInstrumentationProcessor) _cleanupStateWithSeed(seed uint32) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_cleanupStateWithSeed:"), seed)
}

// CleanupStateWithSeed is an exported wrapper for the private method _cleanupStateWithSeed.
func (s SignpostCAInstrumentationProcessor) CleanupStateWithSeed(seed uint32) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_cleanupStateWithSeed:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_cleanupStateWithSeed:"}
		return err
	}
	s._cleanupStateWithSeed(seed)
	return nil
}

// CanCleanupStateWithSeed reports whether the receiver responds to the private selector _cleanupStateWithSeed:.
func (s SignpostCAInstrumentationProcessor) CanCleanupStateWithSeed() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_cleanupStateWithSeed:"))
}
func (s SignpostCAInstrumentationProcessor) _removeOrphansFromQueuePreceedingMCTTimebaseRatio(queue objectivec.IObject, mct uint64, ratio float64) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_removeOrphansFromQueue:preceedingMCT:timebaseRatio:"), queue, mct, ratio)
}

// RemoveOrphansFromQueuePreceedingMCTTimebaseRatio is an exported wrapper for the private method _removeOrphansFromQueuePreceedingMCTTimebaseRatio.
func (s SignpostCAInstrumentationProcessor) RemoveOrphansFromQueuePreceedingMCTTimebaseRatio(queue objectivec.IObject, mct uint64, ratio float64) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_removeOrphansFromQueue:preceedingMCT:timebaseRatio:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_removeOrphansFromQueue:preceedingMCT:timebaseRatio:"}
		return err
	}
	s._removeOrphansFromQueuePreceedingMCTTimebaseRatio(queue, mct, ratio)
	return nil
}

// CanRemoveOrphansFromQueuePreceedingMCTTimebaseRatio reports whether the receiver responds to the private selector _removeOrphansFromQueue:preceedingMCT:timebaseRatio:.
func (s SignpostCAInstrumentationProcessor) CanRemoveOrphansFromQueuePreceedingMCTTimebaseRatio() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_removeOrphansFromQueue:preceedingMCT:timebaseRatio:"))
}
func (s SignpostCAInstrumentationProcessor) _handleContextInfo(info objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_handleContextInfo:"), info)
}

// HandleContextInfo is an exported wrapper for the private method _handleContextInfo.
func (s SignpostCAInstrumentationProcessor) HandleContextInfo(info objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleContextInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleContextInfo:"}
		return err
	}
	s._handleContextInfo(info)
	return nil
}

// CanHandleContextInfo reports whether the receiver responds to the private selector _handleContextInfo:.
func (s SignpostCAInstrumentationProcessor) CanHandleContextInfo() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleContextInfo:"))
}
func (s SignpostCAInstrumentationProcessor) _handleRenderInterval(interval objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_handleRenderInterval:"), interval)
}

// HandleRenderInterval is an exported wrapper for the private method _handleRenderInterval.
func (s SignpostCAInstrumentationProcessor) HandleRenderInterval(interval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleRenderInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleRenderInterval:"}
		return err
	}
	s._handleRenderInterval(interval)
	return nil
}

// CanHandleRenderInterval reports whether the receiver responds to the private selector _handleRenderInterval:.
func (s SignpostCAInstrumentationProcessor) CanHandleRenderInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleRenderInterval:"))
}
func (s SignpostCAInstrumentationProcessor) _handleFrameLifetimeInterval(interval objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_handleFrameLifetimeInterval:"), interval)
}

// HandleFrameLifetimeInterval is an exported wrapper for the private method _handleFrameLifetimeInterval.
func (s SignpostCAInstrumentationProcessor) HandleFrameLifetimeInterval(interval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleFrameLifetimeInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleFrameLifetimeInterval:"}
		return err
	}
	s._handleFrameLifetimeInterval(interval)
	return nil
}

// CanHandleFrameLifetimeInterval reports whether the receiver responds to the private selector _handleFrameLifetimeInterval:.
func (s SignpostCAInstrumentationProcessor) CanHandleFrameLifetimeInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleFrameLifetimeInterval:"))
}
func (s SignpostCAInstrumentationProcessor) _handleFrameLifetimeBeginIsLong(begin objectivec.IObject, _long bool) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_handleFrameLifetimeBegin:isLong:"), begin, _long)
}

// HandleFrameLifetimeBeginIsLong is an exported wrapper for the private method _handleFrameLifetimeBeginIsLong.
func (s SignpostCAInstrumentationProcessor) HandleFrameLifetimeBeginIsLong(begin objectivec.IObject, _long bool) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleFrameLifetimeBegin:isLong:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleFrameLifetimeBegin:isLong:"}
		return err
	}
	s._handleFrameLifetimeBeginIsLong(begin, _long)
	return nil
}

// CanHandleFrameLifetimeBeginIsLong reports whether the receiver responds to the private selector _handleFrameLifetimeBegin:isLong:.
func (s SignpostCAInstrumentationProcessor) CanHandleFrameLifetimeBeginIsLong() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleFrameLifetimeBegin:isLong:"))
}
func (s SignpostCAInstrumentationProcessor) HandleSignpostEvent(event objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("handleSignpostEvent:"), event)
	return rv
}
func (s SignpostCAInstrumentationProcessor) _handleFrameLatencyInterval(interval objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_handleFrameLatencyInterval:"), interval)
}

// HandleFrameLatencyInterval is an exported wrapper for the private method _handleFrameLatencyInterval.
func (s SignpostCAInstrumentationProcessor) HandleFrameLatencyInterval(interval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleFrameLatencyInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleFrameLatencyInterval:"}
		return err
	}
	s._handleFrameLatencyInterval(interval)
	return nil
}

// CanHandleFrameLatencyInterval reports whether the receiver responds to the private selector _handleFrameLatencyInterval:.
func (s SignpostCAInstrumentationProcessor) CanHandleFrameLatencyInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleFrameLatencyInterval:"))
}
func (s SignpostCAInstrumentationProcessor) _handleCommitInterval(interval objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_handleCommitInterval:"), interval)
}

// HandleCommitInterval is an exported wrapper for the private method _handleCommitInterval.
func (s SignpostCAInstrumentationProcessor) HandleCommitInterval(interval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleCommitInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleCommitInterval:"}
		return err
	}
	s._handleCommitInterval(interval)
	return nil
}

// CanHandleCommitInterval reports whether the receiver responds to the private selector _handleCommitInterval:.
func (s SignpostCAInstrumentationProcessor) CanHandleCommitInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleCommitInterval:"))
}
func (s SignpostCAInstrumentationProcessor) _handleImageQueueSampleEvent(event objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_handleImageQueueSampleEvent:"), event)
}

// HandleImageQueueSampleEvent is an exported wrapper for the private method _handleImageQueueSampleEvent.
func (s SignpostCAInstrumentationProcessor) HandleImageQueueSampleEvent(event objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleImageQueueSampleEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleImageQueueSampleEvent:"}
		return err
	}
	s._handleImageQueueSampleEvent(event)
	return nil
}

// CanHandleImageQueueSampleEvent reports whether the receiver responds to the private selector _handleImageQueueSampleEvent:.
func (s SignpostCAInstrumentationProcessor) CanHandleImageQueueSampleEvent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleImageQueueSampleEvent:"))
}
func (s SignpostCAInstrumentationProcessor) _stateForFrameSeed(seed uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_stateForFrameSeed:"), seed)
	return objectivec.Object{ID: rv}
}

// StateForFrameSeed is an exported wrapper for the private method _stateForFrameSeed.
func (s SignpostCAInstrumentationProcessor) StateForFrameSeed(seed uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_stateForFrameSeed:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_stateForFrameSeed:"}
		return nil, err
	}
	return s._stateForFrameSeed(seed), nil
}

// CanStateForFrameSeed reports whether the receiver responds to the private selector _stateForFrameSeed:.
func (s SignpostCAInstrumentationProcessor) CanStateForFrameSeed() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_stateForFrameSeed:"))
}
func (s SignpostCAInstrumentationProcessor) HandleSignpostIntervalBegin(begin objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("handleSignpostIntervalBegin:"), begin)
}
func (s SignpostCAInstrumentationProcessor) NewConfiguredExtractor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("newConfiguredExtractor"))
	return objectivec.Object{ID: rv}
}
func (s SignpostCAInstrumentationProcessor) _renderStateForFrameSeed(seed uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_renderStateForFrameSeed:"), seed)
	return objectivec.Object{ID: rv}
}

// RenderStateForFrameSeed is an exported wrapper for the private method _renderStateForFrameSeed.
func (s SignpostCAInstrumentationProcessor) RenderStateForFrameSeed(seed uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_renderStateForFrameSeed:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_renderStateForFrameSeed:"}
		return nil, err
	}
	return s._renderStateForFrameSeed(seed), nil
}

// CanRenderStateForFrameSeed reports whether the receiver responds to the private selector _renderStateForFrameSeed:.
func (s SignpostCAInstrumentationProcessor) CanRenderStateForFrameSeed() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_renderStateForFrameSeed:"))
}

func (_SignpostCAInstrumentationProcessorClass SignpostCAInstrumentationProcessorClass) _hitchesSubsystemCategoryArrayForPlatform(platform uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostCAInstrumentationProcessorClass.class), objc.Sel("_hitchesSubsystemCategoryArrayForPlatform:"), platform)
	return objectivec.Object{ID: rv}
}

// HitchesSubsystemCategoryArrayForPlatform is an exported wrapper for the private method _hitchesSubsystemCategoryArrayForPlatform.
func (_SignpostCAInstrumentationProcessorClass SignpostCAInstrumentationProcessorClass) HitchesSubsystemCategoryArrayForPlatform(platform uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostCAInstrumentationProcessorClass.class), objc.Sel("_hitchesSubsystemCategoryArrayForPlatform:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hitchesSubsystemCategoryArrayForPlatform:"}
		return nil, err
	}
	return _SignpostCAInstrumentationProcessorClass._hitchesSubsystemCategoryArrayForPlatform(platform), nil
}

// CanHitchesSubsystemCategoryArrayForPlatform reports whether the receiver responds to the private selector _hitchesSubsystemCategoryArrayForPlatform:.
func (_SignpostCAInstrumentationProcessorClass SignpostCAInstrumentationProcessorClass) CanHitchesSubsystemCategoryArrayForPlatform() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostCAInstrumentationProcessorClass.class), objc.Sel("_hitchesSubsystemCategoryArrayForPlatform:"))
}
func (_SignpostCAInstrumentationProcessorClass SignpostCAInstrumentationProcessorClass) AddNeededMetalSCToAllowlist(allowlist objectivec.IObject) {
	objc.SendIfResponds[objc.ID](objc.ID(_SignpostCAInstrumentationProcessorClass.class), objc.Sel("addNeededMetalSCToAllowlist:"), allowlist)
}
func (_SignpostCAInstrumentationProcessorClass SignpostCAInstrumentationProcessorClass) AddNeededSCToAllowlist(allowlist objectivec.IObject) {
	objc.SendIfResponds[objc.ID](objc.ID(_SignpostCAInstrumentationProcessorClass.class), objc.Sel("addNeededSCToAllowlist:"), allowlist)
}
func (_SignpostCAInstrumentationProcessorClass SignpostCAInstrumentationProcessorClass) AddNeededSCToAllowlistPlatform(allowlist objectivec.IObject, platform uint64) {
	objc.SendIfResponds[objc.ID](objc.ID(_SignpostCAInstrumentationProcessorClass.class), objc.Sel("addNeededSCToAllowlist:platform:"), allowlist, platform)
}
func (_SignpostCAInstrumentationProcessorClass SignpostCAInstrumentationProcessorClass) AddNeededSCToWhitelist(whitelist objectivec.IObject) {
	objc.SendIfResponds[objc.ID](objc.ID(_SignpostCAInstrumentationProcessorClass.class), objc.Sel("addNeededSCToWhitelist:"), whitelist)
}
func (_SignpostCAInstrumentationProcessorClass SignpostCAInstrumentationProcessorClass) FilterPassesRequiredSCForCAInstrumentation(cainstrumentation objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_SignpostCAInstrumentationProcessorClass.class), objc.Sel("filterPassesRequiredSCForCAInstrumentation:"), cainstrumentation)
	return rv
}
func (_SignpostCAInstrumentationProcessorClass SignpostCAInstrumentationProcessorClass) FilterPassesRequiredSCForCAInstrumentationPlatform(cainstrumentation objectivec.IObject, platform uint64) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_SignpostCAInstrumentationProcessorClass.class), objc.Sel("filterPassesRequiredSCForCAInstrumentation:platform:"), cainstrumentation, platform)
	return rv
}
func (_SignpostCAInstrumentationProcessorClass SignpostCAInstrumentationProcessorClass) FilterPassesRequiredSCForCAMetalInstrumentation(instrumentation objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_SignpostCAInstrumentationProcessorClass.class), objc.Sel("filterPassesRequiredSCForCAMetalInstrumentation:"), instrumentation)
	return rv
}
func (_SignpostCAInstrumentationProcessorClass SignpostCAInstrumentationProcessorClass) HitchesAllowlistFilterForPlatform(platform uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostCAInstrumentationProcessorClass.class), objc.Sel("hitchesAllowlistFilterForPlatform:"), platform)
	return objectivec.Object{ID: rv}
}

func (s SignpostCAInstrumentationProcessor) FrameSeedToAccumulatedStateDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameSeedToAccumulatedStateDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostCAInstrumentationProcessor) FrameSeedToAccumulatedRenderStateDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameSeedToAccumulatedRenderStateDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostCAInstrumentationProcessor) QueueIDToSurfaceIDToClientDrawableIntervalDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("queueIDToSurfaceIDToClientDrawableIntervalDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostCAInstrumentationProcessor) QueueCommitIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("queueCommitIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostCAInstrumentationProcessor) QueueUpdateIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("queueUpdateIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostCAInstrumentationProcessor) PreviousFrameLifetime() ISignpostFrameLifetimeInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("previousFrameLifetime"))
	return SignpostFrameLifetimeIntervalFromID(objc.ID(rv))
}
func (s SignpostCAInstrumentationProcessor) SetPreviousFrameLifetime(value ISignpostFrameLifetimeInterval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPreviousFrameLifetime:"), value)
}
func (s SignpostCAInstrumentationProcessor) CurLongFrameLifetimeBegin() ISignpostEvent {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("curLongFrameLifetimeBegin"))
	return SignpostEventFromID(objc.ID(rv))
}
func (s SignpostCAInstrumentationProcessor) SetCurLongFrameLifetimeBegin(value ISignpostEvent) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCurLongFrameLifetimeBegin:"), value)
}
func (s SignpostCAInstrumentationProcessor) CurFrameLifetimeBegin() ISignpostEvent {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("curFrameLifetimeBegin"))
	return SignpostEventFromID(objc.ID(rv))
}
func (s SignpostCAInstrumentationProcessor) SetCurFrameLifetimeBegin(value ISignpostEvent) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCurFrameLifetimeBegin:"), value)
}
func (s SignpostCAInstrumentationProcessor) CurFrameSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("curFrameSeed"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetCurFrameSeed(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCurFrameSeed:"), value)
}
func (s SignpostCAInstrumentationProcessor) IsConciseFormat() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isConciseFormat"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetIsConciseFormat(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIsConciseFormat:"), value)
}
func (s SignpostCAInstrumentationProcessor) UpdateIntervalBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("updateIntervalBlock"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetUpdateIntervalBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUpdateIntervalBlock:"), value)
}
func (s SignpostCAInstrumentationProcessor) CommitIntervalBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("commitIntervalBlock"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetCommitIntervalBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCommitIntervalBlock:"), value)
}
func (s SignpostCAInstrumentationProcessor) ClientDrawableIntervalBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("clientDrawableIntervalBlock"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetClientDrawableIntervalBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setClientDrawableIntervalBlock:"), value)
}
func (s SignpostCAInstrumentationProcessor) TransactionLifetimeBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("transactionLifetimeBlock"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetTransactionLifetimeBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTransactionLifetimeBlock:"), value)
}
func (s SignpostCAInstrumentationProcessor) FrameLatencyBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("frameLatencyBlock"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetFrameLatencyBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFrameLatencyBlock:"), value)
}
func (s SignpostCAInstrumentationProcessor) HidLatencyBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("hidLatencyBlock"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetHidLatencyBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setHidLatencyBlock:"), value)
}
func (s SignpostCAInstrumentationProcessor) RenderBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("renderBlock"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetRenderBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRenderBlock:"), value)
}
func (s SignpostCAInstrumentationProcessor) GpuBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("gpuBlock"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetGpuBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setGpuBlock:"), value)
}
func (s SignpostCAInstrumentationProcessor) FrameLifetimeBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("frameLifetimeBlock"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetFrameLifetimeBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFrameLifetimeBlock:"), value)
}
func (s SignpostCAInstrumentationProcessor) ContextInfoBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("contextInfoBlock"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetContextInfoBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setContextInfoBlock:"), value)
}
func (s SignpostCAInstrumentationProcessor) ImageQueueSampleEventBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("imageQueueSampleEventBlock"))
	return rv
}
func (s SignpostCAInstrumentationProcessor) SetImageQueueSampleEventBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setImageQueueSampleEventBlock:"), value)
}
