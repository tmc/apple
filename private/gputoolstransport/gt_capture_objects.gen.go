// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureObjects] class.
var (
	_GTCaptureObjectsClass     GTCaptureObjectsClass
	_GTCaptureObjectsClassOnce sync.Once
)

func getGTCaptureObjectsClass() GTCaptureObjectsClass {
	_GTCaptureObjectsClassOnce.Do(func() {
		_GTCaptureObjectsClass = GTCaptureObjectsClass{class: objc.GetClass("GTCaptureObjects")}
	})
	return _GTCaptureObjectsClass
}

// GetGTCaptureObjectsClass returns the class object for GTCaptureObjects.
func GetGTCaptureObjectsClass() GTCaptureObjectsClass {
	return getGTCaptureObjectsClass()
}

type GTCaptureObjectsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureObjectsClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureObjectsClass) Alloc() GTCaptureObjects {
	rv := objc.SendIfResponds[GTCaptureObjects](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureObjects.CaptureScopes]
//   - [GTCaptureObjects.SetCaptureScopes]
//   - [GTCaptureObjects.CommandQueues]
//   - [GTCaptureObjects.SetCommandQueues]
//   - [GTCaptureObjects.Devices]
//   - [GTCaptureObjects.SetDevices]
//   - [GTCaptureObjects.EncodeWithCoder]
//   - [GTCaptureObjects.MetalLayers]
//   - [GTCaptureObjects.SetMetalLayers]
//   - [GTCaptureObjects.InitWithCoder]
type GTCaptureObjects struct {
	objectivec.Object
}

// GTCaptureObjectsFromID constructs a [GTCaptureObjects] from an objc.ID.
func GTCaptureObjectsFromID(id objc.ID) GTCaptureObjects {
	return GTCaptureObjects{objectivec.Object{ID: id}}
}

// Ensure GTCaptureObjects implements IGTCaptureObjects.
var _ IGTCaptureObjects = GTCaptureObjects{}

// An interface definition for the [GTCaptureObjects] class.
//
// # Methods
//
//   - [IGTCaptureObjects.CaptureScopes]
//   - [IGTCaptureObjects.SetCaptureScopes]
//   - [IGTCaptureObjects.CommandQueues]
//   - [IGTCaptureObjects.SetCommandQueues]
//   - [IGTCaptureObjects.Devices]
//   - [IGTCaptureObjects.SetDevices]
//   - [IGTCaptureObjects.EncodeWithCoder]
//   - [IGTCaptureObjects.MetalLayers]
//   - [IGTCaptureObjects.SetMetalLayers]
//   - [IGTCaptureObjects.InitWithCoder]
type IGTCaptureObjects interface {
	objectivec.IObject

	// Topic: Methods

	CaptureScopes() foundation.INSArray
	SetCaptureScopes(value foundation.INSArray)
	CommandQueues() foundation.INSArray
	SetCommandQueues(value foundation.INSArray)
	Devices() foundation.INSArray
	SetDevices(value foundation.INSArray)
	EncodeWithCoder(coder foundation.INSCoder)
	MetalLayers() foundation.INSArray
	SetMetalLayers(value foundation.INSArray)
	InitWithCoder(coder foundation.INSCoder) GTCaptureObjects
}

// Init initializes the instance.
func (g GTCaptureObjects) Init() GTCaptureObjects {
	rv := objc.SendIfResponds[GTCaptureObjects](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureObjects) Autorelease() GTCaptureObjects {
	rv := objc.SendIfResponds[GTCaptureObjects](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureObjects creates a new GTCaptureObjects instance.
func NewGTCaptureObjects() GTCaptureObjects {
	class := getGTCaptureObjectsClass()
	rv := objc.SendIfResponds[GTCaptureObjects](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureObjectsWithCoder(coder objectivec.IObject) GTCaptureObjects {
	instance := getGTCaptureObjectsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureObjects{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureObjectsFromID(rv)
}

func (g GTCaptureObjects) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCaptureObjects) InitWithCoder(coder foundation.INSCoder) GTCaptureObjects {
	rv := objc.SendIfResponds[GTCaptureObjects](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCaptureObjectsClass GTCaptureObjectsClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCaptureObjectsClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCaptureObjects) CaptureScopes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("captureScopes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTCaptureObjects) SetCaptureScopes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCaptureScopes:"), value)
}
func (g GTCaptureObjects) CommandQueues() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("commandQueues"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTCaptureObjects) SetCommandQueues(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCommandQueues:"), value)
}
func (g GTCaptureObjects) Devices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("devices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTCaptureObjects) SetDevices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDevices:"), value)
}
func (g GTCaptureObjects) MetalLayers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("metalLayers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTCaptureObjects) SetMetalLayers(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMetalLayers:"), value)
}
