// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSPasteboardWriting protocol.
type NSPasteboardWriting interface {
	objectivec.IObject

	// WritableTypesForPasteboard protocol.
	WritableTypesForPasteboard(pasteboard objectivec.IObject) objectivec.IObject

	// PasteboardPropertyListForType protocol.
	PasteboardPropertyListForType(type_ objectivec.IObject) objectivec.IObject

	// WritingOptionsForTypePasteboard protocol.
	WritingOptionsForTypePasteboard(type_ objectivec.IObject, pasteboard objectivec.IObject) uint64
}

// NSPasteboardWritingObject wraps an existing Objective-C object that conforms to the NSPasteboardWriting protocol.
type NSPasteboardWritingObject struct {
	objectivec.Object
}

func (o NSPasteboardWritingObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSPasteboardWritingObjectFromID constructs a [NSPasteboardWritingObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSPasteboardWritingObjectFromID(id objc.ID) NSPasteboardWritingObject {
	return NSPasteboardWritingObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSPasteboardWritingObject) WritableTypesForPasteboard(pasteboard objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("writableTypesForPasteboard:"), pasteboard)
	return objectivec.Object{ID: rv}
}
func (o NSPasteboardWritingObject) PasteboardPropertyListForType(type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("pasteboardPropertyListForType:"), type_)
	return objectivec.Object{ID: rv}
}
func (o NSPasteboardWritingObject) WritingOptionsForTypePasteboard(type_ objectivec.IObject, pasteboard objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("writingOptionsForType:pasteboard:"), type_, pasteboard)
	return rv
}
