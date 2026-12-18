// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNeuralNetworkV1Container] class.
var (
	_MLNeuralNetworkV1ContainerClass     MLNeuralNetworkV1ContainerClass
	_MLNeuralNetworkV1ContainerClassOnce sync.Once
)

func getMLNeuralNetworkV1ContainerClass() MLNeuralNetworkV1ContainerClass {
	_MLNeuralNetworkV1ContainerClassOnce.Do(func() {
		_MLNeuralNetworkV1ContainerClass = MLNeuralNetworkV1ContainerClass{class: objc.GetClass("MLNeuralNetworkV1Container")}
	})
	return _MLNeuralNetworkV1ContainerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNeuralNetworkV1ContainerClass returns the class object for MLNeuralNetworkV1Container.
func GetMLNeuralNetworkV1ContainerClass() MLNeuralNetworkV1ContainerClass {
	return getMLNeuralNetworkV1ContainerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNeuralNetworkV1ContainerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNeuralNetworkV1ContainerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNeuralNetworkV1ContainerClass) Alloc() MLNeuralNetworkV1Container {
	rv := objc.SendIfResponds[MLNeuralNetworkV1Container](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNeuralNetworkV1Container struct {
	MLNeuralNetworkContainer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNeuralNetworkV1ContainerFromID constructs a [MLNeuralNetworkV1Container] from an objc.ID.
func MLNeuralNetworkV1ContainerFromID(id objc.ID) MLNeuralNetworkV1Container {
	return MLNeuralNetworkV1Container{MLNeuralNetworkContainer: MLNeuralNetworkContainerFromID(id)}
}

// Ensure MLNeuralNetworkV1Container implements IMLNeuralNetworkV1Container.
var _ IMLNeuralNetworkV1Container = MLNeuralNetworkV1Container{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNeuralNetworkV1Container] class.
type IMLNeuralNetworkV1Container interface {
	IMLNeuralNetworkContainer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNeuralNetworkV1Container) Init() MLNeuralNetworkV1Container {
	rv := objc.SendIfResponds[MLNeuralNetworkV1Container](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNeuralNetworkV1Container) Autorelease() MLNeuralNetworkV1Container {
	rv := objc.SendIfResponds[MLNeuralNetworkV1Container](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNeuralNetworkV1Container creates a new MLNeuralNetworkV1Container instance.
func NewMLNeuralNetworkV1Container() MLNeuralNetworkV1Container {
	class := getMLNeuralNetworkV1ContainerClass()
	rv := objc.SendIfResponds[MLNeuralNetworkV1Container](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkV1ContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject) MLNeuralNetworkV1Container {
	instance := getMLNeuralNetworkV1ContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkV1Container{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:"), descriptions, description, names, name, labels, encrypted, info)
	return MLNeuralNetworkV1ContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkV1ContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject, info2 objectivec.IObject) MLNeuralNetworkV1Container {
	instance := getMLNeuralNetworkV1ContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:compilerVersionInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkV1Container{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:compilerVersionInfo:"), descriptions, description, names, name, labels, encrypted, info, info2)
	return MLNeuralNetworkV1ContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkV1ContainerWithFilePathInputLayerNamesOutputLayerNamesParameters(path objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, parameters objectivec.IObject) MLNeuralNetworkV1Container {
	instance := getMLNeuralNetworkV1ContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFilePath:inputLayerNames:outputLayerNames:parameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkV1Container{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilePath:inputLayerNames:outputLayerNames:parameters:"), path, names, names2, parameters)
	return MLNeuralNetworkV1ContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNeuralNetworkV1ContainerClass MLNeuralNetworkV1ContainerClass) ReaderFromArchiveError(archive unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNeuralNetworkV1ContainerClass.class), objc.Sel("readerFromArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
