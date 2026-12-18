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

// The class instance for the [InternalCustomTileLike] class.
var (
	_InternalCustomTileLikeClass     InternalCustomTileLikeClass
	_InternalCustomTileLikeClassOnce sync.Once
)

func getInternalCustomTileLikeClass() InternalCustomTileLikeClass {
	_InternalCustomTileLikeClassOnce.Do(func() {
		_InternalCustomTileLikeClass = InternalCustomTileLikeClass{class: objc.GetClass("InternalCustomTileLike")}
	})
	return _InternalCustomTileLikeClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetInternalCustomTileLikeClass returns the class object for InternalCustomTileLike.
func GetInternalCustomTileLikeClass() InternalCustomTileLikeClass {
	return getInternalCustomTileLikeClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type InternalCustomTileLikeClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ic InternalCustomTileLikeClass) Class() objc.Class {
	return ic.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ic InternalCustomTileLikeClass) Alloc() InternalCustomTileLike {
	rv := objc.SendIfResponds[InternalCustomTileLike](objc.ID(ic.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [InternalCustomTileLike.EvaluateOnCPUWithInputsOutputsError]
//   - [InternalCustomTileLike.InputRank]
//   - [InternalCustomTileLike.OutputShapesForInputShapesError]
//   - [InternalCustomTileLike.SetWeightDataError]
//   - [InternalCustomTileLike.InitWithParameterDictionaryError]
type InternalCustomTileLike struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InternalCustomTileLikeFromID constructs a [InternalCustomTileLike] from an objc.ID.
func InternalCustomTileLikeFromID(id objc.ID) InternalCustomTileLike {
	return InternalCustomTileLike{objectivec.Object{ID: id}}
}

// Ensure InternalCustomTileLike implements IInternalCustomTileLike.
var _ IInternalCustomTileLike = InternalCustomTileLike{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [InternalCustomTileLike] class.
//
// # Methods
//
//   - [IInternalCustomTileLike.EvaluateOnCPUWithInputsOutputsError]
//   - [IInternalCustomTileLike.InputRank]
//   - [IInternalCustomTileLike.OutputShapesForInputShapesError]
//   - [IInternalCustomTileLike.SetWeightDataError]
//   - [IInternalCustomTileLike.InitWithParameterDictionaryError]
type IInternalCustomTileLike interface {
	objectivec.IObject

	// Topic: Methods

	EvaluateOnCPUWithInputsOutputsError(inputs objectivec.IObject, outputs objectivec.IObject) (bool, error)
	InputRank() uint64
	OutputShapesForInputShapesError(shapes objectivec.IObject) (objectivec.IObject, error)
	SetWeightDataError(data objectivec.IObject) (bool, error)
	InitWithParameterDictionaryError(dictionary objectivec.IObject) (InternalCustomTileLike, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (i InternalCustomTileLike) Init() InternalCustomTileLike {
	rv := objc.SendIfResponds[InternalCustomTileLike](i.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (i InternalCustomTileLike) Autorelease() InternalCustomTileLike {
	rv := objc.SendIfResponds[InternalCustomTileLike](i.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewInternalCustomTileLike creates a new InternalCustomTileLike instance.
func NewInternalCustomTileLike() InternalCustomTileLike {
	class := getInternalCustomTileLikeClass()
	rv := objc.SendIfResponds[InternalCustomTileLike](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewInternalCustomTileLikeWithParameterDictionaryError(dictionary objectivec.IObject) (InternalCustomTileLike, error) {
	var errorPtr objc.ID
	instance := getInternalCustomTileLikeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameterDictionary:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return InternalCustomTileLike{}, &objc.UnrecognizedSelectorError{Selector: "initWithParameterDictionary:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameterDictionary:error:"), dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return InternalCustomTileLike{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return InternalCustomTileLike{}, objc.ErrInitFailed
	}
	return InternalCustomTileLikeFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (i InternalCustomTileLike) EvaluateOnCPUWithInputsOutputsError(inputs objectivec.IObject, outputs objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](i.ID, objc.Sel("evaluateOnCPUWithInputs:outputs:error:"), inputs, outputs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("evaluateOnCPUWithInputs:outputs:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (i InternalCustomTileLike) OutputShapesForInputShapesError(shapes objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](i.ID, objc.Sel("outputShapesForInputShapes:error:"), shapes, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (i InternalCustomTileLike) SetWeightDataError(data objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](i.ID, objc.Sel("setWeightData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setWeightData:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (i InternalCustomTileLike) InitWithParameterDictionaryError(dictionary objectivec.IObject) (InternalCustomTileLike, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](i.ID, objc.Sel("initWithParameterDictionary:error:"), dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return InternalCustomTileLike{}, foundation.NSErrorFrom(errorPtr)
	}
	return InternalCustomTileLikeFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (i InternalCustomTileLike) InputRank() uint64 {
	rv := objc.SendIfResponds[uint64](i.ID, objc.Sel("inputRank"))
	return rv
}
