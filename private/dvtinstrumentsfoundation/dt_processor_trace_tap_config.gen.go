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

// The class instance for the [DTProcessorTraceTapConfig] class.
var (
	_DTProcessorTraceTapConfigClass     DTProcessorTraceTapConfigClass
	_DTProcessorTraceTapConfigClassOnce sync.Once
)

func getDTProcessorTraceTapConfigClass() DTProcessorTraceTapConfigClass {
	_DTProcessorTraceTapConfigClassOnce.Do(func() {
		_DTProcessorTraceTapConfigClass = DTProcessorTraceTapConfigClass{class: objc.GetClass("DTProcessorTraceTapConfig")}
	})
	return _DTProcessorTraceTapConfigClass
}

// GetDTProcessorTraceTapConfigClass returns the class object for DTProcessorTraceTapConfig.
func GetDTProcessorTraceTapConfigClass() DTProcessorTraceTapConfigClass {
	return getDTProcessorTraceTapConfigClass()
}

type DTProcessorTraceTapConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTProcessorTraceTapConfigClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTProcessorTraceTapConfigClass) Alloc() DTProcessorTraceTapConfig {
	rv := objc.SendIfResponds[DTProcessorTraceTapConfig](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTProcessorTraceTapConfig.CopyImagesMode]
//   - [DTProcessorTraceTapConfig.SetCopyImagesMode]
//   - [DTProcessorTraceTapConfig.CopyImagesOnSave]
//   - [DTProcessorTraceTapConfig.SetCopyImagesOnSave]
//   - [DTProcessorTraceTapConfig.DecodeOnSave]
//   - [DTProcessorTraceTapConfig.SetDecodeOnSave]
//   - [DTProcessorTraceTapConfig.EnableProductionMode]
//   - [DTProcessorTraceTapConfig.SetEnableProductionMode]
//   - [DTProcessorTraceTapConfig.EnableThrottlingMode]
//   - [DTProcessorTraceTapConfig.SetEnableThrottlingMode]
//   - [DTProcessorTraceTapConfig.FetchChunkSize]
//   - [DTProcessorTraceTapConfig.SetFetchChunkSize]
//   - [DTProcessorTraceTapConfig.RecordingMode]
//   - [DTProcessorTraceTapConfig.SetRecordingMode]
//   - [DTProcessorTraceTapConfig.RingBufferSize]
//   - [DTProcessorTraceTapConfig.SetRingBufferSize]
//   - [DTProcessorTraceTapConfig.SetTapHandler]
//   - [DTProcessorTraceTapConfig.Target]
//   - [DTProcessorTraceTapConfig.SetTarget]
//   - [DTProcessorTraceTapConfig.TargetPid]
//   - [DTProcessorTraceTapConfig.SetTargetPid]
//   - [DTProcessorTraceTapConfig.TargetSystems]
//   - [DTProcessorTraceTapConfig.SetTargetSystems]
type DTProcessorTraceTapConfig struct {
	DTTapConfig
}

// DTProcessorTraceTapConfigFromID constructs a [DTProcessorTraceTapConfig] from an objc.ID.
func DTProcessorTraceTapConfigFromID(id objc.ID) DTProcessorTraceTapConfig {
	return DTProcessorTraceTapConfig{DTTapConfig: DTTapConfigFromID(id)}
}

// Ensure DTProcessorTraceTapConfig implements IDTProcessorTraceTapConfig.
var _ IDTProcessorTraceTapConfig = DTProcessorTraceTapConfig{}

// An interface definition for the [DTProcessorTraceTapConfig] class.
//
// # Methods
//
//   - [IDTProcessorTraceTapConfig.CopyImagesMode]
//   - [IDTProcessorTraceTapConfig.SetCopyImagesMode]
//   - [IDTProcessorTraceTapConfig.CopyImagesOnSave]
//   - [IDTProcessorTraceTapConfig.SetCopyImagesOnSave]
//   - [IDTProcessorTraceTapConfig.DecodeOnSave]
//   - [IDTProcessorTraceTapConfig.SetDecodeOnSave]
//   - [IDTProcessorTraceTapConfig.EnableProductionMode]
//   - [IDTProcessorTraceTapConfig.SetEnableProductionMode]
//   - [IDTProcessorTraceTapConfig.EnableThrottlingMode]
//   - [IDTProcessorTraceTapConfig.SetEnableThrottlingMode]
//   - [IDTProcessorTraceTapConfig.FetchChunkSize]
//   - [IDTProcessorTraceTapConfig.SetFetchChunkSize]
//   - [IDTProcessorTraceTapConfig.RecordingMode]
//   - [IDTProcessorTraceTapConfig.SetRecordingMode]
//   - [IDTProcessorTraceTapConfig.RingBufferSize]
//   - [IDTProcessorTraceTapConfig.SetRingBufferSize]
//   - [IDTProcessorTraceTapConfig.SetTapHandler]
//   - [IDTProcessorTraceTapConfig.Target]
//   - [IDTProcessorTraceTapConfig.SetTarget]
//   - [IDTProcessorTraceTapConfig.TargetPid]
//   - [IDTProcessorTraceTapConfig.SetTargetPid]
//   - [IDTProcessorTraceTapConfig.TargetSystems]
//   - [IDTProcessorTraceTapConfig.SetTargetSystems]
type IDTProcessorTraceTapConfig interface {
	IDTTapConfig

	// Topic: Methods

	CopyImagesMode() int64
	SetCopyImagesMode(value int64)
	CopyImagesOnSave() bool
	SetCopyImagesOnSave(value bool)
	DecodeOnSave() bool
	SetDecodeOnSave(value bool)
	EnableProductionMode() bool
	SetEnableProductionMode(value bool)
	EnableThrottlingMode() bool
	SetEnableThrottlingMode(value bool)
	FetchChunkSize() foundation.NSNumber
	SetFetchChunkSize(value foundation.NSNumber)
	RecordingMode() int64
	SetRecordingMode(value int64)
	RingBufferSize() foundation.NSNumber
	SetRingBufferSize(value foundation.NSNumber)
	SetTapHandler(handler VoidHandler)
	Target() int64
	SetTarget(value int64)
	TargetPid() int32
	SetTargetPid(value int32)
	TargetSystems() foundation.INSSet
	SetTargetSystems(value foundation.INSSet)
}

// Init initializes the instance.
func (d DTProcessorTraceTapConfig) Init() DTProcessorTraceTapConfig {
	rv := objc.SendIfResponds[DTProcessorTraceTapConfig](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTProcessorTraceTapConfig) Autorelease() DTProcessorTraceTapConfig {
	rv := objc.SendIfResponds[DTProcessorTraceTapConfig](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTProcessorTraceTapConfig creates a new DTProcessorTraceTapConfig instance.
func NewDTProcessorTraceTapConfig() DTProcessorTraceTapConfig {
	class := getDTProcessorTraceTapConfigClass()
	rv := objc.SendIfResponds[DTProcessorTraceTapConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTProcessorTraceTapConfigWithPlist(plist objectivec.IObject) DTProcessorTraceTapConfig {
	instance := getDTProcessorTraceTapConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlist:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTProcessorTraceTapConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlist:"), plist)
	return DTProcessorTraceTapConfigFromID(rv)
}

func (d DTProcessorTraceTapConfig) SetTapHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTapHandler:"), _block0)
}

func (d DTProcessorTraceTapConfig) CopyImagesMode() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("copyImagesMode"))
	return rv
}
func (d DTProcessorTraceTapConfig) SetCopyImagesMode(value int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCopyImagesMode:"), value)
}
func (d DTProcessorTraceTapConfig) CopyImagesOnSave() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("copyImagesOnSave"))
	return rv
}
func (d DTProcessorTraceTapConfig) SetCopyImagesOnSave(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCopyImagesOnSave:"), value)
}
func (d DTProcessorTraceTapConfig) DecodeOnSave() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("decodeOnSave"))
	return rv
}
func (d DTProcessorTraceTapConfig) SetDecodeOnSave(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDecodeOnSave:"), value)
}
func (d DTProcessorTraceTapConfig) EnableProductionMode() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("enableProductionMode"))
	return rv
}
func (d DTProcessorTraceTapConfig) SetEnableProductionMode(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEnableProductionMode:"), value)
}
func (d DTProcessorTraceTapConfig) EnableThrottlingMode() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("enableThrottlingMode"))
	return rv
}
func (d DTProcessorTraceTapConfig) SetEnableThrottlingMode(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEnableThrottlingMode:"), value)
}
func (d DTProcessorTraceTapConfig) FetchChunkSize() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fetchChunkSize"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (d DTProcessorTraceTapConfig) SetFetchChunkSize(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFetchChunkSize:"), value)
}
func (d DTProcessorTraceTapConfig) RecordingMode() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("recordingMode"))
	return rv
}
func (d DTProcessorTraceTapConfig) SetRecordingMode(value int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRecordingMode:"), value)
}
func (d DTProcessorTraceTapConfig) RingBufferSize() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ringBufferSize"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (d DTProcessorTraceTapConfig) SetRingBufferSize(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRingBufferSize:"), value)
}
func (d DTProcessorTraceTapConfig) Target() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("target"))
	return rv
}
func (d DTProcessorTraceTapConfig) SetTarget(value int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTarget:"), value)
}
func (d DTProcessorTraceTapConfig) TargetPid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("targetPid"))
	return rv
}
func (d DTProcessorTraceTapConfig) SetTargetPid(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTargetPid:"), value)
}
func (d DTProcessorTraceTapConfig) TargetSystems() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("targetSystems"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (d DTProcessorTraceTapConfig) SetTargetSystems(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTargetSystems:"), value)
}

// SetTapHandlerSync is a synchronous wrapper around [DTProcessorTraceTapConfig.SetTapHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTProcessorTraceTapConfig) SetTapHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetTapHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
