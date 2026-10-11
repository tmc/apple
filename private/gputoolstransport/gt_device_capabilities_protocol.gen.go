// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTDeviceCapabilities protocol.
type GTDeviceCapabilities interface {
	objectivec.IObject

	// DaemonDeviceCapabilities protocol.
	DaemonDeviceCapabilities() objectivec.IObject

	// DeviceCompatibilityCapabilitiesWithHeapDescriptors protocol.
	DeviceCompatibilityCapabilitiesWithHeapDescriptors(descriptors objectivec.IObject) objectivec.IObject

	// GpuToolsVersionQuery protocol.
	GpuToolsVersionQuery() objectivec.IObject

	// InferiorEnvironment protocol.
	InferiorEnvironment(environment objectivec.IObject) objectivec.IObject
}

// GTDeviceCapabilitiesObject wraps an existing Objective-C object that conforms to the GTDeviceCapabilities protocol.
type GTDeviceCapabilitiesObject struct {
	objectivec.Object
}

func (o GTDeviceCapabilitiesObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTDeviceCapabilitiesObjectFromID constructs a [GTDeviceCapabilitiesObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTDeviceCapabilitiesObjectFromID(id objc.ID) GTDeviceCapabilitiesObject {
	return GTDeviceCapabilitiesObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTDeviceCapabilitiesObject) DaemonDeviceCapabilities() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("daemonDeviceCapabilities"))
	return objectivec.Object{ID: rv}
}
func (o GTDeviceCapabilitiesObject) DeviceCompatibilityCapabilitiesWithHeapDescriptors(descriptors objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("deviceCompatibilityCapabilitiesWithHeapDescriptors:"), descriptors)
	return objectivec.Object{ID: rv}
}
func (o GTDeviceCapabilitiesObject) GpuToolsVersionQuery() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("gpuToolsVersionQuery"))
	return objectivec.Object{ID: rv}
}
func (o GTDeviceCapabilitiesObject) InferiorEnvironment(environment objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("inferiorEnvironment:"), environment)
	return objectivec.Object{ID: rv}
}
