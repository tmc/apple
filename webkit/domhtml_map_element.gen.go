// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLMapElement] class.
var (
	_DOMHTMLMapElementClass     DOMHTMLMapElementClass
	_DOMHTMLMapElementClassOnce sync.Once
)

func getDOMHTMLMapElementClass() DOMHTMLMapElementClass {
	_DOMHTMLMapElementClassOnce.Do(func() {
		_DOMHTMLMapElementClass = DOMHTMLMapElementClass{class: objc.GetClass("DOMHTMLMapElement")}
	})
	return _DOMHTMLMapElementClass
}

// GetDOMHTMLMapElementClass returns the class object for DOMHTMLMapElement.
func GetDOMHTMLMapElementClass() DOMHTMLMapElementClass {
	return getDOMHTMLMapElementClass()
}

type DOMHTMLMapElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLMapElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLMapElementClass) Alloc() DOMHTMLMapElement {
	rv := objc.Send[DOMHTMLMapElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLMapElement.Areas]
//   - [DOMHTMLMapElement.Name]
//   - [DOMHTMLMapElement.SetName]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMapElement
type DOMHTMLMapElement struct {
	DOMHTMLElement
}

// DOMHTMLMapElementFromID constructs a [DOMHTMLMapElement] from an objc.ID.
func DOMHTMLMapElementFromID(id objc.ID) DOMHTMLMapElement {
	return DOMHTMLMapElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLMapElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLMapElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLMapElement.Areas]
//   - [IDOMHTMLMapElement.Name]
//   - [IDOMHTMLMapElement.SetName]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMapElement
type IDOMHTMLMapElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Areas() IDOMHTMLCollection
	Name() string
	SetName(value string)
}

// Init initializes the instance.
func (d DOMHTMLMapElement) Init() DOMHTMLMapElement {
	rv := objc.Send[DOMHTMLMapElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLMapElement) Autorelease() DOMHTMLMapElement {
	rv := objc.Send[DOMHTMLMapElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLMapElement creates a new DOMHTMLMapElement instance.
func NewDOMHTMLMapElement() DOMHTMLMapElement {
	class := getDOMHTMLMapElementClass()
	rv := objc.Send[DOMHTMLMapElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMapElement/areas
func (d DOMHTMLMapElement) Areas() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("areas"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMapElement/name
func (d DOMHTMLMapElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLMapElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}
