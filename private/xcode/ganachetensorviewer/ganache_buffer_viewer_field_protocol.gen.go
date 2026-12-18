// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GanacheBufferViewerField protocol.
type GanacheBufferViewerField interface {
	objectivec.IObject

	// Components protocol.
	Components() uint64

	// FieldColor protocol.
	FieldColor() bool

	// FieldCompare protocol.
	FieldCompare() bool

	// FieldFixed protocol.
	FieldFixed() bool

	// FieldVisible protocol.
	FieldVisible() bool

	// Rows protocol.
	Rows() uint64

	// Subtitle protocol.
	Subtitle() objectivec.IObject

	// Title protocol.
	Title() objectivec.IObject

	// Tooltip protocol.
	Tooltip() objectivec.IObject

	// Type protocol.
	Type() uint64
}

// GanacheBufferViewerFieldObject wraps an existing Objective-C object that conforms to the GanacheBufferViewerField protocol.
type GanacheBufferViewerFieldObject struct {
	objectivec.Object
}

func (o GanacheBufferViewerFieldObject) BaseObject() objectivec.Object {
	return o.Object
}

// GanacheBufferViewerFieldObjectFromID constructs a [GanacheBufferViewerFieldObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GanacheBufferViewerFieldObjectFromID(id objc.ID) GanacheBufferViewerFieldObject {
	return GanacheBufferViewerFieldObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GanacheBufferViewerFieldObject) Components() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("components"))
	return rv
}
func (o GanacheBufferViewerFieldObject) FieldColor() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("fieldColor"))
	return rv
}
func (o GanacheBufferViewerFieldObject) FieldCompare() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("fieldCompare"))
	return rv
}
func (o GanacheBufferViewerFieldObject) FieldFixed() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("fieldFixed"))
	return rv
}
func (o GanacheBufferViewerFieldObject) FieldVisible() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("fieldVisible"))
	return rv
}
func (o GanacheBufferViewerFieldObject) Rows() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("rows"))
	return rv
}
func (o GanacheBufferViewerFieldObject) Subtitle() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("subtitle"))
	return objectivec.Object{ID: rv}
}
func (o GanacheBufferViewerFieldObject) Title() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("title"))
	return objectivec.Object{ID: rv}
}
func (o GanacheBufferViewerFieldObject) Tooltip() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tooltip"))
	return objectivec.Object{ID: rv}
}
func (o GanacheBufferViewerFieldObject) Type() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("type"))
	return rv
}
