// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of methods that you use to customize the position and animation of a share sheet, and to be notified whether the item is successfully shared.
//
// See: https://developer.apple.com/documentation/AppKit/NSSharingServiceDelegate
type NSSharingServiceDelegate interface {
	objectivec.IObject
}

// NSSharingServiceDelegateObject wraps an existing Objective-C object that conforms to the NSSharingServiceDelegate protocol.
type NSSharingServiceDelegateObject struct {
	objectivec.Object
}

func (o NSSharingServiceDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSSharingServiceDelegateObjectFromID constructs a [NSSharingServiceDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSSharingServiceDelegateObjectFromID(id objc.ID) NSSharingServiceDelegateObject {
	return NSSharingServiceDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Invoked when the sharing service will share the specified items.
//
// sharingService: The sharing service.
//
// items: The items being shared.
//
// See: https://developer.apple.com/documentation/AppKit/NSSharingServiceDelegate/sharingService(_:willShareItems:)
func (o NSSharingServiceDelegateObject) SharingServiceWillShareItems(sharingService INSSharingService, items foundation.INSArray) {
	objc.Send[struct{}](o.ID, objc.Sel("sharingService:willShareItems:"), sharingService, items)
}

// Invoked when the sharing service has finished sharing the items.
//
// sharingService: The sharing service.
//
// items: The items being shared.
//
// See: https://developer.apple.com/documentation/AppKit/NSSharingServiceDelegate/sharingService(_:didShareItems:)
func (o NSSharingServiceDelegateObject) SharingServiceDidShareItems(sharingService INSSharingService, items foundation.INSArray) {
	objc.Send[struct{}](o.ID, objc.Sel("sharingService:didShareItems:"), sharingService, items)
}

// Invoked when the sharing service encountered an error when sharing items.
//
// sharingService: The sharing service.
//
// items: The items being shared.
//
// error: The error that was encountered when trying to share the item. If the error
// is [NSUserCancelledError], the user simply cancelled the error.
//
// See: https://developer.apple.com/documentation/AppKit/NSSharingServiceDelegate/sharingService(_:didFailToShareItems:error:)
//
// [NSUserCancelledError]: https://developer.apple.com/documentation/Foundation/NSUserCancelledError-swift.var
func (o NSSharingServiceDelegateObject) SharingServiceDidFailToShareItemsError(sharingService INSSharingService, items foundation.INSArray, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("sharingService:didFailToShareItems:error:"), sharingService, items, error_)
}

// Invoked when the sharing service is performed and the sharing window is
// displayed, to present a transition between the original items and the
// sharing window.
//
// sharingService: The sharing service.
//
// item: The item being shared.
//
// # Return Value
//
// The rectangle, in screen coordinates, to display the transition.
//
// # Discussion
//
// The following is an example implementation of this method:
//
// See: https://developer.apple.com/documentation/AppKit/NSSharingServiceDelegate/sharingService(_:sourceFrameOnScreenForShareItem:)
func (o NSSharingServiceDelegateObject) SharingServiceSourceFrameOnScreenForShareItem(sharingService INSSharingService, item objectivec.IObject) corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](o.ID, objc.Sel("sharingService:sourceFrameOnScreenForShareItem:"), sharingService, item)
	return rv
}

// Invoked to allow returning a custom transition image when sharing an item.
//
// sharingService: The sharing service.
//
// item: The shared item.
//
// contentRect: The content rectangle is the frame of the actual content inside the
// transition image, excluding all decorations. For example, if the transition
// image is a QuickLook thumbnail, the value would be
// [QLThumbnailGetContentRect].
//
// # Return Value
//
// The image to display for the sharing transition. Its size should exactly
// match that of the original image.
//
// # Discussion
//
// A sample implementation of this method:
//
// See: https://developer.apple.com/documentation/AppKit/NSSharingServiceDelegate/sharingService(_:transitionImageForShareItem:contentRect:)
func (o NSSharingServiceDelegateObject) SharingServiceTransitionImageForShareItemContentRect(sharingService INSSharingService, item objectivec.IObject, contentRect *corefoundation.CGRect) INSImage {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("sharingService:transitionImageForShareItem:contentRect:"), sharingService, item, unsafe.Pointer(contentRect))
	return NSImageFromID(rv)
}

// Returns the window that contained the share items.
//
// sharingService: The sharing service.
//
// items: The items being shared.
//
// sharingContentScope: The sharing content scope. The sharing scope can be modified from the
// default value of [NSSharingContentScopeItem] by setting a different value
// in the out parameter `sharingContentScope`. See
// [NSSharingService.SharingContentScope] for supported values.
//
// # Return Value
//
// The window of the shared items.
//
// # Discussion
//
// The following is an example implementation of this method. It changes the
// item scope, and returns the window the source image view is contained
// within.
//
// See: https://developer.apple.com/documentation/AppKit/NSSharingServiceDelegate/sharingService(_:sourceWindowForShareItems:sharingContentScope:)
//
// [NSSharingService.SharingContentScope]: https://developer.apple.com/documentation/AppKit/NSSharingService/SharingContentScope
func (o NSSharingServiceDelegateObject) SharingServiceSourceWindowForShareItemsSharingContentScope(sharingService INSSharingService, items foundation.INSArray, sharingContentScope *NSSharingContentScope) INSWindow {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("sharingService:sourceWindowForShareItems:sharingContentScope:"), sharingService, items, unsafe.Pointer(sharingContentScope))
	return NSWindowFromID(rv)
}

// The method invoked when the service is performed and wants to display its
// contents in a popover.
//
// # Discussion
//
// The delegate should return the view that will act as the anchor of the
// popover, along with the target rectangle within the bounds of that view and
// preferred edge of that rectangle for the popover to appear. The delegate
// may also return `nil`, indicating that there is no anchoring view currently
// available, in which case the service may attempt to display the service via
// some other means.
//
// The service named [NSSharingServiceNameCloudSharing] prefers to display
// itself using a popover anchored to an “Add People” or “Share”
// button. If no such button is available or visible, return `nil`.
//
// See: https://developer.apple.com/documentation/AppKit/NSSharingServiceDelegate/anchoringView(for:showRelativeTo:preferredEdge:)
func (o NSSharingServiceDelegateObject) AnchoringViewForSharingServiceShowRelativeToRectPreferredEdge(sharingService INSSharingService, positioningRect *corefoundation.CGRect, preferredEdge foundation.NSRectEdge) INSView {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("anchoringViewForSharingService:showRelativeToRect:preferredEdge:"), sharingService, unsafe.Pointer(positioningRect), preferredEdge)
	return NSViewFromID(rv)
}

// NSSharingServiceDelegateConfig holds optional typed callbacks for [NSSharingServiceDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nssharingservicedelegate
type NSSharingServiceDelegateConfig struct {

	// Sharing Items
	// WillShareItems — Invoked when the sharing service will share the specified items.
	WillShareItems func(sharingService NSSharingService, items foundation.INSArray)
	// DidShareItems — Invoked when the sharing service has finished sharing the items.
	DidShareItems func(sharingService NSSharingService, items foundation.INSArray)
	// DidFailToShareItemsError — Invoked when the sharing service encountered an error when sharing items.
	DidFailToShareItemsError func(sharingService NSSharingService, items foundation.INSArray, error_ foundation.NSError)

	// Customizing Transition Animation
	// SourceWindowForShareItemsSharingContentScope — Returns the window that contained the share items.
	SourceWindowForShareItemsSharingContentScope func(sharingService NSSharingService, items foundation.INSArray, sharingContentScope *NSSharingContentScope) NSWindow

	// Other Methods
	// AnchoringViewForSharingServiceShowRelativeToRectPreferredEdge — The method invoked when the service is performed and wants to display its contents in a popover.
	AnchoringViewForSharingServiceShowRelativeToRectPreferredEdge func(sharingService NSSharingService, positioningRect *corefoundation.CGRect, preferredEdge foundation.NSRectEdge) NSView
}

// NewNSSharingServiceDelegate creates an Objective-C object implementing the [NSSharingServiceDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSSharingServiceDelegateObject] satisfies the [NSSharingServiceDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nssharingservicedelegate
func NewNSSharingServiceDelegate(config NSSharingServiceDelegateConfig) NSSharingServiceDelegateObject {
	instance, err := delegateClassNSSharingServiceDelegate.New(&config, []bool{
		config.WillShareItems != nil,
		config.DidShareItems != nil,
		config.DidFailToShareItemsError != nil,
		config.SourceWindowForShareItemsSharingContentScope != nil,
		config.AnchoringViewForSharingServiceShowRelativeToRectPreferredEdge != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSSharingServiceDelegate: %v", err))
	}
	return NSSharingServiceDelegateObjectFromID(instance)
}

// delegateClassNSSharingServiceDelegate holds the Objective-C classes behind
// [NewNSSharingServiceDelegate]. Its methods are shared by every object and find the
// object's [NSSharingServiceDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSSharingServiceDelegate = objc.NewDelegateClass("NSSharingServiceDelegate",
	objc.DelegateMethod{
		Selector: "sharingService:willShareItems:",
		Fn: func(self objc.ID, _cmd objc.SEL, sharingServiceID objc.ID, itemsID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSSharingServiceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillShareItems == nil {
				return
			}
			fn := _delegateConfig.WillShareItems
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSSharingServiceDelegate", "sharingService:willShareItems:")
				}
			}()
			sharingService := NSSharingServiceFromID(sharingServiceID)
			items := foundation.NSArrayFromID(itemsID)
			fn(sharingService, items)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "sharingService:didShareItems:",
		Fn: func(self objc.ID, _cmd objc.SEL, sharingServiceID objc.ID, itemsID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSSharingServiceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidShareItems == nil {
				return
			}
			fn := _delegateConfig.DidShareItems
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSSharingServiceDelegate", "sharingService:didShareItems:")
				}
			}()
			sharingService := NSSharingServiceFromID(sharingServiceID)
			items := foundation.NSArrayFromID(itemsID)
			fn(sharingService, items)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "sharingService:didFailToShareItems:error:",
		Fn: func(self objc.ID, _cmd objc.SEL, sharingServiceID objc.ID, itemsID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSSharingServiceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidFailToShareItemsError == nil {
				return
			}
			fn := _delegateConfig.DidFailToShareItemsError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSSharingServiceDelegate", "sharingService:didFailToShareItems:error:")
				}
			}()
			sharingService := NSSharingServiceFromID(sharingServiceID)
			items := foundation.NSArrayFromID(itemsID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(sharingService, items, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "sharingService:sourceWindowForShareItems:sharingContentScope:",
		Fn: func(self objc.ID, _cmd objc.SEL, sharingServiceID objc.ID, itemsID objc.ID, sharingContentScope *NSSharingContentScope) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSSharingServiceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SourceWindowForShareItemsSharingContentScope == nil {
				return
			}
			fn := _delegateConfig.SourceWindowForShareItemsSharingContentScope
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSSharingServiceDelegate", "sharingService:sourceWindowForShareItems:sharingContentScope:")
				}
			}()
			sharingService := NSSharingServiceFromID(sharingServiceID)
			items := foundation.NSArrayFromID(itemsID)
			_delegateResult = fn(sharingService, items, sharingContentScope).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "anchoringViewForSharingService:showRelativeToRect:preferredEdge:",
		Fn: func(self objc.ID, _cmd objc.SEL, sharingServiceID objc.ID, positioningRect *corefoundation.CGRect, preferredEdge foundation.NSRectEdge) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSSharingServiceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.AnchoringViewForSharingServiceShowRelativeToRectPreferredEdge == nil {
				return
			}
			fn := _delegateConfig.AnchoringViewForSharingServiceShowRelativeToRectPreferredEdge
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSSharingServiceDelegate", "anchoringViewForSharingService:showRelativeToRect:preferredEdge:")
				}
			}()
			sharingService := NSSharingServiceFromID(sharingServiceID)
			_delegateResult = fn(sharingService, positioningRect, preferredEdge).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
)
