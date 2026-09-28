// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLFrameSetElement] class.
var (
	_DOMHTMLFrameSetElementClass     DOMHTMLFrameSetElementClass
	_DOMHTMLFrameSetElementClassOnce sync.Once
)

func getDOMHTMLFrameSetElementClass() DOMHTMLFrameSetElementClass {
	_DOMHTMLFrameSetElementClassOnce.Do(func() {
		_DOMHTMLFrameSetElementClass = DOMHTMLFrameSetElementClass{class: objc.GetClass("DOMHTMLFrameSetElement")}
	})
	return _DOMHTMLFrameSetElementClass
}

// GetDOMHTMLFrameSetElementClass returns the class object for DOMHTMLFrameSetElement.
func GetDOMHTMLFrameSetElementClass() DOMHTMLFrameSetElementClass {
	return getDOMHTMLFrameSetElementClass()
}

type DOMHTMLFrameSetElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLFrameSetElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLFrameSetElementClass) Alloc() DOMHTMLFrameSetElement {
	rv := objc.Send[DOMHTMLFrameSetElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLFrameSetElement.Cols]
//   - [DOMHTMLFrameSetElement.SetCols]
//   - [DOMHTMLFrameSetElement.Rows]
//   - [DOMHTMLFrameSetElement.SetRows]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameSetElement
type DOMHTMLFrameSetElement struct {
	DOMHTMLElement
}

// DOMHTMLFrameSetElementFromID constructs a [DOMHTMLFrameSetElement] from an objc.ID.
func DOMHTMLFrameSetElementFromID(id objc.ID) DOMHTMLFrameSetElement {
	return DOMHTMLFrameSetElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLFrameSetElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLFrameSetElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLFrameSetElement.Cols]
//   - [IDOMHTMLFrameSetElement.SetCols]
//   - [IDOMHTMLFrameSetElement.Rows]
//   - [IDOMHTMLFrameSetElement.SetRows]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameSetElement
type IDOMHTMLFrameSetElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Cols() string
	SetCols(value string)
	Rows() string
	SetRows(value string)
}

// Init initializes the instance.
func (d DOMHTMLFrameSetElement) Init() DOMHTMLFrameSetElement {
	rv := objc.Send[DOMHTMLFrameSetElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLFrameSetElement) Autorelease() DOMHTMLFrameSetElement {
	rv := objc.Send[DOMHTMLFrameSetElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLFrameSetElement creates a new DOMHTMLFrameSetElement instance.
func NewDOMHTMLFrameSetElement() DOMHTMLFrameSetElement {
	class := getDOMHTMLFrameSetElementClass()
	rv := objc.Send[DOMHTMLFrameSetElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameSetElement/cols
func (d DOMHTMLFrameSetElement) Cols() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cols"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFrameSetElement) SetCols(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCols:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFrameSetElement/rows
func (d DOMHTMLFrameSetElement) Rows() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("rows"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFrameSetElement) SetRows(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setRows:"), objc.String(value))
}
