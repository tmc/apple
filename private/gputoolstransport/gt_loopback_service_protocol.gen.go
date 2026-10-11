// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTLoopbackService protocol.
type GTLoopbackService interface {
	objectivec.IObject

	// Echo protocol.
	Echo(echo objectivec.IObject) objectivec.IObject

	// EchoCompletionHandler protocol.
	EchoCompletionHandler(echo objectivec.IObject, handler unsafe.Pointer)

	// EchoRepeatCallback protocol.
	EchoRepeatCallback(echo objectivec.IObject, repeat uint64, callback unsafe.Pointer)

	// EchoRepeatCallbackComplete protocol.
	EchoRepeatCallbackComplete(echo objectivec.IObject, repeat uint64, callback unsafe.Pointer, complete unsafe.Pointer)
}

// GTLoopbackServiceObject wraps an existing Objective-C object that conforms to the GTLoopbackService protocol.
type GTLoopbackServiceObject struct {
	objectivec.Object
}

func (o GTLoopbackServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTLoopbackServiceObjectFromID constructs a [GTLoopbackServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTLoopbackServiceObjectFromID(id objc.ID) GTLoopbackServiceObject {
	return GTLoopbackServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTLoopbackServiceObject) Echo(echo objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("echo:"), echo)
	return objectivec.Object{ID: rv}
}
func (o GTLoopbackServiceObject) EchoCompletionHandler(echo objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("echo:completionHandler:"), echo, handler)
}
func (o GTLoopbackServiceObject) EchoRepeatCallback(echo objectivec.IObject, repeat uint64, callback unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("echo:repeat:callback:"), echo, repeat, callback)
}
func (o GTLoopbackServiceObject) EchoRepeatCallbackComplete(echo objectivec.IObject, repeat uint64, callback unsafe.Pointer, complete unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("echo:repeat:callback:complete:"), echo, repeat, callback, complete)
}
