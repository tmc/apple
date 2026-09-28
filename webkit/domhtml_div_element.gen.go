// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLDivElement] class.
var (
	_DOMHTMLDivElementClass     DOMHTMLDivElementClass
	_DOMHTMLDivElementClassOnce sync.Once
)

func getDOMHTMLDivElementClass() DOMHTMLDivElementClass {
	_DOMHTMLDivElementClassOnce.Do(func() {
		_DOMHTMLDivElementClass = DOMHTMLDivElementClass{class: objc.GetClass("DOMHTMLDivElement")}
	})
	return _DOMHTMLDivElementClass
}

// GetDOMHTMLDivElementClass returns the class object for DOMHTMLDivElement.
func GetDOMHTMLDivElementClass() DOMHTMLDivElementClass {
	return getDOMHTMLDivElementClass()
}

type DOMHTMLDivElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLDivElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLDivElementClass) Alloc() DOMHTMLDivElement {
	rv := objc.Send[DOMHTMLDivElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLDivElement.Align]
//   - [DOMHTMLDivElement.SetAlign]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDivElement
type DOMHTMLDivElement struct {
	DOMHTMLElement
}

// DOMHTMLDivElementFromID constructs a [DOMHTMLDivElement] from an objc.ID.
func DOMHTMLDivElementFromID(id objc.ID) DOMHTMLDivElement {
	return DOMHTMLDivElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLDivElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLDivElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLDivElement.Align]
//   - [IDOMHTMLDivElement.SetAlign]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDivElement
type IDOMHTMLDivElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Align() string
	SetAlign(value string)
}

// Init initializes the instance.
func (d DOMHTMLDivElement) Init() DOMHTMLDivElement {
	rv := objc.Send[DOMHTMLDivElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLDivElement) Autorelease() DOMHTMLDivElement {
	rv := objc.Send[DOMHTMLDivElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLDivElement creates a new DOMHTMLDivElement instance.
func NewDOMHTMLDivElement() DOMHTMLDivElement {
	class := getDOMHTMLDivElementClass()
	rv := objc.Send[DOMHTMLDivElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDivElement/align
func (d DOMHTMLDivElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLDivElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}
