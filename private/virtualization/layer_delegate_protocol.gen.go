// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// CALayerDelegate protocol.
type CALayerDelegate interface {
	objectivec.IObject

	// ActionForLayerForKey protocol.
	ActionForLayerForKey(layer objectivec.IObject, key objectivec.IObject) objectivec.IObject

	// DisplayLayer protocol.
	DisplayLayer(layer objectivec.IObject)

	// DrawLayerInContext protocol.
	DrawLayerInContext(layer objectivec.IObject, context coregraphics.CGContextRef)

	// LayerWillDraw protocol.
	LayerWillDraw(draw objectivec.IObject)

	// LayoutSublayersOfLayer protocol.
	LayoutSublayersOfLayer(layer objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CALayerDelegateObject wraps an existing Objective-C object that conforms to the CALayerDelegate protocol.
type CALayerDelegateObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CALayerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CALayerDelegateObjectFromID constructs a [CALayerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func CALayerDelegateObjectFromID(id objc.ID) CALayerDelegateObject {
	return CALayerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CALayerDelegateObject) ActionForLayerForKey(layer objectivec.IObject, key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("actionForLayer:forKey:"), layer, key)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CALayerDelegateObject) DisplayLayer(layer objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("displayLayer:"), layer)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CALayerDelegateObject) DrawLayerInContext(layer objectivec.IObject, context coregraphics.CGContextRef) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("drawLayer:inContext:"), layer, context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CALayerDelegateObject) LayerWillDraw(draw objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("layerWillDraw:"), draw)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CALayerDelegateObject) LayoutSublayersOfLayer(layer objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("layoutSublayersOfLayer:"), layer)
}
