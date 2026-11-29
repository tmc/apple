// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMemoryBalloonDevice extends [publicapi.VZMemoryBalloonDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMemoryBalloonDevice{VZMemoryBalloonDevice: x}
//
// # Methods
//
//   - [VZMemoryBalloonDevice._init]
type VZMemoryBalloonDevice struct {
	publicapi.VZMemoryBalloonDevice
}

var _ publicapi.IVZMemoryBalloonDevice = VZMemoryBalloonDevice{}

func (v VZMemoryBalloonDevice) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
