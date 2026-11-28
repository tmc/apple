// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTLeaksServiceAuthorizedRPC protocol.
type DTLeaksServiceAuthorizedRPC interface {
	objectivec.IObject

	// RequestGraphOptions protocol.
	RequestGraphOptions(graph uint64, options objectivec.IObject) objectivec.IObject

	// RequestMallocStackLogForAddressSizeIsLiteZone protocol.
	RequestMallocStackLogForAddressSizeIsLiteZone(log int32, address *uint64, size uint64, zone uint32) objectivec.IObject

	// RequestVMregionStackLogForAddressSize protocol.
	RequestVMregionStackLogForAddressSize(log int32, address *uint64, size uint64) objectivec.IObject

	// SetMallocStackLoggingModeForPid protocol.
	SetMallocStackLoggingModeForPid(mode int32, pid int32) int32
}

// DTLeaksServiceAuthorizedRPCObject wraps an existing Objective-C object that conforms to the DTLeaksServiceAuthorizedRPC protocol.
type DTLeaksServiceAuthorizedRPCObject struct {
	objectivec.Object
}

func (o DTLeaksServiceAuthorizedRPCObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTLeaksServiceAuthorizedRPCObjectFromID constructs a [DTLeaksServiceAuthorizedRPCObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTLeaksServiceAuthorizedRPCObjectFromID(id objc.ID) DTLeaksServiceAuthorizedRPCObject {
	return DTLeaksServiceAuthorizedRPCObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTLeaksServiceAuthorizedRPCObject) RequestGraphOptions(graph uint64, options objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("requestGraph:options:"), graph, options)
	return objectivec.Object{ID: rv}
}
func (o DTLeaksServiceAuthorizedRPCObject) RequestMallocStackLogForAddressSizeIsLiteZone(log int32, address *uint64, size uint64, zone uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("requestMallocStackLog:forAddress:size:isLiteZone:"), log, unsafe.Pointer(address), size, zone)
	return objectivec.Object{ID: rv}
}
func (o DTLeaksServiceAuthorizedRPCObject) RequestVMregionStackLogForAddressSize(log int32, address *uint64, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("requestVMregionStackLog:forAddress:size:"), log, unsafe.Pointer(address), size)
	return objectivec.Object{ID: rv}
}
func (o DTLeaksServiceAuthorizedRPCObject) SetMallocStackLoggingModeForPid(mode int32, pid int32) int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("setMallocStackLoggingMode:forPid:"), mode, pid)
	return rv
}
