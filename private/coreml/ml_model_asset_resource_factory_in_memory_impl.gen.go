// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelAssetResourceFactoryInMemoryImpl] class.
var (
	_MLModelAssetResourceFactoryInMemoryImplClass     MLModelAssetResourceFactoryInMemoryImplClass
	_MLModelAssetResourceFactoryInMemoryImplClassOnce sync.Once
)

func getMLModelAssetResourceFactoryInMemoryImplClass() MLModelAssetResourceFactoryInMemoryImplClass {
	_MLModelAssetResourceFactoryInMemoryImplClassOnce.Do(func() {
		_MLModelAssetResourceFactoryInMemoryImplClass = MLModelAssetResourceFactoryInMemoryImplClass{class: objc.GetClass("MLModelAssetResourceFactoryInMemoryImpl")}
	})
	return _MLModelAssetResourceFactoryInMemoryImplClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelAssetResourceFactoryInMemoryImplClass returns the class object for MLModelAssetResourceFactoryInMemoryImpl.
func GetMLModelAssetResourceFactoryInMemoryImplClass() MLModelAssetResourceFactoryInMemoryImplClass {
	return getMLModelAssetResourceFactoryInMemoryImplClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelAssetResourceFactoryInMemoryImplClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelAssetResourceFactoryInMemoryImplClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelAssetResourceFactoryInMemoryImplClass) Alloc() MLModelAssetResourceFactoryInMemoryImpl {
	rv := objc.SendIfResponds[MLModelAssetResourceFactoryInMemoryImpl](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelAssetResourceFactoryInMemoryImpl.CompiledModelURL]
//   - [MLModelAssetResourceFactoryInMemoryImpl.ModelAssetDescriptionWithError]
//   - [MLModelAssetResourceFactoryInMemoryImpl.ModelStructureWithError]
//   - [MLModelAssetResourceFactoryInMemoryImpl.ModelWithConfigurationError]
//   - [MLModelAssetResourceFactoryInMemoryImpl.InitWithArchiveData]
//   - [MLModelAssetResourceFactoryInMemoryImpl.DebugDescription]
//   - [MLModelAssetResourceFactoryInMemoryImpl.Description]
//   - [MLModelAssetResourceFactoryInMemoryImpl.Hash]
//   - [MLModelAssetResourceFactoryInMemoryImpl.Superclass]
type MLModelAssetResourceFactoryInMemoryImpl struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelAssetResourceFactoryInMemoryImplFromID constructs a [MLModelAssetResourceFactoryInMemoryImpl] from an objc.ID.
func MLModelAssetResourceFactoryInMemoryImplFromID(id objc.ID) MLModelAssetResourceFactoryInMemoryImpl {
	return MLModelAssetResourceFactoryInMemoryImpl{objectivec.Object{ID: id}}
}

// Ensure MLModelAssetResourceFactoryInMemoryImpl implements IMLModelAssetResourceFactoryInMemoryImpl.
var _ IMLModelAssetResourceFactoryInMemoryImpl = MLModelAssetResourceFactoryInMemoryImpl{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelAssetResourceFactoryInMemoryImpl] class.
//
// # Methods
//
//   - [IMLModelAssetResourceFactoryInMemoryImpl.CompiledModelURL]
//   - [IMLModelAssetResourceFactoryInMemoryImpl.ModelAssetDescriptionWithError]
//   - [IMLModelAssetResourceFactoryInMemoryImpl.ModelStructureWithError]
//   - [IMLModelAssetResourceFactoryInMemoryImpl.ModelWithConfigurationError]
//   - [IMLModelAssetResourceFactoryInMemoryImpl.InitWithArchiveData]
//   - [IMLModelAssetResourceFactoryInMemoryImpl.DebugDescription]
//   - [IMLModelAssetResourceFactoryInMemoryImpl.Description]
//   - [IMLModelAssetResourceFactoryInMemoryImpl.Hash]
//   - [IMLModelAssetResourceFactoryInMemoryImpl.Superclass]
type IMLModelAssetResourceFactoryInMemoryImpl interface {
	objectivec.IObject

	// Topic: Methods

	CompiledModelURL() foundation.NSURL
	ModelAssetDescriptionWithError() (objectivec.IObject, error)
	ModelStructureWithError() (objectivec.IObject, error)
	ModelWithConfigurationError(configuration objectivec.IObject) (objectivec.IObject, error)
	InitWithArchiveData(data objectivec.IObject) MLModelAssetResourceFactoryInMemoryImpl
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelAssetResourceFactoryInMemoryImpl) Init() MLModelAssetResourceFactoryInMemoryImpl {
	rv := objc.SendIfResponds[MLModelAssetResourceFactoryInMemoryImpl](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelAssetResourceFactoryInMemoryImpl) Autorelease() MLModelAssetResourceFactoryInMemoryImpl {
	rv := objc.SendIfResponds[MLModelAssetResourceFactoryInMemoryImpl](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelAssetResourceFactoryInMemoryImpl creates a new MLModelAssetResourceFactoryInMemoryImpl instance.
func NewMLModelAssetResourceFactoryInMemoryImpl() MLModelAssetResourceFactoryInMemoryImpl {
	class := getMLModelAssetResourceFactoryInMemoryImplClass()
	rv := objc.SendIfResponds[MLModelAssetResourceFactoryInMemoryImpl](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelAssetResourceFactoryInMemoryImplWithArchiveData(data objectivec.IObject) MLModelAssetResourceFactoryInMemoryImpl {
	instance := getMLModelAssetResourceFactoryInMemoryImplClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithArchiveData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelAssetResourceFactoryInMemoryImpl{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArchiveData:"), data)
	return MLModelAssetResourceFactoryInMemoryImplFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactoryInMemoryImpl) ModelAssetDescriptionWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelAssetDescriptionWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactoryInMemoryImpl) ModelStructureWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelStructureWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactoryInMemoryImpl) ModelWithConfigurationError(configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelWithConfiguration:error:"), configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactoryInMemoryImpl) InitWithArchiveData(data objectivec.IObject) MLModelAssetResourceFactoryInMemoryImpl {
	rv := objc.SendIfResponds[MLModelAssetResourceFactoryInMemoryImpl](m.ID, objc.Sel("initWithArchiveData:"), data)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactoryInMemoryImpl) CompiledModelURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("compiledModelURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactoryInMemoryImpl) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactoryInMemoryImpl) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactoryInMemoryImpl) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactoryInMemoryImpl) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
