// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLTreeEnsembleRegressor] class.
var (
	_MLTreeEnsembleRegressorClass     MLTreeEnsembleRegressorClass
	_MLTreeEnsembleRegressorClassOnce sync.Once
)

func getMLTreeEnsembleRegressorClass() MLTreeEnsembleRegressorClass {
	_MLTreeEnsembleRegressorClassOnce.Do(func() {
		_MLTreeEnsembleRegressorClass = MLTreeEnsembleRegressorClass{class: objc.GetClass("MLTreeEnsembleRegressor")}
	})
	return _MLTreeEnsembleRegressorClass
}

// GetMLTreeEnsembleRegressorClass returns the class object for MLTreeEnsembleRegressor.
func GetMLTreeEnsembleRegressorClass() MLTreeEnsembleRegressorClass {
	return getMLTreeEnsembleRegressorClass()
}

type MLTreeEnsembleRegressorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLTreeEnsembleRegressorClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLTreeEnsembleRegressorClass) Alloc() MLTreeEnsembleRegressor {
	rv := objc.SendIfResponds[MLTreeEnsembleRegressor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLTreeEnsembleRegressor.ModelData]
//   - [MLTreeEnsembleRegressor.RegressOptionsError]
//   - [MLTreeEnsembleRegressor.ScalarRegress]
//   - [MLTreeEnsembleRegressor.ScalarRegressError]
//   - [MLTreeEnsembleRegressor.VectorRegressDest]
//   - [MLTreeEnsembleRegressor.DebugDescription]
//   - [MLTreeEnsembleRegressor.Description]
//   - [MLTreeEnsembleRegressor.Hash]
//   - [MLTreeEnsembleRegressor.Superclass]
type MLTreeEnsembleRegressor struct {
	objectivec.Object
}

// MLTreeEnsembleRegressorFromID constructs a [MLTreeEnsembleRegressor] from an objc.ID.
func MLTreeEnsembleRegressorFromID(id objc.ID) MLTreeEnsembleRegressor {
	return MLTreeEnsembleRegressor{objectivec.Object{ID: id}}
}

// NOTE: MLTreeEnsembleRegressor embeds objectivec.Object because the parent type is
// unavailable, but IMLTreeEnsembleRegressor embeds IMLRegressor, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [MLTreeEnsembleRegressor] class.
//
// # Methods
//
//   - [IMLTreeEnsembleRegressor.ModelData]
//   - [IMLTreeEnsembleRegressor.RegressOptionsError]
//   - [IMLTreeEnsembleRegressor.ScalarRegress]
//   - [IMLTreeEnsembleRegressor.ScalarRegressError]
//   - [IMLTreeEnsembleRegressor.VectorRegressDest]
//   - [IMLTreeEnsembleRegressor.DebugDescription]
//   - [IMLTreeEnsembleRegressor.Description]
//   - [IMLTreeEnsembleRegressor.Hash]
//   - [IMLTreeEnsembleRegressor.Superclass]
type IMLTreeEnsembleRegressor interface {
	IMLRegressor

	// Topic: Methods

	ModelData() string
	RegressOptionsError(regress objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	ScalarRegress(regress []float64) float64
	ScalarRegressError(regress objectivec.IObject) (float64, error)
	VectorRegressDest(regress []float64, dest []float64)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (m MLTreeEnsembleRegressor) Init() MLTreeEnsembleRegressor {
	rv := objc.SendIfResponds[MLTreeEnsembleRegressor](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLTreeEnsembleRegressor) Autorelease() MLTreeEnsembleRegressor {
	rv := objc.SendIfResponds[MLTreeEnsembleRegressor](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLTreeEnsembleRegressor creates a new MLTreeEnsembleRegressor instance.
func NewMLTreeEnsembleRegressor() MLTreeEnsembleRegressor {
	class := getMLTreeEnsembleRegressorClass()
	rv := objc.SendIfResponds[MLTreeEnsembleRegressor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (m MLTreeEnsembleRegressor) ModelData() string {
	rv := objc.SendIfResponds[*byte](m.ID, objc.Sel("modelData"))
	return objc.GoString(rv)
}
func (m MLTreeEnsembleRegressor) RegressOptionsError(regress objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("regress:options:error:"), regress, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (m MLTreeEnsembleRegressor) ScalarRegress(regress []float64) float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("scalarRegress:"), regress)
	return rv
}
func (m MLTreeEnsembleRegressor) ScalarRegressError(regress objectivec.IObject) (float64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("scalarRegress:error:"), regress, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0.0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (m MLTreeEnsembleRegressor) VectorRegressDest(regress []float64, dest []float64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("vectorRegress:dest:"), regress, dest)
}

func (_MLTreeEnsembleRegressorClass MLTreeEnsembleRegressorClass) CompileSpecificationToArchiveOptionsError(specification unsafe.Pointer, archive unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLTreeEnsembleRegressorClass.class), objc.Sel("compileSpecification:toArchive:options:error:"), specification, archive, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLTreeEnsembleRegressorClass MLTreeEnsembleRegressorClass) CompiledVersionForSpecificationOptionsError(specification unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLTreeEnsembleRegressorClass.class), objc.Sel("compiledVersionForSpecification:options:error:"), specification, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLTreeEnsembleRegressorClass MLTreeEnsembleRegressorClass) LoadModelFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLTreeEnsembleRegressorClass.class), objc.Sel("loadModelFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"), archive, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLTreeEnsembleRegressorClass MLTreeEnsembleRegressorClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLTreeEnsembleRegressorClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLTreeEnsembleRegressorClass MLTreeEnsembleRegressorClass) LoadModelFromSpecificationWithCompilationOptionsOptionsError(options unsafe.Pointer, options2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLTreeEnsembleRegressorClass.class), objc.Sel("loadModelFromSpecificationWithCompilationOptions:options:error:"), options, options2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (m MLTreeEnsembleRegressor) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (m MLTreeEnsembleRegressor) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (m MLTreeEnsembleRegressor) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}
func (m MLTreeEnsembleRegressor) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
