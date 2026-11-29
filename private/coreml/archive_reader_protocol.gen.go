// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// _ArchiveReader protocol.
type ArchiveReader interface {
	objectivec.IObject

	// CopyLayerShapesToContainer protocol.
	CopyLayerShapesToContainer(container objectivec.IObject)

	// LayerInfos protocol.
	LayerInfos() objectivec.IObject

	// LoadUpdatableParams protocol.
	LoadUpdatableParams(params *objc.ID) objectivec.IObject

	// ModelName protocol.
	ModelName() objectivec.IObject

	// ModelPath protocol.
	ModelPath() objectivec.IObject

	// TransformParams protocol.
	TransformParams() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ArchiveReaderObject wraps an existing Objective-C object that conforms to the ArchiveReader protocol.
type ArchiveReaderObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o ArchiveReaderObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ArchiveReaderObjectFromID constructs a [ArchiveReaderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func ArchiveReaderObjectFromID(id objc.ID) ArchiveReaderObject {
	return ArchiveReaderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o ArchiveReaderObject) CopyLayerShapesToContainer(container objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyLayerShapesToContainer:"), container)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o ArchiveReaderObject) LayerInfos() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("layerInfos"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o ArchiveReaderObject) LoadUpdatableParams(params *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("loadUpdatableParams:"), unsafe.Pointer(params))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o ArchiveReaderObject) ModelName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("modelName"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o ArchiveReaderObject) ModelPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("modelPath"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o ArchiveReaderObject) TransformParams() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("transformParams"))
	return objectivec.Object{ID: rv}
}
