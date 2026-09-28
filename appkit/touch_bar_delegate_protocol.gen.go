// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A protocol that allows you to provide the items for a bar dynamically.
//
// See: https://developer.apple.com/documentation/AppKit/NSTouchBarDelegate
type NSTouchBarDelegate interface {
	objectivec.IObject
}

// NSTouchBarDelegateObject wraps an existing Objective-C object that conforms to the NSTouchBarDelegate protocol.
type NSTouchBarDelegateObject struct {
	objectivec.Object
}

func (o NSTouchBarDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSTouchBarDelegateObjectFromID constructs a [NSTouchBarDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSTouchBarDelegateObjectFromID(id objc.ID) NSTouchBarDelegateObject {
	return NSTouchBarDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Asks the delegate object for the bar item for the specified bar and item
// identifier.
//
// touchBar: The bar that’s requesting the bar item.
//
// identifier: The item identifier associated with the item being requested.
//
// # Return Value
//
// A fully initialized bar item for the specified bar and identifier.
//
// # Discussion
//
// When the system needs to populate a bar’s items array, the system calls
// this delegate method to retrieve an item if that item can’t be found in
// the bar’s private array or in the bar’s [NSTouchBar.TemplateItems]
// property.
//
// See: https://developer.apple.com/documentation/AppKit/NSTouchBarDelegate/touchBar(_:makeItemForIdentifier:)
func (o NSTouchBarDelegateObject) TouchBarMakeItemForIdentifier(touchBar INSTouchBar, identifier NSTouchBarItemIdentifier) INSTouchBarItem {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("touchBar:makeItemForIdentifier:"), touchBar, objc.String(string(identifier)))
	return NSTouchBarItemFromID(rv)
}

// NSTouchBarDelegateConfig holds optional typed callbacks for [NSTouchBarDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nstouchbardelegate
type NSTouchBarDelegateConfig struct {

	// Providing bar items
	// TouchBarMakeItemForIdentifier — Asks the delegate object for the bar item for the specified bar and item identifier.
	TouchBarMakeItemForIdentifier func(touchBar NSTouchBar, identifier NSTouchBarItemIdentifier) NSTouchBarItem
}

// NewNSTouchBarDelegate creates an Objective-C object implementing the [NSTouchBarDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSTouchBarDelegateObject] satisfies the [NSTouchBarDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nstouchbardelegate
func NewNSTouchBarDelegate(config NSTouchBarDelegateConfig) NSTouchBarDelegateObject {
	instance, err := delegateClassNSTouchBarDelegate.New(&config, []bool{
		config.TouchBarMakeItemForIdentifier != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSTouchBarDelegate: %v", err))
	}
	return NSTouchBarDelegateObjectFromID(instance)
}

// delegateClassNSTouchBarDelegate holds the Objective-C classes behind
// [NewNSTouchBarDelegate]. Its methods are shared by every object and find the
// object's [NSTouchBarDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSTouchBarDelegate = objc.NewDelegateClass("NSTouchBarDelegate",
	objc.DelegateMethod{
		Selector: "touchBar:makeItemForIdentifier:",
		Fn: func(self objc.ID, _cmd objc.SEL, touchBarID objc.ID, identifierID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSTouchBarDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.TouchBarMakeItemForIdentifier == nil {
				return
			}
			fn := _delegateConfig.TouchBarMakeItemForIdentifier
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSTouchBarDelegate", "touchBar:makeItemForIdentifier:")
				}
			}()
			touchBar := NSTouchBarFromID(touchBarID)
			identifier := NSTouchBarItemIdentifier(objc.GoString(objc.Send[*byte](identifierID, objc.Sel("UTF8String"))))
			_delegateResult = fn(touchBar, identifier).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
)
