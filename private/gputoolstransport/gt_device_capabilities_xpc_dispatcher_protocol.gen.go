// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTDeviceCapabilitiesXPCDispatcher protocol.
type GTDeviceCapabilitiesXPCDispatcher interface {
	objectivec.IObject

	// DaemonDeviceCapabilitiesReplyConnection protocol.
	DaemonDeviceCapabilitiesReplyConnection(capabilities objectivec.IObject, connection objectivec.IObject)

	// DeviceCompatibilityCapabilitiesWithHeapDescriptors_ReplyConnection protocol.
	DeviceCompatibilityCapabilitiesWithHeapDescriptors_ReplyConnection(descriptors_ objectivec.IObject, connection objectivec.IObject)

	// GpuToolsVersionQueryReplyConnection protocol.
	GpuToolsVersionQueryReplyConnection(query objectivec.IObject, connection objectivec.IObject)

	// InferiorEnvironment_ReplyConnection protocol.
	InferiorEnvironment_ReplyConnection(environment_ objectivec.IObject, connection objectivec.IObject)
}

// GTDeviceCapabilitiesXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTDeviceCapabilitiesXPCDispatcher protocol.
type GTDeviceCapabilitiesXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTDeviceCapabilitiesXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTDeviceCapabilitiesXPCDispatcherObjectFromID constructs a [GTDeviceCapabilitiesXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTDeviceCapabilitiesXPCDispatcherObjectFromID(id objc.ID) GTDeviceCapabilitiesXPCDispatcherObject {
	return GTDeviceCapabilitiesXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTDeviceCapabilitiesXPCDispatcherObject) DaemonDeviceCapabilitiesReplyConnection(capabilities objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("daemonDeviceCapabilities:replyConnection:"), capabilities, connection)
}
func (o GTDeviceCapabilitiesXPCDispatcherObject) DeviceCompatibilityCapabilitiesWithHeapDescriptors_ReplyConnection(descriptors_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deviceCompatibilityCapabilitiesWithHeapDescriptors_:replyConnection:"), descriptors_, connection)
}
func (o GTDeviceCapabilitiesXPCDispatcherObject) GpuToolsVersionQueryReplyConnection(query objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("gpuToolsVersionQuery:replyConnection:"), query, connection)
}
func (o GTDeviceCapabilitiesXPCDispatcherObject) InferiorEnvironment_ReplyConnection(environment_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("inferiorEnvironment_:replyConnection:"), environment_, connection)
}
