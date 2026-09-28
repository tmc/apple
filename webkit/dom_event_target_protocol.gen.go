// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DOMEventTarget protocol.
//
// See: https://developer.apple.com/documentation/WebKit/DOMEventTarget
type DOMEventTarget interface {
	objectivec.IObject
	foundation.NSCopying

	// AddEventListenerListenerUseCapture protocol.
	//
	// See: https://developer.apple.com/documentation/WebKit/DOMEventTarget/addEventListener(_:listener:useCapture:)
	AddEventListenerListenerUseCapture(type_ string, listener DOMEventListener, useCapture bool)

	// DispatchEvent protocol.
	//
	// See: https://developer.apple.com/documentation/WebKit/DOMEventTarget/dispatchEvent(_:)
	DispatchEvent(event IDOMEvent) bool

	// RemoveEventListenerListenerUseCapture protocol.
	//
	// See: https://developer.apple.com/documentation/WebKit/DOMEventTarget/removeEventListener(_:listener:useCapture:)
	RemoveEventListenerListenerUseCapture(type_ string, listener DOMEventListener, useCapture bool)

	// AddEventListener protocol.
	//
	// See: https://developer.apple.com/documentation/WebKit/DOMEventTarget/addEventListener:::
	AddEventListener(type_ string, listener DOMEventListener, useCapture bool)

	// RemoveEventListener protocol.
	//
	// See: https://developer.apple.com/documentation/WebKit/DOMEventTarget/removeEventListener:::
	RemoveEventListener(type_ string, listener DOMEventListener, useCapture bool)
}

// DOMEventTargetObject wraps an existing Objective-C object that conforms to the DOMEventTarget protocol.
type DOMEventTargetObject struct {
	foundation.NSCopyingObject
}

func (o DOMEventTargetObject) BaseObject() objectivec.Object {
	return o.NSCopyingObject.BaseObject()
}

// DOMEventTargetObjectFromID constructs a [DOMEventTargetObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DOMEventTargetObjectFromID(id objc.ID) DOMEventTargetObject {
	return DOMEventTargetObject{
		NSCopyingObject: foundation.NSCopyingObjectFromID(id),
	}
}

// See: https://developer.apple.com/documentation/WebKit/DOMEventTarget/addEventListener(_:listener:useCapture:)
func (o DOMEventTargetObject) AddEventListenerListenerUseCapture(type_ string, listener DOMEventListener, useCapture bool) {
	objc.Send[struct{}](o.ID, objc.Sel("addEventListener:listener:useCapture:"), objc.String(type_), listener, useCapture)
}

// See: https://developer.apple.com/documentation/WebKit/DOMEventTarget/dispatchEvent(_:)
func (o DOMEventTargetObject) DispatchEvent(event IDOMEvent) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("dispatchEvent:"), event)
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMEventTarget/removeEventListener(_:listener:useCapture:)
func (o DOMEventTargetObject) RemoveEventListenerListenerUseCapture(type_ string, listener DOMEventListener, useCapture bool) {
	objc.Send[struct{}](o.ID, objc.Sel("removeEventListener:listener:useCapture:"), objc.String(type_), listener, useCapture)
}

// See: https://developer.apple.com/documentation/WebKit/DOMEventTarget/addEventListener:::
func (o DOMEventTargetObject) AddEventListener(type_ string, listener DOMEventListener, useCapture bool) {
	objc.Send[struct{}](o.ID, objc.Sel("addEventListener:::"), objc.String(type_), listener, useCapture)
}

// See: https://developer.apple.com/documentation/WebKit/DOMEventTarget/removeEventListener:::
func (o DOMEventTargetObject) RemoveEventListener(type_ string, listener DOMEventListener, useCapture bool) {
	objc.Send[struct{}](o.ID, objc.Sel("removeEventListener:::"), objc.String(type_), listener, useCapture)
}
