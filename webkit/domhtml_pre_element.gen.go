// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLPreElement] class.
var (
	_DOMHTMLPreElementClass     DOMHTMLPreElementClass
	_DOMHTMLPreElementClassOnce sync.Once
)

func getDOMHTMLPreElementClass() DOMHTMLPreElementClass {
	_DOMHTMLPreElementClassOnce.Do(func() {
		_DOMHTMLPreElementClass = DOMHTMLPreElementClass{class: objc.GetClass("DOMHTMLPreElement")}
	})
	return _DOMHTMLPreElementClass
}

// GetDOMHTMLPreElementClass returns the class object for DOMHTMLPreElement.
func GetDOMHTMLPreElementClass() DOMHTMLPreElementClass {
	return getDOMHTMLPreElementClass()
}

type DOMHTMLPreElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLPreElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLPreElementClass) Alloc() DOMHTMLPreElement {
	rv := objc.Send[DOMHTMLPreElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLPreElement.Width]
//   - [DOMHTMLPreElement.SetWidth]
//   - [DOMHTMLPreElement.Wrap]
//   - [DOMHTMLPreElement.SetWrap]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLPreElement
type DOMHTMLPreElement struct {
	DOMHTMLElement
}

// DOMHTMLPreElementFromID constructs a [DOMHTMLPreElement] from an objc.ID.
func DOMHTMLPreElementFromID(id objc.ID) DOMHTMLPreElement {
	return DOMHTMLPreElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLPreElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLPreElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLPreElement.Width]
//   - [IDOMHTMLPreElement.SetWidth]
//   - [IDOMHTMLPreElement.Wrap]
//   - [IDOMHTMLPreElement.SetWrap]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLPreElement
type IDOMHTMLPreElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Width() int32
	SetWidth(value int32)
	Wrap() bool
	SetWrap(value bool)
}

// Init initializes the instance.
func (d DOMHTMLPreElement) Init() DOMHTMLPreElement {
	rv := objc.Send[DOMHTMLPreElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLPreElement) Autorelease() DOMHTMLPreElement {
	rv := objc.Send[DOMHTMLPreElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLPreElement creates a new DOMHTMLPreElement instance.
func NewDOMHTMLPreElement() DOMHTMLPreElement {
	class := getDOMHTMLPreElementClass()
	rv := objc.Send[DOMHTMLPreElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLPreElement/width
func (d DOMHTMLPreElement) Width() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("width"))
	return rv
}
func (d DOMHTMLPreElement) SetWidth(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setWidth:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLPreElement/wrap
func (d DOMHTMLPreElement) Wrap() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("wrap"))
	return rv
}
func (d DOMHTMLPreElement) SetWrap(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setWrap:"), value)
}
