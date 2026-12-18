// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAggregation] class.
var (
	_SignpostAggregationClass     SignpostAggregationClass
	_SignpostAggregationClassOnce sync.Once
)

func getSignpostAggregationClass() SignpostAggregationClass {
	_SignpostAggregationClassOnce.Do(func() {
		_SignpostAggregationClass = SignpostAggregationClass{class: objc.GetClass("SignpostAggregation")}
	})
	return _SignpostAggregationClass
}

// GetSignpostAggregationClass returns the class object for SignpostAggregation.
func GetSignpostAggregationClass() SignpostAggregationClass {
	return getSignpostAggregationClass()
}

type SignpostAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAggregationClass) Alloc() SignpostAggregation {
	rv := objc.SendIfResponds[SignpostAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAggregation._canAdd]
//   - [SignpostAggregation._coreAnalyticsEventName]
//   - [SignpostAggregation._coreAnalyticsEventPayloadDictionary]
//   - [SignpostAggregation._fixupGroupsAndDurationsWithErrors]
//   - [SignpostAggregation._groupToTypeToDuration]
//   - [SignpostAggregation.Set_groupToTypeToDuration]
//   - [SignpostAggregation._groupToTypeToMeasuredValue]
//   - [SignpostAggregation.Set_groupToTypeToMeasuredValue]
//   - [SignpostAggregation._handleCountSegment]
//   - [SignpostAggregation._handleValueSegmentPlaceholderTypeParser]
//   - [SignpostAggregation._initWithSubsystemCategoryNameRawIntervalsDurationNs]
//   - [SignpostAggregation._processDescription]
//   - [SignpostAggregation._processInterval]
//   - [SignpostAggregation._processMetadataSegmentParser]
//   - [SignpostAggregation._sortRawIntervals]
//   - [SignpostAggregation._telemetryEnabledGroupDurations]
//   - [SignpostAggregation._telemetryEnabledGroups]
//   - [SignpostAggregation._updateValueDictWithParserPlaceholderTypeClass]
//   - [SignpostAggregation.AddAggregation]
//   - [SignpostAggregation.AggregationDescription]
//   - [SignpostAggregation.Category]
//   - [SignpostAggregation.DictionaryRepresentation]
//   - [SignpostAggregation.DropRawIntervals]
//   - [SignpostAggregation.DurationMs]
//   - [SignpostAggregation.DurationNs]
//   - [SignpostAggregation.DurationSeconds]
//   - [SignpostAggregation.EarliestDate]
//   - [SignpostAggregation.EarliestMCT]
//   - [SignpostAggregation.SetEarliestMCT]
//   - [SignpostAggregation.GroupNameToGroupDict]
//   - [SignpostAggregation.JsonDescription]
//   - [SignpostAggregation.LatestDate]
//   - [SignpostAggregation.LatestMCT]
//   - [SignpostAggregation.SetLatestMCT]
//   - [SignpostAggregation.Name]
//   - [SignpostAggregation.RawIntervals]
//   - [SignpostAggregation.SignatureString]
//   - [SignpostAggregation.Subsystem]
//   - [SignpostAggregation.TelemetryEnabled]
//   - [SignpostAggregation.InitWithIntervalErrorsOut]
//   - [SignpostAggregation.DebugDescription]
//   - [SignpostAggregation.Description]
//   - [SignpostAggregation.Hash]
//   - [SignpostAggregation.Superclass]
type SignpostAggregation struct {
	objectivec.Object
}

// SignpostAggregationFromID constructs a [SignpostAggregation] from an objc.ID.
func SignpostAggregationFromID(id objc.ID) SignpostAggregation {
	return SignpostAggregation{objectivec.Object{ID: id}}
}

// Ensure SignpostAggregation implements ISignpostAggregation.
var _ ISignpostAggregation = SignpostAggregation{}

// An interface definition for the [SignpostAggregation] class.
//
// # Methods
//
//   - [ISignpostAggregation._canAdd]
//   - [ISignpostAggregation._coreAnalyticsEventName]
//   - [ISignpostAggregation._coreAnalyticsEventPayloadDictionary]
//   - [ISignpostAggregation._fixupGroupsAndDurationsWithErrors]
//   - [ISignpostAggregation._groupToTypeToDuration]
//   - [ISignpostAggregation.Set_groupToTypeToDuration]
//   - [ISignpostAggregation._groupToTypeToMeasuredValue]
//   - [ISignpostAggregation.Set_groupToTypeToMeasuredValue]
//   - [ISignpostAggregation._handleCountSegment]
//   - [ISignpostAggregation._handleValueSegmentPlaceholderTypeParser]
//   - [ISignpostAggregation._initWithSubsystemCategoryNameRawIntervalsDurationNs]
//   - [ISignpostAggregation._processDescription]
//   - [ISignpostAggregation._processInterval]
//   - [ISignpostAggregation._processMetadataSegmentParser]
//   - [ISignpostAggregation._sortRawIntervals]
//   - [ISignpostAggregation._telemetryEnabledGroupDurations]
//   - [ISignpostAggregation._telemetryEnabledGroups]
//   - [ISignpostAggregation._updateValueDictWithParserPlaceholderTypeClass]
//   - [ISignpostAggregation.AddAggregation]
//   - [ISignpostAggregation.AggregationDescription]
//   - [ISignpostAggregation.Category]
//   - [ISignpostAggregation.DictionaryRepresentation]
//   - [ISignpostAggregation.DropRawIntervals]
//   - [ISignpostAggregation.DurationMs]
//   - [ISignpostAggregation.DurationNs]
//   - [ISignpostAggregation.DurationSeconds]
//   - [ISignpostAggregation.EarliestDate]
//   - [ISignpostAggregation.EarliestMCT]
//   - [ISignpostAggregation.SetEarliestMCT]
//   - [ISignpostAggregation.GroupNameToGroupDict]
//   - [ISignpostAggregation.JsonDescription]
//   - [ISignpostAggregation.LatestDate]
//   - [ISignpostAggregation.LatestMCT]
//   - [ISignpostAggregation.SetLatestMCT]
//   - [ISignpostAggregation.Name]
//   - [ISignpostAggregation.RawIntervals]
//   - [ISignpostAggregation.SignatureString]
//   - [ISignpostAggregation.Subsystem]
//   - [ISignpostAggregation.TelemetryEnabled]
//   - [ISignpostAggregation.InitWithIntervalErrorsOut]
//   - [ISignpostAggregation.DebugDescription]
//   - [ISignpostAggregation.Description]
//   - [ISignpostAggregation.Hash]
//   - [ISignpostAggregation.Superclass]
type ISignpostAggregation interface {
	objectivec.IObject

	// Topic: Methods

	_canAdd(add objectivec.IObject) objectivec.IObject
	_coreAnalyticsEventName() objectivec.IObject
	_coreAnalyticsEventPayloadDictionary() objectivec.IObject
	_fixupGroupsAndDurationsWithErrors(errors objectivec.IObject)
	_groupToTypeToDuration() foundation.INSDictionary
	Set_groupToTypeToDuration(value foundation.INSDictionary)
	_groupToTypeToMeasuredValue() foundation.INSDictionary
	Set_groupToTypeToMeasuredValue(value foundation.INSDictionary)
	_handleCountSegment(segment objectivec.IObject) objectivec.IObject
	_handleValueSegmentPlaceholderTypeParser(segment objectivec.IObject, type_ byte, parser objectivec.IObject) objectivec.IObject
	_initWithSubsystemCategoryNameRawIntervalsDurationNs(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, intervals objectivec.IObject, ns uint64) objectivec.IObject
	_processDescription(description objectivec.IObject) objectivec.IObject
	_processInterval(interval objectivec.IObject) objectivec.IObject
	_processMetadataSegmentParser(segment objectivec.IObject, parser objectivec.IObject) objectivec.IObject
	_sortRawIntervals()
	_telemetryEnabledGroupDurations() objectivec.IObject
	_telemetryEnabledGroups() objectivec.IObject
	_updateValueDictWithParserPlaceholderTypeClass(dict objectivec.IObject, parser objectivec.IObject, type_ byte, class objc.Class) objectivec.IObject
	AddAggregation(aggregation objectivec.IObject) objectivec.IObject
	AggregationDescription() string
	Category() string
	DictionaryRepresentation() objectivec.IObject
	DropRawIntervals()
	DurationMs() float64
	DurationNs() uint64
	DurationSeconds() float64
	EarliestDate() foundation.NSDate
	EarliestMCT() uint64
	SetEarliestMCT(value uint64)
	GroupNameToGroupDict() foundation.INSDictionary
	JsonDescription(description uint64) objectivec.IObject
	LatestDate() foundation.NSDate
	LatestMCT() uint64
	SetLatestMCT(value uint64)
	Name() string
	RawIntervals() foundation.INSArray
	SignatureString() string
	Subsystem() string
	TelemetryEnabled() bool
	InitWithIntervalErrorsOut(interval objectivec.IObject, out *objc.ID) SignpostAggregation
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SignpostAggregation) Init() SignpostAggregation {
	rv := objc.SendIfResponds[SignpostAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAggregation) Autorelease() SignpostAggregation {
	rv := objc.SendIfResponds[SignpostAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAggregation creates a new SignpostAggregation instance.
func NewSignpostAggregation() SignpostAggregation {
	class := getSignpostAggregationClass()
	rv := objc.SendIfResponds[SignpostAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostAggregationWithIntervalErrorsOut(interval objectivec.IObject, out *objc.ID) SignpostAggregation {
	instance := getSignpostAggregationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:errorsOut:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAggregation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:errorsOut:"), interval, unsafe.Pointer(out))
	return SignpostAggregationFromID(rv)
}

func (s SignpostAggregation) _canAdd(add objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_canAdd:"), add)
	return objectivec.Object{ID: rv}
}

// CanAdd is an exported wrapper for the private method _canAdd.
func (s SignpostAggregation) CanAdd(add objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_canAdd:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_canAdd:"}
		return nil, err
	}
	return s._canAdd(add), nil
}

// CanCanAdd reports whether the receiver responds to the private selector _canAdd:.
func (s SignpostAggregation) CanCanAdd() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_canAdd:"))
}
func (s SignpostAggregation) _coreAnalyticsEventName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_coreAnalyticsEventName"))
	return objectivec.Object{ID: rv}
}

// CoreAnalyticsEventName is an exported wrapper for the private method _coreAnalyticsEventName.
func (s SignpostAggregation) CoreAnalyticsEventName() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsEventName")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_coreAnalyticsEventName"}
		return nil, err
	}
	return s._coreAnalyticsEventName(), nil
}

// CanCoreAnalyticsEventName reports whether the receiver responds to the private selector _coreAnalyticsEventName.
func (s SignpostAggregation) CanCoreAnalyticsEventName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsEventName"))
}
func (s SignpostAggregation) _coreAnalyticsEventPayloadDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_coreAnalyticsEventPayloadDictionary"))
	return objectivec.Object{ID: rv}
}

// CoreAnalyticsEventPayloadDictionary is an exported wrapper for the private method _coreAnalyticsEventPayloadDictionary.
func (s SignpostAggregation) CoreAnalyticsEventPayloadDictionary() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsEventPayloadDictionary")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_coreAnalyticsEventPayloadDictionary"}
		return nil, err
	}
	return s._coreAnalyticsEventPayloadDictionary(), nil
}

// CanCoreAnalyticsEventPayloadDictionary reports whether the receiver responds to the private selector _coreAnalyticsEventPayloadDictionary.
func (s SignpostAggregation) CanCoreAnalyticsEventPayloadDictionary() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsEventPayloadDictionary"))
}
func (s SignpostAggregation) _fixupGroupsAndDurationsWithErrors(errors objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_fixupGroupsAndDurationsWithErrors:"), errors)
}

// FixupGroupsAndDurationsWithErrors is an exported wrapper for the private method _fixupGroupsAndDurationsWithErrors.
func (s SignpostAggregation) FixupGroupsAndDurationsWithErrors(errors objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_fixupGroupsAndDurationsWithErrors:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fixupGroupsAndDurationsWithErrors:"}
		return err
	}
	s._fixupGroupsAndDurationsWithErrors(errors)
	return nil
}

// CanFixupGroupsAndDurationsWithErrors reports whether the receiver responds to the private selector _fixupGroupsAndDurationsWithErrors:.
func (s SignpostAggregation) CanFixupGroupsAndDurationsWithErrors() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_fixupGroupsAndDurationsWithErrors:"))
}
func (s SignpostAggregation) _handleCountSegment(segment objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_handleCountSegment:"), segment)
	return objectivec.Object{ID: rv}
}

// HandleCountSegment is an exported wrapper for the private method _handleCountSegment.
func (s SignpostAggregation) HandleCountSegment(segment objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleCountSegment:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleCountSegment:"}
		return nil, err
	}
	return s._handleCountSegment(segment), nil
}

// CanHandleCountSegment reports whether the receiver responds to the private selector _handleCountSegment:.
func (s SignpostAggregation) CanHandleCountSegment() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleCountSegment:"))
}
func (s SignpostAggregation) _handleValueSegmentPlaceholderTypeParser(segment objectivec.IObject, type_ byte, parser objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_handleValueSegment:placeholderType:parser:"), segment, type_, parser)
	return objectivec.Object{ID: rv}
}

// HandleValueSegmentPlaceholderTypeParser is an exported wrapper for the private method _handleValueSegmentPlaceholderTypeParser.
func (s SignpostAggregation) HandleValueSegmentPlaceholderTypeParser(segment objectivec.IObject, type_ byte, parser objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleValueSegment:placeholderType:parser:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleValueSegment:placeholderType:parser:"}
		return nil, err
	}
	return s._handleValueSegmentPlaceholderTypeParser(segment, type_, parser), nil
}

// CanHandleValueSegmentPlaceholderTypeParser reports whether the receiver responds to the private selector _handleValueSegment:placeholderType:parser:.
func (s SignpostAggregation) CanHandleValueSegmentPlaceholderTypeParser() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleValueSegment:placeholderType:parser:"))
}
func (s SignpostAggregation) _initWithSubsystemCategoryNameRawIntervalsDurationNs(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, intervals objectivec.IObject, ns uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithSubsystem:category:name:rawIntervals:durationNs:"), subsystem, category, name, intervals, ns)
	return objectivec.Object{ID: rv}
}

// InitWithSubsystemCategoryNameRawIntervalsDurationNs is an exported wrapper for the private method _initWithSubsystemCategoryNameRawIntervalsDurationNs.
func (s SignpostAggregation) InitWithSubsystemCategoryNameRawIntervalsDurationNs(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, intervals objectivec.IObject, ns uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithSubsystem:category:name:rawIntervals:durationNs:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithSubsystem:category:name:rawIntervals:durationNs:"}
		return nil, err
	}
	return s._initWithSubsystemCategoryNameRawIntervalsDurationNs(subsystem, category, name, intervals, ns), nil
}

// CanInitWithSubsystemCategoryNameRawIntervalsDurationNs reports whether the receiver responds to the private selector _initWithSubsystem:category:name:rawIntervals:durationNs:.
func (s SignpostAggregation) CanInitWithSubsystemCategoryNameRawIntervalsDurationNs() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithSubsystem:category:name:rawIntervals:durationNs:"))
}
func (s SignpostAggregation) _processDescription(description objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_processDescription:"), description)
	return objectivec.Object{ID: rv}
}

// ProcessDescription is an exported wrapper for the private method _processDescription.
func (s SignpostAggregation) ProcessDescription(description objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processDescription:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processDescription:"}
		return nil, err
	}
	return s._processDescription(description), nil
}

// CanProcessDescription reports whether the receiver responds to the private selector _processDescription:.
func (s SignpostAggregation) CanProcessDescription() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processDescription:"))
}
func (s SignpostAggregation) _processInterval(interval objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_processInterval:"), interval)
	return objectivec.Object{ID: rv}
}

// ProcessInterval is an exported wrapper for the private method _processInterval.
func (s SignpostAggregation) ProcessInterval(interval objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processInterval:"}
		return nil, err
	}
	return s._processInterval(interval), nil
}

// CanProcessInterval reports whether the receiver responds to the private selector _processInterval:.
func (s SignpostAggregation) CanProcessInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processInterval:"))
}
func (s SignpostAggregation) _processMetadataSegmentParser(segment objectivec.IObject, parser objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_processMetadataSegment:parser:"), segment, parser)
	return objectivec.Object{ID: rv}
}

// ProcessMetadataSegmentParser is an exported wrapper for the private method _processMetadataSegmentParser.
func (s SignpostAggregation) ProcessMetadataSegmentParser(segment objectivec.IObject, parser objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processMetadataSegment:parser:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processMetadataSegment:parser:"}
		return nil, err
	}
	return s._processMetadataSegmentParser(segment, parser), nil
}

// CanProcessMetadataSegmentParser reports whether the receiver responds to the private selector _processMetadataSegment:parser:.
func (s SignpostAggregation) CanProcessMetadataSegmentParser() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processMetadataSegment:parser:"))
}
func (s SignpostAggregation) _sortRawIntervals() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_sortRawIntervals"))
}

// SortRawIntervals is an exported wrapper for the private method _sortRawIntervals.
func (s SignpostAggregation) SortRawIntervals() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_sortRawIntervals")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sortRawIntervals"}
		return err
	}
	s._sortRawIntervals()
	return nil
}

// CanSortRawIntervals reports whether the receiver responds to the private selector _sortRawIntervals.
func (s SignpostAggregation) CanSortRawIntervals() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_sortRawIntervals"))
}
func (s SignpostAggregation) _telemetryEnabledGroupDurations() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_telemetryEnabledGroupDurations"))
	return objectivec.Object{ID: rv}
}

// TelemetryEnabledGroupDurations is an exported wrapper for the private method _telemetryEnabledGroupDurations.
func (s SignpostAggregation) TelemetryEnabledGroupDurations() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_telemetryEnabledGroupDurations")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_telemetryEnabledGroupDurations"}
		return nil, err
	}
	return s._telemetryEnabledGroupDurations(), nil
}

// CanTelemetryEnabledGroupDurations reports whether the receiver responds to the private selector _telemetryEnabledGroupDurations.
func (s SignpostAggregation) CanTelemetryEnabledGroupDurations() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_telemetryEnabledGroupDurations"))
}
func (s SignpostAggregation) _telemetryEnabledGroups() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_telemetryEnabledGroups"))
	return objectivec.Object{ID: rv}
}

// TelemetryEnabledGroups is an exported wrapper for the private method _telemetryEnabledGroups.
func (s SignpostAggregation) TelemetryEnabledGroups() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_telemetryEnabledGroups")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_telemetryEnabledGroups"}
		return nil, err
	}
	return s._telemetryEnabledGroups(), nil
}

// CanTelemetryEnabledGroups reports whether the receiver responds to the private selector _telemetryEnabledGroups.
func (s SignpostAggregation) CanTelemetryEnabledGroups() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_telemetryEnabledGroups"))
}
func (s SignpostAggregation) _updateValueDictWithParserPlaceholderTypeClass(dict objectivec.IObject, parser objectivec.IObject, type_ byte, class objc.Class) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_updateValueDict:withParser:placeholderType:class:"), dict, parser, type_, class)
	return objectivec.Object{ID: rv}
}

// UpdateValueDictWithParserPlaceholderTypeClass is an exported wrapper for the private method _updateValueDictWithParserPlaceholderTypeClass.
func (s SignpostAggregation) UpdateValueDictWithParserPlaceholderTypeClass(dict objectivec.IObject, parser objectivec.IObject, type_ byte, class objc.Class) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_updateValueDict:withParser:placeholderType:class:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateValueDict:withParser:placeholderType:class:"}
		return nil, err
	}
	return s._updateValueDictWithParserPlaceholderTypeClass(dict, parser, type_, class), nil
}

// CanUpdateValueDictWithParserPlaceholderTypeClass reports whether the receiver responds to the private selector _updateValueDict:withParser:placeholderType:class:.
func (s SignpostAggregation) CanUpdateValueDictWithParserPlaceholderTypeClass() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_updateValueDict:withParser:placeholderType:class:"))
}
func (s SignpostAggregation) AddAggregation(aggregation objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("addAggregation:"), aggregation)
	return objectivec.Object{ID: rv}
}
func (s SignpostAggregation) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SignpostAggregation) DropRawIntervals() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("dropRawIntervals"))
}
func (s SignpostAggregation) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SignpostAggregation) InitWithIntervalErrorsOut(interval objectivec.IObject, out *objc.ID) SignpostAggregation {
	rv := objc.SendIfResponds[SignpostAggregation](s.ID, objc.Sel("initWithInterval:errorsOut:"), interval, unsafe.Pointer(out))
	return rv
}

func (_SignpostAggregationClass SignpostAggregationClass) _aggregationDescriptionStringForInterval(interval objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAggregationClass.class), objc.Sel("_aggregationDescriptionStringForInterval:"), interval)
	return objectivec.Object{ID: rv}
}

// AggregationDescriptionStringForInterval is an exported wrapper for the private method _aggregationDescriptionStringForInterval.
func (_SignpostAggregationClass SignpostAggregationClass) AggregationDescriptionStringForInterval(interval objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostAggregationClass.class), objc.Sel("_aggregationDescriptionStringForInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_aggregationDescriptionStringForInterval:"}
		return nil, err
	}
	return _SignpostAggregationClass._aggregationDescriptionStringForInterval(interval), nil
}

// CanAggregationDescriptionStringForInterval reports whether the receiver responds to the private selector _aggregationDescriptionStringForInterval:.
func (_SignpostAggregationClass SignpostAggregationClass) CanAggregationDescriptionStringForInterval() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostAggregationClass.class), objc.Sel("_aggregationDescriptionStringForInterval:"))
}
func (_SignpostAggregationClass SignpostAggregationClass) _signatureForSubsystemCategoryNameAggregationDescription(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, description objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAggregationClass.class), objc.Sel("_signatureForSubsystem:category:name:aggregationDescription:"), subsystem, category, name, description)
	return objectivec.Object{ID: rv}
}

// SignatureForSubsystemCategoryNameAggregationDescription is an exported wrapper for the private method _signatureForSubsystemCategoryNameAggregationDescription.
func (_SignpostAggregationClass SignpostAggregationClass) SignatureForSubsystemCategoryNameAggregationDescription(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, description objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostAggregationClass.class), objc.Sel("_signatureForSubsystem:category:name:aggregationDescription:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_signatureForSubsystem:category:name:aggregationDescription:"}
		return nil, err
	}
	return _SignpostAggregationClass._signatureForSubsystemCategoryNameAggregationDescription(subsystem, category, name, description), nil
}

// CanSignatureForSubsystemCategoryNameAggregationDescription reports whether the receiver responds to the private selector _signatureForSubsystem:category:name:aggregationDescription:.
func (_SignpostAggregationClass SignpostAggregationClass) CanSignatureForSubsystemCategoryNameAggregationDescription() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostAggregationClass.class), objc.Sel("_signatureForSubsystem:category:name:aggregationDescription:"))
}
func (_SignpostAggregationClass SignpostAggregationClass) _timeRangeDictForInterval(interval objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAggregationClass.class), objc.Sel("_timeRangeDictForInterval:"), interval)
	return objectivec.Object{ID: rv}
}

// TimeRangeDictForInterval is an exported wrapper for the private method _timeRangeDictForInterval.
func (_SignpostAggregationClass SignpostAggregationClass) TimeRangeDictForInterval(interval objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostAggregationClass.class), objc.Sel("_timeRangeDictForInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_timeRangeDictForInterval:"}
		return nil, err
	}
	return _SignpostAggregationClass._timeRangeDictForInterval(interval), nil
}

// CanTimeRangeDictForInterval reports whether the receiver responds to the private selector _timeRangeDictForInterval:.
func (_SignpostAggregationClass SignpostAggregationClass) CanTimeRangeDictForInterval() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostAggregationClass.class), objc.Sel("_timeRangeDictForInterval:"))
}
func (_SignpostAggregationClass SignpostAggregationClass) SumOfAggregation0Aggregation1ErrorOut(aggregation0 objectivec.IObject, aggregation1 objectivec.IObject, out *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAggregationClass.class), objc.Sel("sumOfAggregation0:aggregation1:errorOut:"), aggregation0, aggregation1, unsafe.Pointer(out))
	return objectivec.Object{ID: rv}
}

func (s SignpostAggregation) _groupToTypeToDuration() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_groupToTypeToDuration"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// CanGroupToTypeToDuration reports whether the receiver responds to the private selector _groupToTypeToDuration.
func (s SignpostAggregation) CanGroupToTypeToDuration() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_groupToTypeToDuration"))
}

// GroupToTypeToDuration is an exported wrapper for the private property _groupToTypeToDuration.
func (s SignpostAggregation) GroupToTypeToDuration() (foundation.INSDictionary, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_groupToTypeToDuration")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_groupToTypeToDuration"}
	}
	return s._groupToTypeToDuration(), nil
}
func (s SignpostAggregation) Set_groupToTypeToDuration(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_groupToTypeToDuration:"), value)
}
func (s SignpostAggregation) _groupToTypeToMeasuredValue() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_groupToTypeToMeasuredValue"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// CanGroupToTypeToMeasuredValue reports whether the receiver responds to the private selector _groupToTypeToMeasuredValue.
func (s SignpostAggregation) CanGroupToTypeToMeasuredValue() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_groupToTypeToMeasuredValue"))
}

// GroupToTypeToMeasuredValue is an exported wrapper for the private property _groupToTypeToMeasuredValue.
func (s SignpostAggregation) GroupToTypeToMeasuredValue() (foundation.INSDictionary, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_groupToTypeToMeasuredValue")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_groupToTypeToMeasuredValue"}
	}
	return s._groupToTypeToMeasuredValue(), nil
}
func (s SignpostAggregation) Set_groupToTypeToMeasuredValue(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_groupToTypeToMeasuredValue:"), value)
}
func (s SignpostAggregation) AggregationDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("aggregationDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregation) Category() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("category"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregation) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregation) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregation) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SignpostAggregation) DurationNs() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNs"))
	return rv
}
func (s SignpostAggregation) DurationSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SignpostAggregation) EarliestDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("earliestDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SignpostAggregation) EarliestMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("earliestMCT"))
	return rv
}
func (s SignpostAggregation) SetEarliestMCT(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEarliestMCT:"), value)
}
func (s SignpostAggregation) GroupNameToGroupDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("groupNameToGroupDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostAggregation) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SignpostAggregation) LatestDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("latestDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SignpostAggregation) LatestMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("latestMCT"))
	return rv
}
func (s SignpostAggregation) SetLatestMCT(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLatestMCT:"), value)
}
func (s SignpostAggregation) Name() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregation) RawIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("rawIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAggregation) SignatureString() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("signatureString"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregation) Subsystem() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("subsystem"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregation) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SignpostAggregation) TelemetryEnabled() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("telemetryEnabled"))
	return rv
}
