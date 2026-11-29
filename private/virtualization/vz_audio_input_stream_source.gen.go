// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZAudioInputStreamSource extends [publicapi.VZAudioInputStreamSource] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZAudioInputStreamSource{VZAudioInputStreamSource: x}
//
// # Methods
//
//   - [VZAudioInputStreamSource._init]
//   - [VZAudioInputStreamSource.Hash]
//   - [VZAudioInputStreamSource.Superclass]
type VZAudioInputStreamSource struct {
	publicapi.VZAudioInputStreamSource
}

var _ publicapi.IVZAudioInputStreamSource = VZAudioInputStreamSource{}

func (v VZAudioInputStreamSource) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZAudioInputStreamSource) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZAudioInputStreamSource) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
