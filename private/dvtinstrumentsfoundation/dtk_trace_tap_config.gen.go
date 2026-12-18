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

// The class instance for the [DTKTraceTapConfig] class.
var (
	_DTKTraceTapConfigClass     DTKTraceTapConfigClass
	_DTKTraceTapConfigClassOnce sync.Once
)

func getDTKTraceTapConfigClass() DTKTraceTapConfigClass {
	_DTKTraceTapConfigClassOnce.Do(func() {
		_DTKTraceTapConfigClass = DTKTraceTapConfigClass{class: objc.GetClass("DTKTraceTapConfig")}
	})
	return _DTKTraceTapConfigClass
}

// GetDTKTraceTapConfigClass returns the class object for DTKTraceTapConfig.
func GetDTKTraceTapConfigClass() DTKTraceTapConfigClass {
	return getDTKTraceTapConfigClass()
}

type DTKTraceTapConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKTraceTapConfigClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKTraceTapConfigClass) Alloc() DTKTraceTapConfig {
	rv := objc.SendIfResponds[DTKTraceTapConfig](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKTraceTapConfig._addTriggerConfig]
//   - [DTKTraceTapConfig.AddTriggerConfig]
//   - [DTKTraceTapConfig.BufferSizeOverride]
//   - [DTKTraceTapConfig.SetBufferSizeOverride]
//   - [DTKTraceTapConfig.BufferSizeOverrideClamping]
//   - [DTKTraceTapConfig.SetBufferSizeOverrideClamping]
//   - [DTKTraceTapConfig.CanUseRawKtraceFile]
//   - [DTKTraceTapConfig.SetCanUseRawKtraceFile]
//   - [DTKTraceTapConfig.CollectionInterval]
//   - [DTKTraceTapConfig.SetCollectionInterval]
//   - [DTKTraceTapConfig.EnumerateTriggerConfigs]
//   - [DTKTraceTapConfig.KdebugTriggerIndex]
//   - [DTKTraceTapConfig.SetKdebugTriggerIndex]
//   - [DTKTraceTapConfig.ProviderOptions]
//   - [DTKTraceTapConfig.SetProviderOptions]
//   - [DTKTraceTapConfig.RecordingPriority]
//   - [DTKTraceTapConfig.SetRecordingPriority]
//   - [DTKTraceTapConfig.SetSessionHandler]
//   - [DTKTraceTapConfig.SetStackshotHandler]
//   - [DTKTraceTapConfig.TriggerConfigCount]
type DTKTraceTapConfig struct {
	DTTapConfig
}

// DTKTraceTapConfigFromID constructs a [DTKTraceTapConfig] from an objc.ID.
func DTKTraceTapConfigFromID(id objc.ID) DTKTraceTapConfig {
	return DTKTraceTapConfig{DTTapConfig: DTTapConfigFromID(id)}
}

// Ensure DTKTraceTapConfig implements IDTKTraceTapConfig.
var _ IDTKTraceTapConfig = DTKTraceTapConfig{}

// An interface definition for the [DTKTraceTapConfig] class.
//
// # Methods
//
//   - [IDTKTraceTapConfig._addTriggerConfig]
//   - [IDTKTraceTapConfig.AddTriggerConfig]
//   - [IDTKTraceTapConfig.BufferSizeOverride]
//   - [IDTKTraceTapConfig.SetBufferSizeOverride]
//   - [IDTKTraceTapConfig.BufferSizeOverrideClamping]
//   - [IDTKTraceTapConfig.SetBufferSizeOverrideClamping]
//   - [IDTKTraceTapConfig.CanUseRawKtraceFile]
//   - [IDTKTraceTapConfig.SetCanUseRawKtraceFile]
//   - [IDTKTraceTapConfig.CollectionInterval]
//   - [IDTKTraceTapConfig.SetCollectionInterval]
//   - [IDTKTraceTapConfig.EnumerateTriggerConfigs]
//   - [IDTKTraceTapConfig.KdebugTriggerIndex]
//   - [IDTKTraceTapConfig.SetKdebugTriggerIndex]
//   - [IDTKTraceTapConfig.ProviderOptions]
//   - [IDTKTraceTapConfig.SetProviderOptions]
//   - [IDTKTraceTapConfig.RecordingPriority]
//   - [IDTKTraceTapConfig.SetRecordingPriority]
//   - [IDTKTraceTapConfig.SetSessionHandler]
//   - [IDTKTraceTapConfig.SetStackshotHandler]
//   - [IDTKTraceTapConfig.TriggerConfigCount]
type IDTKTraceTapConfig interface {
	IDTTapConfig

	// Topic: Methods

	_addTriggerConfig(config objectivec.IObject) int32
	AddTriggerConfig(config objectivec.IObject) int32
	BufferSizeOverride() uint64
	SetBufferSizeOverride(value uint64)
	BufferSizeOverrideClamping() bool
	SetBufferSizeOverrideClamping(value bool)
	CanUseRawKtraceFile() bool
	SetCanUseRawKtraceFile(value bool)
	CollectionInterval() uint64
	SetCollectionInterval(value uint64)
	EnumerateTriggerConfigs(configs VoidHandler)
	KdebugTriggerIndex() uint32
	SetKdebugTriggerIndex(value uint32)
	ProviderOptions() foundation.INSDictionary
	SetProviderOptions(value foundation.INSDictionary)
	RecordingPriority() byte
	SetRecordingPriority(value byte)
	SetSessionHandler(handler VoidHandler)
	SetStackshotHandler(handler VoidHandler)
	TriggerConfigCount() uint64
}

// Init initializes the instance.
func (d DTKTraceTapConfig) Init() DTKTraceTapConfig {
	rv := objc.SendIfResponds[DTKTraceTapConfig](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKTraceTapConfig) Autorelease() DTKTraceTapConfig {
	rv := objc.SendIfResponds[DTKTraceTapConfig](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKTraceTapConfig creates a new DTKTraceTapConfig instance.
func NewDTKTraceTapConfig() DTKTraceTapConfig {
	class := getDTKTraceTapConfigClass()
	rv := objc.SendIfResponds[DTKTraceTapConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKTraceTapConfigWithPlist(plist objectivec.IObject) DTKTraceTapConfig {
	instance := getDTKTraceTapConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlist:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKTraceTapConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlist:"), plist)
	return DTKTraceTapConfigFromID(rv)
}

func (d DTKTraceTapConfig) _addTriggerConfig(config objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("_addTriggerConfig:"), config)
	return rv
}
func (d DTKTraceTapConfig) AddTriggerConfig(config objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("addTriggerConfig:"), config)
	return rv
}
func (d DTKTraceTapConfig) EnumerateTriggerConfigs(configs VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(configs)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateTriggerConfigs:"), _block0)
}
func (d DTKTraceTapConfig) SetSessionHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSessionHandler:"), _block0)
}
func (d DTKTraceTapConfig) SetStackshotHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStackshotHandler:"), _block0)
}
func (d DTKTraceTapConfig) TriggerConfigCount() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("triggerConfigCount"))
	return rv
}

func (d DTKTraceTapConfig) BufferSizeOverride() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("bufferSizeOverride"))
	return rv
}
func (d DTKTraceTapConfig) SetBufferSizeOverride(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBufferSizeOverride:"), value)
}
func (d DTKTraceTapConfig) BufferSizeOverrideClamping() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("bufferSizeOverrideClamping"))
	return rv
}
func (d DTKTraceTapConfig) SetBufferSizeOverrideClamping(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBufferSizeOverrideClamping:"), value)
}
func (d DTKTraceTapConfig) CanUseRawKtraceFile() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("canUseRawKtraceFile"))
	return rv
}
func (d DTKTraceTapConfig) SetCanUseRawKtraceFile(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCanUseRawKtraceFile:"), value)
}
func (d DTKTraceTapConfig) CollectionInterval() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("collectionInterval"))
	return rv
}
func (d DTKTraceTapConfig) SetCollectionInterval(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCollectionInterval:"), value)
}
func (d DTKTraceTapConfig) KdebugTriggerIndex() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("kdebugTriggerIndex"))
	return rv
}
func (d DTKTraceTapConfig) SetKdebugTriggerIndex(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setKdebugTriggerIndex:"), value)
}
func (d DTKTraceTapConfig) ProviderOptions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("providerOptions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTKTraceTapConfig) SetProviderOptions(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProviderOptions:"), value)
}
func (d DTKTraceTapConfig) RecordingPriority() byte {
	rv := objc.SendIfResponds[byte](d.ID, objc.Sel("recordingPriority"))
	return rv
}
func (d DTKTraceTapConfig) SetRecordingPriority(value byte) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecordingPriority:"), value)
}

// EnumerateTriggerConfigsSync is a synchronous wrapper around [DTKTraceTapConfig.EnumerateTriggerConfigs].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTKTraceTapConfig) EnumerateTriggerConfigsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateTriggerConfigs(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetSessionHandlerSync is a synchronous wrapper around [DTKTraceTapConfig.SetSessionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTKTraceTapConfig) SetSessionHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetSessionHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetStackshotHandlerSync is a synchronous wrapper around [DTKTraceTapConfig.SetStackshotHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTKTraceTapConfig) SetStackshotHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetStackshotHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
