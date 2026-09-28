// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DOMNodeFilter protocol.
//
// See: https://developer.apple.com/documentation/WebKit/DOMNodeFilter
type DOMNodeFilter interface {
	objectivec.IObject

	// AcceptNode protocol.
	//
	// See: https://developer.apple.com/documentation/WebKit/DOMNodeFilter/accept(_:)
	AcceptNode(n IDOMNode) int16
}

// DOMNodeFilterObject wraps an existing Objective-C object that conforms to the DOMNodeFilter protocol.
type DOMNodeFilterObject struct {
	objectivec.Object
}

func (o DOMNodeFilterObject) BaseObject() objectivec.Object {
	return o.Object
}

// DOMNodeFilterObjectFromID constructs a [DOMNodeFilterObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DOMNodeFilterObjectFromID(id objc.ID) DOMNodeFilterObject {
	return DOMNodeFilterObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// See: https://developer.apple.com/documentation/WebKit/DOMNodeFilter/accept(_:)
func (o DOMNodeFilterObject) AcceptNode(n IDOMNode) int16 {
	rv := objc.Send[int16](o.ID, objc.Sel("acceptNode:"), n)
	return rv
}
