// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// SLSharingSessionManagerDelegate protocol.
type SLSharingSessionManagerDelegate interface {
	objectivec.IObject

	// SharingSessionManagerPickerCanceledForSession protocol.
	SharingSessionManagerPickerCanceledForSession(manager objectivec.IObject, session objectivec.IObject)

	// SharingSessionManagerSessionDidBegin protocol.
	SharingSessionManagerSessionDidBegin(manager objectivec.IObject, begin objectivec.IObject)

	// SharingSessionManagerSessionDidChangeContent protocol.
	SharingSessionManagerSessionDidChangeContent(manager objectivec.IObject, content objectivec.IObject)

	// SharingSessionManagerSessionDidChangeMetaData protocol.
	SharingSessionManagerSessionDidChangeMetaData(manager objectivec.IObject, data objectivec.IObject)

	// SharingSessionManagerSessionDidEnd protocol.
	SharingSessionManagerSessionDidEnd(manager objectivec.IObject, end objectivec.IObject)
}

// SLSharingSessionManagerDelegateObject wraps an existing Objective-C object that conforms to the SLSharingSessionManagerDelegate protocol.
type SLSharingSessionManagerDelegateObject struct {
	objectivec.Object
}

func (o SLSharingSessionManagerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// SLSharingSessionManagerDelegateObjectFromID constructs a [SLSharingSessionManagerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SLSharingSessionManagerDelegateObjectFromID(id objc.ID) SLSharingSessionManagerDelegateObject {
	return SLSharingSessionManagerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SLSharingSessionManagerDelegateObject) SharingSessionManagerPickerCanceledForSession(manager objectivec.IObject, session objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sharingSessionManager:pickerCanceledForSession:"), manager, session)
}
func (o SLSharingSessionManagerDelegateObject) SharingSessionManagerSessionDidBegin(manager objectivec.IObject, begin objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sharingSessionManager:sessionDidBegin:"), manager, begin)
}
func (o SLSharingSessionManagerDelegateObject) SharingSessionManagerSessionDidChangeContent(manager objectivec.IObject, content objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sharingSessionManager:sessionDidChangeContent:"), manager, content)
}
func (o SLSharingSessionManagerDelegateObject) SharingSessionManagerSessionDidChangeMetaData(manager objectivec.IObject, data objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sharingSessionManager:sessionDidChangeMetaData:"), manager, data)
}
func (o SLSharingSessionManagerDelegateObject) SharingSessionManagerSessionDidEnd(manager objectivec.IObject, end objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sharingSessionManager:sessionDidEnd:"), manager, end)
}

// SLSharingSessionManagerDelegateConfig holds optional typed callbacks for [SLSharingSessionManagerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type SLSharingSessionManagerDelegateConfig struct {

	// Other Methods
	SharingSessionManagerPickerCanceledForSession func(manager objectivec.IObject, session objectivec.IObject)
	SharingSessionManagerSessionDidBegin          func(manager objectivec.IObject, begin objectivec.IObject)
	SharingSessionManagerSessionDidChangeContent  func(manager objectivec.IObject, content objectivec.IObject)
	SharingSessionManagerSessionDidChangeMetaData func(manager objectivec.IObject, data objectivec.IObject)
	SharingSessionManagerSessionDidEnd            func(manager objectivec.IObject, end objectivec.IObject)
}

// NewSLSharingSessionManagerDelegate creates an Objective-C object implementing the [SLSharingSessionManagerDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [SLSharingSessionManagerDelegateObject] satisfies the [SLSharingSessionManagerDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewSLSharingSessionManagerDelegate(config SLSharingSessionManagerDelegateConfig) SLSharingSessionManagerDelegateObject {
	instance, err := delegateClassSLSharingSessionManagerDelegate.New(&config, []bool{
		config.SharingSessionManagerPickerCanceledForSession != nil,
		config.SharingSessionManagerSessionDidBegin != nil,
		config.SharingSessionManagerSessionDidChangeContent != nil,
		config.SharingSessionManagerSessionDidChangeMetaData != nil,
		config.SharingSessionManagerSessionDidEnd != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewSLSharingSessionManagerDelegate: %v", err))
	}
	return SLSharingSessionManagerDelegateObjectFromID(instance)
}

// delegateClassSLSharingSessionManagerDelegate holds the Objective-C classes behind
// [NewSLSharingSessionManagerDelegate]. Its methods are shared by every object and find the
// object's [SLSharingSessionManagerDelegateConfig] with [objc.DelegateConfig].
var delegateClassSLSharingSessionManagerDelegate = objc.NewDelegateClass("SLSharingSessionManagerDelegate",
	objc.DelegateMethod{
		Selector: "sharingSessionManager:pickerCanceledForSession:",
		Fn: func(self objc.ID, _cmd objc.SEL, managerID objc.ID, sessionID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SLSharingSessionManagerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SharingSessionManagerPickerCanceledForSession == nil {
				return
			}
			fn := _delegateConfig.SharingSessionManagerPickerCanceledForSession
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SLSharingSessionManagerDelegate", "sharingSessionManager:pickerCanceledForSession:")
				}
			}()
			manager := objectivec.ObjectFromID(managerID)
			session := objectivec.ObjectFromID(sessionID)
			fn(manager, session)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "sharingSessionManager:sessionDidBegin:",
		Fn: func(self objc.ID, _cmd objc.SEL, managerID objc.ID, beginID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SLSharingSessionManagerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SharingSessionManagerSessionDidBegin == nil {
				return
			}
			fn := _delegateConfig.SharingSessionManagerSessionDidBegin
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SLSharingSessionManagerDelegate", "sharingSessionManager:sessionDidBegin:")
				}
			}()
			manager := objectivec.ObjectFromID(managerID)
			begin := objectivec.ObjectFromID(beginID)
			fn(manager, begin)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "sharingSessionManager:sessionDidChangeContent:",
		Fn: func(self objc.ID, _cmd objc.SEL, managerID objc.ID, contentID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SLSharingSessionManagerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SharingSessionManagerSessionDidChangeContent == nil {
				return
			}
			fn := _delegateConfig.SharingSessionManagerSessionDidChangeContent
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SLSharingSessionManagerDelegate", "sharingSessionManager:sessionDidChangeContent:")
				}
			}()
			manager := objectivec.ObjectFromID(managerID)
			content := objectivec.ObjectFromID(contentID)
			fn(manager, content)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "sharingSessionManager:sessionDidChangeMetaData:",
		Fn: func(self objc.ID, _cmd objc.SEL, managerID objc.ID, dataID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SLSharingSessionManagerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SharingSessionManagerSessionDidChangeMetaData == nil {
				return
			}
			fn := _delegateConfig.SharingSessionManagerSessionDidChangeMetaData
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SLSharingSessionManagerDelegate", "sharingSessionManager:sessionDidChangeMetaData:")
				}
			}()
			manager := objectivec.ObjectFromID(managerID)
			data := objectivec.ObjectFromID(dataID)
			fn(manager, data)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "sharingSessionManager:sessionDidEnd:",
		Fn: func(self objc.ID, _cmd objc.SEL, managerID objc.ID, endID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SLSharingSessionManagerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SharingSessionManagerSessionDidEnd == nil {
				return
			}
			fn := _delegateConfig.SharingSessionManagerSessionDidEnd
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SLSharingSessionManagerDelegate", "sharingSessionManager:sessionDidEnd:")
				}
			}()
			manager := objectivec.ObjectFromID(managerID)
			end := objectivec.ObjectFromID(endID)
			fn(manager, end)
			_delegateDone = true
		},
	},
)
