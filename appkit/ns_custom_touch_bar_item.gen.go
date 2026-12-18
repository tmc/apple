// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [NSCustomTouchBarItem] class.
var (
	_NSCustomTouchBarItemClass     NSCustomTouchBarItemClass
	_NSCustomTouchBarItemClassOnce sync.Once
)

func getNSCustomTouchBarItemClass() NSCustomTouchBarItemClass {
	_NSCustomTouchBarItemClassOnce.Do(func() {
		_NSCustomTouchBarItemClass = NSCustomTouchBarItemClass{class: objc.GetClass("NSCustomTouchBarItem")}
	})
	return _NSCustomTouchBarItemClass
}

// GetNSCustomTouchBarItemClass returns the class object for NSCustomTouchBarItem.
func GetNSCustomTouchBarItemClass() NSCustomTouchBarItemClass {
	return getNSCustomTouchBarItemClass()
}

type NSCustomTouchBarItemClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSCustomTouchBarItemClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSCustomTouchBarItemClass) Alloc() NSCustomTouchBarItem {
	rv := objc.Send[NSCustomTouchBarItem](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A bar item that contains a responder of your choice, such as a view, a
// button, or a scrubber.
//
// # Providing item content
//
//   - [NSCustomTouchBarItem.SetView]: The view displayed in the bar to represent this item.
//   - [NSCustomTouchBarItem.SetViewController]: A view controller whose view is displayed in the bar to represent this item.
//
// # Configuring bar customization
//
//   - [NSCustomTouchBarItem.SetCustomizationLabel]: The user-visible string identifying this item during bar customization.
//
// See: https://developer.apple.com/documentation/AppKit/NSCustomTouchBarItem
type NSCustomTouchBarItem struct {
	NSTouchBarItem
}

// NSCustomTouchBarItemFromID constructs a [NSCustomTouchBarItem] from an objc.ID.
//
// A bar item that contains a responder of your choice, such as a view, a
// button, or a scrubber.
func NSCustomTouchBarItemFromID(id objc.ID) NSCustomTouchBarItem {
	return NSCustomTouchBarItem{NSTouchBarItem: NSTouchBarItemFromID(id)}
}

// NOTE: NSCustomTouchBarItem adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSCustomTouchBarItem] class.
//
// # Providing item content
//
//   - [INSCustomTouchBarItem.SetView]: The view displayed in the bar to represent this item.
//   - [INSCustomTouchBarItem.SetViewController]: A view controller whose view is displayed in the bar to represent this item.
//
// # Configuring bar customization
//
//   - [INSCustomTouchBarItem.SetCustomizationLabel]: The user-visible string identifying this item during bar customization.
//
// See: https://developer.apple.com/documentation/AppKit/NSCustomTouchBarItem
type INSCustomTouchBarItem interface {
	INSTouchBarItem

	// Topic: Providing item content

	// The view displayed in the bar to represent this item.
	SetView(value INSView)
	// A view controller whose view is displayed in the bar to represent this item.
	SetViewController(value INSViewController)

	// Topic: Configuring bar customization

	// The user-visible string identifying this item during bar customization.
	SetCustomizationLabel(value string)
}

// Init initializes the instance.
func (c NSCustomTouchBarItem) Init() NSCustomTouchBarItem {
	rv := objc.Send[NSCustomTouchBarItem](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c NSCustomTouchBarItem) Autorelease() NSCustomTouchBarItem {
	rv := objc.Send[NSCustomTouchBarItem](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSCustomTouchBarItem creates a new NSCustomTouchBarItem instance.
func NewNSCustomTouchBarItem() NSCustomTouchBarItem {
	class := getNSCustomTouchBarItemClass()
	rv := objc.Send[NSCustomTouchBarItem](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSCustomTouchBarItem] instead.
//
//go:fix inline
func NewCustomTouchBarItem() NSCustomTouchBarItem {
	return NewNSCustomTouchBarItem()
}

// Initializes and returns a new item from a storyboard or nib file.
//
// See: https://developer.apple.com/documentation/AppKit/NSTouchBarItem/init(coder:)
func NewNSCustomTouchBarItemWithCoder(coder foundation.INSCoder) NSCustomTouchBarItem {
	instance := getNSCustomTouchBarItemClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSCustomTouchBarItemFromID(rv)
}

// Deprecated: Use [NewNSCustomTouchBarItemWithCoder] instead.
//
//go:fix inline
func NewCustomTouchBarItemWithCoder(coder foundation.INSCoder) NSCustomTouchBarItem {
	return NewNSCustomTouchBarItemWithCoder(coder)
}

// Creates a new item with the specified identifier.
//
// # Discussion
//
// The designated initializer. The identifier must be globally unique for
// every item, except for space items.
//
// See: https://developer.apple.com/documentation/AppKit/NSTouchBarItem/init(identifier:)
func NewNSCustomTouchBarItemWithIdentifier(identifier NSTouchBarItemIdentifier) NSCustomTouchBarItem {
	instance := getNSCustomTouchBarItemClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithIdentifier:"), objc.String(string(identifier)))
	return NSCustomTouchBarItemFromID(rv)
}

// Deprecated: Use [NewNSCustomTouchBarItemWithIdentifier] instead.
//
//go:fix inline
func NewCustomTouchBarItemWithIdentifier(identifier NSTouchBarItemIdentifier) NSCustomTouchBarItem {
	return NewNSCustomTouchBarItemWithIdentifier(identifier)
}

// SetView sets the view property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSCustomTouchBarItem/view
func (c NSCustomTouchBarItem) SetView(value INSView) {
	objc.Send[struct{}](c.ID, objc.Sel("setView:"), value)
}

// SetViewController sets the viewController property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSCustomTouchBarItem/viewController
func (c NSCustomTouchBarItem) SetViewController(value INSViewController) {
	objc.Send[struct{}](c.ID, objc.Sel("setViewController:"), value)
}

// SetCustomizationLabel sets the customizationLabel property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSCustomTouchBarItem/customizationLabel
func (c NSCustomTouchBarItem) SetCustomizationLabel(value string) {
	objc.Send[struct{}](c.ID, objc.Sel("setCustomizationLabel:"), objc.String(value))
}
