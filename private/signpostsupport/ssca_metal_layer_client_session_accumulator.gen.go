// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMetalLayerClientSessionAccumulator] class.
var (
	_SSCAMetalLayerClientSessionAccumulatorClass     SSCAMetalLayerClientSessionAccumulatorClass
	_SSCAMetalLayerClientSessionAccumulatorClassOnce sync.Once
)

func getSSCAMetalLayerClientSessionAccumulatorClass() SSCAMetalLayerClientSessionAccumulatorClass {
	_SSCAMetalLayerClientSessionAccumulatorClassOnce.Do(func() {
		_SSCAMetalLayerClientSessionAccumulatorClass = SSCAMetalLayerClientSessionAccumulatorClass{class: objc.GetClass("SSCAMetalLayerClientSessionAccumulator")}
	})
	return _SSCAMetalLayerClientSessionAccumulatorClass
}

// GetSSCAMetalLayerClientSessionAccumulatorClass returns the class object for SSCAMetalLayerClientSessionAccumulator.
func GetSSCAMetalLayerClientSessionAccumulatorClass() SSCAMetalLayerClientSessionAccumulatorClass {
	return getSSCAMetalLayerClientSessionAccumulatorClass()
}

type SSCAMetalLayerClientSessionAccumulatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMetalLayerClientSessionAccumulatorClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMetalLayerClientSessionAccumulatorClass) Alloc() SSCAMetalLayerClientSessionAccumulator {
	rv := objc.SendIfResponds[SSCAMetalLayerClientSessionAccumulator](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMetalLayerClientSessionAccumulator.ProcessEvent]
//   - [SSCAMetalLayerClientSessionAccumulator.DictionaryRepresentation]
//   - [SSCAMetalLayerClientSessionAccumulator.JsonDescription]
//   - [SSCAMetalLayerClientSessionAccumulator._processFPEvent]
//   - [SSCAMetalLayerClientSessionAccumulator._processFPInterval]
//   - [SSCAMetalLayerClientSessionAccumulator._processLayerMetadata]
//   - [SSCAMetalLayerClientSessionAccumulator._processOnGlassDrawableInterval]
//   - [SSCAMetalLayerClientSessionAccumulator.ConfiguredExtractor]
//   - [SSCAMetalLayerClientSessionAccumulator.CoreAnalyticsEvents]
//   - [SSCAMetalLayerClientSessionAccumulator.ProcessDeviceReboot]
//   - [SSCAMetalLayerClientSessionAccumulator.ProcessInterval]
//   - [SSCAMetalLayerClientSessionAccumulator.InitWithIncludeTimelines]
//   - [SSCAMetalLayerClientSessionAccumulator.MutableBootSessions]
//   - [SSCAMetalLayerClientSessionAccumulator.MutableProcessingErrors]
//   - [SSCAMetalLayerClientSessionAccumulator.BootSessions]
//   - [SSCAMetalLayerClientSessionAccumulator.ProcessNameToClientSessions]
//   - [SSCAMetalLayerClientSessionAccumulator.ProcessingErrors]
//   - [SSCAMetalLayerClientSessionAccumulator.EarliestDateProcessed]
//   - [SSCAMetalLayerClientSessionAccumulator.LatestDateProcessed]
//   - [SSCAMetalLayerClientSessionAccumulator.LayerStatsProcessingBlock]
//   - [SSCAMetalLayerClientSessionAccumulator.SetLayerStatsProcessingBlock]
//   - [SSCAMetalLayerClientSessionAccumulator.ResourceUsageStatsProcessingBlock]
//   - [SSCAMetalLayerClientSessionAccumulator.SetResourceUsageStatsProcessingBlock]
//   - [SSCAMetalLayerClientSessionAccumulator.ProcessingBlockTargetQueue]
//   - [SSCAMetalLayerClientSessionAccumulator.IncludeTimelines]
//   - [SSCAMetalLayerClientSessionAccumulator.Hash]
//   - [SSCAMetalLayerClientSessionAccumulator.Superclass]
//   - [SSCAMetalLayerClientSessionAccumulator.Description]
//   - [SSCAMetalLayerClientSessionAccumulator.DebugDescription]
type SSCAMetalLayerClientSessionAccumulator struct {
	objectivec.Object
}

// SSCAMetalLayerClientSessionAccumulatorFromID constructs a [SSCAMetalLayerClientSessionAccumulator] from an objc.ID.
func SSCAMetalLayerClientSessionAccumulatorFromID(id objc.ID) SSCAMetalLayerClientSessionAccumulator {
	return SSCAMetalLayerClientSessionAccumulator{objectivec.Object{ID: id}}
}

// Ensure SSCAMetalLayerClientSessionAccumulator implements ISSCAMetalLayerClientSessionAccumulator.
var _ ISSCAMetalLayerClientSessionAccumulator = SSCAMetalLayerClientSessionAccumulator{}

// An interface definition for the [SSCAMetalLayerClientSessionAccumulator] class.
//
// # Methods
//
//   - [ISSCAMetalLayerClientSessionAccumulator.ProcessEvent]
//   - [ISSCAMetalLayerClientSessionAccumulator.DictionaryRepresentation]
//   - [ISSCAMetalLayerClientSessionAccumulator.JsonDescription]
//   - [ISSCAMetalLayerClientSessionAccumulator._processFPEvent]
//   - [ISSCAMetalLayerClientSessionAccumulator._processFPInterval]
//   - [ISSCAMetalLayerClientSessionAccumulator._processLayerMetadata]
//   - [ISSCAMetalLayerClientSessionAccumulator._processOnGlassDrawableInterval]
//   - [ISSCAMetalLayerClientSessionAccumulator.ConfiguredExtractor]
//   - [ISSCAMetalLayerClientSessionAccumulator.CoreAnalyticsEvents]
//   - [ISSCAMetalLayerClientSessionAccumulator.ProcessDeviceReboot]
//   - [ISSCAMetalLayerClientSessionAccumulator.ProcessInterval]
//   - [ISSCAMetalLayerClientSessionAccumulator.InitWithIncludeTimelines]
//   - [ISSCAMetalLayerClientSessionAccumulator.MutableBootSessions]
//   - [ISSCAMetalLayerClientSessionAccumulator.MutableProcessingErrors]
//   - [ISSCAMetalLayerClientSessionAccumulator.BootSessions]
//   - [ISSCAMetalLayerClientSessionAccumulator.ProcessNameToClientSessions]
//   - [ISSCAMetalLayerClientSessionAccumulator.ProcessingErrors]
//   - [ISSCAMetalLayerClientSessionAccumulator.EarliestDateProcessed]
//   - [ISSCAMetalLayerClientSessionAccumulator.LatestDateProcessed]
//   - [ISSCAMetalLayerClientSessionAccumulator.LayerStatsProcessingBlock]
//   - [ISSCAMetalLayerClientSessionAccumulator.SetLayerStatsProcessingBlock]
//   - [ISSCAMetalLayerClientSessionAccumulator.ResourceUsageStatsProcessingBlock]
//   - [ISSCAMetalLayerClientSessionAccumulator.SetResourceUsageStatsProcessingBlock]
//   - [ISSCAMetalLayerClientSessionAccumulator.ProcessingBlockTargetQueue]
//   - [ISSCAMetalLayerClientSessionAccumulator.IncludeTimelines]
//   - [ISSCAMetalLayerClientSessionAccumulator.Hash]
//   - [ISSCAMetalLayerClientSessionAccumulator.Superclass]
//   - [ISSCAMetalLayerClientSessionAccumulator.Description]
//   - [ISSCAMetalLayerClientSessionAccumulator.DebugDescription]
type ISSCAMetalLayerClientSessionAccumulator interface {
	objectivec.IObject

	// Topic: Methods

	ProcessEvent(event objectivec.IObject)
	DictionaryRepresentation() objectivec.IObject
	JsonDescription(description uint64) objectivec.IObject
	_processFPEvent(fpevent objectivec.IObject)
	_processFPInterval(fpinterval objectivec.IObject)
	_processLayerMetadata(metadata objectivec.IObject)
	_processOnGlassDrawableInterval(interval objectivec.IObject)
	ConfiguredExtractor() objectivec.IObject
	CoreAnalyticsEvents() objectivec.IObject
	ProcessDeviceReboot()
	ProcessInterval(interval objectivec.IObject)
	InitWithIncludeTimelines(timelines bool) SSCAMetalLayerClientSessionAccumulator
	MutableBootSessions() foundation.INSArray
	MutableProcessingErrors() foundation.INSArray
	BootSessions() foundation.INSArray
	ProcessNameToClientSessions() foundation.INSDictionary
	ProcessingErrors() foundation.INSArray
	EarliestDateProcessed() foundation.NSDate
	LatestDateProcessed() foundation.NSDate
	LayerStatsProcessingBlock() unsafe.Pointer
	SetLayerStatsProcessingBlock(value unsafe.Pointer)
	ResourceUsageStatsProcessingBlock() unsafe.Pointer
	SetResourceUsageStatsProcessingBlock(value unsafe.Pointer)
	ProcessingBlockTargetQueue() objectivec.Object
	IncludeTimelines() bool
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (s SSCAMetalLayerClientSessionAccumulator) Init() SSCAMetalLayerClientSessionAccumulator {
	rv := objc.SendIfResponds[SSCAMetalLayerClientSessionAccumulator](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMetalLayerClientSessionAccumulator) Autorelease() SSCAMetalLayerClientSessionAccumulator {
	rv := objc.SendIfResponds[SSCAMetalLayerClientSessionAccumulator](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMetalLayerClientSessionAccumulator creates a new SSCAMetalLayerClientSessionAccumulator instance.
func NewSSCAMetalLayerClientSessionAccumulator() SSCAMetalLayerClientSessionAccumulator {
	class := getSSCAMetalLayerClientSessionAccumulatorClass()
	rv := objc.SendIfResponds[SSCAMetalLayerClientSessionAccumulator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMetalLayerClientSessionAccumulatorWithIncludeTimelines(timelines bool) SSCAMetalLayerClientSessionAccumulator {
	instance := getSSCAMetalLayerClientSessionAccumulatorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIncludeTimelines:"), timelines)
	return SSCAMetalLayerClientSessionAccumulatorFromID(rv)
}

func (s SSCAMetalLayerClientSessionAccumulator) ProcessEvent(event objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processEvent:"), event)
}
func (s SSCAMetalLayerClientSessionAccumulator) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSessionAccumulator) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSessionAccumulator) _processFPEvent(fpevent objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_processFPEvent:"), fpevent)
}

// ProcessFPEvent is an exported wrapper for the private method _processFPEvent.
func (s SSCAMetalLayerClientSessionAccumulator) ProcessFPEvent(fpevent objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processFPEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processFPEvent:"}
		return err
	}
	s._processFPEvent(fpevent)
	return nil
}

// CanProcessFPEvent reports whether the receiver responds to the private selector _processFPEvent:.
func (s SSCAMetalLayerClientSessionAccumulator) CanProcessFPEvent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processFPEvent:"))
}
func (s SSCAMetalLayerClientSessionAccumulator) _processFPInterval(fpinterval objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_processFPInterval:"), fpinterval)
}

// ProcessFPInterval is an exported wrapper for the private method _processFPInterval.
func (s SSCAMetalLayerClientSessionAccumulator) ProcessFPInterval(fpinterval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processFPInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processFPInterval:"}
		return err
	}
	s._processFPInterval(fpinterval)
	return nil
}

// CanProcessFPInterval reports whether the receiver responds to the private selector _processFPInterval:.
func (s SSCAMetalLayerClientSessionAccumulator) CanProcessFPInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processFPInterval:"))
}
func (s SSCAMetalLayerClientSessionAccumulator) _processLayerMetadata(metadata objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_processLayerMetadata:"), metadata)
}

// ProcessLayerMetadata is an exported wrapper for the private method _processLayerMetadata.
func (s SSCAMetalLayerClientSessionAccumulator) ProcessLayerMetadata(metadata objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processLayerMetadata:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processLayerMetadata:"}
		return err
	}
	s._processLayerMetadata(metadata)
	return nil
}

// CanProcessLayerMetadata reports whether the receiver responds to the private selector _processLayerMetadata:.
func (s SSCAMetalLayerClientSessionAccumulator) CanProcessLayerMetadata() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processLayerMetadata:"))
}
func (s SSCAMetalLayerClientSessionAccumulator) _processOnGlassDrawableInterval(interval objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_processOnGlassDrawableInterval:"), interval)
}

// ProcessOnGlassDrawableInterval is an exported wrapper for the private method _processOnGlassDrawableInterval.
func (s SSCAMetalLayerClientSessionAccumulator) ProcessOnGlassDrawableInterval(interval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processOnGlassDrawableInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processOnGlassDrawableInterval:"}
		return err
	}
	s._processOnGlassDrawableInterval(interval)
	return nil
}

// CanProcessOnGlassDrawableInterval reports whether the receiver responds to the private selector _processOnGlassDrawableInterval:.
func (s SSCAMetalLayerClientSessionAccumulator) CanProcessOnGlassDrawableInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processOnGlassDrawableInterval:"))
}
func (s SSCAMetalLayerClientSessionAccumulator) ConfiguredExtractor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("configuredExtractor"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSessionAccumulator) CoreAnalyticsEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("coreAnalyticsEvents"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSessionAccumulator) ProcessDeviceReboot() {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processDeviceReboot"))
}
func (s SSCAMetalLayerClientSessionAccumulator) ProcessInterval(interval objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processInterval:"), interval)
}
func (s SSCAMetalLayerClientSessionAccumulator) InitWithIncludeTimelines(timelines bool) SSCAMetalLayerClientSessionAccumulator {
	rv := objc.SendIfResponds[SSCAMetalLayerClientSessionAccumulator](s.ID, objc.Sel("initWithIncludeTimelines:"), timelines)
	return rv
}

func (_SSCAMetalLayerClientSessionAccumulatorClass SSCAMetalLayerClientSessionAccumulatorClass) CoreAnalyticsEventName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SSCAMetalLayerClientSessionAccumulatorClass.class), objc.Sel("coreAnalyticsEventName"))
	return objectivec.Object{ID: rv}
}
func (_SSCAMetalLayerClientSessionAccumulatorClass SSCAMetalLayerClientSessionAccumulatorClass) AddNeededSCToAllowlist(allowlist objectivec.IObject) {
	objc.SendIfResponds[objc.ID](objc.ID(_SSCAMetalLayerClientSessionAccumulatorClass.class), objc.Sel("addNeededSCToAllowlist:"), allowlist)
}
func (_SSCAMetalLayerClientSessionAccumulatorClass SSCAMetalLayerClientSessionAccumulatorClass) CoreAnalyticsProcessingMetadataName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SSCAMetalLayerClientSessionAccumulatorClass.class), objc.Sel("coreAnalyticsProcessingMetadataName"))
	return objectivec.Object{ID: rv}
}
func (_SSCAMetalLayerClientSessionAccumulatorClass SSCAMetalLayerClientSessionAccumulatorClass) FilterSupportsCAMetalLayerClientSessionAccumulation(accumulation objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_SSCAMetalLayerClientSessionAccumulatorClass.class), objc.Sel("filterSupportsCAMetalLayerClientSessionAccumulation:"), accumulation)
	return rv
}

func (s SSCAMetalLayerClientSessionAccumulator) MutableBootSessions() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableBootSessions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) MutableProcessingErrors() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableProcessingErrors"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) BootSessions() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("bootSessions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) ProcessNameToClientSessions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processNameToClientSessions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) ProcessingErrors() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processingErrors"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) EarliestDateProcessed() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("earliestDateProcessed"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) LatestDateProcessed() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("latestDateProcessed"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) LayerStatsProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("layerStatsProcessingBlock"))
	return rv
}
func (s SSCAMetalLayerClientSessionAccumulator) SetLayerStatsProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLayerStatsProcessingBlock:"), value)
}
func (s SSCAMetalLayerClientSessionAccumulator) ResourceUsageStatsProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("resourceUsageStatsProcessingBlock"))
	return rv
}
func (s SSCAMetalLayerClientSessionAccumulator) SetResourceUsageStatsProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setResourceUsageStatsProcessingBlock:"), value)
}
func (s SSCAMetalLayerClientSessionAccumulator) ProcessingBlockTargetQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processingBlockTargetQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSCAMetalLayerClientSessionAccumulator) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerClientSessionAccumulator) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SSCAMetalLayerClientSessionAccumulator) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSessionAccumulator) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
