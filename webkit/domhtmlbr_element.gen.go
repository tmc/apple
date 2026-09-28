// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLBRElement] class.
var (
	_DOMHTMLBRElementClass     DOMHTMLBRElementClass
	_DOMHTMLBRElementClassOnce sync.Once
)

func getDOMHTMLBRElementClass() DOMHTMLBRElementClass {
	_DOMHTMLBRElementClassOnce.Do(func() {
		_DOMHTMLBRElementClass = DOMHTMLBRElementClass{class: objc.GetClass("DOMHTMLBRElement")}
	})
	return _DOMHTMLBRElementClass
}

// GetDOMHTMLBRElementClass returns the class object for DOMHTMLBRElement.
func GetDOMHTMLBRElementClass() DOMHTMLBRElementClass {
	return getDOMHTMLBRElementClass()
}

type DOMHTMLBRElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLBRElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLBRElementClass) Alloc() DOMHTMLBRElement {
	rv := objc.Send[DOMHTMLBRElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLBRElement.Clear]
//   - [DOMHTMLBRElement.SetClear]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBRElement
type DOMHTMLBRElement struct {
	DOMHTMLElement
}

// DOMHTMLBRElementFromID constructs a [DOMHTMLBRElement] from an objc.ID.
func DOMHTMLBRElementFromID(id objc.ID) DOMHTMLBRElement {
	return DOMHTMLBRElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLBRElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLBRElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLBRElement.Clear]
//   - [IDOMHTMLBRElement.SetClear]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBRElement
type IDOMHTMLBRElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Clear() string
	SetClear(value string)
}

// Init initializes the instance.
func (d DOMHTMLBRElement) Init() DOMHTMLBRElement {
	rv := objc.Send[DOMHTMLBRElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLBRElement) Autorelease() DOMHTMLBRElement {
	rv := objc.Send[DOMHTMLBRElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLBRElement creates a new DOMHTMLBRElement instance.
func NewDOMHTMLBRElement() DOMHTMLBRElement {
	class := getDOMHTMLBRElementClass()
	rv := objc.Send[DOMHTMLBRElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLBRElement/clear
func (d DOMHTMLBRElement) Clear() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("clear"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLBRElement) SetClear(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setClear:"), objc.String(value))
}
