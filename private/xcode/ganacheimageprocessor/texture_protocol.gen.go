// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLTexture protocol.
type MTLTexture interface {
	objectivec.IObject

	// GetBytesBytesPerRowBytesPerImageFromRegionMipmapLevelSlice protocol.
	GetBytesBytesPerRowBytesPerImageFromRegionMipmapLevelSlice(bytes unsafe.Pointer, row uint64, image uint64, region unsafe.Pointer, level uint64, slice uint64)

	// ReplaceRegionMipmapLevelSliceWithBytesBytesPerRowBytesPerImage protocol.
	ReplaceRegionMipmapLevelSliceWithBytesBytesPerRowBytesPerImage(region unsafe.Pointer, level uint64, slice uint64, bytes unsafe.Pointer, row uint64, image uint64)

	// GetBytesBytesPerRowFromRegionMipmapLevel protocol.
	GetBytesBytesPerRowFromRegionMipmapLevel(bytes unsafe.Pointer, row uint64, region unsafe.Pointer, level uint64)

	// ReplaceRegionMipmapLevelWithBytesBytesPerRow protocol.
	ReplaceRegionMipmapLevelWithBytesBytesPerRow(region unsafe.Pointer, level uint64, bytes unsafe.Pointer, row uint64)

	// NewTextureViewWithPixelFormat protocol.
	NewTextureViewWithPixelFormat(format uint64) objectivec.IObject

	// NewTextureViewWithPixelFormatTextureTypeLevelsSlices protocol.
	NewTextureViewWithPixelFormatTextureTypeLevelsSlices(format uint64, type_ uint64, levels unsafe.Pointer, slices unsafe.Pointer) objectivec.IObject

	// NewSharedTextureHandle protocol.
	NewSharedTextureHandle() objectivec.IObject

	// NewTextureViewWithDescriptor protocol.
	NewTextureViewWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewRemoteTextureViewForDevice protocol.
	NewRemoteTextureViewForDevice(device objectivec.IObject) objectivec.IObject

	// NewTextureViewWithPixelFormatTextureTypeLevelsSlicesSwizzle protocol.
	NewTextureViewWithPixelFormatTextureTypeLevelsSlicesSwizzle(format uint64, type_ uint64, levels unsafe.Pointer, slices unsafe.Pointer, swizzle unsafe.Pointer) objectivec.IObject

	// IsShareable protocol.
	IsShareable() bool

	// IsFramebufferOnly protocol.
	IsFramebufferOnly() bool
}

// MTLTextureObject wraps an existing Objective-C object that conforms to the MTLTexture protocol.
type MTLTextureObject struct {
	objectivec.Object
}

func (o MTLTextureObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLTextureObjectFromID constructs a [MTLTextureObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLTextureObjectFromID(id objc.ID) MTLTextureObject {
	return MTLTextureObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLTextureObject) GetBytesBytesPerRowBytesPerImageFromRegionMipmapLevelSlice(bytes unsafe.Pointer, row uint64, image uint64, region unsafe.Pointer, level uint64, slice uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("getBytes:bytesPerRow:bytesPerImage:fromRegion:mipmapLevel:slice:"), bytes, row, image, region, level, slice)
}
func (o MTLTextureObject) ReplaceRegionMipmapLevelSliceWithBytesBytesPerRowBytesPerImage(region unsafe.Pointer, level uint64, slice uint64, bytes unsafe.Pointer, row uint64, image uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("replaceRegion:mipmapLevel:slice:withBytes:bytesPerRow:bytesPerImage:"), region, level, slice, bytes, row, image)
}
func (o MTLTextureObject) GetBytesBytesPerRowFromRegionMipmapLevel(bytes unsafe.Pointer, row uint64, region unsafe.Pointer, level uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("getBytes:bytesPerRow:fromRegion:mipmapLevel:"), bytes, row, region, level)
}
func (o MTLTextureObject) ReplaceRegionMipmapLevelWithBytesBytesPerRow(region unsafe.Pointer, level uint64, bytes unsafe.Pointer, row uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("replaceRegion:mipmapLevel:withBytes:bytesPerRow:"), region, level, bytes, row)
}
func (o MTLTextureObject) NewTextureViewWithPixelFormat(format uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureViewWithPixelFormat:"), format)
	return objectivec.Object{ID: rv}
}
func (o MTLTextureObject) NewTextureViewWithPixelFormatTextureTypeLevelsSlices(format uint64, type_ uint64, levels unsafe.Pointer, slices unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureViewWithPixelFormat:textureType:levels:slices:"), format, type_, levels, slices)
	return objectivec.Object{ID: rv}
}
func (o MTLTextureObject) NewSharedTextureHandle() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newSharedTextureHandle"))
	return objectivec.Object{ID: rv}
}
func (o MTLTextureObject) NewTextureViewWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureViewWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLTextureObject) NewRemoteTextureViewForDevice(device objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newRemoteTextureViewForDevice:"), device)
	return objectivec.Object{ID: rv}
}
func (o MTLTextureObject) NewTextureViewWithPixelFormatTextureTypeLevelsSlicesSwizzle(format uint64, type_ uint64, levels unsafe.Pointer, slices unsafe.Pointer, swizzle unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureViewWithPixelFormat:textureType:levels:slices:swizzle:"), format, type_, levels, slices, swizzle)
	return objectivec.Object{ID: rv}
}
func (o MTLTextureObject) IsShareable() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isShareable"))
	return rv
}
func (o MTLTextureObject) IsFramebufferOnly() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isFramebufferOnly"))
	return rv
}
