// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKTraceTapTriggerConfig] class.
var (
	_DTKTraceTapTriggerConfigClass     DTKTraceTapTriggerConfigClass
	_DTKTraceTapTriggerConfigClassOnce sync.Once
)

func getDTKTraceTapTriggerConfigClass() DTKTraceTapTriggerConfigClass {
	_DTKTraceTapTriggerConfigClassOnce.Do(func() {
		_DTKTraceTapTriggerConfigClass = DTKTraceTapTriggerConfigClass{class: objc.GetClass("DTKTraceTapTriggerConfig")}
	})
	return _DTKTraceTapTriggerConfigClass
}

// GetDTKTraceTapTriggerConfigClass returns the class object for DTKTraceTapTriggerConfig.
func GetDTKTraceTapTriggerConfigClass() DTKTraceTapTriggerConfigClass {
	return getDTKTraceTapTriggerConfigClass()
}

type DTKTraceTapTriggerConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKTraceTapTriggerConfigClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKTraceTapTriggerConfigClass) Alloc() DTKTraceTapTriggerConfig {
	rv := objc.SendIfResponds[DTKTraceTapTriggerConfig](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKTraceTapTriggerConfig._GetTriggerDict]
//   - [DTKTraceTapTriggerConfig._SetTriggerDict]
//   - [DTKTraceTapTriggerConfig.AddAction]
//   - [DTKTraceTapTriggerConfig.CallstackFrameDepth]
//   - [DTKTraceTapTriggerConfig.SetCallstackFrameDepth]
//   - [DTKTraceTapTriggerConfig.EnumerateActions]
//   - [DTKTraceTapTriggerConfig.EnumeratePIDsInFilter]
//   - [DTKTraceTapTriggerConfig.EnumerateThreadStatesToInclude]
//   - [DTKTraceTapTriggerConfig.EventLimitHint]
//   - [DTKTraceTapTriggerConfig.SetEventLimitHint]
//   - [DTKTraceTapTriggerConfig.HasThreadStateFilter]
//   - [DTKTraceTapTriggerConfig.IncludePID]
//   - [DTKTraceTapTriggerConfig.IncludeThreadState]
//   - [DTKTraceTapTriggerConfig.IsAllProcesses]
//   - [DTKTraceTapTriggerConfig.SetIsAllProcesses]
//   - [DTKTraceTapTriggerConfig.KdebugFilter]
//   - [DTKTraceTapTriggerConfig.SetKdebugFilter]
//   - [DTKTraceTapTriggerConfig.Kind]
//   - [DTKTraceTapTriggerConfig.SetKind]
//   - [DTKTraceTapTriggerConfig.Plist]
//   - [DTKTraceTapTriggerConfig.PmiCounterName]
//   - [DTKTraceTapTriggerConfig.SetPmiCounterName]
//   - [DTKTraceTapTriggerConfig.PmiDeviceIndices]
//   - [DTKTraceTapTriggerConfig.SetPmiDeviceIndices]
//   - [DTKTraceTapTriggerConfig.PmiEventMnemonic]
//   - [DTKTraceTapTriggerConfig.SetPmiEventMnemonic]
//   - [DTKTraceTapTriggerConfig.PmiEventThreshold]
//   - [DTKTraceTapTriggerConfig.SetPmiEventThreshold]
//   - [DTKTraceTapTriggerConfig.RecountConfiguration]
//   - [DTKTraceTapTriggerConfig.SetRecountConfiguration]
//   - [DTKTraceTapTriggerConfig.SampleInterval]
//   - [DTKTraceTapTriggerConfig.SetSampleInterval]
//   - [DTKTraceTapTriggerConfig.SetHasThreadStateFilter]
//   - [DTKTraceTapTriggerConfig.SetUuid]
//   - [DTKTraceTapTriggerConfig.Uuid]
//   - [DTKTraceTapTriggerConfig.InitWithPlist]
//   - [DTKTraceTapTriggerConfig.InitWithUUIDString]
type DTKTraceTapTriggerConfig struct {
	objectivec.Object
}

// DTKTraceTapTriggerConfigFromID constructs a [DTKTraceTapTriggerConfig] from an objc.ID.
func DTKTraceTapTriggerConfigFromID(id objc.ID) DTKTraceTapTriggerConfig {
	return DTKTraceTapTriggerConfig{objectivec.Object{ID: id}}
}

// Ensure DTKTraceTapTriggerConfig implements IDTKTraceTapTriggerConfig.
var _ IDTKTraceTapTriggerConfig = DTKTraceTapTriggerConfig{}

// An interface definition for the [DTKTraceTapTriggerConfig] class.
//
// # Methods
//
//   - [IDTKTraceTapTriggerConfig._GetTriggerDict]
//   - [IDTKTraceTapTriggerConfig._SetTriggerDict]
//   - [IDTKTraceTapTriggerConfig.AddAction]
//   - [IDTKTraceTapTriggerConfig.CallstackFrameDepth]
//   - [IDTKTraceTapTriggerConfig.SetCallstackFrameDepth]
//   - [IDTKTraceTapTriggerConfig.EnumerateActions]
//   - [IDTKTraceTapTriggerConfig.EnumeratePIDsInFilter]
//   - [IDTKTraceTapTriggerConfig.EnumerateThreadStatesToInclude]
//   - [IDTKTraceTapTriggerConfig.EventLimitHint]
//   - [IDTKTraceTapTriggerConfig.SetEventLimitHint]
//   - [IDTKTraceTapTriggerConfig.HasThreadStateFilter]
//   - [IDTKTraceTapTriggerConfig.IncludePID]
//   - [IDTKTraceTapTriggerConfig.IncludeThreadState]
//   - [IDTKTraceTapTriggerConfig.IsAllProcesses]
//   - [IDTKTraceTapTriggerConfig.SetIsAllProcesses]
//   - [IDTKTraceTapTriggerConfig.KdebugFilter]
//   - [IDTKTraceTapTriggerConfig.SetKdebugFilter]
//   - [IDTKTraceTapTriggerConfig.Kind]
//   - [IDTKTraceTapTriggerConfig.SetKind]
//   - [IDTKTraceTapTriggerConfig.Plist]
//   - [IDTKTraceTapTriggerConfig.PmiCounterName]
//   - [IDTKTraceTapTriggerConfig.SetPmiCounterName]
//   - [IDTKTraceTapTriggerConfig.PmiDeviceIndices]
//   - [IDTKTraceTapTriggerConfig.SetPmiDeviceIndices]
//   - [IDTKTraceTapTriggerConfig.PmiEventMnemonic]
//   - [IDTKTraceTapTriggerConfig.SetPmiEventMnemonic]
//   - [IDTKTraceTapTriggerConfig.PmiEventThreshold]
//   - [IDTKTraceTapTriggerConfig.SetPmiEventThreshold]
//   - [IDTKTraceTapTriggerConfig.RecountConfiguration]
//   - [IDTKTraceTapTriggerConfig.SetRecountConfiguration]
//   - [IDTKTraceTapTriggerConfig.SampleInterval]
//   - [IDTKTraceTapTriggerConfig.SetSampleInterval]
//   - [IDTKTraceTapTriggerConfig.SetHasThreadStateFilter]
//   - [IDTKTraceTapTriggerConfig.SetUuid]
//   - [IDTKTraceTapTriggerConfig.Uuid]
//   - [IDTKTraceTapTriggerConfig.InitWithPlist]
//   - [IDTKTraceTapTriggerConfig.InitWithUUIDString]
type IDTKTraceTapTriggerConfig interface {
	objectivec.IObject

	// Topic: Methods

	_GetTriggerDict() objectivec.IObject
	_SetTriggerDict(dict objectivec.IObject)
	AddAction(action int32)
	CallstackFrameDepth() uint64
	SetCallstackFrameDepth(value uint64)
	EnumerateActions(actions VoidHandler)
	EnumeratePIDsInFilter(filter VoidHandler)
	EnumerateThreadStatesToInclude(include VoidHandler)
	EventLimitHint() uint64
	SetEventLimitHint(value uint64)
	HasThreadStateFilter() bool
	IncludePID(pid int32)
	IncludeThreadState(state uint32)
	IsAllProcesses() bool
	SetIsAllProcesses(value bool)
	KdebugFilter() IDTKPKDebugCodeSet
	SetKdebugFilter(value IDTKPKDebugCodeSet)
	Kind() int32
	SetKind(value int32)
	Plist() objectivec.IObject
	PmiCounterName() string
	SetPmiCounterName(value string)
	PmiDeviceIndices() foundation.INSArray
	SetPmiDeviceIndices(value foundation.INSArray)
	PmiEventMnemonic() string
	SetPmiEventMnemonic(value string)
	PmiEventThreshold() uint64
	SetPmiEventThreshold(value uint64)
	RecountConfiguration() IXRRecountConfiguration
	SetRecountConfiguration(value IXRRecountConfiguration)
	SampleInterval() uint64
	SetSampleInterval(value uint64)
	SetHasThreadStateFilter(filter bool)
	SetUuid(uuid objectivec.IObject)
	Uuid() string
	InitWithPlist(plist objectivec.IObject) DTKTraceTapTriggerConfig
	InitWithUUIDString(uUIDString objectivec.IObject) DTKTraceTapTriggerConfig
}

// Init initializes the instance.
func (d DTKTraceTapTriggerConfig) Init() DTKTraceTapTriggerConfig {
	rv := objc.SendIfResponds[DTKTraceTapTriggerConfig](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKTraceTapTriggerConfig) Autorelease() DTKTraceTapTriggerConfig {
	rv := objc.SendIfResponds[DTKTraceTapTriggerConfig](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKTraceTapTriggerConfig creates a new DTKTraceTapTriggerConfig instance.
func NewDTKTraceTapTriggerConfig() DTKTraceTapTriggerConfig {
	class := getDTKTraceTapTriggerConfigClass()
	rv := objc.SendIfResponds[DTKTraceTapTriggerConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKTraceTapTriggerConfigWithPlist(plist objectivec.IObject) DTKTraceTapTriggerConfig {
	instance := getDTKTraceTapTriggerConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlist:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKTraceTapTriggerConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlist:"), plist)
	return DTKTraceTapTriggerConfigFromID(rv)
}

func NewDTKTraceTapTriggerConfigWithUUIDString(uUIDString objectivec.IObject) DTKTraceTapTriggerConfig {
	instance := getDTKTraceTapTriggerConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithUUIDString:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKTraceTapTriggerConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithUUIDString:"), uUIDString)
	return DTKTraceTapTriggerConfigFromID(rv)
}

func (d DTKTraceTapTriggerConfig) _GetTriggerDict() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_GetTriggerDict"))
	return objectivec.Object{ID: rv}
}

// GetTriggerDict is an exported wrapper for the private method _GetTriggerDict.
func (d DTKTraceTapTriggerConfig) GetTriggerDict() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_GetTriggerDict")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_GetTriggerDict"}
		return nil, err
	}
	return d._GetTriggerDict(), nil
}

// CanGetTriggerDict reports whether the receiver responds to the private selector _GetTriggerDict.
func (d DTKTraceTapTriggerConfig) CanGetTriggerDict() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_GetTriggerDict"))
}
func (d DTKTraceTapTriggerConfig) _SetTriggerDict(dict objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_SetTriggerDict:"), dict)
}

// SetTriggerDict is an exported wrapper for the private method _SetTriggerDict.
func (d DTKTraceTapTriggerConfig) SetTriggerDict(dict objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_SetTriggerDict:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_SetTriggerDict:"}
		return err
	}
	d._SetTriggerDict(dict)
	return nil
}

// CanSetTriggerDict reports whether the receiver responds to the private selector _SetTriggerDict:.
func (d DTKTraceTapTriggerConfig) CanSetTriggerDict() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_SetTriggerDict:"))
}
func (d DTKTraceTapTriggerConfig) AddAction(action int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addAction:"), action)
}
func (d DTKTraceTapTriggerConfig) EnumerateActions(actions VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(actions)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateActions:"), _block0)
}
func (d DTKTraceTapTriggerConfig) EnumeratePIDsInFilter(filter VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(filter)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumeratePIDsInFilter:"), _block0)
}
func (d DTKTraceTapTriggerConfig) EnumerateThreadStatesToInclude(include VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(include)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateThreadStatesToInclude:"), _block0)
}
func (d DTKTraceTapTriggerConfig) IncludePID(pid int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("includePID:"), pid)
}
func (d DTKTraceTapTriggerConfig) IncludeThreadState(state uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("includeThreadState:"), state)
}
func (d DTKTraceTapTriggerConfig) Plist() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("plist"))
	return objectivec.Object{ID: rv}
}
func (d DTKTraceTapTriggerConfig) SetHasThreadStateFilter(filter bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setHasThreadStateFilter:"), filter)
}
func (d DTKTraceTapTriggerConfig) SetUuid(uuid objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setUuid:"), uuid)
}
func (d DTKTraceTapTriggerConfig) InitWithPlist(plist objectivec.IObject) DTKTraceTapTriggerConfig {
	rv := objc.SendIfResponds[DTKTraceTapTriggerConfig](d.ID, objc.Sel("initWithPlist:"), plist)
	return rv
}
func (d DTKTraceTapTriggerConfig) InitWithUUIDString(uUIDString objectivec.IObject) DTKTraceTapTriggerConfig {
	rv := objc.SendIfResponds[DTKTraceTapTriggerConfig](d.ID, objc.Sel("initWithUUIDString:"), uUIDString)
	return rv
}

func (_DTKTraceTapTriggerConfigClass DTKTraceTapTriggerConfigClass) DeviceSignPostConfig() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTKTraceTapTriggerConfigClass.class), objc.Sel("deviceSignPostConfig"))
	return objectivec.Object{ID: rv}
}

func (d DTKTraceTapTriggerConfig) CallstackFrameDepth() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("callstackFrameDepth"))
	return rv
}
func (d DTKTraceTapTriggerConfig) SetCallstackFrameDepth(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCallstackFrameDepth:"), value)
}
func (d DTKTraceTapTriggerConfig) EventLimitHint() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("eventLimitHint"))
	return rv
}
func (d DTKTraceTapTriggerConfig) SetEventLimitHint(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEventLimitHint:"), value)
}
func (d DTKTraceTapTriggerConfig) HasThreadStateFilter() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasThreadStateFilter"))
	return rv
}
func (d DTKTraceTapTriggerConfig) IsAllProcesses() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isAllProcesses"))
	return rv
}
func (d DTKTraceTapTriggerConfig) SetIsAllProcesses(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsAllProcesses:"), value)
}
func (d DTKTraceTapTriggerConfig) KdebugFilter() IDTKPKDebugCodeSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("kdebugFilter"))
	return DTKPKDebugCodeSetFromID(objc.ID(rv))
}
func (d DTKTraceTapTriggerConfig) SetKdebugFilter(value IDTKPKDebugCodeSet) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setKdebugFilter:"), value)
}
func (d DTKTraceTapTriggerConfig) Kind() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("kind"))
	return rv
}
func (d DTKTraceTapTriggerConfig) SetKind(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setKind:"), value)
}
func (d DTKTraceTapTriggerConfig) PmiCounterName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pmiCounterName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKTraceTapTriggerConfig) SetPmiCounterName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPmiCounterName:"), objc.String(value))
}
func (d DTKTraceTapTriggerConfig) PmiDeviceIndices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pmiDeviceIndices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTKTraceTapTriggerConfig) SetPmiDeviceIndices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPmiDeviceIndices:"), value)
}
func (d DTKTraceTapTriggerConfig) PmiEventMnemonic() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pmiEventMnemonic"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKTraceTapTriggerConfig) SetPmiEventMnemonic(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPmiEventMnemonic:"), objc.String(value))
}
func (d DTKTraceTapTriggerConfig) PmiEventThreshold() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("pmiEventThreshold"))
	return rv
}
func (d DTKTraceTapTriggerConfig) SetPmiEventThreshold(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPmiEventThreshold:"), value)
}
func (d DTKTraceTapTriggerConfig) RecountConfiguration() IXRRecountConfiguration {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("recountConfiguration"))
	return XRRecountConfigurationFromID(objc.ID(rv))
}
func (d DTKTraceTapTriggerConfig) SetRecountConfiguration(value IXRRecountConfiguration) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecountConfiguration:"), value)
}
func (d DTKTraceTapTriggerConfig) SampleInterval() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("sampleInterval"))
	return rv
}
func (d DTKTraceTapTriggerConfig) SetSampleInterval(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSampleInterval:"), value)
}
func (d DTKTraceTapTriggerConfig) Uuid() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("uuid"))
	return foundation.NSStringFromID(rv).String()
}

// EnumerateActionsSync is a synchronous wrapper around [DTKTraceTapTriggerConfig.EnumerateActions].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTKTraceTapTriggerConfig) EnumerateActionsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateActions(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumeratePIDsInFilterSync is a synchronous wrapper around [DTKTraceTapTriggerConfig.EnumeratePIDsInFilter].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTKTraceTapTriggerConfig) EnumeratePIDsInFilterSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumeratePIDsInFilter(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateThreadStatesToIncludeSync is a synchronous wrapper around [DTKTraceTapTriggerConfig.EnumerateThreadStatesToInclude].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTKTraceTapTriggerConfig) EnumerateThreadStatesToIncludeSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateThreadStatesToInclude(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
