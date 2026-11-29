// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZVirtioSocketDeviceObserver] class.
var (
	_VZVirtioSocketDeviceObserverClass     VZVirtioSocketDeviceObserverClass
	_VZVirtioSocketDeviceObserverClassOnce sync.Once
)

func getVZVirtioSocketDeviceObserverClass() VZVirtioSocketDeviceObserverClass {
	_VZVirtioSocketDeviceObserverClassOnce.Do(func() {
		_VZVirtioSocketDeviceObserverClass = VZVirtioSocketDeviceObserverClass{class: objc.GetClass("_VZVirtioSocketDeviceObserver")}
	})
	return _VZVirtioSocketDeviceObserverClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtioSocketDeviceObserverClass returns the class object for _VZVirtioSocketDeviceObserver.
func GetVZVirtioSocketDeviceObserverClass() VZVirtioSocketDeviceObserverClass {
	return getVZVirtioSocketDeviceObserverClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtioSocketDeviceObserverClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtioSocketDeviceObserverClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVirtioSocketDeviceObserverClass) Alloc() VZVirtioSocketDeviceObserver {
	rv := objc.SendIfResponds[VZVirtioSocketDeviceObserver](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZVirtioSocketDeviceObserver._initWithConnectionQueueDelegate]
type VZVirtioSocketDeviceObserver struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioSocketDeviceObserverFromID constructs a [VZVirtioSocketDeviceObserver] from an objc.ID.
func VZVirtioSocketDeviceObserverFromID(id objc.ID) VZVirtioSocketDeviceObserver {
	return VZVirtioSocketDeviceObserver{objectivec.Object{ID: id}}
}

// Ensure VZVirtioSocketDeviceObserver implements IVZVirtioSocketDeviceObserver.
var _ IVZVirtioSocketDeviceObserver = VZVirtioSocketDeviceObserver{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVirtioSocketDeviceObserver] class.
//
// # Methods
//
//   - [IVZVirtioSocketDeviceObserver._initWithConnectionQueueDelegate]
type IVZVirtioSocketDeviceObserver interface {
	objectivec.IObject

	// Topic: Methods

	_initWithConnectionQueueDelegate(connection objectivec.IObject, queue objectivec.IObject, delegate objectivec.IObject) objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVirtioSocketDeviceObserver) Init() VZVirtioSocketDeviceObserver {
	rv := objc.SendIfResponds[VZVirtioSocketDeviceObserver](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVirtioSocketDeviceObserver) Autorelease() VZVirtioSocketDeviceObserver {
	rv := objc.SendIfResponds[VZVirtioSocketDeviceObserver](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtioSocketDeviceObserver creates a new VZVirtioSocketDeviceObserver instance.
func NewVZVirtioSocketDeviceObserver() VZVirtioSocketDeviceObserver {
	class := getVZVirtioSocketDeviceObserverClass()
	rv := objc.SendIfResponds[VZVirtioSocketDeviceObserver](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZVirtioSocketDeviceObserver) _initWithConnectionQueueDelegate(connection objectivec.IObject, queue objectivec.IObject, delegate objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithConnection:queue:delegate:"), connection, queue, delegate)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithConnectionQueueDelegate is an exported wrapper for the private method _initWithConnectionQueueDelegate.
func (v VZVirtioSocketDeviceObserver) InitWithConnectionQueueDelegate(connection objectivec.IObject, queue objectivec.IObject, delegate objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithConnection:queue:delegate:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithConnection:queue:delegate:"}
		return nil, err
	}
	return v._initWithConnectionQueueDelegate(connection, queue, delegate), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithConnectionQueueDelegate reports whether the receiver responds to the private selector _initWithConnection:queue:delegate:.
func (v VZVirtioSocketDeviceObserver) CanInitWithConnectionQueueDelegate() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithConnection:queue:delegate:"))
}
