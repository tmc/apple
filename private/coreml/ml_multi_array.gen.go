// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLMultiArray] class.
var (
	_MLMultiArrayClass     MLMultiArrayClass
	_MLMultiArrayClassOnce sync.Once
)

func getMLMultiArrayClass() MLMultiArrayClass {
	_MLMultiArrayClassOnce.Do(func() {
		_MLMultiArrayClass = MLMultiArrayClass{class: objc.GetClass("MLMultiArray")}
	})
	return _MLMultiArrayClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLMultiArrayClass returns the class object for MLMultiArray.
func GetMLMultiArrayClass() MLMultiArrayClass {
	return getMLMultiArrayClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLMultiArrayClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLMultiArrayClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLMultiArray extends [publicapi.MLMultiArray] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLMultiArray{MLMultiArray: x}
//
// # Methods
//
//   - [MLMultiArray.CopyIntoMultiArrayError]
//   - [MLMultiArray.DebugQuickLookObject]
//   - [MLMultiArray.DoublePointer]
//   - [MLMultiArray.FillWithNumber]
//   - [MLMultiArray.Float32Pointer]
//   - [MLMultiArray.GetContiguousFirstMajorFloat32BufferWithHandler]
//   - [MLMultiArray.IsContiguousInOrder]
//   - [MLMultiArray.IsEqualToMultiArray]
//   - [MLMultiArray.MultiArrayBuffer]
//   - [MLMultiArray.MultiArrayViewExpandingDimensionsAtAxis]
//   - [MLMultiArray.NumberArray]
//   - [MLMultiArray.NumberAtOffset]
//   - [MLMultiArray.OffsetForKeyedSubscript]
//   - [MLMultiArray.RenderTo32BGRAPixelBufferChannelOrderIsBGRError]
//   - [MLMultiArray.RenderToCVPixelBufferChannelOrderIsBGRError]
//   - [MLMultiArray.RenderToOneComponent16HalfPixelBufferError]
//   - [MLMultiArray.RenderToOneComponent8PixelBufferError]
//   - [MLMultiArray.SetNumberAtOffset]
//   - [MLMultiArray.SetRangeWithRawDataDestIndexError]
//   - [MLMultiArray.SliceAtOriginShapeSqueezeError]
//   - [MLMultiArray.Squeeze]
//   - [MLMultiArray.SqueezeDimensionsError]
//   - [MLMultiArray.VectorizeIntoMultiArrayStorageOrderError]
//   - [MLMultiArray.InitWithArrayDataType]
//   - [MLMultiArray.InitWithBytesNoCopyShapeDataTypeStridesDeallocatorMutableShapedBufferProviderError]
//   - [MLMultiArray.InitWithBytesNoCopyShapeDataTypeStridesMutableShapedBufferProvider]
//   - [MLMultiArray.InitWithPixelBufferShapeStrides]
//   - [MLMultiArray.InitWithPixelBufferShapeStridesMutableShapedBufferProvider]
//   - [MLMultiArray.InitWithScalarsShapeDataType]
//   - [MLMultiArray.InitWithShapeDataTypeStorageOrderBufferAlignment]
//   - [MLMultiArray.InitWithShapeDataTypeStorageOrderError]
//   - [MLMultiArray.BackingPixelBufferWasLocked]
//   - [MLMultiArray.Bytes]
//   - [MLMultiArray.IsContiguous]
//   - [MLMultiArray.MtlBuffer]
//   - [MLMultiArray.MutableBytes]
//   - [MLMultiArray.NumberOfBytesPerElement]
//   - [MLMultiArray.GetContiguousFirstMajorFloat32BufferWithHandlerSync]
//   - [MLMultiArray.InitWithBytesNoCopyShapeDataTypeStridesMutableShapedBufferProviderSync]
//   - [MLMultiArray.InitWithPixelBufferShapeStridesMutableShapedBufferProviderSync]
type MLMultiArray struct {
	publicapi.MLMultiArray
}

var _ publicapi.IMLMultiArray = MLMultiArray{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) CopyIntoMultiArrayError(array objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("copyIntoMultiArray:error:"), array, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("copyIntoMultiArray:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) DebugQuickLookObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugQuickLookObject"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) DoublePointer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("doublePointer"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) FillWithNumber(number objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("fillWithNumber:"), number)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) Float32Pointer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("float32Pointer"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) GetContiguousFirstMajorFloat32BufferWithHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("getContiguousFirstMajorFloat32BufferWithHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) IsContiguousInOrder(order int64) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isContiguousInOrder:"), order)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) IsEqualToMultiArray(array objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isEqualToMultiArray:"), array)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) MultiArrayBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("multiArrayBuffer"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) MultiArrayViewExpandingDimensionsAtAxis(axis int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("multiArrayViewExpandingDimensionsAtAxis:"), axis)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) NumberArray() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("numberArray"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) NumberAtOffset(offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("numberAtOffset:"), offset)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) OffsetForKeyedSubscript(subscript objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("offsetForKeyedSubscript:"), subscript)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) RenderTo32BGRAPixelBufferChannelOrderIsBGRError(buffer corevideo.CVImageBufferRef, bgr bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("renderTo32BGRAPixelBuffer:channelOrderIsBGR:error:"), buffer, bgr, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("renderTo32BGRAPixelBuffer:channelOrderIsBGR:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) RenderToCVPixelBufferChannelOrderIsBGRError(buffer corevideo.CVImageBufferRef, bgr bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("renderToCVPixelBuffer:channelOrderIsBGR:error:"), buffer, bgr, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("renderToCVPixelBuffer:channelOrderIsBGR:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) RenderToOneComponent16HalfPixelBufferError(buffer corevideo.CVImageBufferRef) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("renderToOneComponent16HalfPixelBuffer:error:"), buffer, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("renderToOneComponent16HalfPixelBuffer:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) RenderToOneComponent8PixelBufferError(buffer corevideo.CVImageBufferRef) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("renderToOneComponent8PixelBuffer:error:"), buffer, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("renderToOneComponent8PixelBuffer:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) SetNumberAtOffset(number objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNumber:atOffset:"), number, offset)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) SetRangeWithRawDataDestIndexError(data objectivec.IObject, index uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("setRangeWithRawData:destIndex:error:"), data, index, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setRangeWithRawData:destIndex:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) SliceAtOriginShapeSqueezeError(origin objectivec.IObject, shape objectivec.IObject, squeeze bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("sliceAtOrigin:shape:squeeze:error:"), origin, shape, squeeze, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) Squeeze() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("squeeze"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) SqueezeDimensionsError(dimensions objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("squeezeDimensions:error:"), dimensions, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) VectorizeIntoMultiArrayStorageOrderError(array objectivec.IObject, order int64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("vectorizeIntoMultiArray:storageOrder:error:"), array, order, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("vectorizeIntoMultiArray:storageOrder:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) InitWithArrayDataType(array objectivec.IObject, type_ int64) publicapi.MLMultiArray {
	rv := objc.SendIfResponds[publicapi.MLMultiArray](m.ID, objc.Sel("initWithArray:dataType:"), array, type_)
	return rv
}

var _mlmultiarray_initwithbytesnocopy_shape_datatype_strides_deallocator_mutableshapedbufferprovider_error_p4_key byte
var _mlmultiarray_initwithbytesnocopy_shape_datatype_strides_deallocator_mutableshapedbufferprovider_error_p5_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) InitWithBytesNoCopyShapeDataTypeStridesDeallocatorMutableShapedBufferProviderError(copy_ unsafe.Pointer, shape objectivec.IObject, type_ int64, strides objectivec.IObject, deallocator func(), provider func()) (publicapi.MLMultiArray, error) {
	_block4, _cleanup4 := NewVoidBlock(deallocator)
	defer _cleanup4()
	_block5, _cleanup5 := NewVoidBlock(provider)
	defer _cleanup5()
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithBytesNoCopy:shape:dataType:strides:deallocator:mutableShapedBufferProvider:error:"), copy_, shape, type_, strides, objc.ID(_block4), objc.ID(_block5), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.MLMultiArray{}, foundation.NSErrorFrom(errorPtr)
	}
	objc.AssociateBlockWithReceiver(rv, &_mlmultiarray_initwithbytesnocopy_shape_datatype_strides_deallocator_mutableshapedbufferprovider_error_p4_key, objc.Block(_block4))
	objc.AssociateBlockWithReceiver(rv, &_mlmultiarray_initwithbytesnocopy_shape_datatype_strides_deallocator_mutableshapedbufferprovider_error_p5_key, objc.Block(_block5))
	return publicapi.MLMultiArrayFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) InitWithBytesNoCopyShapeDataTypeStridesMutableShapedBufferProvider(copy_ unsafe.Pointer, shape objectivec.IObject, type_ int64, strides objectivec.IObject, provider VoidHandler) publicapi.MLMultiArray {
	_block4, _cleanup4 := NewVoidBlock(provider)
	defer _cleanup4()
	rv := objc.SendIfResponds[publicapi.MLMultiArray](m.ID, objc.Sel("initWithBytesNoCopy:shape:dataType:strides:mutableShapedBufferProvider:"), copy_, shape, type_, strides, _block4)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) InitWithPixelBufferShapeStrides(buffer corevideo.CVImageBufferRef, shape objectivec.IObject, strides objectivec.IObject) publicapi.MLMultiArray {
	rv := objc.SendIfResponds[publicapi.MLMultiArray](m.ID, objc.Sel("initWithPixelBuffer:shape:strides:"), buffer, shape, strides)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) InitWithPixelBufferShapeStridesMutableShapedBufferProvider(buffer corevideo.CVImageBufferRef, shape objectivec.IObject, strides objectivec.IObject, provider VoidHandler) publicapi.MLMultiArray {
	_block3, _cleanup3 := NewVoidBlock(provider)
	defer _cleanup3()
	rv := objc.SendIfResponds[publicapi.MLMultiArray](m.ID, objc.Sel("initWithPixelBuffer:shape:strides:mutableShapedBufferProvider:"), buffer, shape, strides, _block3)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) InitWithScalarsShapeDataType(scalars objectivec.IObject, shape objectivec.IObject, type_ int64) publicapi.MLMultiArray {
	rv := objc.SendIfResponds[publicapi.MLMultiArray](m.ID, objc.Sel("initWithScalars:shape:dataType:"), scalars, shape, type_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) InitWithShapeDataTypeStorageOrderBufferAlignment(shape objectivec.IObject, type_ int64, order int64, alignment uint64) publicapi.MLMultiArray {
	rv := objc.SendIfResponds[publicapi.MLMultiArray](m.ID, objc.Sel("initWithShape:dataType:storageOrder:bufferAlignment:"), shape, type_, order, alignment)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) InitWithShapeDataTypeStorageOrderError(shape objectivec.IObject, type_ int64, order int64) (publicapi.MLMultiArray, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithShape:dataType:storageOrder:error:"), shape, type_, order, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.MLMultiArray{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.MLMultiArrayFromID(rv), nil

}

func (_MLMultiArrayClass MLMultiArrayClass) _multiArrayByConcatenatingMultiArraysAlongAxisDataType(arrays objectivec.IObject, axis int64, type_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayClass.class), objc.Sel("_multiArrayByConcatenatingMultiArrays:alongAxis:dataType:"), arrays, axis, type_)
	return objectivec.Object{ID: rv}
}
func (_MLMultiArrayClass MLMultiArrayClass) _shapeOfNestedArrayError(array objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayClass.class), objc.Sel("_shapeOfNestedArray:error:"), array, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// ShapeOfNestedArrayError is an exported wrapper for the private method _shapeOfNestedArrayError.
func (_MLMultiArrayClass MLMultiArrayClass) ShapeOfNestedArrayError(array objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_MLMultiArrayClass.class), objc.Sel("_shapeOfNestedArray:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_shapeOfNestedArray:error:"}
		return nil, err
	}
	return _MLMultiArrayClass._shapeOfNestedArrayError(array)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanShapeOfNestedArrayError reports whether the receiver responds to the private selector _shapeOfNestedArray:error:.
func (_MLMultiArrayClass MLMultiArrayClass) CanShapeOfNestedArrayError() bool {
	return objc.RespondsToSelector(objc.ID(_MLMultiArrayClass.class), objc.Sel("_shapeOfNestedArray:error:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) CppStorageOrder(order int64) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_MLMultiArrayClass.class), objc.Sel("cppStorageOrder:"), order)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) DoubleMatrixWithValuesError(values objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayClass.class), objc.Sel("doubleMatrixWithValues:error:"), values, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) DoubleMultiArrayWithCopyOfMultiArray(array objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayClass.class), objc.Sel("doubleMultiArrayWithCopyOfMultiArray:"), array)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) DoubleMultiArrayWithShapeValueArrayError(shape objectivec.IObject, array objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayClass.class), objc.Sel("doubleMultiArrayWithShape:valueArray:error:"), shape, array, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) DoubleVectorWithValues(values objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayClass.class), objc.Sel("doubleVectorWithValues:"), values)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) Float32MatrixWithValuesError(values objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayClass.class), objc.Sel("float32MatrixWithValues:error:"), values, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) GetShapeOfArrayOfSameLengthArraysNumberOfRowsNumberOfColumnsError(arrays objectivec.IObject) (uint64, uint64, error) {
	var rows uint64
	var columns uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLMultiArrayClass.class), objc.Sel("getShapeOfArrayOfSameLengthArrays:numberOfRows:numberOfColumns:error:"), arrays, unsafe.Pointer(&rows), unsafe.Pointer(&columns), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, 0, errors.New("getShapeOfArrayOfSameLengthArrays:numberOfRows:numberOfColumns:error: returned NO with nil NSError")
	}
	return rows, columns, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) MultiArrayByConcatenatingMultiArraysAlongAxisDataType(arrays objectivec.IObject, axis int64, type_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayClass.class), objc.Sel("multiArrayByConcatenatingMultiArrays:alongAxis:dataType:"), arrays, axis, type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) MultiArrayOwningBufferObjectOfPortError(port E5rtIOPortRef) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayClass.class), objc.Sel("multiArrayOwningBufferObjectOfPort:error:"), port, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) NewMultiArrayForStateStridesDtypeError(state objectivec.IObject, strides objectivec.IObject, dtype int64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayClass.class), objc.Sel("newMultiArrayForState:strides:dtype:error:"), state, strides, dtype, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) PixelBufferBGRA8FromMultiArrayCHWChannelOrderIsBGRError(chw objectivec.IObject, bgr bool) (corevideo.CVImageBufferRef, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[corevideo.CVImageBufferRef](objc.ID(_MLMultiArrayClass.class), objc.Sel("pixelBufferBGRA8FromMultiArrayCHW:channelOrderIsBGR:error:"), chw, bgr, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(corevideo.CVImageBufferRef), foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) PixelBufferGray16HalfFromMultiArrayHWError(hw objectivec.IObject) (corevideo.CVImageBufferRef, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[corevideo.CVImageBufferRef](objc.ID(_MLMultiArrayClass.class), objc.Sel("pixelBufferGray16HalfFromMultiArrayHW:error:"), hw, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(corevideo.CVImageBufferRef), foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) PixelBufferGray8FromMultiArrayHWError(hw objectivec.IObject) (corevideo.CVImageBufferRef, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[corevideo.CVImageBufferRef](objc.ID(_MLMultiArrayClass.class), objc.Sel("pixelBufferGray8FromMultiArrayHW:error:"), hw, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(corevideo.CVImageBufferRef), foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) StringForDataType(type_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayClass.class), objc.Sel("stringForDataType:"), type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLMultiArrayClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) ValidateMultiArraysForConcatenatingAlongAxisNormalizedAxisReason(arrays objectivec.IObject, axis int64, reason *objc.ID) (uint64, bool) {
	var axis2 uint64
	rv := objc.SendIfResponds[bool](objc.ID(_MLMultiArrayClass.class), objc.Sel("validateMultiArrays:forConcatenatingAlongAxis:normalizedAxis:reason:"), arrays, axis, unsafe.Pointer(&axis2), unsafe.Pointer(reason))
	return axis2, rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayClass MLMultiArrayClass) ValidateNestedArrayError(array objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLMultiArrayClass.class), objc.Sel("validateNestedArray:error:"), array, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("validateNestedArray:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) BackingPixelBufferWasLocked() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("backingPixelBufferWasLocked"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) Bytes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("bytes"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) IsContiguous() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isContiguous"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) MtlBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("mtlBuffer"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) MutableBytes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("mutableBytes"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArray) NumberOfBytesPerElement() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("numberOfBytesPerElement"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetContiguousFirstMajorFloat32BufferWithHandlerSync is a synchronous wrapper around [MLMultiArray.GetContiguousFirstMajorFloat32BufferWithHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLMultiArray) GetContiguousFirstMajorFloat32BufferWithHandlerSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	m.GetContiguousFirstMajorFloat32BufferWithHandler(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithBytesNoCopyShapeDataTypeStridesMutableShapedBufferProviderSync is a synchronous wrapper around [MLMultiArray.InitWithBytesNoCopyShapeDataTypeStridesMutableShapedBufferProvider].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLMultiArray) InitWithBytesNoCopyShapeDataTypeStridesMutableShapedBufferProviderSync(ctx context.Context, copy_ unsafe.Pointer, shape objectivec.IObject, type_ int64, strides objectivec.IObject) error {
	done := make(chan struct{}, 1)
	m.InitWithBytesNoCopyShapeDataTypeStridesMutableShapedBufferProvider(copy_, shape, type_, strides, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithPixelBufferShapeStridesMutableShapedBufferProviderSync is a synchronous wrapper around [MLMultiArray.InitWithPixelBufferShapeStridesMutableShapedBufferProvider].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLMultiArray) InitWithPixelBufferShapeStridesMutableShapedBufferProviderSync(ctx context.Context, buffer corevideo.CVImageBufferRef, shape objectivec.IObject, strides objectivec.IObject) error {
	done := make(chan struct{}, 1)
	m.InitWithPixelBufferShapeStridesMutableShapedBufferProvider(buffer, shape, strides, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
