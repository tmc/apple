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

// The class instance for the [MLTreeEnsembleClassifier] class.
var (
	_MLTreeEnsembleClassifierClass     MLTreeEnsembleClassifierClass
	_MLTreeEnsembleClassifierClassOnce sync.Once
)

func getMLTreeEnsembleClassifierClass() MLTreeEnsembleClassifierClass {
	_MLTreeEnsembleClassifierClassOnce.Do(func() {
		_MLTreeEnsembleClassifierClass = MLTreeEnsembleClassifierClass{class: objc.GetClass("MLTreeEnsembleClassifier")}
	})
	return _MLTreeEnsembleClassifierClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLTreeEnsembleClassifierClass returns the class object for MLTreeEnsembleClassifier.
func GetMLTreeEnsembleClassifierClass() MLTreeEnsembleClassifierClass {
	return getMLTreeEnsembleClassifierClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLTreeEnsembleClassifierClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLTreeEnsembleClassifierClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLTreeEnsembleClassifierClass) Alloc() MLTreeEnsembleClassifier {
	rv := objc.SendIfResponds[MLTreeEnsembleClassifier](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLTreeEnsembleClassifier._buildClassificationClassesTopkError]
//   - [MLTreeEnsembleClassifier._setSingleArrayLookupField]
//   - [MLTreeEnsembleClassifier.ClassifyOptionsError]
//   - [MLTreeEnsembleClassifier.ModelData]
//   - [MLTreeEnsembleClassifier.PrepareInputError]
//   - [MLTreeEnsembleClassifier.DebugDescription]
//   - [MLTreeEnsembleClassifier.Description]
//   - [MLTreeEnsembleClassifier.Hash]
//   - [MLTreeEnsembleClassifier.Superclass]
type MLTreeEnsembleClassifier struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLTreeEnsembleClassifierFromID constructs a [MLTreeEnsembleClassifier] from an objc.ID.
func MLTreeEnsembleClassifierFromID(id objc.ID) MLTreeEnsembleClassifier {
	return MLTreeEnsembleClassifier{objectivec.Object{ID: id}}
}

// NOTE: MLTreeEnsembleClassifier embeds objectivec.Object because the parent type is
// unavailable, but IMLTreeEnsembleClassifier embeds IMLClassifier, which that fallback
// cannot satisfy; skip compile-time assertion.

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLTreeEnsembleClassifier] class.
//
// # Methods
//
//   - [IMLTreeEnsembleClassifier._buildClassificationClassesTopkError]
//   - [IMLTreeEnsembleClassifier._setSingleArrayLookupField]
//   - [IMLTreeEnsembleClassifier.ClassifyOptionsError]
//   - [IMLTreeEnsembleClassifier.ModelData]
//   - [IMLTreeEnsembleClassifier.PrepareInputError]
//   - [IMLTreeEnsembleClassifier.DebugDescription]
//   - [IMLTreeEnsembleClassifier.Description]
//   - [IMLTreeEnsembleClassifier.Hash]
//   - [IMLTreeEnsembleClassifier.Superclass]
type IMLTreeEnsembleClassifier interface {
	IMLClassifier

	// Topic: Methods

	_buildClassificationClassesTopkError(classes []float64, topk uint64) (objectivec.IObject, error)
	_setSingleArrayLookupField()
	ClassifyOptionsError(classify objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	ModelData() string
	PrepareInputError(input objectivec.IObject) (objectivec.IObject, error)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLTreeEnsembleClassifier) Init() MLTreeEnsembleClassifier {
	rv := objc.SendIfResponds[MLTreeEnsembleClassifier](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLTreeEnsembleClassifier) Autorelease() MLTreeEnsembleClassifier {
	rv := objc.SendIfResponds[MLTreeEnsembleClassifier](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLTreeEnsembleClassifier creates a new MLTreeEnsembleClassifier instance.
func NewMLTreeEnsembleClassifier() MLTreeEnsembleClassifier {
	class := getMLTreeEnsembleClassifierClass()
	rv := objc.SendIfResponds[MLTreeEnsembleClassifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (m MLTreeEnsembleClassifier) _buildClassificationClassesTopkError(classes []float64, topk uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_buildClassificationClasses:topk:error:"), classes, topk, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// BuildClassificationClassesTopkError is an exported wrapper for the private method _buildClassificationClassesTopkError.
func (m MLTreeEnsembleClassifier) BuildClassificationClassesTopkError(classes []float64, topk uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_buildClassificationClasses:topk:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_buildClassificationClasses:topk:error:"}
		return nil, err
	}
	return m._buildClassificationClassesTopkError(classes, topk)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanBuildClassificationClassesTopkError reports whether the receiver responds to the private selector _buildClassificationClasses:topk:error:.
func (m MLTreeEnsembleClassifier) CanBuildClassificationClassesTopkError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_buildClassificationClasses:topk:error:"))
}
func (m MLTreeEnsembleClassifier) _setSingleArrayLookupField() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_setSingleArrayLookupField"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetSingleArrayLookupField is an exported wrapper for the private method _setSingleArrayLookupField.
func (m MLTreeEnsembleClassifier) SetSingleArrayLookupField() error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_setSingleArrayLookupField")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setSingleArrayLookupField"}
		return err
	}
	m._setSingleArrayLookupField()
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetSingleArrayLookupField reports whether the receiver responds to the private selector _setSingleArrayLookupField.
func (m MLTreeEnsembleClassifier) CanSetSingleArrayLookupField() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_setSingleArrayLookupField"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleClassifier) ClassifyOptionsError(classify objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classify:options:error:"), classify, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleClassifier) ModelData() string {
	rv := objc.SendIfResponds[*byte](m.ID, objc.Sel("modelData"))
	return objc.GoString(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleClassifier) PrepareInputError(input objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("prepareInput:error:"), input, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (_MLTreeEnsembleClassifierClass MLTreeEnsembleClassifierClass) _convertStringClassVectorInt64ClassVectorDimensionsToClassLabelClassTypeAndReturnError(vector unsafe.Pointer, vector2 unsafe.Pointer, dimensions uint64, label *objc.ID) (int64, error) {
	var type_ int64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLTreeEnsembleClassifierClass.class), objc.Sel("_convertStringClassVector:int64ClassVector:dimensions:toClassLabel:classType:andReturnError:"), vector, vector2, dimensions, unsafe.Pointer(label), unsafe.Pointer(&type_), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("_convertStringClassVector:int64ClassVector:dimensions:toClassLabel:classType:andReturnError: returned NO with nil NSError")
	}
	return type_, nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ConvertStringClassVectorInt64ClassVectorDimensionsToClassLabelClassTypeAndReturnError is an exported wrapper for the private method _convertStringClassVectorInt64ClassVectorDimensionsToClassLabelClassTypeAndReturnError.
func (_MLTreeEnsembleClassifierClass MLTreeEnsembleClassifierClass) ConvertStringClassVectorInt64ClassVectorDimensionsToClassLabelClassTypeAndReturnError(vector unsafe.Pointer, vector2 unsafe.Pointer, dimensions uint64, label *objc.ID) (int64, error) {
	if !objc.RespondsToSelector(objc.ID(_MLTreeEnsembleClassifierClass.class), objc.Sel("_convertStringClassVector:int64ClassVector:dimensions:toClassLabel:classType:andReturnError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_convertStringClassVector:int64ClassVector:dimensions:toClassLabel:classType:andReturnError:"}
		return 0, err
	}
	return _MLTreeEnsembleClassifierClass._convertStringClassVectorInt64ClassVectorDimensionsToClassLabelClassTypeAndReturnError(vector, vector2, dimensions, label)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanConvertStringClassVectorInt64ClassVectorDimensionsToClassLabelClassTypeAndReturnError reports whether the receiver responds to the private selector _convertStringClassVector:int64ClassVector:dimensions:toClassLabel:classType:andReturnError:.
func (_MLTreeEnsembleClassifierClass MLTreeEnsembleClassifierClass) CanConvertStringClassVectorInt64ClassVectorDimensionsToClassLabelClassTypeAndReturnError() bool {
	return objc.RespondsToSelector(objc.ID(_MLTreeEnsembleClassifierClass.class), objc.Sel("_convertStringClassVector:int64ClassVector:dimensions:toClassLabel:classType:andReturnError:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLTreeEnsembleClassifierClass MLTreeEnsembleClassifierClass) CompileSpecificationToArchiveOptionsError(specification unsafe.Pointer, archive unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLTreeEnsembleClassifierClass.class), objc.Sel("compileSpecification:toArchive:options:error:"), specification, archive, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLTreeEnsembleClassifierClass MLTreeEnsembleClassifierClass) CompiledVersionForSpecificationOptionsError(specification unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLTreeEnsembleClassifierClass.class), objc.Sel("compiledVersionForSpecification:options:error:"), specification, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLTreeEnsembleClassifierClass MLTreeEnsembleClassifierClass) LoadModelFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLTreeEnsembleClassifierClass.class), objc.Sel("loadModelFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"), archive, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLTreeEnsembleClassifierClass MLTreeEnsembleClassifierClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLTreeEnsembleClassifierClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLTreeEnsembleClassifierClass MLTreeEnsembleClassifierClass) LoadModelFromSpecificationWithCompilationOptionsOptionsError(options unsafe.Pointer, options2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLTreeEnsembleClassifierClass.class), objc.Sel("loadModelFromSpecificationWithCompilationOptions:options:error:"), options, options2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleClassifier) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleClassifier) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleClassifier) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleClassifier) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
