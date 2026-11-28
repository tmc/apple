// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLRasterizationRateMap protocol.
type MTLRasterizationRateMap interface {
	objectivec.IObject

	// CopyParameterDataToBufferOffset protocol.
	CopyParameterDataToBufferOffset(buffer objectivec.IObject, offset uint64)

	// Device protocol.
	Device() objectivec.IObject

	// Label protocol.
	Label() objectivec.IObject

	// LayerCount protocol.
	LayerCount() uint64
}

// MTLRasterizationRateMapObject wraps an existing Objective-C object that conforms to the MTLRasterizationRateMap protocol.
type MTLRasterizationRateMapObject struct {
	objectivec.Object
}

func (o MTLRasterizationRateMapObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLRasterizationRateMapObjectFromID constructs a [MTLRasterizationRateMapObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLRasterizationRateMapObjectFromID(id objc.ID) MTLRasterizationRateMapObject {
	return MTLRasterizationRateMapObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLRasterizationRateMapObject) CopyParameterDataToBufferOffset(buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyParameterDataToBuffer:offset:"), buffer, offset)
}
func (o MTLRasterizationRateMapObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTLRasterizationRateMapObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTLRasterizationRateMapObject) LayerCount() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("layerCount"))
	return rv
}
