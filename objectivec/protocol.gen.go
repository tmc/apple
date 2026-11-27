// Code generated from Apple documentation for ObjectiveC. DO NOT EDIT.

package objectivec

import (
	"unsafe"

	"github.com/tmc/apple/objc"
)

// Protocol is an alias for [objc.Protocol] so [objc.GetProtocol] and
// [foundation.NSProtocolFromString] produce the same pointer type.
//
// See: https://developer.apple.com/documentation/ObjectiveC/Protocol
type Protocol = objc.Protocol

// ProtocolFromID converts an objc.ID (raw Protocol* pointer) to a *Protocol.
func ProtocolFromID(id objc.ID) *Protocol {
	if id == 0 {
		return nil
	}
	return *(*(*Protocol))(unsafe.Pointer(&id))
}
