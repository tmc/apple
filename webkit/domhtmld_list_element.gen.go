// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLDListElement] class.
var (
	_DOMHTMLDListElementClass     DOMHTMLDListElementClass
	_DOMHTMLDListElementClassOnce sync.Once
)

func getDOMHTMLDListElementClass() DOMHTMLDListElementClass {
	_DOMHTMLDListElementClassOnce.Do(func() {
		_DOMHTMLDListElementClass = DOMHTMLDListElementClass{class: objc.GetClass("DOMHTMLDListElement")}
	})
	return _DOMHTMLDListElementClass
}

// GetDOMHTMLDListElementClass returns the class object for DOMHTMLDListElement.
func GetDOMHTMLDListElementClass() DOMHTMLDListElementClass {
	return getDOMHTMLDListElementClass()
}

type DOMHTMLDListElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLDListElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLDListElementClass) Alloc() DOMHTMLDListElement {
	rv := objc.Send[DOMHTMLDListElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLDListElement.Compact]
//   - [DOMHTMLDListElement.SetCompact]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDListElement
type DOMHTMLDListElement struct {
	DOMHTMLElement
}

// DOMHTMLDListElementFromID constructs a [DOMHTMLDListElement] from an objc.ID.
func DOMHTMLDListElementFromID(id objc.ID) DOMHTMLDListElement {
	return DOMHTMLDListElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLDListElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLDListElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLDListElement.Compact]
//   - [IDOMHTMLDListElement.SetCompact]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDListElement
type IDOMHTMLDListElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Compact() bool
	SetCompact(value bool)
}

// Init initializes the instance.
func (d DOMHTMLDListElement) Init() DOMHTMLDListElement {
	rv := objc.Send[DOMHTMLDListElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLDListElement) Autorelease() DOMHTMLDListElement {
	rv := objc.Send[DOMHTMLDListElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLDListElement creates a new DOMHTMLDListElement instance.
func NewDOMHTMLDListElement() DOMHTMLDListElement {
	class := getDOMHTMLDListElementClass()
	rv := objc.Send[DOMHTMLDListElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDListElement/compact
func (d DOMHTMLDListElement) Compact() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("compact"))
	return rv
}
func (d DOMHTMLDListElement) SetCompact(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setCompact:"), value)
}
