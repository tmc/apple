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

// The class instance for the [MLModelIOUtils] class.
var (
	_MLModelIOUtilsClass     MLModelIOUtilsClass
	_MLModelIOUtilsClassOnce sync.Once
)

func getMLModelIOUtilsClass() MLModelIOUtilsClass {
	_MLModelIOUtilsClassOnce.Do(func() {
		_MLModelIOUtilsClass = MLModelIOUtilsClass{class: objc.GetClass("MLModelIOUtils")}
	})
	return _MLModelIOUtilsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelIOUtilsClass returns the class object for MLModelIOUtils.
func GetMLModelIOUtilsClass() MLModelIOUtilsClass {
	return getMLModelIOUtilsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelIOUtilsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelIOUtilsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelIOUtilsClass) Alloc() MLModelIOUtils {
	rv := objc.SendIfResponds[MLModelIOUtils](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelIOUtils struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelIOUtilsFromID constructs a [MLModelIOUtils] from an objc.ID.
func MLModelIOUtilsFromID(id objc.ID) MLModelIOUtils {
	return MLModelIOUtils{objectivec.Object{ID: id}}
}

// Ensure MLModelIOUtils implements IMLModelIOUtils.
var _ IMLModelIOUtils = MLModelIOUtils{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelIOUtils] class.
type IMLModelIOUtils interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelIOUtils) Init() MLModelIOUtils {
	rv := objc.SendIfResponds[MLModelIOUtils](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelIOUtils) Autorelease() MLModelIOUtils {
	rv := objc.SendIfResponds[MLModelIOUtils](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelIOUtils creates a new MLModelIOUtils instance.
func NewMLModelIOUtils() MLModelIOUtils {
	class := getMLModelIOUtilsClass()
	rv := objc.SendIfResponds[MLModelIOUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) DefaultFunctionNameFromDescriptionSpecification(specification unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("defaultFunctionNameFromDescriptionSpecification:"), specification)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) DescriptionFromProto(proto unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("descriptionFromProto:"), proto)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) DeserializeInterfaceFormatArchiveError(format unsafe.Pointer, archive unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("deserializeInterfaceFormat:archive:error:"), format, archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("deserializeInterfaceFormat:archive:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) DeserializeMetadataAndInterfaceFromArchiveError(archive unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("deserializeMetadataAndInterfaceFromArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) DeserializeVersionInfoFromArchiveError(archive unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("deserializeVersionInfoFromArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) FeatureDescriptionsFromProto(proto unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("featureDescriptionsFromProto:"), proto)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) FunctionDescriptionsFromDescriptionSpecification(specification unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("functionDescriptionsFromDescriptionSpecification:"), specification)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) InputDescriptionFromInterface(interface_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("inputDescriptionFromInterface:"), interface_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) LoadFromModelSpecificationInArchiveWithClassVersionInfoConfigurationError(archive unsafe.Pointer, class objc.Class, info objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("loadFromModelSpecificationInArchive:withClass:versionInfo:configuration:error:"), archive, class, info, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) OrderedFeatureNamesFromInterfaceForInput(interface_ unsafe.Pointer, input bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("orderedFeatureNamesFromInterface:forInput:"), interface_, input)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) OrderedInputFeatureNamesFromInterface(interface_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("orderedInputFeatureNamesFromInterface:"), interface_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) OrderedNamesFromProto(proto unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("orderedNamesFromProto:"), proto)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) OrderedOutputFeatureNamesFromInterface(interface_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("orderedOutputFeatureNamesFromInterface:"), interface_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) OrderedStateFeatureNamesFromInterface(interface_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("orderedStateFeatureNamesFromInterface:"), interface_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) OutputDescriptionFromInterface(interface_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("outputDescriptionFromInterface:"), interface_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) PopulateConstraintsForArrayFeatureTypeDataTypeConstraintClassDefaultOptionalValue(type_ unsafe.Pointer, type_2 int64, class objc.Class, value objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("populateConstraintsForArrayFeatureType:dataType:constraintClass:defaultOptionalValue:"), type_, type_2, class, value)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) PopulateConstraintsForFeatureDescription(description unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("populateConstraintsForFeatureDescription:"), description)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) PopulateConstraintsForImageFeatureDescription(description unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("populateConstraintsForImageFeatureDescription:"), description)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) PopulateConstraintsForImageFeatureDescriptionElement(element unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("populateConstraintsForImageFeatureDescriptionElement:"), element)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) RangeFromAllowedSizeRangeProtoMessage(message unsafe.Pointer) foundation.NSRange {
	rv := objc.SendIfResponds[foundation.NSRange](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("rangeFromAllowedSizeRangeProtoMessage:"), message)
	return foundation.NSRange(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) SerializeInterfaceFormatArchiveError(format unsafe.Pointer, archive unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("serializeInterfaceFormat:archive:error:"), format, archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("serializeInterfaceFormat:archive:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) SerializeMetadataAndInterfaceFromSpecificationArchiveError(specification unsafe.Pointer, archive unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("serializeMetadataAndInterfaceFromSpecification:archive:error:"), specification, archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("serializeMetadataAndInterfaceFromSpecification:archive:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) SerializeSpecificationToArchiveError(specification unsafe.Pointer, archive unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("serializeSpecification:toArchive:error:"), specification, archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) SerializeVersionInfoArchiveError(info objectivec.IObject, archive unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("serializeVersionInfo:archive:error:"), info, archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("serializeVersionInfo:archive:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) SpecificationURLFromModelAtURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("specificationURLFromModelAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) StateDescriptionFromInterface(interface_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("stateDescriptionFromInterface:"), interface_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) TrainingInputDescriptionFromInterface(interface_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("trainingInputDescriptionFromInterface:"), interface_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelIOUtilsClass MLModelIOUtilsClass) VersionForSerializedSpecificationOptionsError(specification unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelIOUtilsClass.class), objc.Sel("versionForSerializedSpecification:options:error:"), specification, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
