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

// The class instance for the [MLGLMClassification] class.
var (
	_MLGLMClassificationClass     MLGLMClassificationClass
	_MLGLMClassificationClassOnce sync.Once
)

func getMLGLMClassificationClass() MLGLMClassificationClass {
	_MLGLMClassificationClassOnce.Do(func() {
		_MLGLMClassificationClass = MLGLMClassificationClass{class: objc.GetClass("MLGLMClassification")}
	})
	return _MLGLMClassificationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLGLMClassificationClass returns the class object for MLGLMClassification.
func GetMLGLMClassificationClass() MLGLMClassificationClass {
	return getMLGLMClassificationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLGLMClassificationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLGLMClassificationClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLGLMClassificationClass) Alloc() MLGLMClassification {
	rv := objc.SendIfResponds[MLGLMClassification](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLGLMClassification.CalculateClassProbabilityInputError]
//   - [MLGLMClassification.ClassifyError]
//   - [MLGLMClassification.ClassifyOptionsError]
//   - [MLGLMClassification.ClassifyTopKError]
//   - [MLGLMClassification.InitWithSpecificationConfigurationError]
//   - [MLGLMClassification.DebugDescription]
//   - [MLGLMClassification.Description]
//   - [MLGLMClassification.Hash]
//   - [MLGLMClassification.Superclass]
type MLGLMClassification struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLGLMClassificationFromID constructs a [MLGLMClassification] from an objc.ID.
func MLGLMClassificationFromID(id objc.ID) MLGLMClassification {
	return MLGLMClassification{objectivec.Object{ID: id}}
}

// NOTE: MLGLMClassification embeds objectivec.Object because the parent type is
// unavailable, but IMLGLMClassification embeds IMLClassifier, which that fallback
// cannot satisfy; skip compile-time assertion.

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLGLMClassification] class.
//
// # Methods
//
//   - [IMLGLMClassification.CalculateClassProbabilityInputError]
//   - [IMLGLMClassification.ClassifyError]
//   - [IMLGLMClassification.ClassifyOptionsError]
//   - [IMLGLMClassification.ClassifyTopKError]
//   - [IMLGLMClassification.InitWithSpecificationConfigurationError]
//   - [IMLGLMClassification.DebugDescription]
//   - [IMLGLMClassification.Description]
//   - [IMLGLMClassification.Hash]
//   - [IMLGLMClassification.Superclass]
type IMLGLMClassification interface {
	IMLClassifier

	// Topic: Methods

	CalculateClassProbabilityInputError(input objectivec.IObject) (float64, error)
	ClassifyError(classify objectivec.IObject) (objectivec.IObject, error)
	ClassifyOptionsError(classify objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	ClassifyTopKError(classify objectivec.IObject, k uint64) (objectivec.IObject, error)
	InitWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLGLMClassification, error)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLGLMClassification) Init() MLGLMClassification {
	rv := objc.SendIfResponds[MLGLMClassification](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLGLMClassification) Autorelease() MLGLMClassification {
	rv := objc.SendIfResponds[MLGLMClassification](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLGLMClassification creates a new MLGLMClassification instance.
func NewMLGLMClassification() MLGLMClassification {
	class := getMLGLMClassificationClass()
	rv := objc.SendIfResponds[MLGLMClassification](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLGLMClassificationWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLGLMClassification, error) {
	var errorPtr objc.ID
	instance := getMLGLMClassificationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLGLMClassification{}, &objc.UnrecognizedSelectorError{Selector: "initWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLGLMClassification{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLGLMClassification{}, objc.ErrInitFailed
	}
	return MLGLMClassificationFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMClassification) CalculateClassProbabilityInputError(input objectivec.IObject) (float64, error) {
	var probability float64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("calculateClassProbability:input:error:"), unsafe.Pointer(&probability), input, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0.0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0.0, errors.New("calculateClassProbability:input:error: returned NO with nil NSError")
	}
	return probability, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMClassification) ClassifyError(classify objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classify:error:"), classify, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMClassification) ClassifyOptionsError(classify objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classify:options:error:"), classify, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMClassification) ClassifyTopKError(classify objectivec.IObject, k uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classify:topK:error:"), classify, k, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMClassification) InitWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLGLMClassification, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLGLMClassification{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLGLMClassificationFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLGLMClassificationClass MLGLMClassificationClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLGLMClassificationClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMClassification) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMClassification) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMClassification) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMClassification) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
