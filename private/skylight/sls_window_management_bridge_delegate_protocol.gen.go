// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// SLSWindowManagementBridgeDelegate protocol.
type SLSWindowManagementBridgeDelegate interface {
	objectivec.IObject

	// PerformAsynchronousBridgedWindowManagementOperation protocol.
	PerformAsynchronousBridgedWindowManagementOperation(operation objectivec.IObject)

	// PerformSynchronousBridgedWindowManagementOperation protocol.
	PerformSynchronousBridgedWindowManagementOperation(operation objectivec.IObject) objectivec.IObject

	// PerformWindowManagementBridgeTransactionUsingBlock protocol.
	PerformWindowManagementBridgeTransactionUsingBlock(block VoidHandler)

	// SetWindowTagsOnWindowClear protocol.
	SetWindowTagsOnWindowClear(tags objectivec.IObject, window uint32, clear bool)
}

// SLSWindowManagementBridgeDelegateObject wraps an existing Objective-C object that conforms to the SLSWindowManagementBridgeDelegate protocol.
type SLSWindowManagementBridgeDelegateObject struct {
	objectivec.Object
}

func (o SLSWindowManagementBridgeDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// SLSWindowManagementBridgeDelegateObjectFromID constructs a [SLSWindowManagementBridgeDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SLSWindowManagementBridgeDelegateObjectFromID(id objc.ID) SLSWindowManagementBridgeDelegateObject {
	return SLSWindowManagementBridgeDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SLSWindowManagementBridgeDelegateObject) PerformAsynchronousBridgedWindowManagementOperation(operation objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("performAsynchronousBridgedWindowManagementOperation:"), operation)
}
func (o SLSWindowManagementBridgeDelegateObject) PerformSynchronousBridgedWindowManagementOperation(operation objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("performSynchronousBridgedWindowManagementOperation:"), operation)
	return objectivec.Object{ID: rv}
}
func (o SLSWindowManagementBridgeDelegateObject) PerformWindowManagementBridgeTransactionUsingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("performWindowManagementBridgeTransactionUsingBlock:"), objc.ID(_block0))
}
func (o SLSWindowManagementBridgeDelegateObject) SetWindowTagsOnWindowClear(tags objectivec.IObject, window uint32, clear bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setWindowTags:onWindow:clear:"), tags, window, clear)
}

// SLSWindowManagementBridgeDelegateConfig holds optional typed callbacks for [SLSWindowManagementBridgeDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type SLSWindowManagementBridgeDelegateConfig struct {

	// Other Methods
	PerformAsynchronousBridgedWindowManagementOperation func(operation objectivec.IObject)
	SetWindowTagsOnWindowClear                          func(tags objectivec.IObject, window uint32, clear bool)
}

// NewSLSWindowManagementBridgeDelegate creates an Objective-C object implementing the [SLSWindowManagementBridgeDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [SLSWindowManagementBridgeDelegateObject] satisfies the [SLSWindowManagementBridgeDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewSLSWindowManagementBridgeDelegate(config SLSWindowManagementBridgeDelegateConfig) SLSWindowManagementBridgeDelegateObject {
	instance, err := delegateClassSLSWindowManagementBridgeDelegate.New(&config, []bool{
		config.PerformAsynchronousBridgedWindowManagementOperation != nil,
		config.SetWindowTagsOnWindowClear != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewSLSWindowManagementBridgeDelegate: %v", err))
	}
	return SLSWindowManagementBridgeDelegateObjectFromID(instance)
}

// delegateClassSLSWindowManagementBridgeDelegate holds the Objective-C classes behind
// [NewSLSWindowManagementBridgeDelegate]. Its methods are shared by every object and find the
// object's [SLSWindowManagementBridgeDelegateConfig] with [objc.DelegateConfig].
var delegateClassSLSWindowManagementBridgeDelegate = objc.NewDelegateClass("SLSWindowManagementBridgeDelegate",
	objc.DelegateMethod{
		Selector: "performAsynchronousBridgedWindowManagementOperation:",
		Fn: func(self objc.ID, _cmd objc.SEL, operationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SLSWindowManagementBridgeDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.PerformAsynchronousBridgedWindowManagementOperation == nil {
				return
			}
			fn := _delegateConfig.PerformAsynchronousBridgedWindowManagementOperation
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SLSWindowManagementBridgeDelegate", "performAsynchronousBridgedWindowManagementOperation:")
				}
			}()
			operation := objectivec.ObjectFromID(operationID)
			fn(operation)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "setWindowTags:onWindow:clear:",
		Fn: func(self objc.ID, _cmd objc.SEL, tagsID objc.ID, window uint32, clear bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SLSWindowManagementBridgeDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SetWindowTagsOnWindowClear == nil {
				return
			}
			fn := _delegateConfig.SetWindowTagsOnWindowClear
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SLSWindowManagementBridgeDelegate", "setWindowTags:onWindow:clear:")
				}
			}()
			tags := objectivec.ObjectFromID(tagsID)
			fn(tags, window, clear)
			_delegateDone = true
		},
	},
)
