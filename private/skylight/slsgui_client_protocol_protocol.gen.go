// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SLSGUIClientProtocol protocol.
type SLSGUIClientProtocol interface {
	objectivec.IObject

	// ConfigGUIClientErrorNotifyQueueNotificationTypeNotificationBlock protocol.
	ConfigGUIClientErrorNotifyQueueNotificationTypeNotificationBlock(gUIClient objectivec.IObject, error_ *objc.ID, queue objectivec.IObject, type_ uint64, block UnsafePointerHandler) objectivec.IObject

	// RequestDisplaysIdleError protocol.
	RequestDisplaysIdleError(idle objectivec.IObject) (uint64, error)

	// TerminateConnection protocol.
	TerminateConnection(connection *objc.ID)
}

// SLSGUIClientProtocolObject wraps an existing Objective-C object that conforms to the SLSGUIClientProtocol protocol.
type SLSGUIClientProtocolObject struct {
	objectivec.Object
}

func (o SLSGUIClientProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// SLSGUIClientProtocolObjectFromID constructs a [SLSGUIClientProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SLSGUIClientProtocolObjectFromID(id objc.ID) SLSGUIClientProtocolObject {
	return SLSGUIClientProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SLSGUIClientProtocolObject) ConfigGUIClientErrorNotifyQueueNotificationTypeNotificationBlock(gUIClient objectivec.IObject, error_ *objc.ID, queue objectivec.IObject, type_ uint64, block UnsafePointerHandler) objectivec.IObject {
	_block4, _cleanup4 := NewUnsafePointerBlock(block)
	defer _cleanup4()
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("configGUIClient:error:notifyQueue:notificationType:notificationBlock:"), gUIClient, unsafe.Pointer(error_), queue, type_, objc.ID(_block4))
	return objectivec.Object{ID: rv}
}
func (o SLSGUIClientProtocolObject) RequestDisplaysIdleError(idle objectivec.IObject) (uint64, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("requestDisplaysIdle:error:")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "requestDisplaysIdle:error:"}
	}
	rv, err := objc.SendWithError[uint64](o.ID, objc.Sel("requestDisplaysIdle:error:"), idle)
	if err != nil {
		return 0, err
	}
	return rv, nil
}
func (o SLSGUIClientProtocolObject) TerminateConnection(connection *objc.ID) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("terminateConnection:"), unsafe.Pointer(connection))
}
