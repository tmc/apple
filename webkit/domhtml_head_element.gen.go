// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLHeadElement] class.
var (
	_DOMHTMLHeadElementClass     DOMHTMLHeadElementClass
	_DOMHTMLHeadElementClassOnce sync.Once
)

func getDOMHTMLHeadElementClass() DOMHTMLHeadElementClass {
	_DOMHTMLHeadElementClassOnce.Do(func() {
		_DOMHTMLHeadElementClass = DOMHTMLHeadElementClass{class: objc.GetClass("DOMHTMLHeadElement")}
	})
	return _DOMHTMLHeadElementClass
}

// GetDOMHTMLHeadElementClass returns the class object for DOMHTMLHeadElement.
func GetDOMHTMLHeadElementClass() DOMHTMLHeadElementClass {
	return getDOMHTMLHeadElementClass()
}

type DOMHTMLHeadElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLHeadElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLHeadElementClass) Alloc() DOMHTMLHeadElement {
	rv := objc.Send[DOMHTMLHeadElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLHeadElement.Profile]
//   - [DOMHTMLHeadElement.SetProfile]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHeadElement
type DOMHTMLHeadElement struct {
	DOMHTMLElement
}

// DOMHTMLHeadElementFromID constructs a [DOMHTMLHeadElement] from an objc.ID.
func DOMHTMLHeadElementFromID(id objc.ID) DOMHTMLHeadElement {
	return DOMHTMLHeadElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLHeadElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLHeadElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLHeadElement.Profile]
//   - [IDOMHTMLHeadElement.SetProfile]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHeadElement
type IDOMHTMLHeadElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Profile() string
	SetProfile(value string)
}

// Init initializes the instance.
func (d DOMHTMLHeadElement) Init() DOMHTMLHeadElement {
	rv := objc.Send[DOMHTMLHeadElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLHeadElement) Autorelease() DOMHTMLHeadElement {
	rv := objc.Send[DOMHTMLHeadElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLHeadElement creates a new DOMHTMLHeadElement instance.
func NewDOMHTMLHeadElement() DOMHTMLHeadElement {
	class := getDOMHTMLHeadElementClass()
	rv := objc.Send[DOMHTMLHeadElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLHeadElement/profile
func (d DOMHTMLHeadElement) Profile() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("profile"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLHeadElement) SetProfile(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setProfile:"), objc.String(value))
}
