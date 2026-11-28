// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// _VZFramebufferObserver protocol.
type VZFramebufferObserver interface {
	objectivec.IObject

	// FramebufferDidUpdateGraphicsOrientation protocol.
	FramebufferDidUpdateGraphicsOrientation(framebuffer objectivec.IObject, orientation int64)

	// FramebufferDidUpdateColorSpace protocol.
	FramebufferDidUpdateColorSpace(space objectivec.IObject)
}

// VZFramebufferObserverObject wraps an existing Objective-C object that conforms to the VZFramebufferObserver protocol.
type VZFramebufferObserverObject struct {
	objectivec.Object
}

func (o VZFramebufferObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// VZFramebufferObserverObjectFromID constructs a [VZFramebufferObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZFramebufferObserverObjectFromID(id objc.ID) VZFramebufferObserverObject {
	return VZFramebufferObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o VZFramebufferObserverObject) FramebufferDidUpdateGraphicsOrientation(framebuffer objectivec.IObject, orientation int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("framebuffer:didUpdateGraphicsOrientation:"), framebuffer, orientation)
}
func (o VZFramebufferObserverObject) FramebufferDidUpdateColorSpace(space objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("framebufferDidUpdateColorSpace:"), space)
}
