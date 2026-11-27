// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// NSPasteboardItemDataProvider protocol.
type NSPasteboardItemDataProvider interface {
	objectivec.IObject

	// PasteboardItemProvideDataForType protocol.
	PasteboardItemProvideDataForType(pasteboard objectivec.IObject, item objectivec.IObject, type_ objectivec.IObject)

	// PasteboardFinishedWithDataProvider protocol.
	PasteboardFinishedWithDataProvider(provider objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NSPasteboardItemDataProviderObject wraps an existing Objective-C object that conforms to the NSPasteboardItemDataProvider protocol.
type NSPasteboardItemDataProviderObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o NSPasteboardItemDataProviderObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NSPasteboardItemDataProviderObjectFromID constructs a [NSPasteboardItemDataProviderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSPasteboardItemDataProviderObjectFromID(id objc.ID) NSPasteboardItemDataProviderObject {
	return NSPasteboardItemDataProviderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o NSPasteboardItemDataProviderObject) PasteboardItemProvideDataForType(pasteboard objectivec.IObject, item objectivec.IObject, type_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pasteboard:item:provideDataForType:"), pasteboard, item, type_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o NSPasteboardItemDataProviderObject) PasteboardFinishedWithDataProvider(provider objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pasteboardFinishedWithDataProvider:"), provider)
}
