// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTInstrumentServerSimulatorPrivilege protocol.
type DTInstrumentServerSimulatorPrivilege interface {
	objectivec.IObject

	// _blessSimulatorHub protocol.
	_blessSimulatorHub(hub int32) objectivec.IObject

	// _notifyOfTFPCommunicationsPort protocol.
	_notifyOfTFPCommunicationsPort(port uint32)
}

// DTInstrumentServerSimulatorPrivilegeObject wraps an existing Objective-C object that conforms to the DTInstrumentServerSimulatorPrivilege protocol.
type DTInstrumentServerSimulatorPrivilegeObject struct {
	objectivec.Object
}

func (o DTInstrumentServerSimulatorPrivilegeObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTInstrumentServerSimulatorPrivilegeObjectFromID constructs a [DTInstrumentServerSimulatorPrivilegeObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTInstrumentServerSimulatorPrivilegeObjectFromID(id objc.ID) DTInstrumentServerSimulatorPrivilegeObject {
	return DTInstrumentServerSimulatorPrivilegeObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTInstrumentServerSimulatorPrivilegeObject) _blessSimulatorHub(hub int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("_blessSimulatorHub:"), hub)
	return objectivec.Object{ID: rv}
}
func (o DTInstrumentServerSimulatorPrivilegeObject) _notifyOfTFPCommunicationsPort(port uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("_notifyOfTFPCommunicationsPort:"), port)
}
