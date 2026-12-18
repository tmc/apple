// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GanacheBufferViewerValueNumber protocol.
type GanacheBufferViewerValueNumber interface {
	objectivec.IObject

	// Compare protocol.
	Compare() objectivec.IObject

	// Imaginary protocol.
	Imaginary() objectivec.IObject

	// Number protocol.
	Number() objectivec.IObject

	// Tooltip protocol.
	Tooltip() objectivec.IObject
}

// GanacheBufferViewerValueNumberObject wraps an existing Objective-C object that conforms to the GanacheBufferViewerValueNumber protocol.
type GanacheBufferViewerValueNumberObject struct {
	objectivec.Object
}

func (o GanacheBufferViewerValueNumberObject) BaseObject() objectivec.Object {
	return o.Object
}

// GanacheBufferViewerValueNumberObjectFromID constructs a [GanacheBufferViewerValueNumberObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GanacheBufferViewerValueNumberObjectFromID(id objc.ID) GanacheBufferViewerValueNumberObject {
	return GanacheBufferViewerValueNumberObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GanacheBufferViewerValueNumberObject) Compare() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("compare"))
	return objectivec.Object{ID: rv}
}
func (o GanacheBufferViewerValueNumberObject) Imaginary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("imaginary"))
	return objectivec.Object{ID: rv}
}
func (o GanacheBufferViewerValueNumberObject) Number() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("number"))
	return objectivec.Object{ID: rv}
}
func (o GanacheBufferViewerValueNumberObject) Tooltip() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tooltip"))
	return objectivec.Object{ID: rv}
}
