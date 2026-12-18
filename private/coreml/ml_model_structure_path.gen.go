// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelStructurePath] class.
var (
	_MLModelStructurePathClass     MLModelStructurePathClass
	_MLModelStructurePathClassOnce sync.Once
)

func getMLModelStructurePathClass() MLModelStructurePathClass {
	_MLModelStructurePathClassOnce.Do(func() {
		_MLModelStructurePathClass = MLModelStructurePathClass{class: objc.GetClass("MLModelStructurePath")}
	})
	return _MLModelStructurePathClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelStructurePathClass returns the class object for MLModelStructurePath.
func GetMLModelStructurePathClass() MLModelStructurePathClass {
	return getMLModelStructurePathClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelStructurePathClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelStructurePathClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelStructurePathClass) Alloc() MLModelStructurePath {
	rv := objc.SendIfResponds[MLModelStructurePath](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelStructurePath.Components]
//   - [MLModelStructurePath.IsMLProgramOperationPath]
//   - [MLModelStructurePath.IsNeuralNetworkLayerPath]
//   - [MLModelStructurePath.InitWithMLProgramOperationPathComponentsScopedModelNamesError]
//   - [MLModelStructurePath.InitWithNeuralNetworkLayerNameScopedModelNames]
type MLModelStructurePath struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelStructurePathFromID constructs a [MLModelStructurePath] from an objc.ID.
func MLModelStructurePathFromID(id objc.ID) MLModelStructurePath {
	return MLModelStructurePath{objectivec.Object{ID: id}}
}

// Ensure MLModelStructurePath implements IMLModelStructurePath.
var _ IMLModelStructurePath = MLModelStructurePath{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelStructurePath] class.
//
// # Methods
//
//   - [IMLModelStructurePath.Components]
//   - [IMLModelStructurePath.IsMLProgramOperationPath]
//   - [IMLModelStructurePath.IsNeuralNetworkLayerPath]
//   - [IMLModelStructurePath.InitWithMLProgramOperationPathComponentsScopedModelNamesError]
//   - [IMLModelStructurePath.InitWithNeuralNetworkLayerNameScopedModelNames]
type IMLModelStructurePath interface {
	objectivec.IObject

	// Topic: Methods

	Components() foundation.INSArray
	IsMLProgramOperationPath() bool
	IsNeuralNetworkLayerPath() bool
	InitWithMLProgramOperationPathComponentsScopedModelNamesError(components objectivec.IObject, names objectivec.IObject) (MLModelStructurePath, error)
	InitWithNeuralNetworkLayerNameScopedModelNames(name objectivec.IObject, names objectivec.IObject) MLModelStructurePath
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelStructurePath) Init() MLModelStructurePath {
	rv := objc.SendIfResponds[MLModelStructurePath](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelStructurePath) Autorelease() MLModelStructurePath {
	rv := objc.SendIfResponds[MLModelStructurePath](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelStructurePath creates a new MLModelStructurePath instance.
func NewMLModelStructurePath() MLModelStructurePath {
	class := getMLModelStructurePathClass()
	rv := objc.SendIfResponds[MLModelStructurePath](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelStructurePathWithMLProgramOperationPathComponentsScopedModelNamesError(components objectivec.IObject, names objectivec.IObject) (MLModelStructurePath, error) {
	var errorPtr objc.ID
	instance := getMLModelStructurePathClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMLProgramOperationPathComponents:scopedModelNames:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelStructurePath{}, &objc.UnrecognizedSelectorError{Selector: "initWithMLProgramOperationPathComponents:scopedModelNames:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMLProgramOperationPathComponents:scopedModelNames:error:"), components, names, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLModelStructurePath{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLModelStructurePath{}, objc.ErrInitFailed
	}
	return MLModelStructurePathFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelStructurePathWithNeuralNetworkLayerNameScopedModelNames(name objectivec.IObject, names objectivec.IObject) MLModelStructurePath {
	instance := getMLModelStructurePathClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNeuralNetworkLayerName:scopedModelNames:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelStructurePath{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNeuralNetworkLayerName:scopedModelNames:"), name, names)
	return MLModelStructurePathFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructurePath) InitWithMLProgramOperationPathComponentsScopedModelNamesError(components objectivec.IObject, names objectivec.IObject) (MLModelStructurePath, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithMLProgramOperationPathComponents:scopedModelNames:error:"), components, names, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLModelStructurePath{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLModelStructurePathFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructurePath) InitWithNeuralNetworkLayerNameScopedModelNames(name objectivec.IObject, names objectivec.IObject) MLModelStructurePath {
	rv := objc.SendIfResponds[MLModelStructurePath](m.ID, objc.Sel("initWithNeuralNetworkLayerName:scopedModelNames:"), name, names)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructurePath) Components() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("components"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructurePath) IsMLProgramOperationPath() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isMLProgramOperationPath"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructurePath) IsNeuralNetworkLayerPath() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isNeuralNetworkLayerPath"))
	return rv
}
