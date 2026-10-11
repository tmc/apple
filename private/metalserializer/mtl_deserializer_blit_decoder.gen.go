// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLDeserializerBlitDecoder] class.
var (
	_MTLDeserializerBlitDecoderClass     MTLDeserializerBlitDecoderClass
	_MTLDeserializerBlitDecoderClassOnce sync.Once
)

func getMTLDeserializerBlitDecoderClass() MTLDeserializerBlitDecoderClass {
	_MTLDeserializerBlitDecoderClassOnce.Do(func() {
		_MTLDeserializerBlitDecoderClass = MTLDeserializerBlitDecoderClass{class: objc.GetClass("MTLDeserializerBlitDecoder")}
	})
	return _MTLDeserializerBlitDecoderClass
}

// GetMTLDeserializerBlitDecoderClass returns the class object for MTLDeserializerBlitDecoder.
func GetMTLDeserializerBlitDecoderClass() MTLDeserializerBlitDecoderClass {
	return getMTLDeserializerBlitDecoderClass()
}

type MTLDeserializerBlitDecoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLDeserializerBlitDecoderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLDeserializerBlitDecoderClass) Alloc() MTLDeserializerBlitDecoder {
	rv := objc.SendIfResponds[MTLDeserializerBlitDecoder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLDeserializerBlitDecoder.Dealloc]
//   - [MTLDeserializerBlitDecoder.Fault]
//   - [MTLDeserializerBlitDecoder.DecodeWithHeaderWithIterator]
//   - [MTLDeserializerBlitDecoder.GetBufferForReferenceNonNull]
//   - [MTLDeserializerBlitDecoder.GetTextureForReferenceNonNull]
//   - [MTLDeserializerBlitDecoder.DecodeBlitUpdateFenceWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeBlitWaitForFenceWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeCopyFromBufferToBufferWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeCopyFromBufferToTextureWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeCopyFromTextureToBufferWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeCopyFromTextureToTextureWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeCopyFromTextureToTextureWithNumSliceLevelWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeCopyFromTextureToTextureWithOptionsWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeFillBufferWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeGenerateMipmapsWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeOptimizeWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeOptimizeImageWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeSynchronizeResourceWithIterator]
//   - [MTLDeserializerBlitDecoder.DecodeSynchronizeTextureImageWithIterator]
//   - [MTLDeserializerBlitDecoder.ReadCommandWithIteratorExpectedSizeInto]
//   - [MTLDeserializerBlitDecoder.InitWithDeserializerCommandBuffer]
//   - [MTLDeserializerBlitDecoder.Type]
//   - [MTLDeserializerBlitDecoder.Hash]
//   - [MTLDeserializerBlitDecoder.Superclass]
//   - [MTLDeserializerBlitDecoder.Description]
//   - [MTLDeserializerBlitDecoder.DebugDescription]
type MTLDeserializerBlitDecoder struct {
	objectivec.Object
}

// MTLDeserializerBlitDecoderFromID constructs a [MTLDeserializerBlitDecoder] from an objc.ID.
func MTLDeserializerBlitDecoderFromID(id objc.ID) MTLDeserializerBlitDecoder {
	return MTLDeserializerBlitDecoder{objectivec.Object{ID: id}}
}

// Ensure MTLDeserializerBlitDecoder implements IMTLDeserializerBlitDecoder.
var _ IMTLDeserializerBlitDecoder = MTLDeserializerBlitDecoder{}

// An interface definition for the [MTLDeserializerBlitDecoder] class.
//
// # Methods
//
//   - [IMTLDeserializerBlitDecoder.Dealloc]
//   - [IMTLDeserializerBlitDecoder.Fault]
//   - [IMTLDeserializerBlitDecoder.DecodeWithHeaderWithIterator]
//   - [IMTLDeserializerBlitDecoder.GetBufferForReferenceNonNull]
//   - [IMTLDeserializerBlitDecoder.GetTextureForReferenceNonNull]
//   - [IMTLDeserializerBlitDecoder.DecodeBlitUpdateFenceWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeBlitWaitForFenceWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeCopyFromBufferToBufferWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeCopyFromBufferToTextureWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeCopyFromTextureToBufferWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeCopyFromTextureToTextureWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeCopyFromTextureToTextureWithNumSliceLevelWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeCopyFromTextureToTextureWithOptionsWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeFillBufferWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeGenerateMipmapsWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeOptimizeWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeOptimizeImageWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeSynchronizeResourceWithIterator]
//   - [IMTLDeserializerBlitDecoder.DecodeSynchronizeTextureImageWithIterator]
//   - [IMTLDeserializerBlitDecoder.ReadCommandWithIteratorExpectedSizeInto]
//   - [IMTLDeserializerBlitDecoder.InitWithDeserializerCommandBuffer]
//   - [IMTLDeserializerBlitDecoder.Type]
//   - [IMTLDeserializerBlitDecoder.Hash]
//   - [IMTLDeserializerBlitDecoder.Superclass]
//   - [IMTLDeserializerBlitDecoder.Description]
//   - [IMTLDeserializerBlitDecoder.DebugDescription]
type IMTLDeserializerBlitDecoder interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	Fault()
	DecodeWithHeaderWithIterator(header unsafe.Pointer, iterator objectivec.IObject)
	GetBufferForReferenceNonNull(null uint32) objectivec.IObject
	GetTextureForReferenceNonNull(null uint32) objectivec.IObject
	DecodeBlitUpdateFenceWithIterator(fence unsafe.Pointer, iterator objectivec.IObject)
	DecodeBlitWaitForFenceWithIterator(fence unsafe.Pointer, iterator objectivec.IObject)
	DecodeCopyFromBufferToBufferWithIterator(buffer unsafe.Pointer, iterator objectivec.IObject)
	DecodeCopyFromBufferToTextureWithIterator(texture unsafe.Pointer, iterator objectivec.IObject)
	DecodeCopyFromTextureToBufferWithIterator(buffer unsafe.Pointer, iterator objectivec.IObject)
	DecodeCopyFromTextureToTextureWithIterator(texture unsafe.Pointer, iterator objectivec.IObject)
	DecodeCopyFromTextureToTextureWithNumSliceLevelWithIterator(level unsafe.Pointer, iterator objectivec.IObject)
	DecodeCopyFromTextureToTextureWithOptionsWithIterator(options unsafe.Pointer, iterator objectivec.IObject)
	DecodeFillBufferWithIterator(buffer unsafe.Pointer, iterator objectivec.IObject)
	DecodeGenerateMipmapsWithIterator(mipmaps unsafe.Pointer, iterator objectivec.IObject)
	DecodeOptimizeWithIterator(optimize unsafe.Pointer, iterator objectivec.IObject)
	DecodeOptimizeImageWithIterator(image unsafe.Pointer, iterator objectivec.IObject)
	DecodeSynchronizeResourceWithIterator(resource unsafe.Pointer, iterator objectivec.IObject)
	DecodeSynchronizeTextureImageWithIterator(image unsafe.Pointer, iterator objectivec.IObject)
	ReadCommandWithIteratorExpectedSizeInto(command unsafe.Pointer, iterator objectivec.IObject, size uint64, into unsafe.Pointer)
	InitWithDeserializerCommandBuffer(deserializer objectivec.IObject, buffer objectivec.IObject) MTLDeserializerBlitDecoder
	Type() byte
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (m MTLDeserializerBlitDecoder) Init() MTLDeserializerBlitDecoder {
	rv := objc.SendIfResponds[MTLDeserializerBlitDecoder](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLDeserializerBlitDecoder) Autorelease() MTLDeserializerBlitDecoder {
	rv := objc.SendIfResponds[MTLDeserializerBlitDecoder](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLDeserializerBlitDecoder creates a new MTLDeserializerBlitDecoder instance.
func NewMTLDeserializerBlitDecoder() MTLDeserializerBlitDecoder {
	class := getMTLDeserializerBlitDecoderClass()
	rv := objc.SendIfResponds[MTLDeserializerBlitDecoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDeserializerBlitDecoderWithDeserializerCommandBuffer(deserializer objectivec.IObject, buffer objectivec.IObject) MTLDeserializerBlitDecoder {
	instance := getMTLDeserializerBlitDecoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDeserializer:commandBuffer:"), deserializer, buffer)
	return MTLDeserializerBlitDecoderFromID(rv)
}

func (m MTLDeserializerBlitDecoder) Dealloc() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dealloc"))
}
func (m MTLDeserializerBlitDecoder) Fault() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("fault"))
}
func (m MTLDeserializerBlitDecoder) DecodeWithHeaderWithIterator(header unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeWithHeader:withIterator:"), header, iterator)
}
func (m MTLDeserializerBlitDecoder) GetBufferForReferenceNonNull(null uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getBufferForReferenceNonNull:"), null)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerBlitDecoder) GetTextureForReferenceNonNull(null uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getTextureForReferenceNonNull:"), null)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerBlitDecoder) DecodeBlitUpdateFenceWithIterator(fence unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeBlitUpdateFence:withIterator:"), fence, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeBlitWaitForFenceWithIterator(fence unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeBlitWaitForFence:withIterator:"), fence, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeCopyFromBufferToBufferWithIterator(buffer unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeCopyFromBufferToBuffer:withIterator:"), buffer, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeCopyFromBufferToTextureWithIterator(texture unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeCopyFromBufferToTexture:withIterator:"), texture, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeCopyFromTextureToBufferWithIterator(buffer unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeCopyFromTextureToBuffer:withIterator:"), buffer, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeCopyFromTextureToTextureWithIterator(texture unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeCopyFromTextureToTexture:withIterator:"), texture, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeCopyFromTextureToTextureWithNumSliceLevelWithIterator(level unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeCopyFromTextureToTextureWithNumSliceLevel:withIterator:"), level, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeCopyFromTextureToTextureWithOptionsWithIterator(options unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeCopyFromTextureToTextureWithOptions:withIterator:"), options, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeFillBufferWithIterator(buffer unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeFillBuffer:withIterator:"), buffer, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeGenerateMipmapsWithIterator(mipmaps unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeGenerateMipmaps:withIterator:"), mipmaps, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeOptimizeWithIterator(optimize unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeOptimize:withIterator:"), optimize, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeOptimizeImageWithIterator(image unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeOptimizeImage:withIterator:"), image, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeSynchronizeResourceWithIterator(resource unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeSynchronizeResource:withIterator:"), resource, iterator)
}
func (m MTLDeserializerBlitDecoder) DecodeSynchronizeTextureImageWithIterator(image unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeSynchronizeTextureImage:withIterator:"), image, iterator)
}
func (m MTLDeserializerBlitDecoder) ReadCommandWithIteratorExpectedSizeInto(command unsafe.Pointer, iterator objectivec.IObject, size uint64, into unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("readCommand:withIterator:expectedSize:into:"), command, iterator, size, into)
}
func (m MTLDeserializerBlitDecoder) InitWithDeserializerCommandBuffer(deserializer objectivec.IObject, buffer objectivec.IObject) MTLDeserializerBlitDecoder {
	rv := objc.SendIfResponds[MTLDeserializerBlitDecoder](m.ID, objc.Sel("initWithDeserializer:commandBuffer:"), deserializer, buffer)
	return rv
}

func (m MTLDeserializerBlitDecoder) Type() byte {
	rv := objc.SendIfResponds[byte](m.ID, objc.Sel("type"))
	return rv
}
func (m MTLDeserializerBlitDecoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}
func (m MTLDeserializerBlitDecoder) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](m.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (m MTLDeserializerBlitDecoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLDeserializerBlitDecoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
