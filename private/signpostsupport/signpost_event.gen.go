// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostEvent] class.
var (
	_SignpostEventClass     SignpostEventClass
	_SignpostEventClassOnce sync.Once
)

func getSignpostEventClass() SignpostEventClass {
	_SignpostEventClassOnce.Do(func() {
		_SignpostEventClass = SignpostEventClass{class: objc.GetClass("SignpostEvent")}
	})
	return _SignpostEventClass
}

// GetSignpostEventClass returns the class object for SignpostEvent.
func GetSignpostEventClass() SignpostEventClass {
	return getSignpostEventClass()
}

type SignpostEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostEventClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostEventClass) Alloc() SignpostEvent {
	rv := objc.SendIfResponds[SignpostEvent](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostEvent._nameStringFromSegment]
//   - [SignpostEvent._populateMetrics]
//   - [SignpostEvent._adjustTimeStructAsBegin]
//   - [SignpostEvent._argumentObjectWithName]
//   - [SignpostEvent._argumentObjectWithNameExpectedClass]
//   - [SignpostEvent._dataArgumentWithName]
//   - [SignpostEvent._debugDescription]
//   - [SignpostEvent._numberArgumentWithName]
//   - [SignpostEvent._resolvedBeginTime]
//   - [SignpostEvent._resolvedEndTime]
//   - [SignpostEvent._stringArgumentWithName]
//   - [SignpostEvent.CopyWithTypeMachContinuousTime]
//   - [SignpostEvent.MetadataSegmentsWithPlaceholderToken]
//   - [SignpostEvent.MetadataSegmentsWithPlaceholderTokenKeyValue]
//   - [SignpostEvent.OppositeEventForIntervalWithDeltaSeconds]
//   - [SignpostEvent.PlaceholderTokenValueDictForTokenKey]
//   - [SignpostEvent.InitWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZoneStackFrames]
//   - [SignpostEvent.InitWithNameBeginMctEndMctEmitMctSignpostIdGeneratorEvent]
//   - [SignpostEvent._hasTotalSkyLightCompositeCount]
//   - [SignpostEvent.Set_hasTotalSkyLightCompositeCount]
//   - [SignpostEvent._totalSkyLightCompositeCount]
//   - [SignpostEvent.Set_totalSkyLightCompositeCount]
//   - [SignpostEvent.IsAnimationStart]
//   - [SignpostEvent.SetIsAnimationStart]
//   - [SignpostEvent._machContinuousTimestamp]
//   - [SignpostEvent.Set_machContinuousTimestamp]
//   - [SignpostEvent.ProcessID]
//   - [SignpostEvent.SetProcessID]
//   - [SignpostEvent.ProcessUniqueID]
//   - [SignpostEvent.SetProcessUniqueID]
//   - [SignpostEvent.ThreadID]
//   - [SignpostEvent.SetThreadID]
//   - [SignpostEvent.ProcessImageUUID]
//   - [SignpostEvent.SetProcessImageUUID]
//   - [SignpostEvent.ProcessImagePath]
//   - [SignpostEvent.SetProcessImagePath]
//   - [SignpostEvent.ProcessName]
//   - [SignpostEvent.SetProcessName]
//   - [SignpostEvent.SenderImageUUID]
//   - [SignpostEvent.SetSenderImageUUID]
//   - [SignpostEvent.SenderImagePath]
//   - [SignpostEvent.SetSenderImagePath]
//   - [SignpostEvent.Metadata]
//   - [SignpostEvent.SetMetadata]
//   - [SignpostEvent.MetadataSegments]
//   - [SignpostEvent.SetMetadataSegments]
//   - [SignpostEvent.EventType]
//   - [SignpostEvent.SetEventType]
//   - [SignpostEvent._resolvedEventType]
//   - [SignpostEvent._key]
//   - [SignpostEvent.OverridesTime]
//   - [SignpostEvent._overridesOwnTime]
//   - [SignpostEvent.OverridingBeginMachContinuousTime]
//   - [SignpostEvent.SetOverridingBeginMachContinuousTime]
//   - [SignpostEvent.OverridingEndMachContinuousTime]
//   - [SignpostEvent.SetOverridingEndMachContinuousTime]
//   - [SignpostEvent.OverridingEmitMachContinuousTime]
//   - [SignpostEvent.SetOverridingEmitMachContinuousTime]
//   - [SignpostEvent.StackFrames]
//   - [SignpostEvent.SetStackFrames]
//   - [SignpostEvent.IsGenerator]
//   - [SignpostEvent.IsGenerated]
//   - [SignpostEvent.SetIsGenerated]
//   - [SignpostEvent.TimeRecordedMachContinuousTime]
//   - [SignpostEvent.TimeRecordedNanoseconds]
//   - [SignpostEvent.OverridesBeginTime]
//   - [SignpostEvent.OverridesEndTime]
//   - [SignpostEvent.OverridesEmitTime]
//   - [SignpostEvent.OverridingBeginNanoseconds]
//   - [SignpostEvent.OverridingEndNanoseconds]
//   - [SignpostEvent.OverridingEmitNanoseconds]
//   - [SignpostEvent.Metrics]
//   - [SignpostEvent.IsSyntheticIntervalEvent]
type SignpostEvent struct {
	SignpostObject
}

// SignpostEventFromID constructs a [SignpostEvent] from an objc.ID.
func SignpostEventFromID(id objc.ID) SignpostEvent {
	return SignpostEvent{SignpostObject: SignpostObjectFromID(id)}
}

// Ensure SignpostEvent implements ISignpostEvent.
var _ ISignpostEvent = SignpostEvent{}

// An interface definition for the [SignpostEvent] class.
//
// # Methods
//
//   - [ISignpostEvent._nameStringFromSegment]
//   - [ISignpostEvent._populateMetrics]
//   - [ISignpostEvent._adjustTimeStructAsBegin]
//   - [ISignpostEvent._argumentObjectWithName]
//   - [ISignpostEvent._argumentObjectWithNameExpectedClass]
//   - [ISignpostEvent._dataArgumentWithName]
//   - [ISignpostEvent._debugDescription]
//   - [ISignpostEvent._numberArgumentWithName]
//   - [ISignpostEvent._resolvedBeginTime]
//   - [ISignpostEvent._resolvedEndTime]
//   - [ISignpostEvent._stringArgumentWithName]
//   - [ISignpostEvent.CopyWithTypeMachContinuousTime]
//   - [ISignpostEvent.MetadataSegmentsWithPlaceholderToken]
//   - [ISignpostEvent.MetadataSegmentsWithPlaceholderTokenKeyValue]
//   - [ISignpostEvent.OppositeEventForIntervalWithDeltaSeconds]
//   - [ISignpostEvent.PlaceholderTokenValueDictForTokenKey]
//   - [ISignpostEvent.InitWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZoneStackFrames]
//   - [ISignpostEvent.InitWithNameBeginMctEndMctEmitMctSignpostIdGeneratorEvent]
//   - [ISignpostEvent._hasTotalSkyLightCompositeCount]
//   - [ISignpostEvent.Set_hasTotalSkyLightCompositeCount]
//   - [ISignpostEvent._totalSkyLightCompositeCount]
//   - [ISignpostEvent.Set_totalSkyLightCompositeCount]
//   - [ISignpostEvent.IsAnimationStart]
//   - [ISignpostEvent.SetIsAnimationStart]
//   - [ISignpostEvent._machContinuousTimestamp]
//   - [ISignpostEvent.Set_machContinuousTimestamp]
//   - [ISignpostEvent.ProcessID]
//   - [ISignpostEvent.SetProcessID]
//   - [ISignpostEvent.ProcessUniqueID]
//   - [ISignpostEvent.SetProcessUniqueID]
//   - [ISignpostEvent.ThreadID]
//   - [ISignpostEvent.SetThreadID]
//   - [ISignpostEvent.ProcessImageUUID]
//   - [ISignpostEvent.SetProcessImageUUID]
//   - [ISignpostEvent.ProcessImagePath]
//   - [ISignpostEvent.SetProcessImagePath]
//   - [ISignpostEvent.ProcessName]
//   - [ISignpostEvent.SetProcessName]
//   - [ISignpostEvent.SenderImageUUID]
//   - [ISignpostEvent.SetSenderImageUUID]
//   - [ISignpostEvent.SenderImagePath]
//   - [ISignpostEvent.SetSenderImagePath]
//   - [ISignpostEvent.Metadata]
//   - [ISignpostEvent.SetMetadata]
//   - [ISignpostEvent.MetadataSegments]
//   - [ISignpostEvent.SetMetadataSegments]
//   - [ISignpostEvent.EventType]
//   - [ISignpostEvent.SetEventType]
//   - [ISignpostEvent._resolvedEventType]
//   - [ISignpostEvent._key]
//   - [ISignpostEvent.OverridesTime]
//   - [ISignpostEvent._overridesOwnTime]
//   - [ISignpostEvent.OverridingBeginMachContinuousTime]
//   - [ISignpostEvent.SetOverridingBeginMachContinuousTime]
//   - [ISignpostEvent.OverridingEndMachContinuousTime]
//   - [ISignpostEvent.SetOverridingEndMachContinuousTime]
//   - [ISignpostEvent.OverridingEmitMachContinuousTime]
//   - [ISignpostEvent.SetOverridingEmitMachContinuousTime]
//   - [ISignpostEvent.StackFrames]
//   - [ISignpostEvent.SetStackFrames]
//   - [ISignpostEvent.IsGenerator]
//   - [ISignpostEvent.IsGenerated]
//   - [ISignpostEvent.SetIsGenerated]
//   - [ISignpostEvent.TimeRecordedMachContinuousTime]
//   - [ISignpostEvent.TimeRecordedNanoseconds]
//   - [ISignpostEvent.OverridesBeginTime]
//   - [ISignpostEvent.OverridesEndTime]
//   - [ISignpostEvent.OverridesEmitTime]
//   - [ISignpostEvent.OverridingBeginNanoseconds]
//   - [ISignpostEvent.OverridingEndNanoseconds]
//   - [ISignpostEvent.OverridingEmitNanoseconds]
//   - [ISignpostEvent.Metrics]
//   - [ISignpostEvent.IsSyntheticIntervalEvent]
type ISignpostEvent interface {
	ISignpostObject

	// Topic: Methods

	_nameStringFromSegment(segment objectivec.IObject) objectivec.IObject
	_populateMetrics()
	_adjustTimeStructAsBegin(_struct unsafe.Pointer, begin bool)
	_argumentObjectWithName(name objectivec.IObject) objectivec.IObject
	_argumentObjectWithNameExpectedClass(name objectivec.IObject, _class objectivec.Class) objectivec.IObject
	_dataArgumentWithName(name objectivec.IObject) objectivec.IObject
	_debugDescription(description bool) objectivec.IObject
	_numberArgumentWithName(name objectivec.IObject) objectivec.IObject
	_resolvedBeginTime() uint64
	_resolvedEndTime() uint64
	_stringArgumentWithName(name objectivec.IObject) objectivec.IObject
	CopyWithTypeMachContinuousTime(type_ uint64, time uint64) objectivec.IObject
	MetadataSegmentsWithPlaceholderToken(token objectivec.IObject) objectivec.IObject
	MetadataSegmentsWithPlaceholderTokenKeyValue(key objectivec.IObject, value objectivec.IObject) objectivec.IObject
	OppositeEventForIntervalWithDeltaSeconds(seconds float64) objectivec.IObject
	PlaceholderTokenValueDictForTokenKey(key objectivec.IObject) objectivec.IObject
	InitWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZoneStackFrames(subsystem objectivec.IObject, category objectivec.IObject, ratio float64, date unsafe.Pointer, zone unsafe.Pointer, frames objectivec.IObject) SignpostEvent
	InitWithNameBeginMctEndMctEmitMctSignpostIdGeneratorEvent(name objectivec.IObject, mct uint64, mct2 uint64, mct3 uint64, id uint64, event objectivec.IObject) SignpostEvent
	_hasTotalSkyLightCompositeCount() bool
	Set_hasTotalSkyLightCompositeCount(value bool)
	_totalSkyLightCompositeCount() uint64
	Set_totalSkyLightCompositeCount(value uint64)
	IsAnimationStart() bool
	SetIsAnimationStart(value bool)
	_machContinuousTimestamp() uint64
	Set_machContinuousTimestamp(value uint64)
	ProcessID() int
	SetProcessID(value int)
	ProcessUniqueID() uint64
	SetProcessUniqueID(value uint64)
	ThreadID() uint64
	SetThreadID(value uint64)
	ProcessImageUUID() foundation.NSUUID
	SetProcessImageUUID(value foundation.NSUUID)
	ProcessImagePath() string
	SetProcessImagePath(value string)
	ProcessName() string
	SetProcessName(value string)
	SenderImageUUID() foundation.NSUUID
	SetSenderImageUUID(value foundation.NSUUID)
	SenderImagePath() string
	SetSenderImagePath(value string)
	Metadata() string
	SetMetadata(value string)
	MetadataSegments() foundation.INSArray
	SetMetadataSegments(value foundation.INSArray)
	EventType() uint64
	SetEventType(value uint64)
	_resolvedEventType() uint64
	_key() string
	OverridesTime() bool
	_overridesOwnTime() bool
	OverridingBeginMachContinuousTime() uint64
	SetOverridingBeginMachContinuousTime(value uint64)
	OverridingEndMachContinuousTime() uint64
	SetOverridingEndMachContinuousTime(value uint64)
	OverridingEmitMachContinuousTime() uint64
	SetOverridingEmitMachContinuousTime(value uint64)
	StackFrames() foundation.INSArray
	SetStackFrames(value foundation.INSArray)
	IsGenerator() bool
	IsGenerated() bool
	SetIsGenerated(value bool)
	TimeRecordedMachContinuousTime() uint64
	TimeRecordedNanoseconds() uint64
	OverridesBeginTime() bool
	OverridesEndTime() bool
	OverridesEmitTime() bool
	OverridingBeginNanoseconds() uint64
	OverridingEndNanoseconds() uint64
	OverridingEmitNanoseconds() uint64
	Metrics() ISignpostMetrics
	IsSyntheticIntervalEvent() bool
}

// Init initializes the instance.
func (s SignpostEvent) Init() SignpostEvent {
	rv := objc.SendIfResponds[SignpostEvent](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostEvent) Autorelease() SignpostEvent {
	rv := objc.SendIfResponds[SignpostEvent](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostEvent creates a new SignpostEvent instance.
func NewSignpostEvent() SignpostEvent {
	class := getSignpostEventClass()
	rv := objc.SendIfResponds[SignpostEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostEventWithDictionary(dictionary objectivec.IObject) SignpostEvent {
	instance := getSignpostEventClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return SignpostEventFromID(rv)
}

func NewSignpostEventWithNameBeginMctEndMctEmitMctSignpostIdGeneratorEvent(name objectivec.IObject, mct uint64, mct2 uint64, mct3 uint64, id uint64, event objectivec.IObject) SignpostEvent {
	instance := getSignpostEventClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:beginMct:endMct:emitMct:signpostId:generatorEvent:"), name, mct, mct2, mct3, id, event)
	return SignpostEventFromID(rv)
}

func NewSignpostEventWithSubsystemCategoryNameSignpostIdScopeTimebaseRatioAttributes(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, id uint64, scope uint64, ratio float64, attributes objectivec.IObject) SignpostEvent {
	instance := getSignpostEventClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:name:signpostId:scope:timebaseRatio:attributes:"), subsystem, category, name, id, scope, ratio, attributes)
	return SignpostEventFromID(rv)
}

func NewSignpostEventWithSubsystemCategoryTimebaseRatio(subsystem objectivec.IObject, category objectivec.IObject, ratio float64) SignpostEvent {
	instance := getSignpostEventClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:"), subsystem, category, ratio)
	return SignpostEventFromID(rv)
}

func NewSignpostEventWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZoneStackFrames(subsystem objectivec.IObject, category objectivec.IObject, ratio float64, date unsafe.Pointer, zone unsafe.Pointer, frames objectivec.IObject) SignpostEvent {
	instance := getSignpostEventClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:unixDate:unixTimeZone:stackFrames:"), subsystem, category, ratio, date, zone, frames)
	return SignpostEventFromID(rv)
}

func (s SignpostEvent) _nameStringFromSegment(segment objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_nameStringFromSegment:"), segment)
	return objectivec.Object{ID: rv}
}

// NameStringFromSegment is an exported wrapper for the private method _nameStringFromSegment.
func (s SignpostEvent) NameStringFromSegment(segment objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_nameStringFromSegment:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_nameStringFromSegment:"}
		return nil, err
	}
	return s._nameStringFromSegment(segment), nil
}

// CanNameStringFromSegment reports whether the receiver responds to the private selector _nameStringFromSegment:.
func (s SignpostEvent) CanNameStringFromSegment() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_nameStringFromSegment:"))
}
func (s SignpostEvent) _populateMetrics() {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_populateMetrics"))
}

// PopulateMetrics is an exported wrapper for the private method _populateMetrics.
func (s SignpostEvent) PopulateMetrics() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_populateMetrics")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_populateMetrics"}
		return err
	}
	s._populateMetrics()
	return nil
}

// CanPopulateMetrics reports whether the receiver responds to the private selector _populateMetrics.
func (s SignpostEvent) CanPopulateMetrics() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_populateMetrics"))
}
func (s SignpostEvent) _adjustTimeStructAsBegin(_struct unsafe.Pointer, begin bool) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_adjustTimeStruct:asBegin:"), _struct, begin)
}

// AdjustTimeStructAsBegin is an exported wrapper for the private method _adjustTimeStructAsBegin.
func (s SignpostEvent) AdjustTimeStructAsBegin(_struct unsafe.Pointer, begin bool) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_adjustTimeStruct:asBegin:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_adjustTimeStruct:asBegin:"}
		return err
	}
	s._adjustTimeStructAsBegin(_struct, begin)
	return nil
}

// CanAdjustTimeStructAsBegin reports whether the receiver responds to the private selector _adjustTimeStruct:asBegin:.
func (s SignpostEvent) CanAdjustTimeStructAsBegin() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_adjustTimeStruct:asBegin:"))
}
func (s SignpostEvent) _argumentObjectWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_argumentObjectWithName:"), name)
	return objectivec.Object{ID: rv}
}

// ArgumentObjectWithName is an exported wrapper for the private method _argumentObjectWithName.
func (s SignpostEvent) ArgumentObjectWithName(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_argumentObjectWithName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_argumentObjectWithName:"}
		return nil, err
	}
	return s._argumentObjectWithName(name), nil
}

// CanArgumentObjectWithName reports whether the receiver responds to the private selector _argumentObjectWithName:.
func (s SignpostEvent) CanArgumentObjectWithName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_argumentObjectWithName:"))
}
func (s SignpostEvent) _argumentObjectWithNameExpectedClass(name objectivec.IObject, _class objectivec.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_argumentObjectWithName:expectedClass:"), name, _class)
	return objectivec.Object{ID: rv}
}

// ArgumentObjectWithNameExpectedClass is an exported wrapper for the private method _argumentObjectWithNameExpectedClass.
func (s SignpostEvent) ArgumentObjectWithNameExpectedClass(name objectivec.IObject, _class objectivec.Class) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_argumentObjectWithName:expectedClass:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_argumentObjectWithName:expectedClass:"}
		return nil, err
	}
	return s._argumentObjectWithNameExpectedClass(name, _class), nil
}

// CanArgumentObjectWithNameExpectedClass reports whether the receiver responds to the private selector _argumentObjectWithName:expectedClass:.
func (s SignpostEvent) CanArgumentObjectWithNameExpectedClass() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_argumentObjectWithName:expectedClass:"))
}
func (s SignpostEvent) _dataArgumentWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_dataArgumentWithName:"), name)
	return objectivec.Object{ID: rv}
}

// DataArgumentWithName is an exported wrapper for the private method _dataArgumentWithName.
func (s SignpostEvent) DataArgumentWithName(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_dataArgumentWithName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dataArgumentWithName:"}
		return nil, err
	}
	return s._dataArgumentWithName(name), nil
}

// CanDataArgumentWithName reports whether the receiver responds to the private selector _dataArgumentWithName:.
func (s SignpostEvent) CanDataArgumentWithName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_dataArgumentWithName:"))
}
func (s SignpostEvent) _debugDescription(description bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_debugDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SignpostEvent) _numberArgumentWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_numberArgumentWithName:"), name)
	return objectivec.Object{ID: rv}
}

// NumberArgumentWithName is an exported wrapper for the private method _numberArgumentWithName.
func (s SignpostEvent) NumberArgumentWithName(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_numberArgumentWithName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_numberArgumentWithName:"}
		return nil, err
	}
	return s._numberArgumentWithName(name), nil
}

// CanNumberArgumentWithName reports whether the receiver responds to the private selector _numberArgumentWithName:.
func (s SignpostEvent) CanNumberArgumentWithName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_numberArgumentWithName:"))
}
func (s SignpostEvent) _resolvedBeginTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_resolvedBeginTime"))
	return rv
}

// ResolvedBeginTime is an exported wrapper for the private method _resolvedBeginTime.
func (s SignpostEvent) ResolvedBeginTime() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_resolvedBeginTime")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_resolvedBeginTime"}
		return 0, err
	}
	return s._resolvedBeginTime(), nil
}

// CanResolvedBeginTime reports whether the receiver responds to the private selector _resolvedBeginTime.
func (s SignpostEvent) CanResolvedBeginTime() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_resolvedBeginTime"))
}
func (s SignpostEvent) _resolvedEndTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_resolvedEndTime"))
	return rv
}

// ResolvedEndTime is an exported wrapper for the private method _resolvedEndTime.
func (s SignpostEvent) ResolvedEndTime() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_resolvedEndTime")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_resolvedEndTime"}
		return 0, err
	}
	return s._resolvedEndTime(), nil
}

// CanResolvedEndTime reports whether the receiver responds to the private selector _resolvedEndTime.
func (s SignpostEvent) CanResolvedEndTime() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_resolvedEndTime"))
}
func (s SignpostEvent) _stringArgumentWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_stringArgumentWithName:"), name)
	return objectivec.Object{ID: rv}
}

// StringArgumentWithName is an exported wrapper for the private method _stringArgumentWithName.
func (s SignpostEvent) StringArgumentWithName(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_stringArgumentWithName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_stringArgumentWithName:"}
		return nil, err
	}
	return s._stringArgumentWithName(name), nil
}

// CanStringArgumentWithName reports whether the receiver responds to the private selector _stringArgumentWithName:.
func (s SignpostEvent) CanStringArgumentWithName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_stringArgumentWithName:"))
}
func (s SignpostEvent) CopyWithTypeMachContinuousTime(type_ uint64, time uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("copyWithType:machContinuousTime:"), type_, time)
	return objectivec.Object{ID: rv}
}
func (s SignpostEvent) MetadataSegmentsWithPlaceholderToken(token objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metadataSegmentsWithPlaceholderToken:"), token)
	return objectivec.Object{ID: rv}
}
func (s SignpostEvent) MetadataSegmentsWithPlaceholderTokenKeyValue(key objectivec.IObject, value objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metadataSegmentsWithPlaceholderTokenKey:value:"), key, value)
	return objectivec.Object{ID: rv}
}
func (s SignpostEvent) OppositeEventForIntervalWithDeltaSeconds(seconds float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("oppositeEventForIntervalWithDeltaSeconds:"), seconds)
	return objectivec.Object{ID: rv}
}
func (s SignpostEvent) PlaceholderTokenValueDictForTokenKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("placeholderTokenValueDictForTokenKey:"), key)
	return objectivec.Object{ID: rv}
}
func (s SignpostEvent) InitWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZoneStackFrames(subsystem objectivec.IObject, category objectivec.IObject, ratio float64, date unsafe.Pointer, zone unsafe.Pointer, frames objectivec.IObject) SignpostEvent {
	rv := objc.SendIfResponds[SignpostEvent](s.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:unixDate:unixTimeZone:stackFrames:"), subsystem, category, ratio, date, zone, frames)
	return rv
}
func (s SignpostEvent) InitWithNameBeginMctEndMctEmitMctSignpostIdGeneratorEvent(name objectivec.IObject, mct uint64, mct2 uint64, mct3 uint64, id uint64, event objectivec.IObject) SignpostEvent {
	rv := objc.SendIfResponds[SignpostEvent](s.ID, objc.Sel("initWithName:beginMct:endMct:emitMct:signpostId:generatorEvent:"), name, mct, mct2, mct3, id, event)
	return rv
}

func (_SignpostEventClass SignpostEventClass) _baseMCTForEvent(event objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_SignpostEventClass.class), objc.Sel("_baseMCTForEvent:"), event)
	return rv
}

// BaseMCTForEvent is an exported wrapper for the private method _baseMCTForEvent.
func (_SignpostEventClass SignpostEventClass) BaseMCTForEvent(event objectivec.IObject) (uint64, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostEventClass.class), objc.Sel("_baseMCTForEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_baseMCTForEvent:"}
		return 0, err
	}
	return _SignpostEventClass._baseMCTForEvent(event), nil
}

// CanBaseMCTForEvent reports whether the receiver responds to the private selector _baseMCTForEvent:.
func (_SignpostEventClass SignpostEventClass) CanBaseMCTForEvent() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostEventClass.class), objc.Sel("_baseMCTForEvent:"))
}
func (_SignpostEventClass SignpostEventClass) _generatedEventArrayForEvent(event objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostEventClass.class), objc.Sel("_generatedEventArrayForEvent:"), event)
	return objectivec.Object{ID: rv}
}

// GeneratedEventArrayForEvent is an exported wrapper for the private method _generatedEventArrayForEvent.
func (_SignpostEventClass SignpostEventClass) GeneratedEventArrayForEvent(event objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostEventClass.class), objc.Sel("_generatedEventArrayForEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_generatedEventArrayForEvent:"}
		return nil, err
	}
	return _SignpostEventClass._generatedEventArrayForEvent(event), nil
}

// CanGeneratedEventArrayForEvent reports whether the receiver responds to the private selector _generatedEventArrayForEvent:.
func (_SignpostEventClass SignpostEventClass) CanGeneratedEventArrayForEvent() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostEventClass.class), objc.Sel("_generatedEventArrayForEvent:"))
}
func (_SignpostEventClass SignpostEventClass) _generatedEventFromMetadataGeneratorEvent(metadata objectivec.IObject, event objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostEventClass.class), objc.Sel("_generatedEventFromMetadata:generatorEvent:"), metadata, event)
	return objectivec.Object{ID: rv}
}

// GeneratedEventFromMetadataGeneratorEvent is an exported wrapper for the private method _generatedEventFromMetadataGeneratorEvent.
func (_SignpostEventClass SignpostEventClass) GeneratedEventFromMetadataGeneratorEvent(metadata objectivec.IObject, event objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostEventClass.class), objc.Sel("_generatedEventFromMetadata:generatorEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_generatedEventFromMetadata:generatorEvent:"}
		return nil, err
	}
	return _SignpostEventClass._generatedEventFromMetadataGeneratorEvent(metadata, event), nil
}

// CanGeneratedEventFromMetadataGeneratorEvent reports whether the receiver responds to the private selector _generatedEventFromMetadata:generatorEvent:.
func (_SignpostEventClass SignpostEventClass) CanGeneratedEventFromMetadataGeneratorEvent() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostEventClass.class), objc.Sel("_generatedEventFromMetadata:generatorEvent:"))
}
func (_SignpostEventClass SignpostEventClass) _nameStringFromFormatPrefix(prefix objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostEventClass.class), objc.Sel("_nameStringFromFormatPrefix:"), prefix)
	return objectivec.Object{ID: rv}
}

// NameStringFromFormatPrefix is an exported wrapper for the private method _nameStringFromFormatPrefix.
func (_SignpostEventClass SignpostEventClass) NameStringFromFormatPrefix(prefix objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostEventClass.class), objc.Sel("_nameStringFromFormatPrefix:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_nameStringFromFormatPrefix:"}
		return nil, err
	}
	return _SignpostEventClass._nameStringFromFormatPrefix(prefix), nil
}

// CanNameStringFromFormatPrefix reports whether the receiver responds to the private selector _nameStringFromFormatPrefix:.
func (_SignpostEventClass SignpostEventClass) CanNameStringFromFormatPrefix() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostEventClass.class), objc.Sel("_nameStringFromFormatPrefix:"))
}

func (s SignpostEvent) _hasTotalSkyLightCompositeCount() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasTotalSkyLightCompositeCount"))
	return rv
}

// CanHasTotalSkyLightCompositeCount reports whether the receiver responds to the private selector _hasTotalSkyLightCompositeCount.
func (s SignpostEvent) CanHasTotalSkyLightCompositeCount() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasTotalSkyLightCompositeCount"))
}

// HasTotalSkyLightCompositeCount is an exported wrapper for the private property _hasTotalSkyLightCompositeCount.
func (s SignpostEvent) HasTotalSkyLightCompositeCount() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasTotalSkyLightCompositeCount")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_hasTotalSkyLightCompositeCount"}
	}
	return s._hasTotalSkyLightCompositeCount(), nil
}
func (s SignpostEvent) Set_hasTotalSkyLightCompositeCount(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_hasTotalSkyLightCompositeCount:"), value)
}
func (s SignpostEvent) _totalSkyLightCompositeCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_totalSkyLightCompositeCount"))
	return rv
}

// CanTotalSkyLightCompositeCount reports whether the receiver responds to the private selector _totalSkyLightCompositeCount.
func (s SignpostEvent) CanTotalSkyLightCompositeCount() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_totalSkyLightCompositeCount"))
}

// TotalSkyLightCompositeCount is an exported wrapper for the private property _totalSkyLightCompositeCount.
func (s SignpostEvent) TotalSkyLightCompositeCount() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_totalSkyLightCompositeCount")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_totalSkyLightCompositeCount"}
	}
	return s._totalSkyLightCompositeCount(), nil
}
func (s SignpostEvent) Set_totalSkyLightCompositeCount(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_totalSkyLightCompositeCount:"), value)
}
func (s SignpostEvent) IsAnimationStart() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isAnimationStart"))
	return rv
}
func (s SignpostEvent) SetIsAnimationStart(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIsAnimationStart:"), value)
}
func (s SignpostEvent) _machContinuousTimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_machContinuousTimestamp"))
	return rv
}

// CanMachContinuousTimestamp reports whether the receiver responds to the private selector _machContinuousTimestamp.
func (s SignpostEvent) CanMachContinuousTimestamp() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_machContinuousTimestamp"))
}

// MachContinuousTimestamp is an exported wrapper for the private property _machContinuousTimestamp.
func (s SignpostEvent) MachContinuousTimestamp() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_machContinuousTimestamp")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_machContinuousTimestamp"}
	}
	return s._machContinuousTimestamp(), nil
}
func (s SignpostEvent) Set_machContinuousTimestamp(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_machContinuousTimestamp:"), value)
}
func (s SignpostEvent) ProcessID() int {
	rv := objc.SendIfResponds[int](s.ID, objc.Sel("processID"))
	return rv
}
func (s SignpostEvent) SetProcessID(value int) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessID:"), value)
}
func (s SignpostEvent) ProcessUniqueID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("processUniqueID"))
	return rv
}
func (s SignpostEvent) SetProcessUniqueID(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessUniqueID:"), value)
}
func (s SignpostEvent) ThreadID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("threadID"))
	return rv
}
func (s SignpostEvent) SetThreadID(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setThreadID:"), value)
}
func (s SignpostEvent) ProcessImageUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processImageUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SignpostEvent) SetProcessImageUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessImageUUID:"), value)
}
func (s SignpostEvent) ProcessImagePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processImagePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostEvent) SetProcessImagePath(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessImagePath:"), objc.String(value))
}
func (s SignpostEvent) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostEvent) SetProcessName(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessName:"), objc.String(value))
}
func (s SignpostEvent) SenderImageUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("senderImageUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SignpostEvent) SetSenderImageUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSenderImageUUID:"), value)
}
func (s SignpostEvent) SenderImagePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("senderImagePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostEvent) SetSenderImagePath(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSenderImagePath:"), objc.String(value))
}
func (s SignpostEvent) Metadata() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metadata"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostEvent) SetMetadata(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMetadata:"), objc.String(value))
}
func (s SignpostEvent) MetadataSegments() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metadataSegments"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostEvent) SetMetadataSegments(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMetadataSegments:"), value)
}
func (s SignpostEvent) EventType() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("eventType"))
	return rv
}
func (s SignpostEvent) SetEventType(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEventType:"), value)
}
func (s SignpostEvent) _resolvedEventType() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_resolvedEventType"))
	return rv
}

// CanResolvedEventType reports whether the receiver responds to the private selector _resolvedEventType.
func (s SignpostEvent) CanResolvedEventType() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_resolvedEventType"))
}

// ResolvedEventType is an exported wrapper for the private property _resolvedEventType.
func (s SignpostEvent) ResolvedEventType() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_resolvedEventType")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_resolvedEventType"}
	}
	return s._resolvedEventType(), nil
}
func (s SignpostEvent) _key() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_key"))
	return foundation.NSStringFromID(rv).String()
}

// CanKey reports whether the receiver responds to the private selector _key.
func (s SignpostEvent) CanKey() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_key"))
}

// Key is an exported wrapper for the private property _key.
func (s SignpostEvent) Key() (string, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_key")) {
		return "", &objc.UnrecognizedSelectorError{Selector: "_key"}
	}
	return s._key(), nil
}
func (s SignpostEvent) OverridesTime() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("overridesTime"))
	return rv
}
func (s SignpostEvent) _overridesOwnTime() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_overridesOwnTime"))
	return rv
}

// CanOverridesOwnTime reports whether the receiver responds to the private selector _overridesOwnTime.
func (s SignpostEvent) CanOverridesOwnTime() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_overridesOwnTime"))
}

// OverridesOwnTime is an exported wrapper for the private property _overridesOwnTime.
func (s SignpostEvent) OverridesOwnTime() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_overridesOwnTime")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_overridesOwnTime"}
	}
	return s._overridesOwnTime(), nil
}
func (s SignpostEvent) OverridingBeginMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("overridingBeginMachContinuousTime"))
	return rv
}
func (s SignpostEvent) SetOverridingBeginMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setOverridingBeginMachContinuousTime:"), value)
}
func (s SignpostEvent) OverridingEndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("overridingEndMachContinuousTime"))
	return rv
}
func (s SignpostEvent) SetOverridingEndMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setOverridingEndMachContinuousTime:"), value)
}
func (s SignpostEvent) OverridingEmitMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("overridingEmitMachContinuousTime"))
	return rv
}
func (s SignpostEvent) SetOverridingEmitMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setOverridingEmitMachContinuousTime:"), value)
}
func (s SignpostEvent) StackFrames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stackFrames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostEvent) SetStackFrames(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStackFrames:"), value)
}
func (s SignpostEvent) IsGenerator() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isGenerator"))
	return rv
}
func (s SignpostEvent) IsGenerated() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isGenerated"))
	return rv
}
func (s SignpostEvent) SetIsGenerated(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIsGenerated:"), value)
}
func (s SignpostEvent) TimeRecordedMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("timeRecordedMachContinuousTime"))
	return rv
}
func (s SignpostEvent) TimeRecordedNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("timeRecordedNanoseconds"))
	return rv
}
func (s SignpostEvent) OverridesBeginTime() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("overridesBeginTime"))
	return rv
}
func (s SignpostEvent) OverridesEndTime() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("overridesEndTime"))
	return rv
}
func (s SignpostEvent) OverridesEmitTime() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("overridesEmitTime"))
	return rv
}
func (s SignpostEvent) OverridingBeginNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("overridingBeginNanoseconds"))
	return rv
}
func (s SignpostEvent) OverridingEndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("overridingEndNanoseconds"))
	return rv
}
func (s SignpostEvent) OverridingEmitNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("overridingEmitNanoseconds"))
	return rv
}
func (s SignpostEvent) Metrics() ISignpostMetrics {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metrics"))
	return SignpostMetricsFromID(objc.ID(rv))
}
func (s SignpostEvent) IsSyntheticIntervalEvent() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isSyntheticIntervalEvent"))
	return rv
}
