// Code generated from Apple documentation for espresso. DO NOT EDIT.

package espresso

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/appleneuralengine"
)

// The class instance for the [ETDataTensor] class.
var (
	_ETDataTensorClass     ETDataTensorClass
	_ETDataTensorClassOnce sync.Once
)

func getETDataTensorClass() ETDataTensorClass {
	_ETDataTensorClassOnce.Do(func() {
		_ETDataTensorClass = ETDataTensorClass{class: objc.GetClass("ETDataTensor")}
	})
	return _ETDataTensorClass
}

// GetETDataTensorClass returns the class object for ETDataTensor.
func GetETDataTensorClass() ETDataTensorClass {
	return getETDataTensorClass()
}

type ETDataTensorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ec ETDataTensorClass) Class() objc.Class {
	return ec.class
}

// Alloc allocates memory for a new instance of the class.
func (ec ETDataTensorClass) Alloc() ETDataTensor {
	rv := objc.SendIfResponds[ETDataTensor](objc.ID(ec.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ETDataTensor.AllocatedImageData]
//   - [ETDataTensor.SetAllocatedImageData]
//   - [ETDataTensor.Blob]
//   - [ETDataTensor.SetBlob]
//   - [ETDataTensor.DataArray]
//   - [ETDataTensor.SetDataArray]
//   - [ETDataTensor.DataPointer]
//   - [ETDataTensor.SetDataPointer]
//   - [ETDataTensor.Float_buffer]
//   - [ETDataTensor.SetFloat_buffer]
//   - [ETDataTensor.ImageBuffer]
//   - [ETDataTensor.SetImageBuffer]
//   - [ETDataTensor.MaxNumberOfElements]
//   - [ETDataTensor.SetMaxNumberOfElements]
//   - [ETDataTensor.Shape]
//   - [ETDataTensor.SetShape]
//   - [ETDataTensor.Strides]
//   - [ETDataTensor.SetStrides]
//   - [ETDataTensor.Type]
//   - [ETDataTensor.SetType]
//   - [ETDataTensor.InitWithCVPixelBufferImageParametersError]
//   - [ETDataTensor.InitWithDataTypeShapeStrides]
type ETDataTensor struct {
	objectivec.Object
}

// ETDataTensorFromID constructs a [ETDataTensor] from an objc.ID.
func ETDataTensorFromID(id objc.ID) ETDataTensor {
	return ETDataTensor{objectivec.Object{ID: id}}
}

// Ensure ETDataTensor implements IETDataTensor.
var _ IETDataTensor = ETDataTensor{}

// An interface definition for the [ETDataTensor] class.
//
// # Methods
//
//   - [IETDataTensor.AllocatedImageData]
//   - [IETDataTensor.SetAllocatedImageData]
//   - [IETDataTensor.Blob]
//   - [IETDataTensor.SetBlob]
//   - [IETDataTensor.DataArray]
//   - [IETDataTensor.SetDataArray]
//   - [IETDataTensor.DataPointer]
//   - [IETDataTensor.SetDataPointer]
//   - [IETDataTensor.Float_buffer]
//   - [IETDataTensor.SetFloat_buffer]
//   - [IETDataTensor.ImageBuffer]
//   - [IETDataTensor.SetImageBuffer]
//   - [IETDataTensor.MaxNumberOfElements]
//   - [IETDataTensor.SetMaxNumberOfElements]
//   - [IETDataTensor.Shape]
//   - [IETDataTensor.SetShape]
//   - [IETDataTensor.Strides]
//   - [IETDataTensor.SetStrides]
//   - [IETDataTensor.Type]
//   - [IETDataTensor.SetType]
//   - [IETDataTensor.InitWithCVPixelBufferImageParametersError]
//   - [IETDataTensor.InitWithDataTypeShapeStrides]
type IETDataTensor interface {
	objectivec.IObject

	// Topic: Methods

	AllocatedImageData() unsafe.Pointer
	SetAllocatedImageData(value unsafe.Pointer)
	Blob() unsafe.Pointer
	SetBlob(value unsafe.Pointer)
	DataArray() foundation.INSArray
	SetDataArray(value foundation.INSArray)
	DataPointer() unsafe.Pointer
	SetDataPointer(value unsafe.Pointer)
	Float_buffer() appleneuralengine.FloatBuffer
	SetFloat_buffer(value appleneuralengine.FloatBuffer)
	ImageBuffer() appleneuralengine.VImageBuffer
	SetImageBuffer(value appleneuralengine.VImageBuffer)
	MaxNumberOfElements() foundation.NSNumber
	SetMaxNumberOfElements(value foundation.NSNumber)
	Shape() foundation.INSArray
	SetShape(value foundation.INSArray)
	Strides() foundation.INSArray
	SetStrides(value foundation.INSArray)
	Type() uint64
	SetType(value uint64)
	InitWithCVPixelBufferImageParametersError(buffer corevideo.CVImageBufferRef, parameters objectivec.IObject) (ETDataTensor, error)
	InitWithDataTypeShapeStrides(data unsafe.Pointer, type_ uint64, shape objectivec.IObject, strides objectivec.IObject) ETDataTensor
}

// Init initializes the instance.
func (e ETDataTensor) Init() ETDataTensor {
	rv := objc.SendIfResponds[ETDataTensor](e.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (e ETDataTensor) Autorelease() ETDataTensor {
	rv := objc.SendIfResponds[ETDataTensor](e.ID, objc.Sel("autorelease"))
	return rv
}

// NewETDataTensor creates a new ETDataTensor instance.
func NewETDataTensor() ETDataTensor {
	class := getETDataTensorClass()
	rv := objc.SendIfResponds[ETDataTensor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewETDataTensorWithBlobContainer(container unsafe.Pointer) ETDataTensor {
	panic("espresso: NewETDataTensorWithBlobContainer (initWithBlobContainer:) uses C++ std::shared_ptr by value; unsupported ABI")
}

func NewETDataTensorWithBlobContainerDirectBind(container unsafe.Pointer, bind bool) ETDataTensor {
	panic("espresso: NewETDataTensorWithBlobContainerDirectBind (initWithBlobContainer:directBind:) uses C++ std::shared_ptr by value; unsupported ABI")
}

func NewETDataTensorWithCVPixelBufferImageParametersError(buffer corevideo.CVImageBufferRef, parameters objectivec.IObject) (ETDataTensor, error) {
	var errorPtr objc.ID
	instance := getETDataTensorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCVPixelBuffer:imageParameters:error:"), buffer, parameters, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return ETDataTensor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return ETDataTensor{}, objc.ErrInitFailed
	}
	return ETDataTensorFromID(rv), nil
}

func NewETDataTensorWithDataTypeShapeStrides(data unsafe.Pointer, type_ uint64, shape objectivec.IObject, strides objectivec.IObject) ETDataTensor {
	instance := getETDataTensorClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithData:type:shape:strides:"), data, type_, shape, strides)
	return ETDataTensorFromID(rv)
}

func (e ETDataTensor) InitWithCVPixelBufferImageParametersError(buffer corevideo.CVImageBufferRef, parameters objectivec.IObject) (ETDataTensor, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](e.ID, objc.Sel("initWithCVPixelBuffer:imageParameters:error:"), buffer, parameters, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return ETDataTensor{}, foundation.NSErrorFrom(errorPtr)
	}
	return ETDataTensorFromID(rv), nil

}
func (e ETDataTensor) InitWithDataTypeShapeStrides(data unsafe.Pointer, type_ uint64, shape objectivec.IObject, strides objectivec.IObject) ETDataTensor {
	rv := objc.SendIfResponds[ETDataTensor](e.ID, objc.Sel("initWithData:type:shape:strides:"), data, type_, shape, strides)
	return rv
}

func (e ETDataTensor) AllocatedImageData() unsafe.Pointer {
	panic("espresso: AllocatedImageData (allocatedImageData) uses C++ std::shared_ptr by value; unsupported ABI")
}
func (e ETDataTensor) SetAllocatedImageData(value unsafe.Pointer) {
	panic("espresso: SetAllocatedImageData (setAllocatedImageData:) uses C++ std::shared_ptr by value; unsupported ABI")
}
func (e ETDataTensor) Blob() unsafe.Pointer {
	panic("espresso: Blob (blob) uses C++ std::shared_ptr by value; unsupported ABI")
}
func (e ETDataTensor) SetBlob(value unsafe.Pointer) {
	panic("espresso: SetBlob (setBlob:) uses C++ std::shared_ptr by value; unsupported ABI")
}
func (e ETDataTensor) DataArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("dataArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (e ETDataTensor) SetDataArray(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setDataArray:"), value)
}
func (e ETDataTensor) DataPointer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](e.ID, objc.Sel("dataPointer"))
	return rv
}
func (e ETDataTensor) SetDataPointer(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setDataPointer:"), value)
}
func (e ETDataTensor) Float_buffer() appleneuralengine.FloatBuffer {
	rv := objc.SendIfResponds[appleneuralengine.FloatBuffer](e.ID, objc.Sel("float_buffer"))
	return appleneuralengine.FloatBuffer(rv)
}
func (e ETDataTensor) SetFloat_buffer(value appleneuralengine.FloatBuffer) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setFloat_buffer:"), value)
}
func (e ETDataTensor) ImageBuffer() appleneuralengine.VImageBuffer {
	rv := objc.SendIfResponds[appleneuralengine.VImageBuffer](e.ID, objc.Sel("imageBuffer"))
	return appleneuralengine.VImageBuffer(rv)
}
func (e ETDataTensor) SetImageBuffer(value appleneuralengine.VImageBuffer) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setImageBuffer:"), value)
}
func (e ETDataTensor) MaxNumberOfElements() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("maxNumberOfElements"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (e ETDataTensor) SetMaxNumberOfElements(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setMaxNumberOfElements:"), value)
}
func (e ETDataTensor) Shape() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("shape"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (e ETDataTensor) SetShape(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setShape:"), value)
}
func (e ETDataTensor) Strides() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("strides"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (e ETDataTensor) SetStrides(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setStrides:"), value)
}
func (e ETDataTensor) Type() uint64 {
	rv := objc.SendIfResponds[uint64](e.ID, objc.Sel("type"))
	return rv
}
func (e ETDataTensor) SetType(value uint64) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setType:"), value)
}
