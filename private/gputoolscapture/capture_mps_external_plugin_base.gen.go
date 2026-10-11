// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalPluginBase] class.
var (
	_CaptureMPSExternalPluginBaseClass     CaptureMPSExternalPluginBaseClass
	_CaptureMPSExternalPluginBaseClassOnce sync.Once
)

func getCaptureMPSExternalPluginBaseClass() CaptureMPSExternalPluginBaseClass {
	_CaptureMPSExternalPluginBaseClassOnce.Do(func() {
		_CaptureMPSExternalPluginBaseClass = CaptureMPSExternalPluginBaseClass{class: objc.GetClass("CaptureMPSExternalPluginBase")}
	})
	return _CaptureMPSExternalPluginBaseClass
}

// GetCaptureMPSExternalPluginBaseClass returns the class object for CaptureMPSExternalPluginBase.
func GetCaptureMPSExternalPluginBaseClass() CaptureMPSExternalPluginBaseClass {
	return getCaptureMPSExternalPluginBaseClass()
}

type CaptureMPSExternalPluginBaseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalPluginBaseClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalPluginBaseClass) Alloc() CaptureMPSExternalPluginBase {
	rv := objc.SendIfResponds[CaptureMPSExternalPluginBase](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMPSExternalPluginBase.ForwardingTargetForSelector]
//   - [CaptureMPSExternalPluginBase.Device]
//   - [CaptureMPSExternalPluginBase.InitWithBaseObjectCaptureDevice]
type CaptureMPSExternalPluginBase struct {
	objectivec.Object
}

// CaptureMPSExternalPluginBaseFromID constructs a [CaptureMPSExternalPluginBase] from an objc.ID.
func CaptureMPSExternalPluginBaseFromID(id objc.ID) CaptureMPSExternalPluginBase {
	return CaptureMPSExternalPluginBase{objectivec.Object{ID: id}}
}

// Ensure CaptureMPSExternalPluginBase implements ICaptureMPSExternalPluginBase.
var _ ICaptureMPSExternalPluginBase = CaptureMPSExternalPluginBase{}

// An interface definition for the [CaptureMPSExternalPluginBase] class.
//
// # Methods
//
//   - [ICaptureMPSExternalPluginBase.ForwardingTargetForSelector]
//   - [ICaptureMPSExternalPluginBase.Device]
//   - [ICaptureMPSExternalPluginBase.InitWithBaseObjectCaptureDevice]
type ICaptureMPSExternalPluginBase interface {
	objectivec.IObject

	// Topic: Methods

	ForwardingTargetForSelector(selector objc.SEL) objectivec.IObject
	Device() objectivec.IObject
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalPluginBase
}

// Init initializes the instance.
func (c CaptureMPSExternalPluginBase) Init() CaptureMPSExternalPluginBase {
	rv := objc.SendIfResponds[CaptureMPSExternalPluginBase](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalPluginBase) Autorelease() CaptureMPSExternalPluginBase {
	rv := objc.SendIfResponds[CaptureMPSExternalPluginBase](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalPluginBase creates a new CaptureMPSExternalPluginBase instance.
func NewCaptureMPSExternalPluginBase() CaptureMPSExternalPluginBase {
	class := getCaptureMPSExternalPluginBaseClass()
	rv := objc.SendIfResponds[CaptureMPSExternalPluginBase](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalPluginBaseWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalPluginBase {
	instance := getCaptureMPSExternalPluginBaseClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalPluginBaseFromID(rv)
}

func (c CaptureMPSExternalPluginBase) ForwardingTargetForSelector(selector objc.SEL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("forwardingTargetForSelector:"), selector)
	return objectivec.Object{ID: rv}
}
func (c CaptureMPSExternalPluginBase) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMPSExternalPluginBase) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalPluginBase {
	rv := objc.SendIfResponds[CaptureMPSExternalPluginBase](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}
