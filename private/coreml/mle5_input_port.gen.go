// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLE5InputPort] class.
var (
	_MLE5InputPortClass     MLE5InputPortClass
	_MLE5InputPortClassOnce sync.Once
)

func getMLE5InputPortClass() MLE5InputPortClass {
	_MLE5InputPortClassOnce.Do(func() {
		_MLE5InputPortClass = MLE5InputPortClass{class: objc.GetClass("MLE5InputPort")}
	})
	return _MLE5InputPortClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLE5InputPortClass returns the class object for MLE5InputPort.
func GetMLE5InputPortClass() MLE5InputPortClass {
	return getMLE5InputPortClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLE5InputPortClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLE5InputPortClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLE5InputPortClass) Alloc() MLE5InputPort {
	rv := objc.SendIfResponds[MLE5InputPort](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLE5InputPort.Binder]
//   - [MLE5InputPort.SetBinder]
//   - [MLE5InputPort.BoundFeatureDirectly]
//   - [MLE5InputPort.CopyFeatureValueError]
//   - [MLE5InputPort.Name]
//   - [MLE5InputPort.PixelBufferPool]
//   - [MLE5InputPort.SetPixelBufferPool]
//   - [MLE5InputPort.PortHandle]
//   - [MLE5InputPort.PrepareForFeatureValueError]
//   - [MLE5InputPort.Reset]
//   - [MLE5InputPort.ReusableForFeatureValueWillBindDirectly]
//   - [MLE5InputPort.InitWithPortHandleNameFeatureDescription]
//   - [MLE5InputPort.DebugDescription]
//   - [MLE5InputPort.Description]
//   - [MLE5InputPort.Hash]
//   - [MLE5InputPort.Superclass]
type MLE5InputPort struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5InputPortFromID constructs a [MLE5InputPort] from an objc.ID.
func MLE5InputPortFromID(id objc.ID) MLE5InputPort {
	return MLE5InputPort{objectivec.Object{ID: id}}
}

// Ensure MLE5InputPort implements IMLE5InputPort.
var _ IMLE5InputPort = MLE5InputPort{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLE5InputPort] class.
//
// # Methods
//
//   - [IMLE5InputPort.Binder]
//   - [IMLE5InputPort.SetBinder]
//   - [IMLE5InputPort.BoundFeatureDirectly]
//   - [IMLE5InputPort.CopyFeatureValueError]
//   - [IMLE5InputPort.Name]
//   - [IMLE5InputPort.PixelBufferPool]
//   - [IMLE5InputPort.SetPixelBufferPool]
//   - [IMLE5InputPort.PortHandle]
//   - [IMLE5InputPort.PrepareForFeatureValueError]
//   - [IMLE5InputPort.Reset]
//   - [IMLE5InputPort.ReusableForFeatureValueWillBindDirectly]
//   - [IMLE5InputPort.InitWithPortHandleNameFeatureDescription]
//   - [IMLE5InputPort.DebugDescription]
//   - [IMLE5InputPort.Description]
//   - [IMLE5InputPort.Hash]
//   - [IMLE5InputPort.Superclass]
type IMLE5InputPort interface {
	objectivec.IObject

	// Topic: Methods

	Binder() IMLE5InputPortBinder
	SetBinder(value IMLE5InputPortBinder)
	BoundFeatureDirectly() bool
	CopyFeatureValueError(value objectivec.IObject) (bool, error)
	Name() string
	PixelBufferPool() IMLPixelBufferPool
	SetPixelBufferPool(value IMLPixelBufferPool)
	PortHandle() E5rtIOPortRef
	PrepareForFeatureValueError(value objectivec.IObject) (bool, error)
	Reset()
	ReusableForFeatureValueWillBindDirectly(value objectivec.IObject) (bool, bool)
	InitWithPortHandleNameFeatureDescription(handle E5rtIOPortRef, name objectivec.IObject, description objectivec.IObject) MLE5InputPort
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLE5InputPort) Init() MLE5InputPort {
	rv := objc.SendIfResponds[MLE5InputPort](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLE5InputPort) Autorelease() MLE5InputPort {
	rv := objc.SendIfResponds[MLE5InputPort](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLE5InputPort creates a new MLE5InputPort instance.
func NewMLE5InputPort() MLE5InputPort {
	class := getMLE5InputPortClass()
	rv := objc.SendIfResponds[MLE5InputPort](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLE5InputPortWithPortHandleNameFeatureDescription(handle E5rtIOPortRef, name objectivec.IObject, description objectivec.IObject) MLE5InputPort {
	instance := getMLE5InputPortClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPortHandle:name:featureDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLE5InputPort{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPortHandle:name:featureDescription:"), handle, name, description)
	return MLE5InputPortFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) CopyFeatureValueError(value objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("copyFeatureValue:error:"), value, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("copyFeatureValue:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) PrepareForFeatureValueError(value objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("prepareForFeatureValue:error:"), value, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("prepareForFeatureValue:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) Reset() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("reset"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) ReusableForFeatureValueWillBindDirectly(value objectivec.IObject) (bool, bool) {
	var directly bool
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("reusableForFeatureValue:willBindDirectly:"), value, unsafe.Pointer(&directly))
	return directly, rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) InitWithPortHandleNameFeatureDescription(handle E5rtIOPortRef, name objectivec.IObject, description objectivec.IObject) MLE5InputPort {
	rv := objc.SendIfResponds[MLE5InputPort](m.ID, objc.Sel("initWithPortHandle:name:featureDescription:"), handle, name, description)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) Binder() IMLE5InputPortBinder {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("binder"))
	return MLE5InputPortBinderFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) SetBinder(value IMLE5InputPortBinder) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBinder:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) BoundFeatureDirectly() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("boundFeatureDirectly"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) Name() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) PixelBufferPool() IMLPixelBufferPool {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("pixelBufferPool"))
	return MLPixelBufferPoolFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) SetPixelBufferPool(value IMLPixelBufferPool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPixelBufferPool:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) PortHandle() E5rtIOPortRef {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("portHandle"))
	return E5rtIOPortRef(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPort) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
