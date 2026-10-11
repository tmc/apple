// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLBuffer protocol.
type MTLBuffer interface {
	objectivec.IObject

	// Contents protocol.
	Contents() unsafe.Pointer

	// DidModifyRange protocol.
	DidModifyRange(range_ unsafe.Pointer)

	// NewTextureWithDescriptorOffsetBytesPerRow protocol.
	NewTextureWithDescriptorOffsetBytesPerRow(descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject

	// NewTensorWithDescriptorOffsetError protocol.
	NewTensorWithDescriptorOffsetError(descriptor objectivec.IObject, offset uint64) (objectivec.IObject, error)

	// AddDebugMarkerRange protocol.
	AddDebugMarkerRange(marker objectivec.IObject, range_ unsafe.Pointer)

	// RemoveAllDebugMarkers protocol.
	RemoveAllDebugMarkers()

	// NewRemoteBufferViewForDevice protocol.
	NewRemoteBufferViewForDevice(device objectivec.IObject) objectivec.IObject
}

// MTLBufferObject wraps an existing Objective-C object that conforms to the MTLBuffer protocol.
type MTLBufferObject struct {
	objectivec.Object
}

func (o MTLBufferObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLBufferObjectFromID constructs a [MTLBufferObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLBufferObjectFromID(id objc.ID) MTLBufferObject {
	return MTLBufferObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLBufferObject) Contents() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("contents"))
	return rv
}
func (o MTLBufferObject) DidModifyRange(range_ unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("didModifyRange:"), range_)
}
func (o MTLBufferObject) NewTextureWithDescriptorOffsetBytesPerRow(descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureWithDescriptor:offset:bytesPerRow:"), descriptor, offset, row)
	return objectivec.Object{ID: rv}
}
func (o MTLBufferObject) NewTensorWithDescriptorOffsetError(descriptor objectivec.IObject, offset uint64) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newTensorWithDescriptor:offset:error:"), descriptor, offset)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLBufferObject) AddDebugMarkerRange(marker objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addDebugMarker:range:"), marker, range_)
}
func (o MTLBufferObject) RemoveAllDebugMarkers() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("removeAllDebugMarkers"))
}
func (o MTLBufferObject) NewRemoteBufferViewForDevice(device objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newRemoteBufferViewForDevice:"), device)
	return objectivec.Object{ID: rv}
}
