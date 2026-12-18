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

// The class instance for the [InternalCustomGatherTree] class.
var (
	_InternalCustomGatherTreeClass     InternalCustomGatherTreeClass
	_InternalCustomGatherTreeClassOnce sync.Once
)

func getInternalCustomGatherTreeClass() InternalCustomGatherTreeClass {
	_InternalCustomGatherTreeClassOnce.Do(func() {
		_InternalCustomGatherTreeClass = InternalCustomGatherTreeClass{class: objc.GetClass("InternalCustomGatherTree")}
	})
	return _InternalCustomGatherTreeClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetInternalCustomGatherTreeClass returns the class object for InternalCustomGatherTree.
func GetInternalCustomGatherTreeClass() InternalCustomGatherTreeClass {
	return getInternalCustomGatherTreeClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type InternalCustomGatherTreeClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ic InternalCustomGatherTreeClass) Class() objc.Class {
	return ic.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ic InternalCustomGatherTreeClass) Alloc() InternalCustomGatherTree {
	rv := objc.SendIfResponds[InternalCustomGatherTree](objc.ID(ic.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [InternalCustomGatherTree.EvaluateOnCPUWithInputsOutputsError]
//   - [InternalCustomGatherTree.OutputShapesForInputShapesError]
//   - [InternalCustomGatherTree.SetWeightDataError]
//   - [InternalCustomGatherTree.InitWithParameterDictionaryError]
type InternalCustomGatherTree struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InternalCustomGatherTreeFromID constructs a [InternalCustomGatherTree] from an objc.ID.
func InternalCustomGatherTreeFromID(id objc.ID) InternalCustomGatherTree {
	return InternalCustomGatherTree{objectivec.Object{ID: id}}
}

// Ensure InternalCustomGatherTree implements IInternalCustomGatherTree.
var _ IInternalCustomGatherTree = InternalCustomGatherTree{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [InternalCustomGatherTree] class.
//
// # Methods
//
//   - [IInternalCustomGatherTree.EvaluateOnCPUWithInputsOutputsError]
//   - [IInternalCustomGatherTree.OutputShapesForInputShapesError]
//   - [IInternalCustomGatherTree.SetWeightDataError]
//   - [IInternalCustomGatherTree.InitWithParameterDictionaryError]
type IInternalCustomGatherTree interface {
	objectivec.IObject

	// Topic: Methods

	EvaluateOnCPUWithInputsOutputsError(inputs objectivec.IObject, outputs objectivec.IObject) (bool, error)
	OutputShapesForInputShapesError(shapes objectivec.IObject) (objectivec.IObject, error)
	SetWeightDataError(data objectivec.IObject) (bool, error)
	InitWithParameterDictionaryError(dictionary objectivec.IObject) (InternalCustomGatherTree, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (i InternalCustomGatherTree) Init() InternalCustomGatherTree {
	rv := objc.SendIfResponds[InternalCustomGatherTree](i.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (i InternalCustomGatherTree) Autorelease() InternalCustomGatherTree {
	rv := objc.SendIfResponds[InternalCustomGatherTree](i.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewInternalCustomGatherTree creates a new InternalCustomGatherTree instance.
func NewInternalCustomGatherTree() InternalCustomGatherTree {
	class := getInternalCustomGatherTreeClass()
	rv := objc.SendIfResponds[InternalCustomGatherTree](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewInternalCustomGatherTreeWithParameterDictionaryError(dictionary objectivec.IObject) (InternalCustomGatherTree, error) {
	var errorPtr objc.ID
	instance := getInternalCustomGatherTreeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameterDictionary:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return InternalCustomGatherTree{}, &objc.UnrecognizedSelectorError{Selector: "initWithParameterDictionary:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameterDictionary:error:"), dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return InternalCustomGatherTree{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return InternalCustomGatherTree{}, objc.ErrInitFailed
	}
	return InternalCustomGatherTreeFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (i InternalCustomGatherTree) EvaluateOnCPUWithInputsOutputsError(inputs objectivec.IObject, outputs objectivec.IObject) (bool, error) {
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
func (i InternalCustomGatherTree) OutputShapesForInputShapesError(shapes objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](i.ID, objc.Sel("outputShapesForInputShapes:error:"), shapes, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (i InternalCustomGatherTree) SetWeightDataError(data objectivec.IObject) (bool, error) {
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
func (i InternalCustomGatherTree) InitWithParameterDictionaryError(dictionary objectivec.IObject) (InternalCustomGatherTree, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](i.ID, objc.Sel("initWithParameterDictionary:error:"), dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return InternalCustomGatherTree{}, foundation.NSErrorFrom(errorPtr)
	}
	return InternalCustomGatherTreeFromID(rv), nil

}
