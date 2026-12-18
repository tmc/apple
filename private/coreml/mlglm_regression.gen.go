// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLGLMRegression] class.
var (
	_MLGLMRegressionClass     MLGLMRegressionClass
	_MLGLMRegressionClassOnce sync.Once
)

func getMLGLMRegressionClass() MLGLMRegressionClass {
	_MLGLMRegressionClassOnce.Do(func() {
		_MLGLMRegressionClass = MLGLMRegressionClass{class: objc.GetClass("MLGLMRegression")}
	})
	return _MLGLMRegressionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLGLMRegressionClass returns the class object for MLGLMRegression.
func GetMLGLMRegressionClass() MLGLMRegressionClass {
	return getMLGLMRegressionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLGLMRegressionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLGLMRegressionClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLGLMRegressionClass) Alloc() MLGLMRegression {
	rv := objc.SendIfResponds[MLGLMRegression](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLGLMRegression.RegressOptionsError]
//   - [MLGLMRegression.InitWithLRSpecConfigurationError]
//   - [MLGLMRegression.InitWithSpecificationConfigurationError]
//   - [MLGLMRegression.DebugDescription]
//   - [MLGLMRegression.Description]
//   - [MLGLMRegression.Hash]
//   - [MLGLMRegression.Superclass]
type MLGLMRegression struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLGLMRegressionFromID constructs a [MLGLMRegression] from an objc.ID.
func MLGLMRegressionFromID(id objc.ID) MLGLMRegression {
	return MLGLMRegression{objectivec.Object{ID: id}}
}

// NOTE: MLGLMRegression embeds objectivec.Object because the parent type is
// unavailable, but IMLGLMRegression embeds IMLRegressor, which that fallback
// cannot satisfy; skip compile-time assertion.

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLGLMRegression] class.
//
// # Methods
//
//   - [IMLGLMRegression.RegressOptionsError]
//   - [IMLGLMRegression.InitWithLRSpecConfigurationError]
//   - [IMLGLMRegression.InitWithSpecificationConfigurationError]
//   - [IMLGLMRegression.DebugDescription]
//   - [IMLGLMRegression.Description]
//   - [IMLGLMRegression.Hash]
//   - [IMLGLMRegression.Superclass]
type IMLGLMRegression interface {
	IMLRegressor

	// Topic: Methods

	RegressOptionsError(regress objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	InitWithLRSpecConfigurationError(lRSpec unsafe.Pointer, configuration objectivec.IObject) (MLGLMRegression, error)
	InitWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLGLMRegression, error)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLGLMRegression) Init() MLGLMRegression {
	rv := objc.SendIfResponds[MLGLMRegression](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLGLMRegression) Autorelease() MLGLMRegression {
	rv := objc.SendIfResponds[MLGLMRegression](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLGLMRegression creates a new MLGLMRegression instance.
func NewMLGLMRegression() MLGLMRegression {
	class := getMLGLMRegressionClass()
	rv := objc.SendIfResponds[MLGLMRegression](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLGLMRegressionWithLRSpecConfigurationError(lRSpec unsafe.Pointer, configuration objectivec.IObject) (MLGLMRegression, error) {
	var errorPtr objc.ID
	instance := getMLGLMRegressionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLRSpec:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLGLMRegression{}, &objc.UnrecognizedSelectorError{Selector: "initWithLRSpec:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLRSpec:configuration:error:"), lRSpec, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLGLMRegression{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLGLMRegression{}, objc.ErrInitFailed
	}
	return MLGLMRegressionFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLGLMRegressionWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLGLMRegression, error) {
	var errorPtr objc.ID
	instance := getMLGLMRegressionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLGLMRegression{}, &objc.UnrecognizedSelectorError{Selector: "initWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLGLMRegression{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLGLMRegression{}, objc.ErrInitFailed
	}
	return MLGLMRegressionFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMRegression) RegressOptionsError(regress objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("regress:options:error:"), regress, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMRegression) InitWithLRSpecConfigurationError(lRSpec unsafe.Pointer, configuration objectivec.IObject) (MLGLMRegression, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithLRSpec:configuration:error:"), lRSpec, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLGLMRegression{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLGLMRegressionFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMRegression) InitWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLGLMRegression, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLGLMRegression{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLGLMRegressionFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLGLMRegressionClass MLGLMRegressionClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLGLMRegressionClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMRegression) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMRegression) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMRegression) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGLMRegression) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
