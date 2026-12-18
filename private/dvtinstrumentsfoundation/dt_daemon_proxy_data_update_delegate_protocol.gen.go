// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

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

// GKDTDaemonProxyDataUpdateDelegateConfig holds optional typed callbacks for [GKDTDaemonProxyDataUpdateDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type GKDTDaemonProxyDataUpdateDelegateConfig struct {

	// Other Methods
	RefreshContentsForDataTypeUserInfo func(type_ uint32, info objectivec.IObject)
}

// NewGKDTDaemonProxyDataUpdateDelegate creates an Objective-C object implementing the [GKDTDaemonProxyDataUpdateDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [GKDTDaemonProxyDataUpdateDelegateObject] satisfies the [GKDTDaemonProxyDataUpdateDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewGKDTDaemonProxyDataUpdateDelegate(config GKDTDaemonProxyDataUpdateDelegateConfig) GKDTDaemonProxyDataUpdateDelegateObject {
	instance, err := delegateClassGKDTDaemonProxyDataUpdateDelegate.New(&config, []bool{
		config.RefreshContentsForDataTypeUserInfo != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewGKDTDaemonProxyDataUpdateDelegate: %v", err))
	}
	return GKDTDaemonProxyDataUpdateDelegateObjectFromID(instance)
}

// delegateClassGKDTDaemonProxyDataUpdateDelegate holds the Objective-C classes behind
// [NewGKDTDaemonProxyDataUpdateDelegate]. Its methods are shared by every object and find the
// object's [GKDTDaemonProxyDataUpdateDelegateConfig] with [objc.DelegateConfig].
var delegateClassGKDTDaemonProxyDataUpdateDelegate = objc.NewDelegateClass("GKDTDaemonProxyDataUpdateDelegate",
	objc.DelegateMethod{
		Selector: "refreshContentsForDataType:userInfo:",
		Fn: func(self objc.ID, _cmd objc.SEL, type_ uint32, infoID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*GKDTDaemonProxyDataUpdateDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RefreshContentsForDataTypeUserInfo == nil {
				return
			}
			fn := _delegateConfig.RefreshContentsForDataTypeUserInfo
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("GKDTDaemonProxyDataUpdateDelegate", "refreshContentsForDataType:userInfo:")
				}
			}()
			info := objectivec.ObjectFromID(infoID)
			fn(type_, info)
			_delegateDone = true
		},
	},
)
