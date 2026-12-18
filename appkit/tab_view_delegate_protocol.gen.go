// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// The [NSTabViewDelegate] protocol defines the optional methods implemented by delegates of [NSTabView] objects.
//
// See: https://developer.apple.com/documentation/AppKit/NSTabViewDelegate
type NSTabViewDelegate interface {
	objectivec.IObject
}

// NSTabViewDelegateObject wraps an existing Objective-C object that conforms to the NSTabViewDelegate protocol.
type NSTabViewDelegateObject struct {
	objectivec.Object
}

func (o NSTabViewDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSTabViewDelegateObjectFromID constructs a [NSTabViewDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSTabViewDelegateObjectFromID(id objc.ID) NSTabViewDelegateObject {
	return NSTabViewDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Informs the delegate that the number of tab view items in `tabView` has
// changed.
//
// tabView: The tab view that added or removed tabview items.
//
// See: https://developer.apple.com/documentation/AppKit/NSTabViewDelegate/tabViewDidChangeNumberOfTabViewItems(_:)
func (o NSTabViewDelegateObject) TabViewDidChangeNumberOfTabViewItems(tabView INSTabView) {
	objc.Send[struct{}](o.ID, objc.Sel("tabViewDidChangeNumberOfTabViewItems:"), tabView)
}

// Invoked just before `tabViewItem` in `tabView` is selected.
//
// tabView: The tab view that sent the request.
//
// tabViewItem: The tab view item to select.
//
// # Return Value
//
// true if the tab view item should be selected, otherwise false.
//
// See: https://developer.apple.com/documentation/AppKit/NSTabViewDelegate/tabView(_:shouldSelect:)
func (o NSTabViewDelegateObject) TabViewShouldSelectTabViewItem(tabView INSTabView, tabViewItem INSTabViewItem) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("tabView:shouldSelectTabViewItem:"), tabView, tabViewItem)
	return rv
}

// Informs the delegate that `tabView` is about to select `tabViewItem`.
//
// tabView: The tab view that sent the request.
//
// tabViewItem: The tab view item that is about to be selected.
//
// See: https://developer.apple.com/documentation/AppKit/NSTabViewDelegate/tabView(_:willSelect:)
func (o NSTabViewDelegateObject) TabViewWillSelectTabViewItem(tabView INSTabView, tabViewItem INSTabViewItem) {
	objc.Send[struct{}](o.ID, objc.Sel("tabView:willSelectTabViewItem:"), tabView, tabViewItem)
}

// Informs the delegate that `tabView` has selected `tabViewItem`.
//
// tabView: The tab view that sent the request.
//
// tabViewItem: The tab view item that was selected.
//
// See: https://developer.apple.com/documentation/AppKit/NSTabViewDelegate/tabView(_:didSelect:)
func (o NSTabViewDelegateObject) TabViewDidSelectTabViewItem(tabView INSTabView, tabViewItem INSTabViewItem) {
	objc.Send[struct{}](o.ID, objc.Sel("tabView:didSelectTabViewItem:"), tabView, tabViewItem)
}

// NSTabViewDelegateConfig holds optional typed callbacks for [NSTabViewDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nstabviewdelegate
type NSTabViewDelegateConfig struct {

	// Adding and Removing Tabs
	// DidChangeNumberOfTabViewItems — Informs the delegate that the number of tab view items in `tabView` has changed.
	DidChangeNumberOfTabViewItems func(tabView NSTabView)

	// Other Methods
	// ShouldSelectTabViewItem — Invoked just before `tabViewItem` in `tabView` is selected.
	ShouldSelectTabViewItem func(tabView NSTabView, tabViewItem NSTabViewItem) bool
	// WillSelectTabViewItem — Informs the delegate that `tabView` is about to select `tabViewItem`.
	WillSelectTabViewItem func(tabView NSTabView, tabViewItem NSTabViewItem)
	// DidSelectTabViewItem — Informs the delegate that `tabView` has selected `tabViewItem`.
	DidSelectTabViewItem func(tabView NSTabView, tabViewItem NSTabViewItem)
}

// NewNSTabViewDelegate creates an Objective-C object implementing the [NSTabViewDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSTabViewDelegateObject] satisfies the [NSTabViewDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nstabviewdelegate
func NewNSTabViewDelegate(config NSTabViewDelegateConfig) NSTabViewDelegateObject {
	instance, err := delegateClassNSTabViewDelegate.New(&config, []bool{
		config.DidChangeNumberOfTabViewItems != nil,
		config.ShouldSelectTabViewItem != nil,
		config.WillSelectTabViewItem != nil,
		config.DidSelectTabViewItem != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSTabViewDelegate: %v", err))
	}
	return NSTabViewDelegateObjectFromID(instance)
}

// delegateClassNSTabViewDelegate holds the Objective-C classes behind
// [NewNSTabViewDelegate]. Its methods are shared by every object and find the
// object's [NSTabViewDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSTabViewDelegate = objc.NewDelegateClass("NSTabViewDelegate",
	objc.DelegateMethod{
		Selector: "tabViewDidChangeNumberOfTabViewItems:",
		Fn: func(self objc.ID, _cmd objc.SEL, tabViewID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSTabViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidChangeNumberOfTabViewItems == nil {
				return
			}
			fn := _delegateConfig.DidChangeNumberOfTabViewItems
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSTabViewDelegate", "tabViewDidChangeNumberOfTabViewItems:")
				}
			}()
			tabView := NSTabViewFromID(tabViewID)
			fn(tabView)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "tabView:shouldSelectTabViewItem:",
		Fn: func(self objc.ID, _cmd objc.SEL, tabViewID objc.ID, tabViewItemID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSTabViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldSelectTabViewItem == nil {
				return
			}
			fn := _delegateConfig.ShouldSelectTabViewItem
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSTabViewDelegate", "tabView:shouldSelectTabViewItem:")
				}
			}()
			tabView := NSTabViewFromID(tabViewID)
			tabViewItem := NSTabViewItemFromID(tabViewItemID)
			_delegateResult = fn(tabView, tabViewItem)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "tabView:willSelectTabViewItem:",
		Fn: func(self objc.ID, _cmd objc.SEL, tabViewID objc.ID, tabViewItemID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSTabViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillSelectTabViewItem == nil {
				return
			}
			fn := _delegateConfig.WillSelectTabViewItem
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSTabViewDelegate", "tabView:willSelectTabViewItem:")
				}
			}()
			tabView := NSTabViewFromID(tabViewID)
			tabViewItem := NSTabViewItemFromID(tabViewItemID)
			fn(tabView, tabViewItem)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "tabView:didSelectTabViewItem:",
		Fn: func(self objc.ID, _cmd objc.SEL, tabViewID objc.ID, tabViewItemID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSTabViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidSelectTabViewItem == nil {
				return
			}
			fn := _delegateConfig.DidSelectTabViewItem
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSTabViewDelegate", "tabView:didSelectTabViewItem:")
				}
			}()
			tabView := NSTabViewFromID(tabViewID)
			tabViewItem := NSTabViewItemFromID(tabViewItemID)
			fn(tabView, tabViewItem)
			_delegateDone = true
		},
	},
)
