// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SLSDisplayPowerControlClientProtocol protocol.
type SLSDisplayPowerControlClientProtocol interface {
	objectivec.IObject

	// RequestStateChangeError protocol.
	RequestStateChangeError(change objectivec.IObject) (uint64, error)

	// TerminateConnection protocol.
	TerminateConnection(connection *objc.ID)
}

// SLSDisplayPowerControlClientProtocolObject wraps an existing Objective-C object that conforms to the SLSDisplayPowerControlClientProtocol protocol.
type SLSDisplayPowerControlClientProtocolObject struct {
	objectivec.Object
}

func (o SLSDisplayPowerControlClientProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// SLSDisplayPowerControlClientProtocolObjectFromID constructs a [SLSDisplayPowerControlClientProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SLSDisplayPowerControlClientProtocolObjectFromID(id objc.ID) SLSDisplayPowerControlClientProtocolObject {
	return SLSDisplayPowerControlClientProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SLSDisplayPowerControlClientProtocolObject) RequestStateChangeError(change objectivec.IObject) (uint64, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("requestStateChange:error:")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "requestStateChange:error:"}
	}
	rv, err := objc.SendWithError[uint64](o.ID, objc.Sel("requestStateChange:error:"), change)
	if err != nil {
		return 0, err
	}
	return rv, nil
}
func (o SLSDisplayPowerControlClientProtocolObject) TerminateConnection(connection *objc.ID) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("terminateConnection:"), unsafe.Pointer(connection))
}
