// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DOMXPathNSResolver protocol.
//
// See: https://developer.apple.com/documentation/WebKit/DOMXPathNSResolver
type DOMXPathNSResolver interface {
	objectivec.IObject

	// LookupNamespaceURI protocol.
	//
	// See: https://developer.apple.com/documentation/WebKit/DOMXPathNSResolver/lookupNamespaceURI(_:)
	LookupNamespaceURI(prefix string) string
}

// DOMXPathNSResolverObject wraps an existing Objective-C object that conforms to the DOMXPathNSResolver protocol.
type DOMXPathNSResolverObject struct {
	objectivec.Object
}

func (o DOMXPathNSResolverObject) BaseObject() objectivec.Object {
	return o.Object
}

// DOMXPathNSResolverObjectFromID constructs a [DOMXPathNSResolverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DOMXPathNSResolverObjectFromID(id objc.ID) DOMXPathNSResolverObject {
	return DOMXPathNSResolverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// See: https://developer.apple.com/documentation/WebKit/DOMXPathNSResolver/lookupNamespaceURI(_:)
func (o DOMXPathNSResolverObject) LookupNamespaceURI(prefix string) string {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("lookupNamespaceURI:"), objc.String(prefix))
	return foundation.NSStringFromID(rv).String()
}
