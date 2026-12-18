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

// The class instance for the [MLSNSoundPrint] class.
var (
	_MLSNSoundPrintClass     MLSNSoundPrintClass
	_MLSNSoundPrintClassOnce sync.Once
)

func getMLSNSoundPrintClass() MLSNSoundPrintClass {
	_MLSNSoundPrintClassOnce.Do(func() {
		_MLSNSoundPrintClass = MLSNSoundPrintClass{class: objc.GetClass("_MLSNSoundPrint")}
	})
	return _MLSNSoundPrintClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSNSoundPrintClass returns the class object for _MLSNSoundPrint.
func GetMLSNSoundPrintClass() MLSNSoundPrintClass {
	return getMLSNSoundPrintClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSNSoundPrintClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSNSoundPrintClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSNSoundPrintClass) Alloc() MLSNSoundPrint {
	rv := objc.SendIfResponds[MLSNSoundPrint](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLSNSoundPrint.ModelDescription]
//   - [MLSNSoundPrint.PredictionFromFeaturesOptionsError]
//   - [MLSNSoundPrint.InitWithModelDescriptionParameterDictionaryError]
type MLSNSoundPrint struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSNSoundPrintFromID constructs a [MLSNSoundPrint] from an objc.ID.
func MLSNSoundPrintFromID(id objc.ID) MLSNSoundPrint {
	return MLSNSoundPrint{objectivec.Object{ID: id}}
}

// Ensure MLSNSoundPrint implements IMLSNSoundPrint.
var _ IMLSNSoundPrint = MLSNSoundPrint{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSNSoundPrint] class.
//
// # Methods
//
//   - [IMLSNSoundPrint.ModelDescription]
//   - [IMLSNSoundPrint.PredictionFromFeaturesOptionsError]
//   - [IMLSNSoundPrint.InitWithModelDescriptionParameterDictionaryError]
type IMLSNSoundPrint interface {
	objectivec.IObject

	// Topic: Methods

	ModelDescription() publicapi.IMLModelDescription
	PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLSNSoundPrint, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSNSoundPrint) Init() MLSNSoundPrint {
	rv := objc.SendIfResponds[MLSNSoundPrint](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSNSoundPrint) Autorelease() MLSNSoundPrint {
	rv := objc.SendIfResponds[MLSNSoundPrint](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSNSoundPrint creates a new MLSNSoundPrint instance.
func NewMLSNSoundPrint() MLSNSoundPrint {
	class := getMLSNSoundPrintClass()
	rv := objc.SendIfResponds[MLSNSoundPrint](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSNSoundPrintWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLSNSoundPrint, error) {
	var errorPtr objc.ID
	instance := getMLSNSoundPrintClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSNSoundPrint{}, &objc.UnrecognizedSelectorError{Selector: "initWithModelDescription:parameterDictionary:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLSNSoundPrint{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLSNSoundPrint{}, objc.ErrInitFailed
	}
	return MLSNSoundPrintFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSNSoundPrint) PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionFromFeatures:options:error:"), features, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSNSoundPrint) InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLSNSoundPrint, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(MLSNSoundPrint), foundation.NSErrorFrom(errorPtr)
	}
	return MLSNSoundPrintFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSNSoundPrint) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}
