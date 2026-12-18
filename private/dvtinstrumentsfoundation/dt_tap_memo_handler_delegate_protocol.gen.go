// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// DTTapMemoHandlerDelegate protocol.
type DTTapMemoHandlerDelegate interface {
	objectivec.IObject

	// PeekAtMemo protocol.
	PeekAtMemo(memo objectivec.IObject) objectivec.IObject

	// SendDataMemoToBulkReceiver protocol.
	SendDataMemoToBulkReceiver(memo objectivec.IObject, receiver objectivec.IObject)

	// SendDataMemoToClientUsingConfig protocol.
	SendDataMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject)

	// SendHeartbeatMemoToClientUsingConfig protocol.
	SendHeartbeatMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject)
}

// DTTapMemoHandlerDelegateObject wraps an existing Objective-C object that conforms to the DTTapMemoHandlerDelegate protocol.
type DTTapMemoHandlerDelegateObject struct {
	objectivec.Object
}

func (o DTTapMemoHandlerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTTapMemoHandlerDelegateObjectFromID constructs a [DTTapMemoHandlerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTTapMemoHandlerDelegateObjectFromID(id objc.ID) DTTapMemoHandlerDelegateObject {
	return DTTapMemoHandlerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTTapMemoHandlerDelegateObject) PeekAtMemo(memo objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("peekAtMemo:"), memo)
	return objectivec.Object{ID: rv}
}
func (o DTTapMemoHandlerDelegateObject) SendDataMemoToBulkReceiver(memo objectivec.IObject, receiver objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendDataMemo:toBulkReceiver:"), memo, receiver)
}
func (o DTTapMemoHandlerDelegateObject) SendDataMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendDataMemo:toClientUsingConfig:"), memo, config)
}
func (o DTTapMemoHandlerDelegateObject) SendHeartbeatMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendHeartbeatMemo:toClientUsingConfig:"), memo, config)
}

// DTTapMemoHandlerDelegateConfig holds optional typed callbacks for [DTTapMemoHandlerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type DTTapMemoHandlerDelegateConfig struct {

	// Other Methods
	SendDataMemoToBulkReceiver           func(memo objectivec.IObject, receiver objectivec.IObject)
	SendDataMemoToClientUsingConfig      func(memo objectivec.IObject, config objectivec.IObject)
	SendHeartbeatMemoToClientUsingConfig func(memo objectivec.IObject, config objectivec.IObject)
}

// NewDTTapMemoHandlerDelegate creates an Objective-C object implementing the [DTTapMemoHandlerDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [DTTapMemoHandlerDelegateObject] satisfies the [DTTapMemoHandlerDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewDTTapMemoHandlerDelegate(config DTTapMemoHandlerDelegateConfig) DTTapMemoHandlerDelegateObject {
	instance, err := delegateClassDTTapMemoHandlerDelegate.New(&config, []bool{
		config.SendDataMemoToBulkReceiver != nil,
		config.SendDataMemoToClientUsingConfig != nil,
		config.SendHeartbeatMemoToClientUsingConfig != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewDTTapMemoHandlerDelegate: %v", err))
	}
	return DTTapMemoHandlerDelegateObjectFromID(instance)
}

// delegateClassDTTapMemoHandlerDelegate holds the Objective-C classes behind
// [NewDTTapMemoHandlerDelegate]. Its methods are shared by every object and find the
// object's [DTTapMemoHandlerDelegateConfig] with [objc.DelegateConfig].
var delegateClassDTTapMemoHandlerDelegate = objc.NewDelegateClass("DTTapMemoHandlerDelegate",
	objc.DelegateMethod{
		Selector: "sendDataMemo:toBulkReceiver:",
		Fn: func(self objc.ID, _cmd objc.SEL, memoID objc.ID, receiverID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTTapMemoHandlerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SendDataMemoToBulkReceiver == nil {
				return
			}
			fn := _delegateConfig.SendDataMemoToBulkReceiver
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTTapMemoHandlerDelegate", "sendDataMemo:toBulkReceiver:")
				}
			}()
			memo := objectivec.ObjectFromID(memoID)
			receiver := objectivec.ObjectFromID(receiverID)
			fn(memo, receiver)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "sendDataMemo:toClientUsingConfig:",
		Fn: func(self objc.ID, _cmd objc.SEL, memoID objc.ID, configID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTTapMemoHandlerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SendDataMemoToClientUsingConfig == nil {
				return
			}
			fn := _delegateConfig.SendDataMemoToClientUsingConfig
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTTapMemoHandlerDelegate", "sendDataMemo:toClientUsingConfig:")
				}
			}()
			memo := objectivec.ObjectFromID(memoID)
			config := objectivec.ObjectFromID(configID)
			fn(memo, config)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "sendHeartbeatMemo:toClientUsingConfig:",
		Fn: func(self objc.ID, _cmd objc.SEL, memoID objc.ID, configID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTTapMemoHandlerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SendHeartbeatMemoToClientUsingConfig == nil {
				return
			}
			fn := _delegateConfig.SendHeartbeatMemoToClientUsingConfig
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTTapMemoHandlerDelegate", "sendHeartbeatMemo:toClientUsingConfig:")
				}
			}()
			memo := objectivec.ObjectFromID(memoID)
			config := objectivec.ObjectFromID(configID)
			fn(memo, config)
			_delegateDone = true
		},
	},
)
