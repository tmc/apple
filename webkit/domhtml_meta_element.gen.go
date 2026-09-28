// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLMetaElement] class.
var (
	_DOMHTMLMetaElementClass     DOMHTMLMetaElementClass
	_DOMHTMLMetaElementClassOnce sync.Once
)

func getDOMHTMLMetaElementClass() DOMHTMLMetaElementClass {
	_DOMHTMLMetaElementClassOnce.Do(func() {
		_DOMHTMLMetaElementClass = DOMHTMLMetaElementClass{class: objc.GetClass("DOMHTMLMetaElement")}
	})
	return _DOMHTMLMetaElementClass
}

// GetDOMHTMLMetaElementClass returns the class object for DOMHTMLMetaElement.
func GetDOMHTMLMetaElementClass() DOMHTMLMetaElementClass {
	return getDOMHTMLMetaElementClass()
}

type DOMHTMLMetaElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLMetaElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLMetaElementClass) Alloc() DOMHTMLMetaElement {
	rv := objc.Send[DOMHTMLMetaElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLMetaElement.Content]
//   - [DOMHTMLMetaElement.SetContent]
//   - [DOMHTMLMetaElement.HttpEquiv]
//   - [DOMHTMLMetaElement.SetHttpEquiv]
//   - [DOMHTMLMetaElement.Name]
//   - [DOMHTMLMetaElement.SetName]
//   - [DOMHTMLMetaElement.Scheme]
//   - [DOMHTMLMetaElement.SetScheme]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMetaElement
type DOMHTMLMetaElement struct {
	DOMHTMLElement
}

// DOMHTMLMetaElementFromID constructs a [DOMHTMLMetaElement] from an objc.ID.
func DOMHTMLMetaElementFromID(id objc.ID) DOMHTMLMetaElement {
	return DOMHTMLMetaElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLMetaElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLMetaElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLMetaElement.Content]
//   - [IDOMHTMLMetaElement.SetContent]
//   - [IDOMHTMLMetaElement.HttpEquiv]
//   - [IDOMHTMLMetaElement.SetHttpEquiv]
//   - [IDOMHTMLMetaElement.Name]
//   - [IDOMHTMLMetaElement.SetName]
//   - [IDOMHTMLMetaElement.Scheme]
//   - [IDOMHTMLMetaElement.SetScheme]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMetaElement
type IDOMHTMLMetaElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Content() string
	SetContent(value string)
	HttpEquiv() string
	SetHttpEquiv(value string)
	Name() string
	SetName(value string)
	Scheme() string
	SetScheme(value string)
}

// Init initializes the instance.
func (d DOMHTMLMetaElement) Init() DOMHTMLMetaElement {
	rv := objc.Send[DOMHTMLMetaElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLMetaElement) Autorelease() DOMHTMLMetaElement {
	rv := objc.Send[DOMHTMLMetaElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLMetaElement creates a new DOMHTMLMetaElement instance.
func NewDOMHTMLMetaElement() DOMHTMLMetaElement {
	class := getDOMHTMLMetaElementClass()
	rv := objc.Send[DOMHTMLMetaElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMetaElement/content
func (d DOMHTMLMetaElement) Content() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("content"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLMetaElement) SetContent(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setContent:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMetaElement/httpEquiv
func (d DOMHTMLMetaElement) HttpEquiv() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("httpEquiv"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLMetaElement) SetHttpEquiv(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHttpEquiv:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMetaElement/name
func (d DOMHTMLMetaElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLMetaElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLMetaElement/scheme
func (d DOMHTMLMetaElement) Scheme() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("scheme"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLMetaElement) SetScheme(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setScheme:"), objc.String(value))
}
