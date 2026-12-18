// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [SSCAMetalLayerClientSessionAccumulator._processFPEvent]
//   - [SSCAMetalLayerClientSessionAccumulator._processFPInterval]
//   - [SSCAMetalLayerClientSessionAccumulator._processLayerMetadata]
//   - [SSCAMetalLayerClientSessionAccumulator._processOnGlassDrawableInterval]
//   - [SSCAMetalLayerClientSessionAccumulator._processShaderCompilerInterval]
//   - [SSCAMetalLayerClientSessionAccumulator.BootSessions]
//   - [SSCAMetalLayerClientSessionAccumulator.ConfiguredExtractor]
//   - [SSCAMetalLayerClientSessionAccumulator.CoreAnalyticsEvents]
//   - [SSCAMetalLayerClientSessionAccumulator.DictionaryRepresentation]
//   - [SSCAMetalLayerClientSessionAccumulator.EarliestDateProcessed]
//   - [SSCAMetalLayerClientSessionAccumulator.IncludeTimelines]
//   - [SSCAMetalLayerClientSessionAccumulator.JsonDescription]
//   - [SSCAMetalLayerClientSessionAccumulator.LatestDateProcessed]
//   - [SSCAMetalLayerClientSessionAccumulator.MutableBootSessions]
//   - [SSCAMetalLayerClientSessionAccumulator.MutableProcessingErrors]
//   - [SSCAMetalLayerClientSessionAccumulator.ProcessDeviceReboot]
//   - [SSCAMetalLayerClientSessionAccumulator.ProcessEvent]
//   - [SSCAMetalLayerClientSessionAccumulator.ProcessInterval]
//   - [SSCAMetalLayerClientSessionAccumulator.ProcessNameToClientSessions]
//   - [SSCAMetalLayerClientSessionAccumulator.ProcessingBlockTargetQueue]
//   - [SSCAMetalLayerClientSessionAccumulator.ProcessingErrors]
//   - [SSCAMetalLayerClientSessionAccumulator.SetLayerStatsProcessingBlock]
//   - [SSCAMetalLayerClientSessionAccumulator.SetLayerStatsProcessingBlockWithClientSession]
//   - [SSCAMetalLayerClientSessionAccumulator.SetResourceUsageStatsProcessingBlock]
//   - [SSCAMetalLayerClientSessionAccumulator.SetResourceUsageStatsProcessingBlockWithClientSession]
//   - [SSCAMetalLayerClientSessionAccumulator.InitWithIncludeTimelines]
//   - [SSCAMetalLayerClientSessionAccumulator.DebugDescription]
//   - [SSCAMetalLayerClientSessionAccumulator.Description]
//   - [SSCAMetalLayerClientSessionAccumulator.Hash]
//   - [SSCAMetalLayerClientSessionAccumulator.Superclass]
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
//   - [ISSCAMetalLayerClientSessionAccumulator._processFPEvent]
//   - [ISSCAMetalLayerClientSessionAccumulator._processFPInterval]
//   - [ISSCAMetalLayerClientSessionAccumulator._processLayerMetadata]
//   - [ISSCAMetalLayerClientSessionAccumulator._processOnGlassDrawableInterval]
//   - [ISSCAMetalLayerClientSessionAccumulator._processShaderCompilerInterval]
//   - [ISSCAMetalLayerClientSessionAccumulator.BootSessions]
//   - [ISSCAMetalLayerClientSessionAccumulator.ConfiguredExtractor]
//   - [ISSCAMetalLayerClientSessionAccumulator.CoreAnalyticsEvents]
//   - [ISSCAMetalLayerClientSessionAccumulator.DictionaryRepresentation]
//   - [ISSCAMetalLayerClientSessionAccumulator.EarliestDateProcessed]
//   - [ISSCAMetalLayerClientSessionAccumulator.IncludeTimelines]
//   - [ISSCAMetalLayerClientSessionAccumulator.JsonDescription]
//   - [ISSCAMetalLayerClientSessionAccumulator.LatestDateProcessed]
//   - [ISSCAMetalLayerClientSessionAccumulator.MutableBootSessions]
//   - [ISSCAMetalLayerClientSessionAccumulator.MutableProcessingErrors]
//   - [ISSCAMetalLayerClientSessionAccumulator.ProcessDeviceReboot]
//   - [ISSCAMetalLayerClientSessionAccumulator.ProcessEvent]
//   - [ISSCAMetalLayerClientSessionAccumulator.ProcessInterval]
//   - [ISSCAMetalLayerClientSessionAccumulator.ProcessNameToClientSessions]
//   - [ISSCAMetalLayerClientSessionAccumulator.ProcessingBlockTargetQueue]
//   - [ISSCAMetalLayerClientSessionAccumulator.ProcessingErrors]
//   - [ISSCAMetalLayerClientSessionAccumulator.SetLayerStatsProcessingBlock]
//   - [ISSCAMetalLayerClientSessionAccumulator.SetLayerStatsProcessingBlockWithClientSession]
//   - [ISSCAMetalLayerClientSessionAccumulator.SetResourceUsageStatsProcessingBlock]
//   - [ISSCAMetalLayerClientSessionAccumulator.SetResourceUsageStatsProcessingBlockWithClientSession]
//   - [ISSCAMetalLayerClientSessionAccumulator.InitWithIncludeTimelines]
//   - [ISSCAMetalLayerClientSessionAccumulator.DebugDescription]
//   - [ISSCAMetalLayerClientSessionAccumulator.Description]
//   - [ISSCAMetalLayerClientSessionAccumulator.Hash]
//   - [ISSCAMetalLayerClientSessionAccumulator.Superclass]
type ISSCAMetalLayerClientSessionAccumulator interface {
	objectivec.IObject

	// Topic: Methods

	_processFPEvent(fPEvent objectivec.IObject)
	_processFPInterval(fPInterval objectivec.IObject)
	_processLayerMetadata(metadata objectivec.IObject)
	_processOnGlassDrawableInterval(interval objectivec.IObject)
	_processShaderCompilerInterval(interval objectivec.IObject)
	BootSessions() foundation.INSArray
	ConfiguredExtractor() objectivec.IObject
	CoreAnalyticsEvents() objectivec.IObject
	DictionaryRepresentation() objectivec.IObject
	EarliestDateProcessed() foundation.NSDate
	IncludeTimelines() bool
	JsonDescription(description uint64) objectivec.IObject
	LatestDateProcessed() foundation.NSDate
	MutableBootSessions() foundation.INSArray
	MutableProcessingErrors() foundation.INSArray
	ProcessDeviceReboot()
	ProcessEvent(event objectivec.IObject)
	ProcessInterval(interval objectivec.IObject)
	ProcessNameToClientSessions() foundation.INSDictionary
	ProcessingBlockTargetQueue() objectivec.Object
	ProcessingErrors() foundation.INSArray
	SetLayerStatsProcessingBlock(block VoidHandler)
	SetLayerStatsProcessingBlockWithClientSession(session VoidHandler)
	SetResourceUsageStatsProcessingBlock(block VoidHandler)
	SetResourceUsageStatsProcessingBlockWithClientSession(session VoidHandler)
	InitWithIncludeTimelines(timelines bool) SSCAMetalLayerClientSessionAccumulator
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIncludeTimelines:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerClientSessionAccumulator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIncludeTimelines:"), timelines)
	return SSCAMetalLayerClientSessionAccumulatorFromID(rv)
}

func (s SSCAMetalLayerClientSessionAccumulator) _processFPEvent(fPEvent objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_processFPEvent:"), fPEvent)
}

// ProcessFPEvent is an exported wrapper for the private method _processFPEvent.
func (s SSCAMetalLayerClientSessionAccumulator) ProcessFPEvent(fPEvent objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processFPEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processFPEvent:"}
		return err
	}
	s._processFPEvent(fPEvent)
	return nil
}

// CanProcessFPEvent reports whether the receiver responds to the private selector _processFPEvent:.
func (s SSCAMetalLayerClientSessionAccumulator) CanProcessFPEvent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processFPEvent:"))
}
func (s SSCAMetalLayerClientSessionAccumulator) _processFPInterval(fPInterval objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_processFPInterval:"), fPInterval)
}

// ProcessFPInterval is an exported wrapper for the private method _processFPInterval.
func (s SSCAMetalLayerClientSessionAccumulator) ProcessFPInterval(fPInterval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processFPInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processFPInterval:"}
		return err
	}
	s._processFPInterval(fPInterval)
	return nil
}

// CanProcessFPInterval reports whether the receiver responds to the private selector _processFPInterval:.
func (s SSCAMetalLayerClientSessionAccumulator) CanProcessFPInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processFPInterval:"))
}
func (s SSCAMetalLayerClientSessionAccumulator) _processLayerMetadata(metadata objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_processLayerMetadata:"), metadata)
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
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_processOnGlassDrawableInterval:"), interval)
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
func (s SSCAMetalLayerClientSessionAccumulator) _processShaderCompilerInterval(interval objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_processShaderCompilerInterval:"), interval)
}

// ProcessShaderCompilerInterval is an exported wrapper for the private method _processShaderCompilerInterval.
func (s SSCAMetalLayerClientSessionAccumulator) ProcessShaderCompilerInterval(interval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processShaderCompilerInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processShaderCompilerInterval:"}
		return err
	}
	s._processShaderCompilerInterval(interval)
	return nil
}

// CanProcessShaderCompilerInterval reports whether the receiver responds to the private selector _processShaderCompilerInterval:.
func (s SSCAMetalLayerClientSessionAccumulator) CanProcessShaderCompilerInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processShaderCompilerInterval:"))
}
func (s SSCAMetalLayerClientSessionAccumulator) ConfiguredExtractor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("configuredExtractor"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSessionAccumulator) CoreAnalyticsEvents() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("coreAnalyticsEvents"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSessionAccumulator) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSessionAccumulator) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientSessionAccumulator) ProcessDeviceReboot() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("processDeviceReboot"))
}
func (s SSCAMetalLayerClientSessionAccumulator) ProcessEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("processEvent:"), event)
}
func (s SSCAMetalLayerClientSessionAccumulator) ProcessInterval(interval objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("processInterval:"), interval)
}

var _sscametallayerclientsessionaccumulator_setlayerstatsprocessingblock_p0_key byte

func (s SSCAMetalLayerClientSessionAccumulator) SetLayerStatsProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLayerStatsProcessingBlock:"), _block0)
}

var _sscametallayerclientsessionaccumulator_setlayerstatsprocessingblockwithclientsession_p0_key byte

func (s SSCAMetalLayerClientSessionAccumulator) SetLayerStatsProcessingBlockWithClientSession(session VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(session)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLayerStatsProcessingBlockWithClientSession:"), _block0)
}

var _sscametallayerclientsessionaccumulator_setresourceusagestatsprocessingblock_p0_key byte

func (s SSCAMetalLayerClientSessionAccumulator) SetResourceUsageStatsProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setResourceUsageStatsProcessingBlock:"), _block0)
}

var _sscametallayerclientsessionaccumulator_setresourceusagestatsprocessingblockwithclientsession_p0_key byte

func (s SSCAMetalLayerClientSessionAccumulator) SetResourceUsageStatsProcessingBlockWithClientSession(session VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(session)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setResourceUsageStatsProcessingBlockWithClientSession:"), _block0)
}
func (s SSCAMetalLayerClientSessionAccumulator) InitWithIncludeTimelines(timelines bool) SSCAMetalLayerClientSessionAccumulator {
	rv := objc.SendIfResponds[SSCAMetalLayerClientSessionAccumulator](s.ID, objc.Sel("initWithIncludeTimelines:"), timelines)
	return rv
}

func (_SSCAMetalLayerClientSessionAccumulatorClass SSCAMetalLayerClientSessionAccumulatorClass) AddNeededSCToAllowlist(allowlist objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_SSCAMetalLayerClientSessionAccumulatorClass.class), objc.Sel("addNeededSCToAllowlist:"), allowlist)
}
func (_SSCAMetalLayerClientSessionAccumulatorClass SSCAMetalLayerClientSessionAccumulatorClass) CoreAnalyticsEventName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SSCAMetalLayerClientSessionAccumulatorClass.class), objc.Sel("coreAnalyticsEventName"))
	return objectivec.Object{ID: rv}
}
func (_SSCAMetalLayerClientSessionAccumulatorClass SSCAMetalLayerClientSessionAccumulatorClass) CoreAnalyticsProcessingMetadataName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SSCAMetalLayerClientSessionAccumulatorClass.class), objc.Sel("coreAnalyticsProcessingMetadataName"))
	return objectivec.Object{ID: rv}
}
func (_SSCAMetalLayerClientSessionAccumulatorClass SSCAMetalLayerClientSessionAccumulatorClass) FilterSupportsCAMetalLayerClientSessionAccumulation(accumulation objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_SSCAMetalLayerClientSessionAccumulatorClass.class), objc.Sel("filterSupportsCAMetalLayerClientSessionAccumulation:"), accumulation)
	return rv
}

func (s SSCAMetalLayerClientSessionAccumulator) BootSessions() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("bootSessions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSessionAccumulator) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientSessionAccumulator) EarliestDateProcessed() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("earliestDateProcessed"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerClientSessionAccumulator) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSCAMetalLayerClientSessionAccumulator) LatestDateProcessed() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("latestDateProcessed"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) MutableBootSessions() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableBootSessions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) MutableProcessingErrors() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableProcessingErrors"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) ProcessNameToClientSessions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processNameToClientSessions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) ProcessingBlockTargetQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processingBlockTargetQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) ProcessingErrors() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processingErrors"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientSessionAccumulator) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}

// SetLayerStatsProcessingBlockSync is a synchronous wrapper around [SSCAMetalLayerClientSessionAccumulator.SetLayerStatsProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SSCAMetalLayerClientSessionAccumulator) SetLayerStatsProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetLayerStatsProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetLayerStatsProcessingBlockWithClientSessionSync is a synchronous wrapper around [SSCAMetalLayerClientSessionAccumulator.SetLayerStatsProcessingBlockWithClientSession].
// It blocks until the completion handler fires or the context is cancelled.
func (s SSCAMetalLayerClientSessionAccumulator) SetLayerStatsProcessingBlockWithClientSessionSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetLayerStatsProcessingBlockWithClientSession(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetResourceUsageStatsProcessingBlockSync is a synchronous wrapper around [SSCAMetalLayerClientSessionAccumulator.SetResourceUsageStatsProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SSCAMetalLayerClientSessionAccumulator) SetResourceUsageStatsProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetResourceUsageStatsProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetResourceUsageStatsProcessingBlockWithClientSessionSync is a synchronous wrapper around [SSCAMetalLayerClientSessionAccumulator.SetResourceUsageStatsProcessingBlockWithClientSession].
// It blocks until the completion handler fires or the context is cancelled.
func (s SSCAMetalLayerClientSessionAccumulator) SetResourceUsageStatsProcessingBlockWithClientSessionSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetResourceUsageStatsProcessingBlockWithClientSession(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
