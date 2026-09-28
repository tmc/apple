// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLMenuElement] class.
var (
	_DOMHTMLMenuElementClass     DOMHTMLMenuElementClass
	_DOMHTMLMenuElementClassOnce sync.Once
)

func getDOMHTMLMenuElementClass() DOMHTMLMenuElementClass {
	_DOMHTMLMenuElementClassOnce.Do(func() {
		_DOMHTMLMenuElementClass = DOMHTMLMenuElementClass{class: objc.GetClass("DOMHTMLMenuElement")}
	})
	return _DOMHTMLMenuElementClass
}

// GetDOMHTMLMenuElementClass returns the class object for DOMHTMLMenuElement.
func GetDOMHTMLMenuElementClass() DOMHTMLMenuElementClass {
	return getDOMHTMLMenuElementClass()
}

type DOMHTMLMenuElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLMenuElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLMenuElementClass) Alloc() DOMHTMLMenuElement {
	rv := objc.Send[DOMHTMLMenuElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLMenuElement.Compact]
//   - [DOMHTMLMenuElement.SetCompact]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMenuElement
type DOMHTMLMenuElement struct {
	DOMHTMLElement
}

// DOMHTMLMenuElementFromID constructs a [DOMHTMLMenuElement] from an objc.ID.
func DOMHTMLMenuElementFromID(id objc.ID) DOMHTMLMenuElement {
	return DOMHTMLMenuElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLMenuElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLMenuElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLMenuElement.Compact]
//   - [IDOMHTMLMenuElement.SetCompact]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMenuElement
type IDOMHTMLMenuElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Compact() bool
	SetCompact(value bool)
}

// Init initializes the instance.
func (d DOMHTMLMenuElement) Init() DOMHTMLMenuElement {
	rv := objc.Send[DOMHTMLMenuElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLMenuElement) Autorelease() DOMHTMLMenuElement {
	rv := objc.Send[DOMHTMLMenuElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLMenuElement creates a new DOMHTMLMenuElement instance.
func NewDOMHTMLMenuElement() DOMHTMLMenuElement {
	class := getDOMHTMLMenuElementClass()
	rv := objc.Send[DOMHTMLMenuElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMenuElement/compact
func (d DOMHTMLMenuElement) Compact() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("compact"))
	return rv
}
func (d DOMHTMLMenuElement) SetCompact(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setCompact:"), value)
}
