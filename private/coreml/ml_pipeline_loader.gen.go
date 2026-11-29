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

// The class instance for the [MLPipelineLoader] class.
var (
	_MLPipelineLoaderClass     MLPipelineLoaderClass
	_MLPipelineLoaderClassOnce sync.Once
)

func getMLPipelineLoaderClass() MLPipelineLoaderClass {
	_MLPipelineLoaderClassOnce.Do(func() {
		_MLPipelineLoaderClass = MLPipelineLoaderClass{class: objc.GetClass("MLPipelineLoader")}
	})
	return _MLPipelineLoaderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPipelineLoaderClass returns the class object for MLPipelineLoader.
func GetMLPipelineLoaderClass() MLPipelineLoaderClass {
	return getMLPipelineLoaderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPipelineLoaderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPipelineLoaderClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLPipelineLoaderClass) Alloc() MLPipelineLoader {
	rv := objc.SendIfResponds[MLPipelineLoader](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLPipelineLoader.DebugDescription]
//   - [MLPipelineLoader.Description]
//   - [MLPipelineLoader.Hash]
//   - [MLPipelineLoader.Superclass]
type MLPipelineLoader struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPipelineLoaderFromID constructs a [MLPipelineLoader] from an objc.ID.
func MLPipelineLoaderFromID(id objc.ID) MLPipelineLoader {
	return MLPipelineLoader{objectivec.Object{ID: id}}
}

// Ensure MLPipelineLoader implements IMLPipelineLoader.
var _ IMLPipelineLoader = MLPipelineLoader{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLPipelineLoader] class.
//
// # Methods
//
//   - [IMLPipelineLoader.DebugDescription]
//   - [IMLPipelineLoader.Description]
//   - [IMLPipelineLoader.Hash]
//   - [IMLPipelineLoader.Superclass]
type IMLPipelineLoader interface {
	objectivec.IObject

	// Topic: Methods

	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLPipelineLoader) Init() MLPipelineLoader {
	rv := objc.SendIfResponds[MLPipelineLoader](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLPipelineLoader) Autorelease() MLPipelineLoader {
	rv := objc.SendIfResponds[MLPipelineLoader](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLPipelineLoader creates a new MLPipelineLoader instance.
func NewMLPipelineLoader() MLPipelineLoader {
	class := getMLPipelineLoaderClass()
	rv := objc.SendIfResponds[MLPipelineLoader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPipelineLoaderClass MLPipelineLoaderClass) EnsureFrameworkSupportsCompilerVersionError(version objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLPipelineLoaderClass.class), objc.Sel("ensureFrameworkSupportsCompilerVersion:error:"), version, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("ensureFrameworkSupportsCompilerVersion:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPipelineLoaderClass MLPipelineLoaderClass) LoadModelAssetDescriptionFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLPipelineLoaderClass.class), objc.Sel("loadModelAssetDescriptionFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"), archive, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPipelineLoaderClass MLPipelineLoaderClass) LoadModelFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLPipelineLoaderClass.class), objc.Sel("loadModelFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"), archive, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineLoader) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineLoader) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineLoader) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineLoader) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
