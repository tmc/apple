// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLUListElement] class.
var (
	_DOMHTMLUListElementClass     DOMHTMLUListElementClass
	_DOMHTMLUListElementClassOnce sync.Once
)

func getDOMHTMLUListElementClass() DOMHTMLUListElementClass {
	_DOMHTMLUListElementClassOnce.Do(func() {
		_DOMHTMLUListElementClass = DOMHTMLUListElementClass{class: objc.GetClass("DOMHTMLUListElement")}
	})
	return _DOMHTMLUListElementClass
}

// GetDOMHTMLUListElementClass returns the class object for DOMHTMLUListElement.
func GetDOMHTMLUListElementClass() DOMHTMLUListElementClass {
	return getDOMHTMLUListElementClass()
}

type DOMHTMLUListElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLUListElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLUListElementClass) Alloc() DOMHTMLUListElement {
	rv := objc.Send[DOMHTMLUListElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLUListElement.Compact]
//   - [DOMHTMLUListElement.SetCompact]
//   - [DOMHTMLUListElement.Type]
//   - [DOMHTMLUListElement.SetType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLUListElement
type DOMHTMLUListElement struct {
	DOMHTMLElement
}

// DOMHTMLUListElementFromID constructs a [DOMHTMLUListElement] from an objc.ID.
func DOMHTMLUListElementFromID(id objc.ID) DOMHTMLUListElement {
	return DOMHTMLUListElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLUListElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLUListElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLUListElement.Compact]
//   - [IDOMHTMLUListElement.SetCompact]
//   - [IDOMHTMLUListElement.Type]
//   - [IDOMHTMLUListElement.SetType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLUListElement
type IDOMHTMLUListElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Compact() bool
	SetCompact(value bool)
	Type() string
	SetType(value string)
}

// Init initializes the instance.
func (d DOMHTMLUListElement) Init() DOMHTMLUListElement {
	rv := objc.Send[DOMHTMLUListElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLUListElement) Autorelease() DOMHTMLUListElement {
	rv := objc.Send[DOMHTMLUListElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLUListElement creates a new DOMHTMLUListElement instance.
func NewDOMHTMLUListElement() DOMHTMLUListElement {
	class := getDOMHTMLUListElementClass()
	rv := objc.Send[DOMHTMLUListElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLUListElement/compact
func (d DOMHTMLUListElement) Compact() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("compact"))
	return rv
}
func (d DOMHTMLUListElement) SetCompact(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setCompact:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLUListElement/type
func (d DOMHTMLUListElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLUListElement) SetType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}
