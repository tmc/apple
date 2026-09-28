// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLLIElement] class.
var (
	_DOMHTMLLIElementClass     DOMHTMLLIElementClass
	_DOMHTMLLIElementClassOnce sync.Once
)

func getDOMHTMLLIElementClass() DOMHTMLLIElementClass {
	_DOMHTMLLIElementClassOnce.Do(func() {
		_DOMHTMLLIElementClass = DOMHTMLLIElementClass{class: objc.GetClass("DOMHTMLLIElement")}
	})
	return _DOMHTMLLIElementClass
}

// GetDOMHTMLLIElementClass returns the class object for DOMHTMLLIElement.
func GetDOMHTMLLIElementClass() DOMHTMLLIElementClass {
	return getDOMHTMLLIElementClass()
}

type DOMHTMLLIElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLLIElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLLIElementClass) Alloc() DOMHTMLLIElement {
	rv := objc.Send[DOMHTMLLIElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLLIElement.Type]
//   - [DOMHTMLLIElement.SetType]
//   - [DOMHTMLLIElement.Value]
//   - [DOMHTMLLIElement.SetValue]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLIElement
type DOMHTMLLIElement struct {
	DOMHTMLElement
}

// DOMHTMLLIElementFromID constructs a [DOMHTMLLIElement] from an objc.ID.
func DOMHTMLLIElementFromID(id objc.ID) DOMHTMLLIElement {
	return DOMHTMLLIElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLLIElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLLIElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLLIElement.Type]
//   - [IDOMHTMLLIElement.SetType]
//   - [IDOMHTMLLIElement.Value]
//   - [IDOMHTMLLIElement.SetValue]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLIElement
type IDOMHTMLLIElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Type() string
	SetType(value string)
	Value() int32
	SetValue(value int32)
}

// Init initializes the instance.
func (d DOMHTMLLIElement) Init() DOMHTMLLIElement {
	rv := objc.Send[DOMHTMLLIElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLLIElement) Autorelease() DOMHTMLLIElement {
	rv := objc.Send[DOMHTMLLIElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLLIElement creates a new DOMHTMLLIElement instance.
func NewDOMHTMLLIElement() DOMHTMLLIElement {
	class := getDOMHTMLLIElementClass()
	rv := objc.Send[DOMHTMLLIElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLIElement/type
func (d DOMHTMLLIElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLLIElement) SetType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLIElement/value
func (d DOMHTMLLIElement) Value() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("value"))
	return rv
}
func (d DOMHTMLLIElement) SetValue(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setValue:"), value)
}
