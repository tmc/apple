// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLIdentity] class.
var (
	_MLIdentityClass     MLIdentityClass
	_MLIdentityClassOnce sync.Once
)

func getMLIdentityClass() MLIdentityClass {
	_MLIdentityClassOnce.Do(func() {
		_MLIdentityClass = MLIdentityClass{class: objc.GetClass("MLIdentity")}
	})
	return _MLIdentityClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLIdentityClass returns the class object for MLIdentity.
func GetMLIdentityClass() MLIdentityClass {
	return getMLIdentityClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLIdentityClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLIdentityClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLIdentityClass) Alloc() MLIdentity {
	rv := objc.SendIfResponds[MLIdentity](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
type MLIdentity struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLIdentityFromID constructs a [MLIdentity] from an objc.ID.
func MLIdentityFromID(id objc.ID) MLIdentity {
	return MLIdentity{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLIdentity implements IMLIdentity.
var _ IMLIdentity = MLIdentity{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLIdentity] class.
//
// # Methods
type IMLIdentity interface {
	publicapi.IMLModel

	// Topic: Methods

}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLIdentity) Init() MLIdentity {
	rv := objc.SendIfResponds[MLIdentity](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLIdentity) Autorelease() MLIdentity {
	rv := objc.SendIfResponds[MLIdentity](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLIdentity creates a new MLIdentity instance.
func NewMLIdentity() MLIdentity {
	class := getMLIdentityClass()
	rv := objc.SendIfResponds[MLIdentity](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLIdentityDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLIdentity, error) {
	var errorPtr objc.ID
	instance := getMLIdentityClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLIdentity{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLIdentity{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLIdentity{}, objc.ErrInitFailed
	}
	return MLIdentityFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLIdentityInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLIdentity, error) {
	var errorPtr objc.ID
	instance := getMLIdentityClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLIdentity{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLIdentity{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLIdentity{}, objc.ErrInitFailed
	}
	return MLIdentityFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLIdentityWithConfiguration(configuration objectivec.IObject) MLIdentity {
	instance := getMLIdentityClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLIdentity{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLIdentityFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLIdentityWithDescription(description objectivec.IObject) MLIdentity {
	instance := getMLIdentityClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLIdentity{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLIdentityFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLIdentityWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLIdentity {
	instance := getMLIdentityClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLIdentity{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLIdentityFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLIdentityWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLIdentity {
	instance := getMLIdentityClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLIdentity{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLIdentityFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLIdentityClass MLIdentityClass) LoadModelFromSpecificationConfigurationError(specification MLModelSpecificationRef, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLIdentityClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
