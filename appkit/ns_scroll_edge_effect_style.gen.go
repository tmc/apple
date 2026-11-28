// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSScrollEdgeEffectStyle] class.
var (
	_NSScrollEdgeEffectStyleClass     NSScrollEdgeEffectStyleClass
	_NSScrollEdgeEffectStyleClassOnce sync.Once
)

func getNSScrollEdgeEffectStyleClass() NSScrollEdgeEffectStyleClass {
	_NSScrollEdgeEffectStyleClassOnce.Do(func() {
		_NSScrollEdgeEffectStyleClass = NSScrollEdgeEffectStyleClass{class: objc.GetClass("NSScrollEdgeEffectStyle")}
	})
	return _NSScrollEdgeEffectStyleClass
}

// GetNSScrollEdgeEffectStyleClass returns the class object for NSScrollEdgeEffectStyle.
func GetNSScrollEdgeEffectStyleClass() NSScrollEdgeEffectStyleClass {
	return getNSScrollEdgeEffectStyleClass()
}

type NSScrollEdgeEffectStyleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSScrollEdgeEffectStyleClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSScrollEdgeEffectStyleClass) Alloc() NSScrollEdgeEffectStyle {
	rv := objc.Send[NSScrollEdgeEffectStyle](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// Styles for a scroll view’s edge effect.
//
// See: https://developer.apple.com/documentation/AppKit/NSScrollEdgeEffectStyle
type NSScrollEdgeEffectStyle struct {
	objectivec.Object
}

// NSScrollEdgeEffectStyleFromID constructs a [NSScrollEdgeEffectStyle] from an objc.ID.
//
// Styles for a scroll view’s edge effect.
func NSScrollEdgeEffectStyleFromID(id objc.ID) NSScrollEdgeEffectStyle {
	return NSScrollEdgeEffectStyle{objectivec.Object{ID: id}}
}

// NOTE: NSScrollEdgeEffectStyle adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSScrollEdgeEffectStyle] class.
//
// See: https://developer.apple.com/documentation/AppKit/NSScrollEdgeEffectStyle
type INSScrollEdgeEffectStyle interface {
	objectivec.IObject
}

// Init initializes the instance.
func (s NSScrollEdgeEffectStyle) Init() NSScrollEdgeEffectStyle {
	rv := objc.Send[NSScrollEdgeEffectStyle](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s NSScrollEdgeEffectStyle) Autorelease() NSScrollEdgeEffectStyle {
	rv := objc.Send[NSScrollEdgeEffectStyle](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSScrollEdgeEffectStyle creates a new NSScrollEdgeEffectStyle instance.
func NewNSScrollEdgeEffectStyle() NSScrollEdgeEffectStyle {
	class := getNSScrollEdgeEffectStyleClass()
	rv := objc.Send[NSScrollEdgeEffectStyle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSScrollEdgeEffectStyle] instead.
//
//go:fix inline
func NewScrollEdgeEffectStyle() NSScrollEdgeEffectStyle {
	return NewNSScrollEdgeEffectStyle()
}

// NewNSScrollEdgeEffectStyleChecked checks runtime availability before creating an instance.
// It returns an error matching objc.ErrUnrecognizedSelector when the class or selector is absent.
func NewNSScrollEdgeEffectStyleChecked() (NSScrollEdgeEffectStyle, error) {
	if getNSScrollEdgeEffectStyleClass().class == 0 {
		return NSScrollEdgeEffectStyle{}, &objc.UnrecognizedSelectorError{Selector: "new"}
	}
	if !objc.RespondsToSelector(objc.ID(getNSScrollEdgeEffectStyleClass().class), objc.Sel("new")) {
		return NSScrollEdgeEffectStyle{}, &objc.UnrecognizedSelectorError{Selector: "new"}
	}
	rv := objc.Send[objc.ID](objc.ID(getNSScrollEdgeEffectStyleClass().class), objc.Sel("new"))
	if rv == 0 {
		return NSScrollEdgeEffectStyle{}, objc.ErrInitFailed
	}
	return NSScrollEdgeEffectStyleFromID(rv), nil
}

// The automatic scroll edge effect style.
//
// See: https://developer.apple.com/documentation/AppKit/NSScrollEdgeEffectStyle/automatic
func (_NSScrollEdgeEffectStyleClass NSScrollEdgeEffectStyleClass) AutomaticStyle() NSScrollEdgeEffectStyle {
	rv := objc.Send[objc.ID](objc.ID(_NSScrollEdgeEffectStyleClass.class), objc.Sel("automaticStyle"))
	return NSScrollEdgeEffectStyleFromID(objc.ID(rv))
}

// AutomaticStyleChecked calls AutomaticStyle if the receiver responds to the getter selector.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (_NSScrollEdgeEffectStyleClass NSScrollEdgeEffectStyleClass) AutomaticStyleChecked() (NSScrollEdgeEffectStyle, error) {
	if !objc.RespondsToSelector(objc.ID(_NSScrollEdgeEffectStyleClass.class), objc.Sel("automaticStyle")) {
		return NSScrollEdgeEffectStyle{}, &objc.UnrecognizedSelectorError{Selector: "automaticStyle"}
	}
	return _NSScrollEdgeEffectStyleClass.AutomaticStyle(), nil
}

// A scroll edge effect with a hard cutoff.
//
// See: https://developer.apple.com/documentation/AppKit/NSScrollEdgeEffectStyle/hard
func (_NSScrollEdgeEffectStyleClass NSScrollEdgeEffectStyleClass) HardStyle() NSScrollEdgeEffectStyle {
	rv := objc.Send[objc.ID](objc.ID(_NSScrollEdgeEffectStyleClass.class), objc.Sel("hardStyle"))
	return NSScrollEdgeEffectStyleFromID(objc.ID(rv))
}

// HardStyleChecked calls HardStyle if the receiver responds to the getter selector.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (_NSScrollEdgeEffectStyleClass NSScrollEdgeEffectStyleClass) HardStyleChecked() (NSScrollEdgeEffectStyle, error) {
	if !objc.RespondsToSelector(objc.ID(_NSScrollEdgeEffectStyleClass.class), objc.Sel("hardStyle")) {
		return NSScrollEdgeEffectStyle{}, &objc.UnrecognizedSelectorError{Selector: "hardStyle"}
	}
	return _NSScrollEdgeEffectStyleClass.HardStyle(), nil
}

// A scroll edge effect with a soft edge.
//
// See: https://developer.apple.com/documentation/AppKit/NSScrollEdgeEffectStyle/soft
func (_NSScrollEdgeEffectStyleClass NSScrollEdgeEffectStyleClass) SoftStyle() NSScrollEdgeEffectStyle {
	rv := objc.Send[objc.ID](objc.ID(_NSScrollEdgeEffectStyleClass.class), objc.Sel("softStyle"))
	return NSScrollEdgeEffectStyleFromID(objc.ID(rv))
}

// SoftStyleChecked calls SoftStyle if the receiver responds to the getter selector.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (_NSScrollEdgeEffectStyleClass NSScrollEdgeEffectStyleClass) SoftStyleChecked() (NSScrollEdgeEffectStyle, error) {
	if !objc.RespondsToSelector(objc.ID(_NSScrollEdgeEffectStyleClass.class), objc.Sel("softStyle")) {
		return NSScrollEdgeEffectStyle{}, &objc.UnrecognizedSelectorError{Selector: "softStyle"}
	}
	return _NSScrollEdgeEffectStyleClass.SoftStyle(), nil
}
