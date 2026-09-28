// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// WebPlugInViewFactory protocol.
//
// See: https://developer.apple.com/documentation/WebKit/WebPlugInViewFactory
type WebPlugInViewFactory interface {
	objectivec.IObject
}

// WebPlugInViewFactoryObject wraps an existing Objective-C object that conforms to the WebPlugInViewFactory protocol.
type WebPlugInViewFactoryObject struct {
	objectivec.Object
}

func (o WebPlugInViewFactoryObject) BaseObject() objectivec.Object {
	return o.Object
}

// WebPlugInViewFactoryObjectFromID constructs a [WebPlugInViewFactoryObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WebPlugInViewFactoryObjectFromID(id objc.ID) WebPlugInViewFactoryObject {
	return WebPlugInViewFactoryObject{
		Object: objectivec.ObjectFromID(id),
	}
}
