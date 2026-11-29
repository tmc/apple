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

// The class instance for the [SpeexEndpointer] class.
var (
	_SpeexEndpointerClass     SpeexEndpointerClass
	_SpeexEndpointerClassOnce sync.Once
)

func getSpeexEndpointerClass() SpeexEndpointerClass {
	_SpeexEndpointerClassOnce.Do(func() {
		_SpeexEndpointerClass = SpeexEndpointerClass{class: objc.GetClass("SpeexEndpointer")}
	})
	return _SpeexEndpointerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetSpeexEndpointerClass returns the class object for SpeexEndpointer.
func GetSpeexEndpointerClass() SpeexEndpointerClass {
	return getSpeexEndpointerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type SpeexEndpointerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (sc SpeexEndpointerClass) Class() objc.Class {
	return sc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (sc SpeexEndpointerClass) Alloc() SpeexEndpointer {
	rv := objc.SendIfResponds[SpeexEndpointer](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [SpeexEndpointer.ConfigureWithASBDAndFrameRate]
//   - [SpeexEndpointer.ConfigureWithSampleRateAndFrameRate]
//   - [SpeexEndpointer.EndWaitTime]
//   - [SpeexEndpointer.SetEndWaitTime]
//   - [SpeexEndpointer.EndpointMode]
//   - [SpeexEndpointer.SetEndpointMode]
//   - [SpeexEndpointer.GetStatus]
//   - [SpeexEndpointer.GetStatusCount]
//   - [SpeexEndpointer.InterspeechWaitTime]
//   - [SpeexEndpointer.SetInterspeechWaitTime]
//   - [SpeexEndpointer.Reset]
//   - [SpeexEndpointer.StartWaitTime]
//   - [SpeexEndpointer.SetStartWaitTime]
//   - [SpeexEndpointer.DebugDescription]
//   - [SpeexEndpointer.Description]
//   - [SpeexEndpointer.Hash]
//   - [SpeexEndpointer.Superclass]
type SpeexEndpointer struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SpeexEndpointerFromID constructs a [SpeexEndpointer] from an objc.ID.
func SpeexEndpointerFromID(id objc.ID) SpeexEndpointer {
	return SpeexEndpointer{objectivec.Object{ID: id}}
}

// Ensure SpeexEndpointer implements ISpeexEndpointer.
var _ ISpeexEndpointer = SpeexEndpointer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [SpeexEndpointer] class.
//
// # Methods
//
//   - [ISpeexEndpointer.ConfigureWithASBDAndFrameRate]
//   - [ISpeexEndpointer.ConfigureWithSampleRateAndFrameRate]
//   - [ISpeexEndpointer.EndWaitTime]
//   - [ISpeexEndpointer.SetEndWaitTime]
//   - [ISpeexEndpointer.EndpointMode]
//   - [ISpeexEndpointer.SetEndpointMode]
//   - [ISpeexEndpointer.GetStatus]
//   - [ISpeexEndpointer.GetStatusCount]
//   - [ISpeexEndpointer.InterspeechWaitTime]
//   - [ISpeexEndpointer.SetInterspeechWaitTime]
//   - [ISpeexEndpointer.Reset]
//   - [ISpeexEndpointer.StartWaitTime]
//   - [ISpeexEndpointer.SetStartWaitTime]
//   - [ISpeexEndpointer.DebugDescription]
//   - [ISpeexEndpointer.Description]
//   - [ISpeexEndpointer.Hash]
//   - [ISpeexEndpointer.Superclass]
type ISpeexEndpointer interface {
	objectivec.IObject

	// Topic: Methods

	ConfigureWithASBDAndFrameRate(asbd *coreaudiotypes.AudioStreamBasicDescription, rate uint32) bool
	ConfigureWithSampleRateAndFrameRate(rate float64, rate2 uint32) bool
	EndWaitTime() float64
	SetEndWaitTime(value float64)
	EndpointMode() int32
	SetEndpointMode(value int32)
	GetStatus(status *audiotoolbox.AudioQueueBuffer) int32
	GetStatusCount(status []float32, count uint32) int32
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
func (s SpeexEndpointer) Init() SpeexEndpointer {
	rv := objc.SendIfResponds[SpeexEndpointer](s.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (s SpeexEndpointer) Autorelease() SpeexEndpointer {
	rv := objc.SendIfResponds[SpeexEndpointer](s.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewSpeexEndpointer creates a new SpeexEndpointer instance.
func NewSpeexEndpointer() SpeexEndpointer {
	class := getSpeexEndpointerClass()
	rv := objc.SendIfResponds[SpeexEndpointer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) ConfigureWithASBDAndFrameRate(asbd *coreaudiotypes.AudioStreamBasicDescription, rate uint32) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("configureWithASBD:andFrameRate:"), unsafe.Pointer(asbd), rate)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) ConfigureWithSampleRateAndFrameRate(rate float64, rate2 uint32) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("configureWithSampleRate:andFrameRate:"), rate, rate2)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) GetStatus(status *audiotoolbox.AudioQueueBuffer) int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("getStatus:"), unsafe.Pointer(status))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) GetStatusCount(status []float32, count uint32) int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("getStatus:count:"), objc.CArray(status), count)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) Reset() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("reset"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) EndWaitTime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endWaitTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) SetEndWaitTime(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndWaitTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) EndpointMode() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("endpointMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) SetEndpointMode(value int32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndpointMode:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) InterspeechWaitTime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("interspeechWaitTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) SetInterspeechWaitTime(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInterspeechWaitTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) StartWaitTime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startWaitTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) SetStartWaitTime(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStartWaitTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (s SpeexEndpointer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
