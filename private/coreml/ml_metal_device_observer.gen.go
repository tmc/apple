// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLMetalDeviceObserver] class.
var (
	_MLMetalDeviceObserverClass     MLMetalDeviceObserverClass
	_MLMetalDeviceObserverClassOnce sync.Once
)

func getMLMetalDeviceObserverClass() MLMetalDeviceObserverClass {
	_MLMetalDeviceObserverClassOnce.Do(func() {
		_MLMetalDeviceObserverClass = MLMetalDeviceObserverClass{class: objc.GetClass("MLMetalDeviceObserver")}
	})
	return _MLMetalDeviceObserverClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLMetalDeviceObserverClass returns the class object for MLMetalDeviceObserver.
func GetMLMetalDeviceObserverClass() MLMetalDeviceObserverClass {
	return getMLMetalDeviceObserverClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLMetalDeviceObserverClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLMetalDeviceObserverClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLMetalDeviceObserverClass) Alloc() MLMetalDeviceObserver {
	rv := objc.SendIfResponds[MLMetalDeviceObserver](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLMetalDeviceObserver.CopyAllMTLDevicesWithHandlerDeviceObserver]
//   - [MLMetalDeviceObserver.StartObservingWithBlockDeviceObserver]
//   - [MLMetalDeviceObserver.StopObserving]
type MLMetalDeviceObserver struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLMetalDeviceObserverFromID constructs a [MLMetalDeviceObserver] from an objc.ID.
func MLMetalDeviceObserverFromID(id objc.ID) MLMetalDeviceObserver {
	return MLMetalDeviceObserver{objectivec.Object{ID: id}}
}

// Ensure MLMetalDeviceObserver implements IMLMetalDeviceObserver.
var _ IMLMetalDeviceObserver = MLMetalDeviceObserver{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLMetalDeviceObserver] class.
//
// # Methods
//
//   - [IMLMetalDeviceObserver.CopyAllMTLDevicesWithHandlerDeviceObserver]
//   - [IMLMetalDeviceObserver.StartObservingWithBlockDeviceObserver]
//   - [IMLMetalDeviceObserver.StopObserving]
type IMLMetalDeviceObserver interface {
	objectivec.IObject

	// Topic: Methods

	CopyAllMTLDevicesWithHandlerDeviceObserver(handler VoidHandler, observer *objc.ID) objectivec.IObject
	StartObservingWithBlockDeviceObserver(block VoidHandler, observer *objc.ID) objectivec.IObject
	StopObserving(observing objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLMetalDeviceObserver) Init() MLMetalDeviceObserver {
	rv := objc.SendIfResponds[MLMetalDeviceObserver](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLMetalDeviceObserver) Autorelease() MLMetalDeviceObserver {
	rv := objc.SendIfResponds[MLMetalDeviceObserver](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLMetalDeviceObserver creates a new MLMetalDeviceObserver instance.
func NewMLMetalDeviceObserver() MLMetalDeviceObserver {
	class := getMLMetalDeviceObserverClass()
	rv := objc.SendIfResponds[MLMetalDeviceObserver](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMetalDeviceObserver) CopyAllMTLDevicesWithHandlerDeviceObserver(handler VoidHandler, observer *objc.ID) objectivec.IObject {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("copyAllMTLDevicesWithHandler:deviceObserver:"), _block0, observer)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMetalDeviceObserver) StartObservingWithBlockDeviceObserver(block VoidHandler, observer *objc.ID) objectivec.IObject {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("startObservingWithBlock:deviceObserver:"), _block0, observer)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMetalDeviceObserver) StopObserving(observing objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("stopObserving:"), observing)
}
