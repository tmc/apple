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

// The class instance for the [MLE5OutputPortBinder] class.
var (
	_MLE5OutputPortBinderClass     MLE5OutputPortBinderClass
	_MLE5OutputPortBinderClassOnce sync.Once
)

func getMLE5OutputPortBinderClass() MLE5OutputPortBinderClass {
	_MLE5OutputPortBinderClassOnce.Do(func() {
		_MLE5OutputPortBinderClass = MLE5OutputPortBinderClass{class: objc.GetClass("MLE5OutputPortBinder")}
	})
	return _MLE5OutputPortBinderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLE5OutputPortBinderClass returns the class object for MLE5OutputPortBinder.
func GetMLE5OutputPortBinderClass() MLE5OutputPortBinderClass {
	return getMLE5OutputPortBinderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLE5OutputPortBinderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLE5OutputPortBinderClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLE5OutputPortBinderClass) Alloc() MLE5OutputPortBinder {
	rv := objc.SendIfResponds[MLE5OutputPortBinder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLE5OutputPortBinder._copyOutputFromPortToOutputBackingFeatureDescriptionError]
//   - [MLE5OutputPortBinder._directModeForOutputBackingError]
//   - [MLE5OutputPortBinder._directlyBindOutputBackingError]
//   - [MLE5OutputPortBinder._makeFeatureValueAndReturnError]
//   - [MLE5OutputPortBinder._makeFeatureValueFromOutputBackingError]
//   - [MLE5OutputPortBinder._makeFeatureValueFromPortFeatureDescriptionError]
//   - [MLE5OutputPortBinder._outputModeForOutputBackingError]
//   - [MLE5OutputPortBinder._reusableForCopyBoundOutputBacking]
//   - [MLE5OutputPortBinder._reusableForDirectlyBoundOutputBacking]
//   - [MLE5OutputPortBinder.BindAndReturnError]
//   - [MLE5OutputPortBinder.BoundFeatureDirectly]
//   - [MLE5OutputPortBinder.SetBoundFeatureDirectly]
//   - [MLE5OutputPortBinder.FeatureDescription]
//   - [MLE5OutputPortBinder.FeatureValue]
//   - [MLE5OutputPortBinder.OutputBacking]
//   - [MLE5OutputPortBinder.SetOutputBacking]
//   - [MLE5OutputPortBinder.OutputBackingWasDirectlyBound]
//   - [MLE5OutputPortBinder.SetOutputBackingWasDirectlyBound]
//   - [MLE5OutputPortBinder.PixelBufferPool]
//   - [MLE5OutputPortBinder.SetPixelBufferPool]
//   - [MLE5OutputPortBinder.PortHandle]
//   - [MLE5OutputPortBinder.Reset]
//   - [MLE5OutputPortBinder.ReusableForOutputBackingWillBindDirectly]
//   - [MLE5OutputPortBinder.SerialQueue]
//   - [MLE5OutputPortBinder.InitWithPortFeatureDescription]
//   - [MLE5OutputPortBinder.DebugDescription]
//   - [MLE5OutputPortBinder.Description]
//   - [MLE5OutputPortBinder.Hash]
//   - [MLE5OutputPortBinder.Superclass]
type MLE5OutputPortBinder struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5OutputPortBinderFromID constructs a [MLE5OutputPortBinder] from an objc.ID.
func MLE5OutputPortBinderFromID(id objc.ID) MLE5OutputPortBinder {
	return MLE5OutputPortBinder{objectivec.Object{ID: id}}
}

// Ensure MLE5OutputPortBinder implements IMLE5OutputPortBinder.
var _ IMLE5OutputPortBinder = MLE5OutputPortBinder{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLE5OutputPortBinder] class.
//
// # Methods
//
//   - [IMLE5OutputPortBinder._copyOutputFromPortToOutputBackingFeatureDescriptionError]
//   - [IMLE5OutputPortBinder._directModeForOutputBackingError]
//   - [IMLE5OutputPortBinder._directlyBindOutputBackingError]
//   - [IMLE5OutputPortBinder._makeFeatureValueAndReturnError]
//   - [IMLE5OutputPortBinder._makeFeatureValueFromOutputBackingError]
//   - [IMLE5OutputPortBinder._makeFeatureValueFromPortFeatureDescriptionError]
//   - [IMLE5OutputPortBinder._outputModeForOutputBackingError]
//   - [IMLE5OutputPortBinder._reusableForCopyBoundOutputBacking]
//   - [IMLE5OutputPortBinder._reusableForDirectlyBoundOutputBacking]
//   - [IMLE5OutputPortBinder.BindAndReturnError]
//   - [IMLE5OutputPortBinder.BoundFeatureDirectly]
//   - [IMLE5OutputPortBinder.SetBoundFeatureDirectly]
//   - [IMLE5OutputPortBinder.FeatureDescription]
//   - [IMLE5OutputPortBinder.FeatureValue]
//   - [IMLE5OutputPortBinder.OutputBacking]
//   - [IMLE5OutputPortBinder.SetOutputBacking]
//   - [IMLE5OutputPortBinder.OutputBackingWasDirectlyBound]
//   - [IMLE5OutputPortBinder.SetOutputBackingWasDirectlyBound]
//   - [IMLE5OutputPortBinder.PixelBufferPool]
//   - [IMLE5OutputPortBinder.SetPixelBufferPool]
//   - [IMLE5OutputPortBinder.PortHandle]
//   - [IMLE5OutputPortBinder.Reset]
//   - [IMLE5OutputPortBinder.ReusableForOutputBackingWillBindDirectly]
//   - [IMLE5OutputPortBinder.SerialQueue]
//   - [IMLE5OutputPortBinder.InitWithPortFeatureDescription]
//   - [IMLE5OutputPortBinder.DebugDescription]
//   - [IMLE5OutputPortBinder.Description]
//   - [IMLE5OutputPortBinder.Hash]
//   - [IMLE5OutputPortBinder.Superclass]
type IMLE5OutputPortBinder interface {
	objectivec.IObject

	// Topic: Methods

	_copyOutputFromPortToOutputBackingFeatureDescriptionError(port E5rtIOPortRef, backing objectivec.IObject, description objectivec.IObject) (bool, error)
	_directModeForOutputBackingError(backing objectivec.IObject) (byte, error)
	_directlyBindOutputBackingError(backing objectivec.IObject) (bool, error)
	_makeFeatureValueAndReturnError() (objectivec.IObject, error)
	_makeFeatureValueFromOutputBackingError(backing objectivec.IObject) (objectivec.IObject, error)
	_makeFeatureValueFromPortFeatureDescriptionError(port E5rtIOPortRef, description objectivec.IObject) (objectivec.IObject, error)
	_outputModeForOutputBackingError(backing objectivec.IObject) (int64, error)
	_reusableForCopyBoundOutputBacking() bool
	_reusableForDirectlyBoundOutputBacking(backing objectivec.IObject) bool
	BindAndReturnError() (bool, error)
	BoundFeatureDirectly() bool
	SetBoundFeatureDirectly(value bool)
	FeatureDescription() publicapi.IMLFeatureDescription
	FeatureValue() publicapi.IMLFeatureValue
	OutputBacking() objectivec.IObject
	SetOutputBacking(value objectivec.IObject)
	OutputBackingWasDirectlyBound() bool
	SetOutputBackingWasDirectlyBound(value bool)
	PixelBufferPool() IMLPixelBufferPool
	SetPixelBufferPool(value IMLPixelBufferPool)
	PortHandle() E5rtIOPortRef
	Reset()
	ReusableForOutputBackingWillBindDirectly(backing objectivec.IObject) (bool, bool)
	SerialQueue() objectivec.Object
	InitWithPortFeatureDescription(port E5rtIOPortRef, description objectivec.IObject) MLE5OutputPortBinder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLE5OutputPortBinder) Init() MLE5OutputPortBinder {
	rv := objc.SendIfResponds[MLE5OutputPortBinder](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLE5OutputPortBinder) Autorelease() MLE5OutputPortBinder {
	rv := objc.SendIfResponds[MLE5OutputPortBinder](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLE5OutputPortBinder creates a new MLE5OutputPortBinder instance.
func NewMLE5OutputPortBinder() MLE5OutputPortBinder {
	class := getMLE5OutputPortBinderClass()
	rv := objc.SendIfResponds[MLE5OutputPortBinder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLE5OutputPortBinderWithPortFeatureDescription(port E5rtIOPortRef, description objectivec.IObject) MLE5OutputPortBinder {
	instance := getMLE5OutputPortBinderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPort:featureDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLE5OutputPortBinder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPort:featureDescription:"), port, description)
	return MLE5OutputPortBinderFromID(rv)
}

func (m MLE5OutputPortBinder) _copyOutputFromPortToOutputBackingFeatureDescriptionError(port E5rtIOPortRef, backing objectivec.IObject, description objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_copyOutputFromPort:toOutputBacking:featureDescription:error:"), port, backing, description, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_copyOutputFromPort:toOutputBacking:featureDescription:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// CopyOutputFromPortToOutputBackingFeatureDescriptionError is an exported wrapper for the private method _copyOutputFromPortToOutputBackingFeatureDescriptionError.
func (m MLE5OutputPortBinder) CopyOutputFromPortToOutputBackingFeatureDescriptionError(port E5rtIOPortRef, backing objectivec.IObject, description objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_copyOutputFromPort:toOutputBacking:featureDescription:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_copyOutputFromPort:toOutputBacking:featureDescription:error:"}
		return false, err
	}
	return m._copyOutputFromPortToOutputBackingFeatureDescriptionError(port, backing, description)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCopyOutputFromPortToOutputBackingFeatureDescriptionError reports whether the receiver responds to the private selector _copyOutputFromPort:toOutputBacking:featureDescription:error:.
func (m MLE5OutputPortBinder) CanCopyOutputFromPortToOutputBackingFeatureDescriptionError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_copyOutputFromPort:toOutputBacking:featureDescription:error:"))
}
func (m MLE5OutputPortBinder) _directModeForOutputBackingError(backing objectivec.IObject) (byte, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[byte](m.ID, objc.Sel("_directModeForOutputBacking:error:"), backing, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// DirectModeForOutputBackingError is an exported wrapper for the private method _directModeForOutputBackingError.
func (m MLE5OutputPortBinder) DirectModeForOutputBackingError(backing objectivec.IObject) (byte, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_directModeForOutputBacking:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_directModeForOutputBacking:error:"}
		return 0, err
	}
	return m._directModeForOutputBackingError(backing)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDirectModeForOutputBackingError reports whether the receiver responds to the private selector _directModeForOutputBacking:error:.
func (m MLE5OutputPortBinder) CanDirectModeForOutputBackingError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_directModeForOutputBacking:error:"))
}
func (m MLE5OutputPortBinder) _directlyBindOutputBackingError(backing objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_directlyBindOutputBacking:error:"), backing, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_directlyBindOutputBacking:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// DirectlyBindOutputBackingError is an exported wrapper for the private method _directlyBindOutputBackingError.
func (m MLE5OutputPortBinder) DirectlyBindOutputBackingError(backing objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_directlyBindOutputBacking:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_directlyBindOutputBacking:error:"}
		return false, err
	}
	return m._directlyBindOutputBackingError(backing)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDirectlyBindOutputBackingError reports whether the receiver responds to the private selector _directlyBindOutputBacking:error:.
func (m MLE5OutputPortBinder) CanDirectlyBindOutputBackingError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_directlyBindOutputBacking:error:"))
}
func (m MLE5OutputPortBinder) _makeFeatureValueAndReturnError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_makeFeatureValueAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// MakeFeatureValueAndReturnError is an exported wrapper for the private method _makeFeatureValueAndReturnError.
func (m MLE5OutputPortBinder) MakeFeatureValueAndReturnError() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_makeFeatureValueAndReturnError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_makeFeatureValueAndReturnError:"}
		return nil, err
	}
	return m._makeFeatureValueAndReturnError()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMakeFeatureValueAndReturnError reports whether the receiver responds to the private selector _makeFeatureValueAndReturnError:.
func (m MLE5OutputPortBinder) CanMakeFeatureValueAndReturnError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_makeFeatureValueAndReturnError:"))
}
func (m MLE5OutputPortBinder) _makeFeatureValueFromOutputBackingError(backing objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_makeFeatureValueFromOutputBacking:error:"), backing, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// MakeFeatureValueFromOutputBackingError is an exported wrapper for the private method _makeFeatureValueFromOutputBackingError.
func (m MLE5OutputPortBinder) MakeFeatureValueFromOutputBackingError(backing objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_makeFeatureValueFromOutputBacking:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_makeFeatureValueFromOutputBacking:error:"}
		return nil, err
	}
	return m._makeFeatureValueFromOutputBackingError(backing)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMakeFeatureValueFromOutputBackingError reports whether the receiver responds to the private selector _makeFeatureValueFromOutputBacking:error:.
func (m MLE5OutputPortBinder) CanMakeFeatureValueFromOutputBackingError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_makeFeatureValueFromOutputBacking:error:"))
}
func (m MLE5OutputPortBinder) _makeFeatureValueFromPortFeatureDescriptionError(port E5rtIOPortRef, description objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_makeFeatureValueFromPort:featureDescription:error:"), port, description, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// MakeFeatureValueFromPortFeatureDescriptionError is an exported wrapper for the private method _makeFeatureValueFromPortFeatureDescriptionError.
func (m MLE5OutputPortBinder) MakeFeatureValueFromPortFeatureDescriptionError(port E5rtIOPortRef, description objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_makeFeatureValueFromPort:featureDescription:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_makeFeatureValueFromPort:featureDescription:error:"}
		return nil, err
	}
	return m._makeFeatureValueFromPortFeatureDescriptionError(port, description)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMakeFeatureValueFromPortFeatureDescriptionError reports whether the receiver responds to the private selector _makeFeatureValueFromPort:featureDescription:error:.
func (m MLE5OutputPortBinder) CanMakeFeatureValueFromPortFeatureDescriptionError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_makeFeatureValueFromPort:featureDescription:error:"))
}
func (m MLE5OutputPortBinder) _outputModeForOutputBackingError(backing objectivec.IObject) (int64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("_outputModeForOutputBacking:error:"), backing, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// OutputModeForOutputBackingError is an exported wrapper for the private method _outputModeForOutputBackingError.
func (m MLE5OutputPortBinder) OutputModeForOutputBackingError(backing objectivec.IObject) (int64, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_outputModeForOutputBacking:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_outputModeForOutputBacking:error:"}
		return 0, err
	}
	return m._outputModeForOutputBackingError(backing)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanOutputModeForOutputBackingError reports whether the receiver responds to the private selector _outputModeForOutputBacking:error:.
func (m MLE5OutputPortBinder) CanOutputModeForOutputBackingError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_outputModeForOutputBacking:error:"))
}
func (m MLE5OutputPortBinder) _reusableForCopyBoundOutputBacking() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_reusableForCopyBoundOutputBacking"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ReusableForCopyBoundOutputBacking is an exported wrapper for the private method _reusableForCopyBoundOutputBacking.
func (m MLE5OutputPortBinder) ReusableForCopyBoundOutputBacking() (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_reusableForCopyBoundOutputBacking")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_reusableForCopyBoundOutputBacking"}
		return false, err
	}
	return m._reusableForCopyBoundOutputBacking(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanReusableForCopyBoundOutputBacking reports whether the receiver responds to the private selector _reusableForCopyBoundOutputBacking.
func (m MLE5OutputPortBinder) CanReusableForCopyBoundOutputBacking() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_reusableForCopyBoundOutputBacking"))
}
func (m MLE5OutputPortBinder) _reusableForDirectlyBoundOutputBacking(backing objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_reusableForDirectlyBoundOutputBacking:"), backing)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ReusableForDirectlyBoundOutputBacking is an exported wrapper for the private method _reusableForDirectlyBoundOutputBacking.
func (m MLE5OutputPortBinder) ReusableForDirectlyBoundOutputBacking(backing objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_reusableForDirectlyBoundOutputBacking:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_reusableForDirectlyBoundOutputBacking:"}
		return false, err
	}
	return m._reusableForDirectlyBoundOutputBacking(backing), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanReusableForDirectlyBoundOutputBacking reports whether the receiver responds to the private selector _reusableForDirectlyBoundOutputBacking:.
func (m MLE5OutputPortBinder) CanReusableForDirectlyBoundOutputBacking() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_reusableForDirectlyBoundOutputBacking:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) BindAndReturnError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("bindAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("bindAndReturnError: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) Reset() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("reset"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) ReusableForOutputBackingWillBindDirectly(backing objectivec.IObject) (bool, bool) {
	var directly bool
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("reusableForOutputBacking:willBindDirectly:"), backing, unsafe.Pointer(&directly))
	return directly, rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) InitWithPortFeatureDescription(port E5rtIOPortRef, description objectivec.IObject) MLE5OutputPortBinder {
	rv := objc.SendIfResponds[MLE5OutputPortBinder](m.ID, objc.Sel("initWithPort:featureDescription:"), port, description)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) BoundFeatureDirectly() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("boundFeatureDirectly"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) SetBoundFeatureDirectly(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBoundFeatureDirectly:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) FeatureDescription() publicapi.IMLFeatureDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureDescription"))
	return publicapi.MLFeatureDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) FeatureValue() publicapi.IMLFeatureValue {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureValue"))
	return publicapi.MLFeatureValueFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) OutputBacking() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputBacking"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) SetOutputBacking(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setOutputBacking:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) OutputBackingWasDirectlyBound() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("outputBackingWasDirectlyBound"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) SetOutputBackingWasDirectlyBound(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setOutputBackingWasDirectlyBound:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) PixelBufferPool() IMLPixelBufferPool {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("pixelBufferPool"))
	return MLPixelBufferPoolFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) SetPixelBufferPool(value IMLPixelBufferPool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPixelBufferPool:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) PortHandle() E5rtIOPortRef {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("portHandle"))
	return E5rtIOPortRef(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) SerialQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("serialQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5OutputPortBinder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
