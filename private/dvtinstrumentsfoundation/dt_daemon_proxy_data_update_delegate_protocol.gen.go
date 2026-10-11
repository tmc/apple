// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GKDTDaemonProxyDataUpdateDelegate protocol.
type GKDTDaemonProxyDataUpdateDelegate interface {
	objectivec.IObject

	// RefreshContentsForDataTypeUserInfo protocol.
	RefreshContentsForDataTypeUserInfo(type_ uint32, info objectivec.IObject)
}

// GKDTDaemonProxyDataUpdateDelegateObject wraps an existing Objective-C object that conforms to the GKDTDaemonProxyDataUpdateDelegate protocol.
type GKDTDaemonProxyDataUpdateDelegateObject struct {
	objectivec.Object
}

func (o GKDTDaemonProxyDataUpdateDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// GKDTDaemonProxyDataUpdateDelegateObjectFromID constructs a [GKDTDaemonProxyDataUpdateDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GKDTDaemonProxyDataUpdateDelegateObjectFromID(id objc.ID) GKDTDaemonProxyDataUpdateDelegateObject {
	return GKDTDaemonProxyDataUpdateDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GKDTDaemonProxyDataUpdateDelegateObject) RefreshContentsForDataTypeUserInfo(type_ uint32, info objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("refreshContentsForDataType:userInfo:"), type_, info)
}
