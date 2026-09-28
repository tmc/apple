// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLMarqueeElement] class.
var (
	_DOMHTMLMarqueeElementClass     DOMHTMLMarqueeElementClass
	_DOMHTMLMarqueeElementClassOnce sync.Once
)

func getDOMHTMLMarqueeElementClass() DOMHTMLMarqueeElementClass {
	_DOMHTMLMarqueeElementClassOnce.Do(func() {
		_DOMHTMLMarqueeElementClass = DOMHTMLMarqueeElementClass{class: objc.GetClass("DOMHTMLMarqueeElement")}
	})
	return _DOMHTMLMarqueeElementClass
}

// GetDOMHTMLMarqueeElementClass returns the class object for DOMHTMLMarqueeElement.
func GetDOMHTMLMarqueeElementClass() DOMHTMLMarqueeElementClass {
	return getDOMHTMLMarqueeElementClass()
}

type DOMHTMLMarqueeElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLMarqueeElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLMarqueeElementClass) Alloc() DOMHTMLMarqueeElement {
	rv := objc.Send[DOMHTMLMarqueeElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMarqueeElement
type DOMHTMLMarqueeElement struct {
	DOMHTMLElement
}

// DOMHTMLMarqueeElementFromID constructs a [DOMHTMLMarqueeElement] from an objc.ID.
func DOMHTMLMarqueeElementFromID(id objc.ID) DOMHTMLMarqueeElement {
	return DOMHTMLMarqueeElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLMarqueeElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLMarqueeElement] class.
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMarqueeElement
type IDOMHTMLMarqueeElement interface {
	IDOMHTMLElement
}

// Init initializes the instance.
func (d DOMHTMLMarqueeElement) Init() DOMHTMLMarqueeElement {
	rv := objc.Send[DOMHTMLMarqueeElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLMarqueeElement) Autorelease() DOMHTMLMarqueeElement {
	rv := objc.Send[DOMHTMLMarqueeElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLMarqueeElement creates a new DOMHTMLMarqueeElement instance.
func NewDOMHTMLMarqueeElement() DOMHTMLMarqueeElement {
	class := getDOMHTMLMarqueeElementClass()
	rv := objc.Send[DOMHTMLMarqueeElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}
