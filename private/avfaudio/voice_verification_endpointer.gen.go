// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/audiotoolbox"
	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VoiceVerificationEndpointer] class.
var (
	_VoiceVerificationEndpointerClass     VoiceVerificationEndpointerClass
	_VoiceVerificationEndpointerClassOnce sync.Once
)

func getVoiceVerificationEndpointerClass() VoiceVerificationEndpointerClass {
	_VoiceVerificationEndpointerClassOnce.Do(func() {
		_VoiceVerificationEndpointerClass = VoiceVerificationEndpointerClass{class: objc.GetClass("VoiceVerificationEndpointer")}
	})
	return _VoiceVerificationEndpointerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVoiceVerificationEndpointerClass returns the class object for VoiceVerificationEndpointer.
func GetVoiceVerificationEndpointerClass() VoiceVerificationEndpointerClass {
	return getVoiceVerificationEndpointerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VoiceVerificationEndpointerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VoiceVerificationEndpointerClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VoiceVerificationEndpointerClass) Alloc() VoiceVerificationEndpointer {
	rv := objc.SendIfResponds[VoiceVerificationEndpointer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VoiceVerificationEndpointer.ConfigureWithASBDAndFrameRate]
//   - [VoiceVerificationEndpointer.ConfigureWithSampleRateAndFrameRate]
//   - [VoiceVerificationEndpointer.EndWaitTime]
//   - [VoiceVerificationEndpointer.SetEndWaitTime]
//   - [VoiceVerificationEndpointer.EndpointMode]
//   - [VoiceVerificationEndpointer.SetEndpointMode]
//   - [VoiceVerificationEndpointer.GetStatus]
//   - [VoiceVerificationEndpointer.InterspeechWaitTime]
//   - [VoiceVerificationEndpointer.SetInterspeechWaitTime]
//   - [VoiceVerificationEndpointer.Reset]
//   - [VoiceVerificationEndpointer.StartWaitTime]
//   - [VoiceVerificationEndpointer.SetStartWaitTime]
//   - [VoiceVerificationEndpointer.DebugDescription]
//   - [VoiceVerificationEndpointer.Description]
//   - [VoiceVerificationEndpointer.Hash]
//   - [VoiceVerificationEndpointer.Superclass]
type VoiceVerificationEndpointer struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VoiceVerificationEndpointerFromID constructs a [VoiceVerificationEndpointer] from an objc.ID.
func VoiceVerificationEndpointerFromID(id objc.ID) VoiceVerificationEndpointer {
	return VoiceVerificationEndpointer{objectivec.Object{ID: id}}
}

// Ensure VoiceVerificationEndpointer implements IVoiceVerificationEndpointer.
var _ IVoiceVerificationEndpointer = VoiceVerificationEndpointer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VoiceVerificationEndpointer] class.
//
// # Methods
//
//   - [IVoiceVerificationEndpointer.ConfigureWithASBDAndFrameRate]
//   - [IVoiceVerificationEndpointer.ConfigureWithSampleRateAndFrameRate]
//   - [IVoiceVerificationEndpointer.EndWaitTime]
//   - [IVoiceVerificationEndpointer.SetEndWaitTime]
//   - [IVoiceVerificationEndpointer.EndpointMode]
//   - [IVoiceVerificationEndpointer.SetEndpointMode]
//   - [IVoiceVerificationEndpointer.GetStatus]
//   - [IVoiceVerificationEndpointer.InterspeechWaitTime]
//   - [IVoiceVerificationEndpointer.SetInterspeechWaitTime]
//   - [IVoiceVerificationEndpointer.Reset]
//   - [IVoiceVerificationEndpointer.StartWaitTime]
//   - [IVoiceVerificationEndpointer.SetStartWaitTime]
//   - [IVoiceVerificationEndpointer.DebugDescription]
//   - [IVoiceVerificationEndpointer.Description]
//   - [IVoiceVerificationEndpointer.Hash]
//   - [IVoiceVerificationEndpointer.Superclass]
type IVoiceVerificationEndpointer interface {
	objectivec.IObject

	// Topic: Methods

	ConfigureWithASBDAndFrameRate(asbd *coreaudiotypes.AudioStreamBasicDescription, rate uint32) bool
	ConfigureWithSampleRateAndFrameRate(rate float64, rate2 uint32) bool
	EndWaitTime() float64
	SetEndWaitTime(value float64)
	EndpointMode() int32
	SetEndpointMode(value int32)
	GetStatus(status *audiotoolbox.AudioQueueBuffer) int32
	InterspeechWaitTime() float64
	SetInterspeechWaitTime(value float64)
	Reset()
	StartWaitTime() float64
	SetStartWaitTime(value float64)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VoiceVerificationEndpointer) Init() VoiceVerificationEndpointer {
	rv := objc.SendIfResponds[VoiceVerificationEndpointer](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VoiceVerificationEndpointer) Autorelease() VoiceVerificationEndpointer {
	rv := objc.SendIfResponds[VoiceVerificationEndpointer](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVoiceVerificationEndpointer creates a new VoiceVerificationEndpointer instance.
func NewVoiceVerificationEndpointer() VoiceVerificationEndpointer {
	class := getVoiceVerificationEndpointerClass()
	rv := objc.SendIfResponds[VoiceVerificationEndpointer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) ConfigureWithASBDAndFrameRate(asbd *coreaudiotypes.AudioStreamBasicDescription, rate uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("configureWithASBD:andFrameRate:"), unsafe.Pointer(asbd), rate)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) ConfigureWithSampleRateAndFrameRate(rate float64, rate2 uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("configureWithSampleRate:andFrameRate:"), rate, rate2)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) GetStatus(status *audiotoolbox.AudioQueueBuffer) int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("getStatus:"), unsafe.Pointer(status))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) Reset() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("reset"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) EndWaitTime() float64 {
	rv := objc.SendIfResponds[float64](v.ID, objc.Sel("endWaitTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) SetEndWaitTime(value float64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setEndWaitTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) EndpointMode() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("endpointMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) SetEndpointMode(value int32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setEndpointMode:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) InterspeechWaitTime() float64 {
	rv := objc.SendIfResponds[float64](v.ID, objc.Sel("interspeechWaitTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) SetInterspeechWaitTime(value float64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setInterspeechWaitTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) StartWaitTime() float64 {
	rv := objc.SendIfResponds[float64](v.ID, objc.Sel("startWaitTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) SetStartWaitTime(value float64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setStartWaitTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VoiceVerificationEndpointer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
