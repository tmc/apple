// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// The optional methods that delegates of content manager objects implement for customizing or validating text elements.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextContentManagerDelegate
type NSTextContentManagerDelegate interface {
	objectivec.IObject
}

// NSTextContentManagerDelegateObject wraps an existing Objective-C object that conforms to the NSTextContentManagerDelegate protocol.
type NSTextContentManagerDelegateObject struct {
	objectivec.Object
}

func (o NSTextContentManagerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSTextContentManagerDelegateObjectFromID constructs a [NSTextContentManagerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSTextContentManagerDelegateObjectFromID(id objc.ID) NSTextContentManagerDelegateObject {
	return NSTextContentManagerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// The method the framework calls to return the text element at a specific
// location.
//
// textContentManager: The content manager.
//
// location: The location of the element.
//
// # Return Value
//
// An [NSTextElement].
//
// # Discussion
//
// When non-`nil`, `textContentManager` uses the text element you specify
// instead of creating one based on its standard mapping logic.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextContentManagerDelegate/textContentManager(_:textElementAt:)
func (o NSTextContentManagerDelegateObject) TextContentManagerTextElementAtLocation(textContentManager INSTextContentManager, location NSTextLocation) INSTextElement {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("textContentManager:textElementAtLocation:"), textContentManager, location)
	return NSTextElementFromID(rv)
}

// Returns a Boolean value that indicates whether the framework should skip
// this text element in the enumeration.
//
// textContentManager: The content manager.
//
// textElement: The [NSTextElement] to evaluate.
//
// options: One of the available [NSTextElementProviderEnumerationOptions] options.
//
// # Return Value
//
// A Boolean value that informs the framework to skip this `textElement` in
// the enumeration. Returning `false` indicates `textElement` to be skipped;
// otherwise the element is included in the enumeration.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextContentManagerDelegate/textContentManager(_:shouldEnumerate:options:)
func (o NSTextContentManagerDelegateObject) TextContentManagerShouldEnumerateTextElementOptions(textContentManager INSTextContentManager, textElement INSTextElement, options NSTextContentManagerEnumerationOptions) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("textContentManager:shouldEnumerateTextElement:options:"), textContentManager, textElement, options)
	return rv
}

// NSTextContentManagerDelegateConfig holds optional typed callbacks for [NSTextContentManagerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nstextcontentmanagerdelegate
type NSTextContentManagerDelegateConfig struct {

	// Other Methods
	// TextContentManagerShouldEnumerateTextElementOptions — Returns a Boolean value that indicates whether the framework should skip this text element in the enumeration.
	TextContentManagerShouldEnumerateTextElementOptions func(textContentManager NSTextContentManager, textElement NSTextElement, options NSTextContentManagerEnumerationOptions) bool
}

// NewNSTextContentManagerDelegate creates an Objective-C object implementing the [NSTextContentManagerDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSTextContentManagerDelegateObject] satisfies the [NSTextContentManagerDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nstextcontentmanagerdelegate
func NewNSTextContentManagerDelegate(config NSTextContentManagerDelegateConfig) NSTextContentManagerDelegateObject {
	instance, err := delegateClassNSTextContentManagerDelegate.New(&config, []bool{
		config.TextContentManagerShouldEnumerateTextElementOptions != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSTextContentManagerDelegate: %v", err))
	}
	return NSTextContentManagerDelegateObjectFromID(instance)
}

// delegateClassNSTextContentManagerDelegate holds the Objective-C classes behind
// [NewNSTextContentManagerDelegate]. Its methods are shared by every object and find the
// object's [NSTextContentManagerDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSTextContentManagerDelegate = objc.NewDelegateClass("NSTextContentManagerDelegate",
	objc.DelegateMethod{
		Selector: "textContentManager:shouldEnumerateTextElement:options:",
		Fn: func(self objc.ID, _cmd objc.SEL, textContentManagerID objc.ID, textElementID objc.ID, options NSTextContentManagerEnumerationOptions) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSTextContentManagerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.TextContentManagerShouldEnumerateTextElementOptions == nil {
				return
			}
			fn := _delegateConfig.TextContentManagerShouldEnumerateTextElementOptions
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSTextContentManagerDelegate", "textContentManager:shouldEnumerateTextElement:options:")
				}
			}()
			textContentManager := NSTextContentManagerFromID(textContentManagerID)
			textElement := NSTextElementFromID(textElementID)
			_delegateResult = fn(textContentManager, textElement, options)
			_delegateDone = true
			return _delegateResult
		},
	},
)
