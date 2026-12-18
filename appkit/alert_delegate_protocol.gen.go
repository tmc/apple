// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of optional methods implemented by the delegate of an [NSAlert](<https://developer.apple.com/documentation/AppKit/NSAlert>) object to respond to a user’s request for help.
//
// See: https://developer.apple.com/documentation/AppKit/NSAlertDelegate
type NSAlertDelegate interface {
	objectivec.IObject
}

// NSAlertDelegateObject wraps an existing Objective-C object that conforms to the NSAlertDelegate protocol.
type NSAlertDelegateObject struct {
	objectivec.Object
}

func (o NSAlertDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSAlertDelegateObjectFromID constructs a [NSAlertDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSAlertDelegateObjectFromID(id objc.ID) NSAlertDelegateObject {
	return NSAlertDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Sent to the delegate when the user clicks the alert’s help button. The
// delegate causes help to be displayed for an alert, directly or indirectly.
//
// # Return Value
//
// true when the delegate displayed help directly, false otherwise. When false
// and the alert has a help anchor ([NSAlert.HelpAnchor]), the application’s
// help manager displays help using the help anchor.
//
// # Discussion
//
// The delegate implements this method only to override the help-anchor lookup
// behavior.
//
// See: https://developer.apple.com/documentation/AppKit/NSAlertDelegate/alertShowHelp(_:)
func (o NSAlertDelegateObject) AlertShowHelp(alert NSAlert) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("alertShowHelp:"), alert)
	return rv
}

// NSAlertDelegateConfig holds optional typed callbacks for [NSAlertDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsalertdelegate
type NSAlertDelegateConfig struct {

	// Displaying Help
	// AlertShowHelp — Sent to the delegate when the user clicks the alert’s help button. The delegate causes help to be displayed for an alert, directly or indirectly.
	AlertShowHelp func(alert NSAlert) bool
}

// NewNSAlertDelegate creates an Objective-C object implementing the [NSAlertDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSAlertDelegateObject] satisfies the [NSAlertDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsalertdelegate
func NewNSAlertDelegate(config NSAlertDelegateConfig) NSAlertDelegateObject {
	instance, err := delegateClassNSAlertDelegate.New(&config, []bool{
		config.AlertShowHelp != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSAlertDelegate: %v", err))
	}
	return NSAlertDelegateObjectFromID(instance)
}

// delegateClassNSAlertDelegate holds the Objective-C classes behind
// [NewNSAlertDelegate]. Its methods are shared by every object and find the
// object's [NSAlertDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSAlertDelegate = objc.NewDelegateClass("NSAlertDelegate",
	objc.DelegateMethod{
		Selector: "alertShowHelp:",
		Fn: func(self objc.ID, _cmd objc.SEL, alertID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSAlertDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.AlertShowHelp == nil {
				return
			}
			fn := _delegateConfig.AlertShowHelp
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSAlertDelegate", "alertShowHelp:")
				}
			}()
			alert := NSAlertFromID(alertID)
			_delegateResult = fn(alert)
			_delegateDone = true
			return _delegateResult
		},
	},
)
