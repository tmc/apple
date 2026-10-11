// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// KTProviderLogger protocol.
type KTProviderLogger interface {
	objectivec.IObject

	// FailWithReason protocol.
	FailWithReason(reason objectivec.IObject)

	// InformWithMessage protocol.
	InformWithMessage(message objectivec.IObject)

	// WarnWithMessage protocol.
	WarnWithMessage(message objectivec.IObject)
}

// KTProviderLoggerObject wraps an existing Objective-C object that conforms to the KTProviderLogger protocol.
type KTProviderLoggerObject struct {
	objectivec.Object
}

func (o KTProviderLoggerObject) BaseObject() objectivec.Object {
	return o.Object
}

// KTProviderLoggerObjectFromID constructs a [KTProviderLoggerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func KTProviderLoggerObjectFromID(id objc.ID) KTProviderLoggerObject {
	return KTProviderLoggerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o KTProviderLoggerObject) FailWithReason(reason objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("failWithReason:"), reason)
}
func (o KTProviderLoggerObject) InformWithMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("informWithMessage:"), message)
}
func (o KTProviderLoggerObject) WarnWithMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("warnWithMessage:"), message)
}
