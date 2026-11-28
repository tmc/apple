// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostCAStallAggregationBuilder] class.
var (
	_SignpostCAStallAggregationBuilderClass     SignpostCAStallAggregationBuilderClass
	_SignpostCAStallAggregationBuilderClassOnce sync.Once
)

func getSignpostCAStallAggregationBuilderClass() SignpostCAStallAggregationBuilderClass {
	_SignpostCAStallAggregationBuilderClassOnce.Do(func() {
		_SignpostCAStallAggregationBuilderClass = SignpostCAStallAggregationBuilderClass{class: objc.GetClass("SignpostCAStallAggregationBuilder")}
	})
	return _SignpostCAStallAggregationBuilderClass
}

// GetSignpostCAStallAggregationBuilderClass returns the class object for SignpostCAStallAggregationBuilder.
func GetSignpostCAStallAggregationBuilderClass() SignpostCAStallAggregationBuilderClass {
	return getSignpostCAStallAggregationBuilderClass()
}

type SignpostCAStallAggregationBuilderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostCAStallAggregationBuilderClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostCAStallAggregationBuilderClass) Alloc() SignpostCAStallAggregationBuilder {
	rv := objc.SendIfResponds[SignpostCAStallAggregationBuilder](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostCAStallAggregationBuilder._handleLongCommit]
//   - [SignpostCAStallAggregationBuilder._handleLongFrameLifetime]
//   - [SignpostCAStallAggregationBuilder._initializeCAInstrumentationProcessor]
//   - [SignpostCAStallAggregationBuilder._isOverThreshold]
//   - [SignpostCAStallAggregationBuilder._processDurationNsTypeProcessExecutablePathPidAggregateForSystem]
//   - [SignpostCAStallAggregationBuilder.AddSubsystemCategoriesOfInterestToAllowlist]
//   - [SignpostCAStallAggregationBuilder.AddSubsystemCategoriesOfInterestToWhitelist]
//   - [SignpostCAStallAggregationBuilder.CaInstrumentationProcessor]
//   - [SignpostCAStallAggregationBuilder.HandleDeviceReboot]
//   - [SignpostCAStallAggregationBuilder.HandleSignpostEvent]
//   - [SignpostCAStallAggregationBuilder.HandleSignpostInterval]
//   - [SignpostCAStallAggregationBuilder.HandleSignpostIntervalBegin]
//   - [SignpostCAStallAggregationBuilder.MaxDurationSec]
//   - [SignpostCAStallAggregationBuilder.SetMaxDurationSec]
//   - [SignpostCAStallAggregationBuilder.NewConfiguredExtractor]
//   - [SignpostCAStallAggregationBuilder.StallAggregation]
//   - [SignpostCAStallAggregationBuilder.StallAggregationSnapshot]
//   - [SignpostCAStallAggregationBuilder.SyncQueue]
type SignpostCAStallAggregationBuilder struct {
	objectivec.Object
}

// SignpostCAStallAggregationBuilderFromID constructs a [SignpostCAStallAggregationBuilder] from an objc.ID.
func SignpostCAStallAggregationBuilderFromID(id objc.ID) SignpostCAStallAggregationBuilder {
	return SignpostCAStallAggregationBuilder{objectivec.Object{ID: id}}
}

// Ensure SignpostCAStallAggregationBuilder implements ISignpostCAStallAggregationBuilder.
var _ ISignpostCAStallAggregationBuilder = SignpostCAStallAggregationBuilder{}

// An interface definition for the [SignpostCAStallAggregationBuilder] class.
//
// # Methods
//
//   - [ISignpostCAStallAggregationBuilder._handleLongCommit]
//   - [ISignpostCAStallAggregationBuilder._handleLongFrameLifetime]
//   - [ISignpostCAStallAggregationBuilder._initializeCAInstrumentationProcessor]
//   - [ISignpostCAStallAggregationBuilder._isOverThreshold]
//   - [ISignpostCAStallAggregationBuilder._processDurationNsTypeProcessExecutablePathPidAggregateForSystem]
//   - [ISignpostCAStallAggregationBuilder.AddSubsystemCategoriesOfInterestToAllowlist]
//   - [ISignpostCAStallAggregationBuilder.AddSubsystemCategoriesOfInterestToWhitelist]
//   - [ISignpostCAStallAggregationBuilder.CaInstrumentationProcessor]
//   - [ISignpostCAStallAggregationBuilder.HandleDeviceReboot]
//   - [ISignpostCAStallAggregationBuilder.HandleSignpostEvent]
//   - [ISignpostCAStallAggregationBuilder.HandleSignpostInterval]
//   - [ISignpostCAStallAggregationBuilder.HandleSignpostIntervalBegin]
//   - [ISignpostCAStallAggregationBuilder.MaxDurationSec]
//   - [ISignpostCAStallAggregationBuilder.SetMaxDurationSec]
//   - [ISignpostCAStallAggregationBuilder.NewConfiguredExtractor]
//   - [ISignpostCAStallAggregationBuilder.StallAggregation]
//   - [ISignpostCAStallAggregationBuilder.StallAggregationSnapshot]
//   - [ISignpostCAStallAggregationBuilder.SyncQueue]
type ISignpostCAStallAggregationBuilder interface {
	objectivec.IObject

	// Topic: Methods

	_handleLongCommit(commit objectivec.IObject)
	_handleLongFrameLifetime(lifetime objectivec.IObject)
	_initializeCAInstrumentationProcessor()
	_isOverThreshold(threshold objectivec.IObject) bool
	_processDurationNsTypeProcessExecutablePathPidAggregateForSystem(ns uint64, type_ byte, path objectivec.IObject, pid int32, system bool)
	AddSubsystemCategoriesOfInterestToAllowlist(allowlist objectivec.IObject)
	AddSubsystemCategoriesOfInterestToWhitelist(whitelist objectivec.IObject)
	CaInstrumentationProcessor() ISignpostCAInstrumentationProcessor
	HandleDeviceReboot()
	HandleSignpostEvent(event objectivec.IObject)
	HandleSignpostInterval(interval objectivec.IObject)
	HandleSignpostIntervalBegin(begin objectivec.IObject)
	MaxDurationSec() float32
	SetMaxDurationSec(value float32)
	NewConfiguredExtractor() objectivec.IObject
	StallAggregation() ISignpostCAStallAggregation
	StallAggregationSnapshot() ISignpostCAStallAggregation
	SyncQueue() objectivec.Object
}

// Init initializes the instance.
func (s SignpostCAStallAggregationBuilder) Init() SignpostCAStallAggregationBuilder {
	rv := objc.SendIfResponds[SignpostCAStallAggregationBuilder](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostCAStallAggregationBuilder) Autorelease() SignpostCAStallAggregationBuilder {
	rv := objc.SendIfResponds[SignpostCAStallAggregationBuilder](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostCAStallAggregationBuilder creates a new SignpostCAStallAggregationBuilder instance.
func NewSignpostCAStallAggregationBuilder() SignpostCAStallAggregationBuilder {
	class := getSignpostCAStallAggregationBuilderClass()
	rv := objc.SendIfResponds[SignpostCAStallAggregationBuilder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostCAStallAggregationBuilder) _handleLongCommit(commit objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_handleLongCommit:"), commit)
}

// HandleLongCommit is an exported wrapper for the private method _handleLongCommit.
func (s SignpostCAStallAggregationBuilder) HandleLongCommit(commit objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleLongCommit:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleLongCommit:"}
		return err
	}
	s._handleLongCommit(commit)
	return nil
}

// CanHandleLongCommit reports whether the receiver responds to the private selector _handleLongCommit:.
func (s SignpostCAStallAggregationBuilder) CanHandleLongCommit() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleLongCommit:"))
}
func (s SignpostCAStallAggregationBuilder) _handleLongFrameLifetime(lifetime objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_handleLongFrameLifetime:"), lifetime)
}

// HandleLongFrameLifetime is an exported wrapper for the private method _handleLongFrameLifetime.
func (s SignpostCAStallAggregationBuilder) HandleLongFrameLifetime(lifetime objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleLongFrameLifetime:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleLongFrameLifetime:"}
		return err
	}
	s._handleLongFrameLifetime(lifetime)
	return nil
}

// CanHandleLongFrameLifetime reports whether the receiver responds to the private selector _handleLongFrameLifetime:.
func (s SignpostCAStallAggregationBuilder) CanHandleLongFrameLifetime() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleLongFrameLifetime:"))
}
func (s SignpostCAStallAggregationBuilder) _initializeCAInstrumentationProcessor() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_initializeCAInstrumentationProcessor"))
}

// InitializeCAInstrumentationProcessor is an exported wrapper for the private method _initializeCAInstrumentationProcessor.
func (s SignpostCAStallAggregationBuilder) InitializeCAInstrumentationProcessor() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initializeCAInstrumentationProcessor")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initializeCAInstrumentationProcessor"}
		return err
	}
	s._initializeCAInstrumentationProcessor()
	return nil
}

// CanInitializeCAInstrumentationProcessor reports whether the receiver responds to the private selector _initializeCAInstrumentationProcessor.
func (s SignpostCAStallAggregationBuilder) CanInitializeCAInstrumentationProcessor() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initializeCAInstrumentationProcessor"))
}
func (s SignpostCAStallAggregationBuilder) _isOverThreshold(threshold objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_isOverThreshold:"), threshold)
	return rv
}

// IsOverThreshold is an exported wrapper for the private method _isOverThreshold.
func (s SignpostCAStallAggregationBuilder) IsOverThreshold(threshold objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_isOverThreshold:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isOverThreshold:"}
		return false, err
	}
	return s._isOverThreshold(threshold), nil
}

// CanIsOverThreshold reports whether the receiver responds to the private selector _isOverThreshold:.
func (s SignpostCAStallAggregationBuilder) CanIsOverThreshold() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_isOverThreshold:"))
}
func (s SignpostCAStallAggregationBuilder) _processDurationNsTypeProcessExecutablePathPidAggregateForSystem(ns uint64, type_ byte, path objectivec.IObject, pid int32, system bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_processDurationNs:type:processExecutablePath:pid:aggregateForSystem:"), ns, type_, path, pid, system)
}

// ProcessDurationNsTypeProcessExecutablePathPidAggregateForSystem is an exported wrapper for the private method _processDurationNsTypeProcessExecutablePathPidAggregateForSystem.
func (s SignpostCAStallAggregationBuilder) ProcessDurationNsTypeProcessExecutablePathPidAggregateForSystem(ns uint64, type_ byte, path objectivec.IObject, pid int32, system bool) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processDurationNs:type:processExecutablePath:pid:aggregateForSystem:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processDurationNs:type:processExecutablePath:pid:aggregateForSystem:"}
		return err
	}
	s._processDurationNsTypeProcessExecutablePathPidAggregateForSystem(ns, type_, path, pid, system)
	return nil
}

// CanProcessDurationNsTypeProcessExecutablePathPidAggregateForSystem reports whether the receiver responds to the private selector _processDurationNs:type:processExecutablePath:pid:aggregateForSystem:.
func (s SignpostCAStallAggregationBuilder) CanProcessDurationNsTypeProcessExecutablePathPidAggregateForSystem() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processDurationNs:type:processExecutablePath:pid:aggregateForSystem:"))
}
func (s SignpostCAStallAggregationBuilder) AddSubsystemCategoriesOfInterestToAllowlist(allowlist objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addSubsystemCategoriesOfInterestToAllowlist:"), allowlist)
}
func (s SignpostCAStallAggregationBuilder) AddSubsystemCategoriesOfInterestToWhitelist(whitelist objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addSubsystemCategoriesOfInterestToWhitelist:"), whitelist)
}
func (s SignpostCAStallAggregationBuilder) HandleDeviceReboot() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("handleDeviceReboot"))
}
func (s SignpostCAStallAggregationBuilder) HandleSignpostEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("handleSignpostEvent:"), event)
}
func (s SignpostCAStallAggregationBuilder) HandleSignpostInterval(interval objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("handleSignpostInterval:"), interval)
}
func (s SignpostCAStallAggregationBuilder) HandleSignpostIntervalBegin(begin objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("handleSignpostIntervalBegin:"), begin)
}
func (s SignpostCAStallAggregationBuilder) NewConfiguredExtractor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("newConfiguredExtractor"))
	return objectivec.Object{ID: rv}
}

func (s SignpostCAStallAggregationBuilder) CaInstrumentationProcessor() ISignpostCAInstrumentationProcessor {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("caInstrumentationProcessor"))
	return SignpostCAInstrumentationProcessorFromID(objc.ID(rv))
}
func (s SignpostCAStallAggregationBuilder) MaxDurationSec() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("maxDurationSec"))
	return rv
}
func (s SignpostCAStallAggregationBuilder) SetMaxDurationSec(value float32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMaxDurationSec:"), value)
}
func (s SignpostCAStallAggregationBuilder) StallAggregation() ISignpostCAStallAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stallAggregation"))
	return SignpostCAStallAggregationFromID(objc.ID(rv))
}
func (s SignpostCAStallAggregationBuilder) StallAggregationSnapshot() ISignpostCAStallAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stallAggregationSnapshot"))
	return SignpostCAStallAggregationFromID(objc.ID(rv))
}
func (s SignpostCAStallAggregationBuilder) SyncQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("syncQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
