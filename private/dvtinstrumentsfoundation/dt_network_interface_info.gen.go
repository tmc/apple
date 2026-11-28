// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTNetworkInterfaceInfo] class.
var (
	_DTNetworkInterfaceInfoClass     DTNetworkInterfaceInfoClass
	_DTNetworkInterfaceInfoClassOnce sync.Once
)

func getDTNetworkInterfaceInfoClass() DTNetworkInterfaceInfoClass {
	_DTNetworkInterfaceInfoClassOnce.Do(func() {
		_DTNetworkInterfaceInfoClass = DTNetworkInterfaceInfoClass{class: objc.GetClass("DTNetworkInterfaceInfo")}
	})
	return _DTNetworkInterfaceInfoClass
}

// GetDTNetworkInterfaceInfoClass returns the class object for DTNetworkInterfaceInfo.
func GetDTNetworkInterfaceInfoClass() DTNetworkInterfaceInfoClass {
	return getDTNetworkInterfaceInfoClass()
}

type DTNetworkInterfaceInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTNetworkInterfaceInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTNetworkInterfaceInfoClass) Alloc() DTNetworkInterfaceInfo {
	rv := objc.SendIfResponds[DTNetworkInterfaceInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTNetworkInterfaceInfo struct {
	objectivec.Object
}

// DTNetworkInterfaceInfoFromID constructs a [DTNetworkInterfaceInfo] from an objc.ID.
func DTNetworkInterfaceInfoFromID(id objc.ID) DTNetworkInterfaceInfo {
	return DTNetworkInterfaceInfo{objectivec.Object{ID: id}}
}

// Ensure DTNetworkInterfaceInfo implements IDTNetworkInterfaceInfo.
var _ IDTNetworkInterfaceInfo = DTNetworkInterfaceInfo{}

// An interface definition for the [DTNetworkInterfaceInfo] class.
type IDTNetworkInterfaceInfo interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DTNetworkInterfaceInfo) Init() DTNetworkInterfaceInfo {
	rv := objc.SendIfResponds[DTNetworkInterfaceInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTNetworkInterfaceInfo) Autorelease() DTNetworkInterfaceInfo {
	rv := objc.SendIfResponds[DTNetworkInterfaceInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTNetworkInterfaceInfo creates a new DTNetworkInterfaceInfo instance.
func NewDTNetworkInterfaceInfo() DTNetworkInterfaceInfo {
	class := getDTNetworkInterfaceInfoClass()
	rv := objc.SendIfResponds[DTNetworkInterfaceInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_DTNetworkInterfaceInfoClass DTNetworkInterfaceInfoClass) AddInterfaceToNameMapping(interface_ SCNetworkInterfaceRef, mapping objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTNetworkInterfaceInfoClass.class), objc.Sel("addInterface:toNameMapping:"), interface_, mapping)
}
func (_DTNetworkInterfaceInfoClass DTNetworkInterfaceInfoClass) InterfaceNameMappings() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTNetworkInterfaceInfoClass.class), objc.Sel("interfaceNameMappings"))
	return objectivec.Object{ID: rv}
}
