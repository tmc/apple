// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLE5OutputPort] class.
var (
	_MLE5OutputPortClass     MLE5OutputPortClass
	_MLE5OutputPortClassOnce sync.Once
)

func getMLE5OutputPortClass() MLE5OutputPortClass {
	_MLE5OutputPortClassOnce.Do(func() {
		_MLE5OutputPortClass = MLE5OutputPortClass{class: objc.GetClass("MLE5OutputPort")}
	})
	return _MLE5OutputPortClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLE5OutputPortClass returns the class object for MLE5OutputPort.
func GetMLE5OutputPortClass() MLE5OutputPortClass {
	return getMLE5OutputPortClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLE5OutputPortClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLE5OutputPortClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLE5OutputPortClass) Alloc() MLE5OutputPort {
	rv := objc.SendIfResponds[MLE5OutputPort](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLE5OutputPort.Binder]
//   - [MLE5OutputPort.SetBinder]
//   - [MLE5OutputPort.BoundFeatureDirectly]
//   - [MLE5OutputPort.FeatureDescription]
//   - [MLE5OutputPort.FeatureValue]
//   - [MLE5OutputPort.Name]
//   - [MLE5OutputPort.OutputBackingWasDirectlyBound]
//   - [MLE5OutputPort.PixelBufferPool]
//   - [MLE5OutputPort.SetPixelBufferPool]
//   - [MLE5OutputPort.PortHandle]
//   - [MLE5OutputPort.PrepareWithOptionsError]
//   - [MLE5OutputPort.Reset]
//   - [MLE5OutputPort.ReusableForOutputBackingWillBindDirectly]
//   - [MLE5OutputPort.InitWithPortHandleNameFeatureDescription]
//   - [MLE5OutputPort.DebugDescription]
//   - [MLE5OutputPort.Description]
//   - [MLE5OutputPort.Hash]
//   - [MLE5OutputPort.Superclass]
type MLE5OutputPort struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5OutputPortFromID constructs a [MLE5OutputPort] from an objc.ID.
func MLE5OutputPortFromID(id objc.ID) MLE5OutputPort {
	return MLE5OutputPort{objectivec.Object{ID: id}}
}

// Ensure MLE5OutputPort implements IMLE5OutputPort.
var _ IMLE5OutputPort = MLE5OutputPort{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLE5OutputPort] class.
//
// # Methods
//
//   - [IMLE5OutputPort.Binder]
//   - [IMLE5OutputPort.SetBinder]
//   - [IMLE5OutputPort.BoundFeatureDirectly]
//   - [IMLE5OutputPort.FeatureDescription]
//   - [IMLE5OutputPort.FeatureValue]
//   - [IMLE5OutputPort.Name]
//   - [IMLE5OutputPort.OutputBackingWasDirectlyBound]
//   - [IMLE5OutputPort.PixelBufferPool]
//   - [IMLE5OutputPort.SetPixelBufferPool]
//   - [IMLE5OutputPort.PortHandle]
//   - [IMLE5OutputPort.PrepareWithOptionsError]
//   - [IMLE5OutputPort.Reset]
//   - [IMLE5OutputPort.ReusableForOutputBackingWillBindDirectly]
//   - [IMLE5OutputPort.InitWithPortHandleNameFeatureDescription]
//   - [IMLE5OutputPort.DebugDescription]
//   - [IMLE5OutputPort.Description]
//   - [IMLE5OutputPort.Hash]
//   - [IMLE5OutputPort.Superclass]
type IMLE5OutputPort interface {
	objectivec.IObject

	// Topic: Methods

	Binder() IMLE5OutputPortBinder
	SetBinder(value IMLE5OutputPortBinder)
	BoundFeatureDirectly() bool
	FeatureDescription() publicapi.IMLFeatureDescription
	FeatureValue() publicapi.IMLFeatureValue
	Name() string
	OutputBackingWasDirectlyBound() bool
	PixelBufferPool() IMLPixelBufferPool
	SetPixelBufferPool(value IMLPixelBufferPool)
	PortHandle() E5rtIOPortRef
	PrepareWithOptionsError(options objectivec.IObject) (bool, error)
	Reset()
	ReusableForOutputBackingWillBindDirectly(backing objectivec.IObject) (bool, bool)
	InitWithPortHandleNameFeatureDescription(handle E5rtIOPortRef, name objectivec.IObject, description objectivec.IObject) MLE5OutputPort
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLE5OutputPort) Init() MLE5OutputPort {
	rv := objc.SendIfResponds[MLE5OutputPort](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLE5OutputPort) Autorelease() MLE5OutputPort {
	rv := objc.SendIfResponds[MLE5OutputPort](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLE5OutputPort creates a new MLE5OutputPort instance.
func NewMLE5OutputPort() MLE5OutputPort {
	class := getMLE5OutputPortClass()
	rv := objc.SendIfResponds[MLE5OutputPort](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLE5OutputPortWithPortHandleNameFeatureDescription(handle E5rtIOPortRef, name objectivec.IObject, description objectivec.IObject) MLE5OutputPort {
	instance := getMLE5OutputPortClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPortHandle:name:featureDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLE5OutputPort{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPortHandle:name:featureDescription:"), handle, name, description)
	return MLE5OutputPortFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) PrepareWithOptionsError(options objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("prepareWithOptions:error:"), options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("prepareWithOptions:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) Reset() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("reset"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) ReusableForOutputBackingWillBindDirectly(backing objectivec.IObject) (bool, bool) {
	var directly bool
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("reusableForOutputBacking:willBindDirectly:"), backing, unsafe.Pointer(&directly))
	return directly, rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) InitWithPortHandleNameFeatureDescription(handle E5rtIOPortRef, name objectivec.IObject, description objectivec.IObject) MLE5OutputPort {
	rv := objc.SendIfResponds[MLE5OutputPort](m.ID, objc.Sel("initWithPortHandle:name:featureDescription:"), handle, name, description)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) Binder() IMLE5OutputPortBinder {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("binder"))
	return MLE5OutputPortBinderFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) SetBinder(value IMLE5OutputPortBinder) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBinder:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) BoundFeatureDirectly() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("boundFeatureDirectly"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) FeatureDescription() publicapi.IMLFeatureDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureDescription"))
	return publicapi.MLFeatureDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) FeatureValue() publicapi.IMLFeatureValue {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureValue"))
	return publicapi.MLFeatureValueFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) Name() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) OutputBackingWasDirectlyBound() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("outputBackingWasDirectlyBound"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) PixelBufferPool() IMLPixelBufferPool {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("pixelBufferPool"))
	return MLPixelBufferPoolFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) SetPixelBufferPool(value IMLPixelBufferPool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPixelBufferPool:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) PortHandle() E5rtIOPortRef {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("portHandle"))
	return E5rtIOPortRef(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPort) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
