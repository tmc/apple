// Code generated from Apple documentation for Network. DO NOT EDIT.

package network

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// NWPrettyDescription protocol.
type NWPrettyDescription interface {
	objectivec.IObject

	// DescriptionWithIndentShowFullContent protocol.
	DescriptionWithIndentShowFullContent(indent int32, content bool) objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NWPrettyDescriptionObject wraps an existing Objective-C object that conforms to the NWPrettyDescription protocol.
type NWPrettyDescriptionObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o NWPrettyDescriptionObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NWPrettyDescriptionObjectFromID constructs a [NWPrettyDescriptionObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NWPrettyDescriptionObjectFromID(id objc.ID) NWPrettyDescriptionObject {
	return NWPrettyDescriptionObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o NWPrettyDescriptionObject) DescriptionWithIndentShowFullContent(indent int32, content bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("descriptionWithIndent:showFullContent:"), indent, content)
	return objectivec.Object{ID: rv}
}
