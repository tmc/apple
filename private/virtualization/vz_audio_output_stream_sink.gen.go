// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZAudioOutputStreamSink extends [publicapi.VZAudioOutputStreamSink] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZAudioOutputStreamSink{VZAudioOutputStreamSink: x}
//
// # Methods
//
//   - [VZAudioOutputStreamSink._init]
//   - [VZAudioOutputStreamSink.Hash]
//   - [VZAudioOutputStreamSink.Superclass]
type VZAudioOutputStreamSink struct {
	publicapi.VZAudioOutputStreamSink
}

var _ publicapi.IVZAudioOutputStreamSink = VZAudioOutputStreamSink{}

func (v VZAudioOutputStreamSink) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZAudioOutputStreamSink) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZAudioOutputStreamSink) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
