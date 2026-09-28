// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// The optional methods that delegates of content storage objects implement to handle content processing.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextContentStorageDelegate
type NSTextContentStorageDelegate interface {
	objectivec.IObject
	NSTextContentManagerDelegate
}

// NSTextContentStorageDelegateObject wraps an existing Objective-C object that conforms to the NSTextContentStorageDelegate protocol.
type NSTextContentStorageDelegateObject struct {
	objectivec.Object
}

func (o NSTextContentStorageDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSTextContentStorageDelegateObjectFromID constructs a [NSTextContentStorageDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSTextContentStorageDelegateObjectFromID(id objc.ID) NSTextContentStorageDelegateObject {
	return NSTextContentStorageDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Returns a custom paragraph for a range that you provide from the object’s
// attributed string.
//
// textContentStorage: The object’s content manager.
//
// range: The [NSRange] that describes the extent of the string.
//
// # Return Value
//
// A new [NSTextParagraph], or `nil`.
//
// # Discussion
//
// When non-`nil`, `textContentStorage` uses the text paragraph instead of
// creating the standard [NSTextParagraph] with the attributed substring in
// range. The attributed string for a custom text paragraph must have a length
// of `range.Length()`.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextContentStorageDelegate/textContentStorage(_:textParagraphWith:)
//
// [NSRange]: https://developer.apple.com/documentation/Foundation/NSRange-c.struct
func (o NSTextContentStorageDelegateObject) TextContentStorageTextParagraphWithRange(textContentStorage INSTextContentStorage, range_ foundation.NSRange) INSTextParagraph {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("textContentStorage:textParagraphWithRange:"), textContentStorage, range_)
	return NSTextParagraphFromID(rv)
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
func (o NSTextContentStorageDelegateObject) TextContentManagerTextElementAtLocation(textContentManager INSTextContentManager, location NSTextLocation) INSTextElement {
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
func (o NSTextContentStorageDelegateObject) TextContentManagerShouldEnumerateTextElementOptions(textContentManager INSTextContentManager, textElement INSTextElement, options NSTextContentManagerEnumerationOptions) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("textContentManager:shouldEnumerateTextElement:options:"), textContentManager, textElement, options)
	return rv
}

// NSTextContentStorageDelegateConfig holds optional typed callbacks for [NSTextContentStorageDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nstextcontentstoragedelegate
type NSTextContentStorageDelegateConfig struct {

	// Other Methods
	// TextContentStorageTextParagraphWithRange — Returns a custom paragraph for a range that you provide from the object’s attributed string.
	TextContentStorageTextParagraphWithRange func(textContentStorage NSTextContentStorage, range_ foundation.NSRange) NSTextParagraph
}

// NewNSTextContentStorageDelegate creates an Objective-C object implementing the [NSTextContentStorageDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSTextContentStorageDelegateObject] satisfies the [NSTextContentStorageDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nstextcontentstoragedelegate
func NewNSTextContentStorageDelegate(config NSTextContentStorageDelegateConfig) NSTextContentStorageDelegateObject {
	instance, err := delegateClassNSTextContentStorageDelegate.New(&config, []bool{
		config.TextContentStorageTextParagraphWithRange != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSTextContentStorageDelegate: %v", err))
	}
	return NSTextContentStorageDelegateObjectFromID(instance)
}

// delegateClassNSTextContentStorageDelegate holds the Objective-C classes behind
// [NewNSTextContentStorageDelegate]. Its methods are shared by every object and find the
// object's [NSTextContentStorageDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSTextContentStorageDelegate = objc.NewDelegateClass("NSTextContentStorageDelegate",
	objc.DelegateMethod{
		Selector: "textContentStorage:textParagraphWithRange:",
		Fn: func(self objc.ID, _cmd objc.SEL, textContentStorageID objc.ID, range_ foundation.NSRange) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSTextContentStorageDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.TextContentStorageTextParagraphWithRange == nil {
				return
			}
			fn := _delegateConfig.TextContentStorageTextParagraphWithRange
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSTextContentStorageDelegate", "textContentStorage:textParagraphWithRange:")
				}
			}()
			textContentStorage := NSTextContentStorageFromID(textContentStorageID)
			_delegateResult = fn(textContentStorage, range_).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
)
