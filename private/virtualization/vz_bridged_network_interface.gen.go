// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZBridgedNetworkInterface] class.
var (
	_VZBridgedNetworkInterfaceClass     VZBridgedNetworkInterfaceClass
	_VZBridgedNetworkInterfaceClassOnce sync.Once
)

func getVZBridgedNetworkInterfaceClass() VZBridgedNetworkInterfaceClass {
	_VZBridgedNetworkInterfaceClassOnce.Do(func() {
		_VZBridgedNetworkInterfaceClass = VZBridgedNetworkInterfaceClass{class: objc.GetClass("VZBridgedNetworkInterface")}
	})
	return _VZBridgedNetworkInterfaceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZBridgedNetworkInterfaceClass returns the class object for VZBridgedNetworkInterface.
func GetVZBridgedNetworkInterfaceClass() VZBridgedNetworkInterfaceClass {
	return getVZBridgedNetworkInterfaceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZBridgedNetworkInterfaceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZBridgedNetworkInterfaceClass) Class() objc.Class {
	return vc.class
}

func (_VZBridgedNetworkInterfaceClass VZBridgedNetworkInterfaceClass) _interfaceWithIdentifierError(identifier objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VZBridgedNetworkInterfaceClass.class), objc.Sel("_interfaceWithIdentifier:error:"), identifier, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// InterfaceWithIdentifierError is an exported wrapper for the private method _interfaceWithIdentifierError.
func (_VZBridgedNetworkInterfaceClass VZBridgedNetworkInterfaceClass) InterfaceWithIdentifierError(identifier objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VZBridgedNetworkInterfaceClass.class), objc.Sel("_interfaceWithIdentifier:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_interfaceWithIdentifier:error:"}
		return nil, err
	}
	return _VZBridgedNetworkInterfaceClass._interfaceWithIdentifierError(identifier)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInterfaceWithIdentifierError reports whether the receiver responds to the private selector _interfaceWithIdentifier:error:.
func (_VZBridgedNetworkInterfaceClass VZBridgedNetworkInterfaceClass) CanInterfaceWithIdentifierError() bool {
	return objc.RespondsToSelector(objc.ID(_VZBridgedNetworkInterfaceClass.class), objc.Sel("_interfaceWithIdentifier:error:"))
}
