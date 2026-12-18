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

// The class instance for the [MLE5InputPortBinder] class.
var (
	_MLE5InputPortBinderClass     MLE5InputPortBinderClass
	_MLE5InputPortBinderClassOnce sync.Once
)

func getMLE5InputPortBinderClass() MLE5InputPortBinderClass {
	_MLE5InputPortBinderClassOnce.Do(func() {
		_MLE5InputPortBinderClass = MLE5InputPortBinderClass{class: objc.GetClass("MLE5InputPortBinder")}
	})
	return _MLE5InputPortBinderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLE5InputPortBinderClass returns the class object for MLE5InputPortBinder.
func GetMLE5InputPortBinderClass() MLE5InputPortBinderClass {
	return getMLE5InputPortBinderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLE5InputPortBinderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLE5InputPortBinderClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLE5InputPortBinderClass) Alloc() MLE5InputPortBinder {
	rv := objc.SendIfResponds[MLE5InputPortBinder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLE5InputPortBinder._reusableForFeatureValueDirectMode]
//   - [MLE5InputPortBinder.BindMemoryObjectForFeatureValueError]
//   - [MLE5InputPortBinder.BindingMode]
//   - [MLE5InputPortBinder.SetBindingMode]
//   - [MLE5InputPortBinder.CopyFeatureValueError]
//   - [MLE5InputPortBinder.DirectlyBoundFeatureValue]
//   - [MLE5InputPortBinder.SetDirectlyBoundFeatureValue]
//   - [MLE5InputPortBinder.FeatureDescription]
//   - [MLE5InputPortBinder.PixelBufferPool]
//   - [MLE5InputPortBinder.SetPixelBufferPool]
//   - [MLE5InputPortBinder.PortHandle]
//   - [MLE5InputPortBinder.Reset]
//   - [MLE5InputPortBinder.ReusableForFeatureValueWillBindDirectly]
//   - [MLE5InputPortBinder.InitWithPortFeatureDescription]
//   - [MLE5InputPortBinder.DebugDescription]
//   - [MLE5InputPortBinder.Description]
//   - [MLE5InputPortBinder.Hash]
//   - [MLE5InputPortBinder.Superclass]
type MLE5InputPortBinder struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5InputPortBinderFromID constructs a [MLE5InputPortBinder] from an objc.ID.
func MLE5InputPortBinderFromID(id objc.ID) MLE5InputPortBinder {
	return MLE5InputPortBinder{objectivec.Object{ID: id}}
}

// Ensure MLE5InputPortBinder implements IMLE5InputPortBinder.
var _ IMLE5InputPortBinder = MLE5InputPortBinder{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLE5InputPortBinder] class.
//
// # Methods
//
//   - [IMLE5InputPortBinder._reusableForFeatureValueDirectMode]
//   - [IMLE5InputPortBinder.BindMemoryObjectForFeatureValueError]
//   - [IMLE5InputPortBinder.BindingMode]
//   - [IMLE5InputPortBinder.SetBindingMode]
//   - [IMLE5InputPortBinder.CopyFeatureValueError]
//   - [IMLE5InputPortBinder.DirectlyBoundFeatureValue]
//   - [IMLE5InputPortBinder.SetDirectlyBoundFeatureValue]
//   - [IMLE5InputPortBinder.FeatureDescription]
//   - [IMLE5InputPortBinder.PixelBufferPool]
//   - [IMLE5InputPortBinder.SetPixelBufferPool]
//   - [IMLE5InputPortBinder.PortHandle]
//   - [IMLE5InputPortBinder.Reset]
//   - [IMLE5InputPortBinder.ReusableForFeatureValueWillBindDirectly]
//   - [IMLE5InputPortBinder.InitWithPortFeatureDescription]
//   - [IMLE5InputPortBinder.DebugDescription]
//   - [IMLE5InputPortBinder.Description]
//   - [IMLE5InputPortBinder.Hash]
//   - [IMLE5InputPortBinder.Superclass]
type IMLE5InputPortBinder interface {
	objectivec.IObject

	// Topic: Methods

	_reusableForFeatureValueDirectMode(value objectivec.IObject, mode byte) bool
	BindMemoryObjectForFeatureValueError(value objectivec.IObject) (bool, error)
	BindingMode() byte
	SetBindingMode(value byte)
	CopyFeatureValueError(value objectivec.IObject) (bool, error)
	DirectlyBoundFeatureValue() publicapi.IMLFeatureValue
	SetDirectlyBoundFeatureValue(value publicapi.IMLFeatureValue)
	FeatureDescription() publicapi.IMLFeatureDescription
	PixelBufferPool() IMLPixelBufferPool
	SetPixelBufferPool(value IMLPixelBufferPool)
	PortHandle() E5rtIOPortRef
	Reset()
	ReusableForFeatureValueWillBindDirectly(value objectivec.IObject) (bool, bool)
	InitWithPortFeatureDescription(port E5rtIOPortRef, description objectivec.IObject) MLE5InputPortBinder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLE5InputPortBinder) Init() MLE5InputPortBinder {
	rv := objc.SendIfResponds[MLE5InputPortBinder](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLE5InputPortBinder) Autorelease() MLE5InputPortBinder {
	rv := objc.SendIfResponds[MLE5InputPortBinder](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLE5InputPortBinder creates a new MLE5InputPortBinder instance.
func NewMLE5InputPortBinder() MLE5InputPortBinder {
	class := getMLE5InputPortBinderClass()
	rv := objc.SendIfResponds[MLE5InputPortBinder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLE5InputPortBinderWithPortFeatureDescription(port E5rtIOPortRef, description objectivec.IObject) MLE5InputPortBinder {
	instance := getMLE5InputPortBinderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPort:featureDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLE5InputPortBinder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPort:featureDescription:"), port, description)
	return MLE5InputPortBinderFromID(rv)
}

func (m MLE5InputPortBinder) _reusableForFeatureValueDirectMode(value objectivec.IObject, mode byte) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_reusableForFeatureValue:directMode:"), value, mode)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ReusableForFeatureValueDirectMode is an exported wrapper for the private method _reusableForFeatureValueDirectMode.
func (m MLE5InputPortBinder) ReusableForFeatureValueDirectMode(value objectivec.IObject, mode byte) (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_reusableForFeatureValue:directMode:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_reusableForFeatureValue:directMode:"}
		return false, err
	}
	return m._reusableForFeatureValueDirectMode(value, mode), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanReusableForFeatureValueDirectMode reports whether the receiver responds to the private selector _reusableForFeatureValue:directMode:.
func (m MLE5InputPortBinder) CanReusableForFeatureValueDirectMode() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_reusableForFeatureValue:directMode:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) BindMemoryObjectForFeatureValueError(value objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("bindMemoryObjectForFeatureValue:error:"), value, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("bindMemoryObjectForFeatureValue:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) CopyFeatureValueError(value objectivec.IObject) (bool, error) {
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
func (m MLE5InputPortBinder) Reset() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("reset"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) ReusableForFeatureValueWillBindDirectly(value objectivec.IObject) (bool, bool) {
	var directly bool
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("reusableForFeatureValue:willBindDirectly:"), value, unsafe.Pointer(&directly))
	return directly, rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) InitWithPortFeatureDescription(port E5rtIOPortRef, description objectivec.IObject) MLE5InputPortBinder {
	rv := objc.SendIfResponds[MLE5InputPortBinder](m.ID, objc.Sel("initWithPort:featureDescription:"), port, description)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) BindingMode() byte {
	rv := objc.SendIfResponds[byte](m.ID, objc.Sel("bindingMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) SetBindingMode(value byte) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBindingMode:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) DirectlyBoundFeatureValue() publicapi.IMLFeatureValue {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("directlyBoundFeatureValue"))
	return publicapi.MLFeatureValueFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) SetDirectlyBoundFeatureValue(value publicapi.IMLFeatureValue) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDirectlyBoundFeatureValue:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) FeatureDescription() publicapi.IMLFeatureDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureDescription"))
	return publicapi.MLFeatureDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) PixelBufferPool() IMLPixelBufferPool {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("pixelBufferPool"))
	return MLPixelBufferPoolFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) SetPixelBufferPool(value IMLPixelBufferPool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPixelBufferPool:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) PortHandle() E5rtIOPortRef {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("portHandle"))
	return E5rtIOPortRef(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5InputPortBinder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
