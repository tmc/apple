// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// [WebDocumentSearching] is an optional protocol for document view objects that support searching. Classes that adopt this protocol should also adopt [WebDocumentView] and inherit from [NSView].
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentSearching
type WebDocumentSearching interface {
	objectivec.IObject

	// Searches for a string in a given direction from the current position.
	//
	// See: https://developer.apple.com/documentation/WebKit/WebDocumentSearching/search(for:direction:caseSensitive:wrap:)
	SearchForDirectionCaseSensitiveWrap(string_ string, forward bool, caseFlag bool, wrapFlag bool) bool
}

// WebDocumentSearchingObject wraps an existing Objective-C object that conforms to the WebDocumentSearching protocol.
type WebDocumentSearchingObject struct {
	objectivec.Object
}

func (o WebDocumentSearchingObject) BaseObject() objectivec.Object {
	return o.Object
}

// WebDocumentSearchingObjectFromID constructs a [WebDocumentSearchingObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebDocumentSearchingObjectFromID(id objc.ID) WebDocumentSearchingObject {
	return WebDocumentSearchingObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Searches for a string in a given direction from the current position.
//
// string: The string to search for.
//
// forward: If true, the search is in the forward direction from the current location;
// otherwise, the search is in the backward direction.
//
// caseFlag: If true then the search is case sensitive; otherwise, it is not.
//
// wrapFlag: If true, the search continues from the end of the document to the current
// location; otherwise, it stops at the end of the document.
//
// # Return Value
//
// true if the receiver contains `string` in the specified direction;
// otherwise, false.
//
// # Discussion
//
// The receiver should select the string if it is found.
//
// See: https://developer.apple.com/documentation/WebKit/WebDocumentSearching/search(for:direction:caseSensitive:wrap:)
func (o WebDocumentSearchingObject) SearchForDirectionCaseSensitiveWrap(string_ string, forward bool, caseFlag bool, wrapFlag bool) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("searchFor:direction:caseSensitive:wrap:"), objc.String(string_), forward, caseFlag, wrapFlag)
	return rv
}
