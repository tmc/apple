// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMAttr] class.
var (
	_DOMAttrClass     DOMAttrClass
	_DOMAttrClassOnce sync.Once
)

func getDOMAttrClass() DOMAttrClass {
	_DOMAttrClassOnce.Do(func() {
		_DOMAttrClass = DOMAttrClass{class: objc.GetClass("DOMAttr")}
	})
	return _DOMAttrClass
}

// GetDOMAttrClass returns the class object for DOMAttr.
func GetDOMAttrClass() DOMAttrClass {
	return getDOMAttrClass()
}

type DOMAttrClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMAttrClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMAttrClass) Alloc() DOMAttr {
	rv := objc.Send[DOMAttr](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMAttr.Name]
//   - [DOMAttr.OwnerElement]
//   - [DOMAttr.Specified]
//   - [DOMAttr.Style]
//   - [DOMAttr.Value]
//   - [DOMAttr.SetValue]
//
// See: https://developer.apple.com/documentation/WebKit/DOMAttr
type DOMAttr struct {
	DOMNode
}

// DOMAttrFromID constructs a [DOMAttr] from an objc.ID.
func DOMAttrFromID(id objc.ID) DOMAttr {
	return DOMAttr{DOMNode: DOMNodeFromID(id)}
}

// NOTE: DOMAttr adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMAttr] class.
//
// # Instance Properties
//
//   - [IDOMAttr.Name]
//   - [IDOMAttr.OwnerElement]
//   - [IDOMAttr.Specified]
//   - [IDOMAttr.Style]
//   - [IDOMAttr.Value]
//   - [IDOMAttr.SetValue]
//
// See: https://developer.apple.com/documentation/WebKit/DOMAttr
type IDOMAttr interface {
	IDOMNode

	// Topic: Instance Properties

	Name() string
	OwnerElement() IDOMElement
	Specified() bool
	Style() IDOMCSSStyleDeclaration
	Value() string
	SetValue(value string)
}

// Init initializes the instance.
func (d DOMAttr) Init() DOMAttr {
	rv := objc.Send[DOMAttr](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMAttr) Autorelease() DOMAttr {
	rv := objc.Send[DOMAttr](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMAttr creates a new DOMAttr instance.
func NewDOMAttr() DOMAttr {
	class := getDOMAttrClass()
	rv := objc.Send[DOMAttr](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMAttr/name
func (d DOMAttr) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMAttr/ownerElement
func (d DOMAttr) OwnerElement() IDOMElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("ownerElement"))
	return DOMElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMAttr/specified
func (d DOMAttr) Specified() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("specified"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMAttr/style
func (d DOMAttr) Style() IDOMCSSStyleDeclaration {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("style"))
	return DOMCSSStyleDeclarationFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMAttr/value
func (d DOMAttr) Value() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("value"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMAttr) SetValue(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setValue:"), objc.String(value))
}
