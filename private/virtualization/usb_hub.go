package virtualization

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// FromLocationIDError returns the configuration for a USB location ID.
// The factory's result has Objective-C type id and is borrowed.
func (c VZUSBHubConfigurationClass) FromLocationIDError(locationID uint32) (objectivec.IObject, error) {
	return c.configuration("fromLocationID:error:", locationID)
}

// PassthroughConfigurationWithServiceError returns a configuration for a USB
// service. The factory's result has Objective-C type id and is borrowed.
func (c VZUSBHubConfigurationClass) PassthroughConfigurationWithServiceError(service uint32) (objectivec.IObject, error) {
	return c.configuration("passthroughConfigurationWithService:error:", service)
}

// Both factories have the encoding @28@0:8I16^@20.
func (c VZUSBHubConfigurationClass) configuration(selector string, value uint32) (objectivec.IObject, error) {
	class, sel := objc.ID(c.Class()), objc.Sel(selector)
	if !objc.RespondsToSelector(class, sel) {
		return nil, &objc.UnrecognizedSelectorError{Selector: selector}
	}
	var failure objc.ID
	id := objc.Send[objc.ID](class, sel, value, unsafe.Pointer(&failure))
	if id == 0 {
		if failure == 0 {
			return nil, objc.ErrInitFailed
		}
		return nil, foundation.NSErrorFrom(failure)
	}
	return objectivec.ObjectFromID(id), nil
}
