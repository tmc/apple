// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioGraphicsScanout extends [publicapi.VZVirtioGraphicsScanout] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZVirtioGraphicsScanout{VZVirtioGraphicsScanout: x}
//
// # Methods
//
//   - [VZVirtioGraphicsScanout.InitWithConfigurationError]
type VZVirtioGraphicsScanout struct {
	publicapi.VZVirtioGraphicsScanout
}

var _ publicapi.IVZVirtioGraphicsScanout = VZVirtioGraphicsScanout{}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioGraphicsScanout) InitWithConfigurationError(configuration objectivec.IObject) (publicapi.VZVirtioGraphicsScanout, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithConfiguration:error:"), configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.VZVirtioGraphicsScanout{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.VZVirtioGraphicsScanoutFromID(rv), nil

}
