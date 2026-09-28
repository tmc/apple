// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [NSSwitch] class.
var (
	_NSSwitchClass     NSSwitchClass
	_NSSwitchClassOnce sync.Once
)

func getNSSwitchClass() NSSwitchClass {
	_NSSwitchClassOnce.Do(func() {
		_NSSwitchClass = NSSwitchClass{class: objc.GetClass("NSSwitch")}
	})
	return _NSSwitchClass
}

// GetNSSwitchClass returns the class object for NSSwitch.
func GetNSSwitchClass() NSSwitchClass {
	return getNSSwitchClass()
}

type NSSwitchClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSSwitchClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSSwitchClass) Alloc() NSSwitch {
	rv := objc.Send[NSSwitch](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A control that offers a binary choice.
//
// # Overview
//
// The [NSSwitch] class provides a simple interface for displaying and
// toggling a Boolean state, such as on/off. A switch toggles its
// [NSSwitch.State] and sends its [NSControl.Action] when clicked, activated
// through the keyboard, or tapped in the Touch Bar. [NSSwitch] also allows
// dragging between states, and if [NSControl.Continuous] is true, the switch
// sends its [NSControl.Action] for each change in position during the drag.
//
// [NSSwitch] doesn’t use an instance of [NSCell] to provide its
// functionality. The [NSControlClass.CellClass] class property and
// [NSControl.Cell] instance property both return nil, and they ignore
// attempts to set a non-nil value.
//
// For design guidance, see Human Interface Guidelines > [Toggles].
//
// # Managing Switch State
//
//   - [NSSwitch.State]: The current position of the switch.
//   - [NSSwitch.SetState]
//
// See: https://developer.apple.com/documentation/AppKit/NSSwitch
//
// [Toggles]: https://developer.apple.com/design/Human-Interface-Guidelines/toggles
type NSSwitch struct {
	NSControl
}

// NSSwitchFromID constructs a [NSSwitch] from an objc.ID.
//
// A control that offers a binary choice.
func NSSwitchFromID(id objc.ID) NSSwitch {
	return NSSwitch{NSControl: NSControlFromID(id)}
}

// NOTE: NSSwitch adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSSwitch] class.
//
// # Managing Switch State
//
//   - [INSSwitch.State]: The current position of the switch.
//   - [INSSwitch.SetState]
//
// See: https://developer.apple.com/documentation/AppKit/NSSwitch
type INSSwitch interface {
	INSControl

	// Topic: Managing Switch State

	// The current position of the switch.
	State() NSControlStateValue
	SetState(value NSControlStateValue)
}

// Init initializes the instance.
func (s NSSwitch) Init() NSSwitch {
	rv := objc.Send[NSSwitch](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s NSSwitch) Autorelease() NSSwitch {
	rv := objc.Send[NSSwitch](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSSwitch creates a new NSSwitch instance.
func NewNSSwitch() NSSwitch {
	class := getNSSwitchClass()
	rv := objc.Send[NSSwitch](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSSwitch] instead.
//
//go:fix inline
func NewSwitch() NSSwitch {
	return NewNSSwitch()
}

// Initializes a control with data in an unarchiver.
//
// See: https://developer.apple.com/documentation/AppKit/NSControl/init(coder:)
func NewNSSwitchWithCoder(coder foundation.INSCoder) NSSwitch {
	instance := getNSSwitchClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSSwitchFromID(rv)
}

// Deprecated: Use [NewNSSwitchWithCoder] instead.
//
//go:fix inline
func NewSwitchWithCoder(coder foundation.INSCoder) NSSwitch {
	return NewNSSwitchWithCoder(coder)
}

// Initializes a control with the specified frame rectangle.
//
// frameRect: The rectangle of the control, specified in points in the coordinate space
// of the enclosing view.
//
// # Return Value
//
// An initialized control object, or `nil` if the object couldn’t be
// initialized.
//
// # Discussion
//
// If a cell has been specified for controls of this type, this method also
// creates an instance of the cell. Because [NSControl] is an abstract class,
// invocations of this method should appear only in the designated
// initializers of subclasses; that is, there should always be a more specific
// designated initializer for the subclass, as this method is the designated
// initializer for [NSControl].
//
// See: https://developer.apple.com/documentation/AppKit/NSControl/init(frame:)
func NewNSSwitchWithFrame(frameRect corefoundation.CGRect) NSSwitch {
	instance := getNSSwitchClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frameRect)
	return NSSwitchFromID(rv)
}

// Deprecated: Use [NewNSSwitchWithFrame] instead.
//
//go:fix inline
func NewSwitchWithFrame(frameRect corefoundation.CGRect) NSSwitch {
	return NewNSSwitchWithFrame(frameRect)
}

// The current position of the switch.
//
// # Discussion
//
// The values [off] and [on] indicate that the switch is in the off or on
// position. The switch treats any value other than [off] as on.
//
// Setting this property through the [Animator] proxy animates the switch to
// the new value.
//
// See: https://developer.apple.com/documentation/AppKit/NSSwitch/state
//
// [off]: https://developer.apple.com/documentation/AppKit/NSControl/StateValue/off
// [on]: https://developer.apple.com/documentation/AppKit/NSControl/StateValue/on
func (s NSSwitch) State() NSControlStateValue {
	rv := objc.Send[NSControlStateValue](s.ID, objc.Sel("state"))
	return NSControlStateValue(rv)
}
func (s NSSwitch) SetState(value NSControlStateValue) {
	objc.Send[struct{}](s.ID, objc.Sel("setState:"), value)
}

// Protocol methods for NSAccessibilitySwitch
