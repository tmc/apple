// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"unsafe"

	"github.com/tmc/apple/audiotoolbox"
	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// Endpointer protocol.
type Endpointer interface {
	objectivec.IObject

	// ConfigureWithASBDAndFrameRate protocol.
	ConfigureWithASBDAndFrameRate(asbd *coreaudiotypes.AudioStreamBasicDescription, rate uint32) bool

	// ConfigureWithSampleRateAndFrameRate protocol.
	ConfigureWithSampleRateAndFrameRate(rate float64, rate2 uint32) bool

	// EndWaitTime protocol.
	EndWaitTime() float64

	// EndpointMode protocol.
	EndpointMode() int32

	// GetStatus protocol.
	GetStatus(status *audiotoolbox.AudioQueueBuffer) int32

	// InterspeechWaitTime protocol.
	InterspeechWaitTime() float64

	// Reset protocol.
	Reset()

	// SetEndWaitTime protocol.
	SetEndWaitTime(time float64)

	// SetEndpointMode protocol.
	SetEndpointMode(mode int32)

	// SetInterspeechWaitTime protocol.
	SetInterspeechWaitTime(time float64)

	// SetStartWaitTime protocol.
	SetStartWaitTime(time float64)

	// StartWaitTime protocol.
	StartWaitTime() float64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EndpointerObject wraps an existing Objective-C object that conforms to the Endpointer protocol.
type EndpointerObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EndpointerObjectFromID constructs a [EndpointerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func EndpointerObjectFromID(id objc.ID) EndpointerObject {
	return EndpointerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) ConfigureWithASBDAndFrameRate(asbd *coreaudiotypes.AudioStreamBasicDescription, rate uint32) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("configureWithASBD:andFrameRate:"), unsafe.Pointer(asbd), rate)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) ConfigureWithSampleRateAndFrameRate(rate float64, rate2 uint32) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("configureWithSampleRate:andFrameRate:"), rate, rate2)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) EndWaitTime() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("endWaitTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) EndpointMode() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("endpointMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) GetStatus(status *audiotoolbox.AudioQueueBuffer) int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("getStatus:"), unsafe.Pointer(status))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) InterspeechWaitTime() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("interspeechWaitTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) Reset() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("reset"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) SetEndWaitTime(time float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEndWaitTime:"), time)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) SetEndpointMode(mode int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEndpointMode:"), mode)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) SetInterspeechWaitTime(time float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setInterspeechWaitTime:"), time)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) SetStartWaitTime(time float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setStartWaitTime:"), time)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EndpointerObject) StartWaitTime() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("startWaitTime"))
	return rv
}
