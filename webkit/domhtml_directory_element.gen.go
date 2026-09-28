// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLDirectoryElement] class.
var (
	_DOMHTMLDirectoryElementClass     DOMHTMLDirectoryElementClass
	_DOMHTMLDirectoryElementClassOnce sync.Once
)

func getDOMHTMLDirectoryElementClass() DOMHTMLDirectoryElementClass {
	_DOMHTMLDirectoryElementClassOnce.Do(func() {
		_DOMHTMLDirectoryElementClass = DOMHTMLDirectoryElementClass{class: objc.GetClass("DOMHTMLDirectoryElement")}
	})
	return _DOMHTMLDirectoryElementClass
}

// GetDOMHTMLDirectoryElementClass returns the class object for DOMHTMLDirectoryElement.
func GetDOMHTMLDirectoryElementClass() DOMHTMLDirectoryElementClass {
	return getDOMHTMLDirectoryElementClass()
}

type DOMHTMLDirectoryElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLDirectoryElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLDirectoryElementClass) Alloc() DOMHTMLDirectoryElement {
	rv := objc.Send[DOMHTMLDirectoryElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLDirectoryElement.Compact]
//   - [DOMHTMLDirectoryElement.SetCompact]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDirectoryElement
type DOMHTMLDirectoryElement struct {
	DOMHTMLElement
}

// DOMHTMLDirectoryElementFromID constructs a [DOMHTMLDirectoryElement] from an objc.ID.
func DOMHTMLDirectoryElementFromID(id objc.ID) DOMHTMLDirectoryElement {
	return DOMHTMLDirectoryElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLDirectoryElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLDirectoryElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLDirectoryElement.Compact]
//   - [IDOMHTMLDirectoryElement.SetCompact]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDirectoryElement
type IDOMHTMLDirectoryElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Compact() bool
	SetCompact(value bool)
}

// Init initializes the instance.
func (d DOMHTMLDirectoryElement) Init() DOMHTMLDirectoryElement {
	rv := objc.Send[DOMHTMLDirectoryElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLDirectoryElement) Autorelease() DOMHTMLDirectoryElement {
	rv := objc.Send[DOMHTMLDirectoryElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLDirectoryElement creates a new DOMHTMLDirectoryElement instance.
func NewDOMHTMLDirectoryElement() DOMHTMLDirectoryElement {
	class := getDOMHTMLDirectoryElementClass()
	rv := objc.Send[DOMHTMLDirectoryElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDirectoryElement/compact
func (d DOMHTMLDirectoryElement) Compact() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("compact"))
	return rv
}
func (d DOMHTMLDirectoryElement) SetCompact(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setCompact:"), value)
}
