// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLFeatureValue] class.
var (
	_MLFeatureValueClass     MLFeatureValueClass
	_MLFeatureValueClassOnce sync.Once
)

func getMLFeatureValueClass() MLFeatureValueClass {
	_MLFeatureValueClassOnce.Do(func() {
		_MLFeatureValueClass = MLFeatureValueClass{class: objc.GetClass("MLFeatureValue")}
	})
	return _MLFeatureValueClass
}

// GetMLFeatureValueClass returns the class object for MLFeatureValue.
func GetMLFeatureValueClass() MLFeatureValueClass {
	return getMLFeatureValueClass()
}

type MLFeatureValueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLFeatureValueClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLFeatureValueClass) Alloc() MLFeatureValue {
	rv := objc.SendIfResponds[MLFeatureValue](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLFeatureValue.DebugQuickLookObject]
//   - [MLFeatureValue.GetFeatureSize]
//   - [MLFeatureValue.GetFeatureSizeNdArrayMode]
//   - [MLFeatureValue.InternalStateValue]
//   - [MLFeatureValue.ObjectValue]
//   - [MLFeatureValue.SetObjectValue]
//   - [MLFeatureValue.StateValue]
//   - [MLFeatureValue.Value]
//   - [MLFeatureValue.SetValue]
//   - [MLFeatureValue.InitWithUndefinedValueAndType]
//   - [MLFeatureValue.InitWithValueType]
//   - [MLFeatureValue.IsUndefined]
type MLFeatureValue struct {
	objectivec.Object
}

// MLFeatureValueFromID constructs a [MLFeatureValue] from an objc.ID.
func MLFeatureValueFromID(id objc.ID) MLFeatureValue {
	return MLFeatureValue{objectivec.Object{ID: id}}
}

// Ensure MLFeatureValue implements IMLFeatureValue.
var _ IMLFeatureValue = MLFeatureValue{}

// An interface definition for the [MLFeatureValue] class.
//
// # Methods
//
//   - [IMLFeatureValue.DebugQuickLookObject]
//   - [IMLFeatureValue.GetFeatureSize]
//   - [IMLFeatureValue.GetFeatureSizeNdArrayMode]
//   - [IMLFeatureValue.InternalStateValue]
//   - [IMLFeatureValue.ObjectValue]
//   - [IMLFeatureValue.SetObjectValue]
//   - [IMLFeatureValue.StateValue]
//   - [IMLFeatureValue.Value]
//   - [IMLFeatureValue.SetValue]
//   - [IMLFeatureValue.InitWithUndefinedValueAndType]
//   - [IMLFeatureValue.InitWithValueType]
//   - [IMLFeatureValue.IsUndefined]
type IMLFeatureValue interface {
	objectivec.IObject

	// Topic: Methods

	DebugQuickLookObject() objectivec.IObject
	GetFeatureSize(size []objectivec.IObject) objectivec.IObject
	GetFeatureSizeNdArrayMode(size []objectivec.IObject, mode bool) objectivec.IObject
	InternalStateValue() objectivec.IObject
	ObjectValue() objectivec.Object
	SetObjectValue(value objectivec.Object)
	StateValue() objectivec.IObject
	Value() objectivec.IObject
	SetValue(value objectivec.IObject)
	InitWithUndefinedValueAndType(type_ int64) MLFeatureValue
	InitWithValueType(value objectivec.IObject, type_ int64) MLFeatureValue
	IsUndefined() bool
}

// Init initializes the instance.
func (m MLFeatureValue) Init() MLFeatureValue {
	rv := objc.SendIfResponds[MLFeatureValue](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLFeatureValue) Autorelease() MLFeatureValue {
	rv := objc.SendIfResponds[MLFeatureValue](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLFeatureValue creates a new MLFeatureValue instance.
func NewMLFeatureValue() MLFeatureValue {
	class := getMLFeatureValueClass()
	rv := objc.SendIfResponds[MLFeatureValue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMLFeatureValueWithUndefinedValueAndType(type_ int64) MLFeatureValue {
	instance := getMLFeatureValueClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithUndefinedValueAndType:"), type_)
	return MLFeatureValueFromID(rv)
}

func NewMLFeatureValueWithValueType(value objectivec.IObject, type_ int64) MLFeatureValue {
	instance := getMLFeatureValueClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithValue:type:"), value, type_)
	return MLFeatureValueFromID(rv)
}

func (m MLFeatureValue) DebugQuickLookObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugQuickLookObject"))
	return objectivec.Object{ID: rv}
}
func (m MLFeatureValue) GetFeatureSize(size []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getFeatureSize:"), objectivec.IObjectSliceToNSArray(size))
	return objectivec.Object{ID: rv}
}
func (m MLFeatureValue) GetFeatureSizeNdArrayMode(size []objectivec.IObject, mode bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getFeatureSize:ndArrayMode:"), objectivec.IObjectSliceToNSArray(size), mode)
	return objectivec.Object{ID: rv}
}
func (m MLFeatureValue) InternalStateValue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("internalStateValue"))
	return objectivec.Object{ID: rv}
}
func (m MLFeatureValue) StateValue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("stateValue"))
	return objectivec.Object{ID: rv}
}
func (m MLFeatureValue) InitWithUndefinedValueAndType(type_ int64) MLFeatureValue {
	rv := objc.SendIfResponds[MLFeatureValue](m.ID, objc.Sel("initWithUndefinedValueAndType:"), type_)
	return rv
}
func (m MLFeatureValue) InitWithValueType(value objectivec.IObject, type_ int64) MLFeatureValue {
	rv := objc.SendIfResponds[MLFeatureValue](m.ID, objc.Sel("initWithValue:type:"), value, type_)
	return rv
}

func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueOfTypeFromObjectError(type_ int64, object objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueOfType:fromObject:error:"), type_, object, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithCGImageConstraintOptionsError(cGImage coregraphics.CGImageRef, constraint objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithCGImage:constraint:options:error:"), cGImage, constraint, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithCGImageOrientationConstraintOptionsError(cGImage coregraphics.CGImageRef, orientation uint32, constraint objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithCGImage:orientation:constraint:options:error:"), cGImage, orientation, constraint, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithCGImageOrientationPixelsWidePixelsHighPixelFormatTypeOptionsError(cGImage coregraphics.CGImageRef, orientation uint32, wide int64, high int64, type_ uint32, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithCGImage:orientation:pixelsWide:pixelsHigh:pixelFormatType:options:error:"), cGImage, orientation, wide, high, type_, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithCGImagePixelsWidePixelsHighPixelFormatTypeOptionsError(cGImage coregraphics.CGImageRef, wide int64, high int64, type_ uint32, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithCGImage:pixelsWide:pixelsHigh:pixelFormatType:options:error:"), cGImage, wide, high, type_, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithDictionaryError(dictionary objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithDictionary:error:"), dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithDouble(double float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithDouble:"), double)
	return objectivec.Object{ID: rv}
}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithImageAtURLConstraintOptionsError(url foundation.NSURL, constraint objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithImageAtURL:constraint:options:error:"), url, constraint, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithImageAtURLOrientationConstraintOptionsError(url foundation.NSURL, orientation uint32, constraint objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithImageAtURL:orientation:constraint:options:error:"), url, orientation, constraint, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithImageAtURLOrientationPixelsWidePixelsHighPixelFormatTypeOptionsError(url foundation.NSURL, orientation uint32, wide int64, high int64, type_ uint32, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithImageAtURL:orientation:pixelsWide:pixelsHigh:pixelFormatType:options:error:"), url, orientation, wide, high, type_, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithImageAtURLPixelsWidePixelsHighPixelFormatTypeOptionsError(url foundation.NSURL, wide int64, high int64, type_ uint32, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithImageAtURL:pixelsWide:pixelsHigh:pixelFormatType:options:error:"), url, wide, high, type_, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithInt64(int64_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithInt64:"), int64_)
	return objectivec.Object{ID: rv}
}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithInt64KeyDictionary(dictionary objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithInt64KeyDictionary:"), dictionary)
	return objectivec.Object{ID: rv}
}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithMultiArray(array objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithMultiArray:"), array)
	return objectivec.Object{ID: rv}
}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithPixelBuffer(buffer corevideo.CVImageBufferRef) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithPixelBuffer:"), buffer)
	return objectivec.Object{ID: rv}
}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithSequence(sequence objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithSequence:"), sequence)
	return objectivec.Object{ID: rv}
}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithState(state objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithState:"), state)
	return objectivec.Object{ID: rv}
}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithString(string_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithString:"), string_)
	return objectivec.Object{ID: rv}
}
func (_MLFeatureValueClass MLFeatureValueClass) FeatureValueWithStringKeyDictionary(dictionary objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("featureValueWithStringKeyDictionary:"), dictionary)
	return objectivec.Object{ID: rv}
}
func (_MLFeatureValueClass MLFeatureValueClass) InternalFeatureValueWithState(state objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("internalFeatureValueWithState:"), state)
	return objectivec.Object{ID: rv}
}
func (_MLFeatureValueClass MLFeatureValueClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLFeatureValueClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_MLFeatureValueClass MLFeatureValueClass) UndefinedFeatureValueWithType(type_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureValueClass.class), objc.Sel("undefinedFeatureValueWithType:"), type_)
	return objectivec.Object{ID: rv}
}
func (_MLFeatureValueClass MLFeatureValueClass) VisionCropAndScaleOptionFromOptions(options objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_MLFeatureValueClass.class), objc.Sel("visionCropAndScaleOptionFromOptions:"), options)
	return rv
}

func (m MLFeatureValue) ObjectValue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("objectValue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (m MLFeatureValue) SetObjectValue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setObjectValue:"), value)
}
func (m MLFeatureValue) IsUndefined() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isUndefined"))
	return rv
}
func (m MLFeatureValue) Value() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("value"))
	return objectivec.Object{ID: rv}
}
func (m MLFeatureValue) SetValue(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setValue:"), value)
}
