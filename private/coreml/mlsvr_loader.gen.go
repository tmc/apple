// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSVRLoader] class.
var (
	_MLSVRLoaderClass     MLSVRLoaderClass
	_MLSVRLoaderClassOnce sync.Once
)

func getMLSVRLoaderClass() MLSVRLoaderClass {
	_MLSVRLoaderClassOnce.Do(func() {
		_MLSVRLoaderClass = MLSVRLoaderClass{class: objc.GetClass("MLSVRLoader")}
	})
	return _MLSVRLoaderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSVRLoaderClass returns the class object for MLSVRLoader.
func GetMLSVRLoaderClass() MLSVRLoaderClass {
	return getMLSVRLoaderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSVRLoaderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSVRLoaderClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSVRLoaderClass) Alloc() MLSVRLoader {
	rv := objc.SendIfResponds[MLSVRLoader](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLSVRLoader.DebugDescription]
//   - [MLSVRLoader.Description]
//   - [MLSVRLoader.Hash]
//   - [MLSVRLoader.Superclass]
type MLSVRLoader struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSVRLoaderFromID constructs a [MLSVRLoader] from an objc.ID.
func MLSVRLoaderFromID(id objc.ID) MLSVRLoader {
	return MLSVRLoader{objectivec.Object{ID: id}}
}

// Ensure MLSVRLoader implements IMLSVRLoader.
var _ IMLSVRLoader = MLSVRLoader{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSVRLoader] class.
//
// # Methods
//
//   - [IMLSVRLoader.DebugDescription]
//   - [IMLSVRLoader.Description]
//   - [IMLSVRLoader.Hash]
//   - [IMLSVRLoader.Superclass]
type IMLSVRLoader interface {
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
func (m MLSVRLoader) Init() MLSVRLoader {
	rv := objc.SendIfResponds[MLSVRLoader](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSVRLoader) Autorelease() MLSVRLoader {
	rv := objc.SendIfResponds[MLSVRLoader](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSVRLoader creates a new MLSVRLoader instance.
func NewMLSVRLoader() MLSVRLoader {
	class := getMLSVRLoaderClass()
	rv := objc.SendIfResponds[MLSVRLoader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSVRLoaderClass MLSVRLoaderClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLSVRLoaderClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVRLoader) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVRLoader) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVRLoader) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVRLoader) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
