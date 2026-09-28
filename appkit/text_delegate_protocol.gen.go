// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of optional methods implemented by the delegate of an [NSText](<https://developer.apple.com/documentation/AppKit/NSText>) object to edit text and change text formats.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextDelegate
type NSTextDelegate interface {
	objectivec.IObject
}

// NSTextDelegateObject wraps an existing Objective-C object that conforms to the NSTextDelegate protocol.
type NSTextDelegateObject struct {
	objectivec.Object
}

func (o NSTextDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSTextDelegateObjectFromID constructs a [NSTextDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSTextDelegateObjectFromID(id objc.ID) NSTextDelegateObject {
	return NSTextDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Informs the delegate that the text object has changed its characters or
// formatting attributes.
//
// # Discussion
//
// The name of `aNotification` is [didChangeNotification].
//
// See: https://developer.apple.com/documentation/AppKit/NSTextDelegate/textDidChange(_:)
//
// [didChangeNotification]: https://developer.apple.com/documentation/AppKit/NSText/didChangeNotification
func (o NSTextDelegateObject) TextDidChange(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("textDidChange:"), notification)
}

// Invoked when a text object begins to change its text, this method requests
// permission for `aTextObject` to begin editing.
//
// # Discussion
//
// If the delegate returns true, the text object proceeds to make changes. If
// the delegate returns false, the text object abandons the editing operation.
// This method is also invoked when the user drags and drops a file onto the
// text object.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextDelegate/textShouldBeginEditing(_:)
func (o NSTextDelegateObject) TextShouldBeginEditing(textObject INSText) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("textShouldBeginEditing:"), textObject)
	return rv
}

// Informs the delegate that the text object has begun editing (that the user
// has begun changing it).
//
// # Discussion
//
// The name of `aNotification` is [didBeginEditingNotification].
//
// See: https://developer.apple.com/documentation/AppKit/NSTextDelegate/textDidBeginEditing(_:)
//
// [didBeginEditingNotification]: https://developer.apple.com/documentation/AppKit/NSText/didBeginEditingNotification
func (o NSTextDelegateObject) TextDidBeginEditing(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("textDidBeginEditing:"), notification)
}

// Invoked from a text object’s implementation of
// [NSResponder.ResignFirstResponder], this method requests permission for
// `aTextObject` to end editing.
//
// # Discussion
//
// If the delegate returns true, the text object proceeds to finish editing
// and resign first responder status. If the delegate returns false, the text
// object selects all of its text and remains the first responder.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextDelegate/textShouldEndEditing(_:)
func (o NSTextDelegateObject) TextShouldEndEditing(textObject INSText) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("textShouldEndEditing:"), textObject)
	return rv
}

// Informs the delegate that the text object has finished editing (that it has
// resigned first responder status).
//
// # Discussion
//
// The name of `aNotification` is [didEndEditingNotification].
//
// See: https://developer.apple.com/documentation/AppKit/NSTextDelegate/textDidEndEditing(_:)
//
// [didEndEditingNotification]: https://developer.apple.com/documentation/AppKit/NSText/didEndEditingNotification
func (o NSTextDelegateObject) TextDidEndEditing(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("textDidEndEditing:"), notification)
}

// NSTextDelegateConfig holds optional typed callbacks for [NSTextDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nstextdelegate
type NSTextDelegateConfig struct {

	// Changing text formatting
	// TextDidChange — Informs the delegate that the text object has changed its characters or formatting attributes.
	TextDidChange func(notification foundation.NSNotification)

	// Editing text
	// TextShouldBeginEditing — Invoked when a text object begins to change its text, this method requests permission for `aTextObject` to begin editing.
	TextShouldBeginEditing func(textObject NSText) bool
	// TextDidBeginEditing — Informs the delegate that the text object has begun editing (that the user has begun changing it).
	TextDidBeginEditing func(notification foundation.NSNotification)
	// TextShouldEndEditing — Invoked from a text object’s implementation of [resignFirstResponder()](<https://developer.apple.com/documentation/AppKit/NSResponder/resignFirstResponder()>), this method requests permission for `aTextObject` to end editing.
	TextShouldEndEditing func(textObject NSText) bool
	// TextDidEndEditing — Informs the delegate that the text object has finished editing (that it has resigned first responder status).
	TextDidEndEditing func(notification foundation.NSNotification)
}

// NewNSTextDelegate creates an Objective-C object implementing the [NSTextDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSTextDelegateObject] satisfies the [NSTextDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nstextdelegate
func NewNSTextDelegate(config NSTextDelegateConfig) NSTextDelegateObject {
	instance, err := delegateClassNSTextDelegate.New(&config, []bool{
		config.TextDidChange != nil,
		config.TextShouldBeginEditing != nil,
		config.TextDidBeginEditing != nil,
		config.TextShouldEndEditing != nil,
		config.TextDidEndEditing != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSTextDelegate: %v", err))
	}
	return NSTextDelegateObjectFromID(instance)
}

// delegateClassNSTextDelegate holds the Objective-C classes behind
// [NewNSTextDelegate]. Its methods are shared by every object and find the
// object's [NSTextDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSTextDelegate = objc.NewDelegateClass("NSTextDelegate",
	objc.DelegateMethod{
		Selector: "textDidChange:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSTextDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.TextDidChange == nil {
				return
			}
			fn := _delegateConfig.TextDidChange
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSTextDelegate", "textDidChange:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "textShouldBeginEditing:",
		Fn: func(self objc.ID, _cmd objc.SEL, textObjectID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSTextDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.TextShouldBeginEditing == nil {
				return
			}
			fn := _delegateConfig.TextShouldBeginEditing
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSTextDelegate", "textShouldBeginEditing:")
				}
			}()
			textObject := NSTextFromID(textObjectID)
			_delegateResult = fn(textObject)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "textDidBeginEditing:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSTextDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.TextDidBeginEditing == nil {
				return
			}
			fn := _delegateConfig.TextDidBeginEditing
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSTextDelegate", "textDidBeginEditing:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "textShouldEndEditing:",
		Fn: func(self objc.ID, _cmd objc.SEL, textObjectID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSTextDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.TextShouldEndEditing == nil {
				return
			}
			fn := _delegateConfig.TextShouldEndEditing
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSTextDelegate", "textShouldEndEditing:")
				}
			}()
			textObject := NSTextFromID(textObjectID)
			_delegateResult = fn(textObject)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "textDidEndEditing:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSTextDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.TextDidEndEditing == nil {
				return
			}
			fn := _delegateConfig.TextDidEndEditing
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSTextDelegate", "textDidEndEditing:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
)
