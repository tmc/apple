// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// An interface for handling incoming messages.
//
// See: https://developer.apple.com/documentation/Foundation/PortDelegate
type NSPortDelegate interface {
	objectivec.IObject
}

// NSPortDelegateObject wraps an existing Objective-C object that conforms to the NSPortDelegate protocol.
type NSPortDelegateObject struct {
	objectivec.Object
}

func (o NSPortDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSPortDelegateObjectFromID constructs a [NSPortDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSPortDelegateObjectFromID(id objc.ID) NSPortDelegateObject {
	return NSPortDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Processes a given incoming message on the port.
//
// message: An incoming port message.
//
// # Discussion
//
// See [NSPort] for more information.
//
// The delegate should implement either [HandlePortMessage] or the
// [NSMachPortDelegate] protocol method [HandleMachMessage]. You must not
// implement both delegate methods.
//
// See: https://developer.apple.com/documentation/Foundation/PortDelegate/handle(_:)
func (o NSPortDelegateObject) HandlePortMessage(message INSPortMessage) {
	objc.Send[struct{}](o.ID, objc.Sel("handlePortMessage:"), message)
}

// NSPortDelegateConfig holds optional typed callbacks for [NSPortDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsportdelegate
type NSPortDelegateConfig struct {

	// Other Methods
	// HandlePortMessage — Processes a given incoming message on the port.
	HandlePortMessage func(message NSPortMessage)
}

// NewNSPortDelegate creates an Objective-C object implementing the [NSPortDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSPortDelegateObject] satisfies the [NSPortDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsportdelegate
func NewNSPortDelegate(config NSPortDelegateConfig) NSPortDelegateObject {
	instance, err := delegateClassNSPortDelegate.New(&config, []bool{
		config.HandlePortMessage != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSPortDelegate: %v", err))
	}
	return NSPortDelegateObjectFromID(instance)
}

// delegateClassNSPortDelegate holds the Objective-C classes behind
// [NewNSPortDelegate]. Its methods are shared by every object and find the
// object's [NSPortDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSPortDelegate = objc.NewDelegateClass("NSPortDelegate",
	objc.DelegateMethod{
		Selector: "handlePortMessage:",
		Fn: func(self objc.ID, _cmd objc.SEL, messageID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSPortDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.HandlePortMessage == nil {
				return
			}
			fn := _delegateConfig.HandlePortMessage
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSPortDelegate", "handlePortMessage:")
				}
			}()
			message := NSPortMessageFromID(messageID)
			fn(message)
			_delegateDone = true
		},
	},
)
