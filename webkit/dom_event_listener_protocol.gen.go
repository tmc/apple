// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DOMEventListener protocol.
//
// See: https://developer.apple.com/documentation/WebKit/DOMEventListener
type DOMEventListener interface {
	objectivec.IObject

	// HandleEvent protocol.
	//
	// See: https://developer.apple.com/documentation/WebKit/DOMEventListener/handle(_:)
	HandleEvent(event IDOMEvent)
}

// DOMEventListenerObject wraps an existing Objective-C object that conforms to the DOMEventListener protocol.
type DOMEventListenerObject struct {
	objectivec.Object
}

func (o DOMEventListenerObject) BaseObject() objectivec.Object {
	return o.Object
}

// DOMEventListenerObjectFromID constructs a [DOMEventListenerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DOMEventListenerObjectFromID(id objc.ID) DOMEventListenerObject {
	return DOMEventListenerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// See: https://developer.apple.com/documentation/WebKit/DOMEventListener/handle(_:)
func (o DOMEventListenerObject) HandleEvent(event IDOMEvent) {
	objc.Send[struct{}](o.ID, objc.Sel("handleEvent:"), event)
}
