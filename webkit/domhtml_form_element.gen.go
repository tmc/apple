// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLFormElement] class.
var (
	_DOMHTMLFormElementClass     DOMHTMLFormElementClass
	_DOMHTMLFormElementClassOnce sync.Once
)

func getDOMHTMLFormElementClass() DOMHTMLFormElementClass {
	_DOMHTMLFormElementClassOnce.Do(func() {
		_DOMHTMLFormElementClass = DOMHTMLFormElementClass{class: objc.GetClass("DOMHTMLFormElement")}
	})
	return _DOMHTMLFormElementClass
}

// GetDOMHTMLFormElementClass returns the class object for DOMHTMLFormElement.
func GetDOMHTMLFormElementClass() DOMHTMLFormElementClass {
	return getDOMHTMLFormElementClass()
}

type DOMHTMLFormElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLFormElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLFormElementClass) Alloc() DOMHTMLFormElement {
	rv := objc.Send[DOMHTMLFormElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLFormElement.AcceptCharset]
//   - [DOMHTMLFormElement.SetAcceptCharset]
//   - [DOMHTMLFormElement.Action]
//   - [DOMHTMLFormElement.SetAction]
//   - [DOMHTMLFormElement.Elements]
//   - [DOMHTMLFormElement.Encoding]
//   - [DOMHTMLFormElement.SetEncoding]
//   - [DOMHTMLFormElement.Enctype]
//   - [DOMHTMLFormElement.SetEnctype]
//   - [DOMHTMLFormElement.Length]
//   - [DOMHTMLFormElement.Method]
//   - [DOMHTMLFormElement.SetMethod]
//   - [DOMHTMLFormElement.Name]
//   - [DOMHTMLFormElement.SetName]
//   - [DOMHTMLFormElement.Target]
//   - [DOMHTMLFormElement.SetTarget]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFormElement
type DOMHTMLFormElement struct {
	DOMHTMLElement
}

// DOMHTMLFormElementFromID constructs a [DOMHTMLFormElement] from an objc.ID.
func DOMHTMLFormElementFromID(id objc.ID) DOMHTMLFormElement {
	return DOMHTMLFormElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLFormElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLFormElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLFormElement.AcceptCharset]
//   - [IDOMHTMLFormElement.SetAcceptCharset]
//   - [IDOMHTMLFormElement.Action]
//   - [IDOMHTMLFormElement.SetAction]
//   - [IDOMHTMLFormElement.Elements]
//   - [IDOMHTMLFormElement.Encoding]
//   - [IDOMHTMLFormElement.SetEncoding]
//   - [IDOMHTMLFormElement.Enctype]
//   - [IDOMHTMLFormElement.SetEnctype]
//   - [IDOMHTMLFormElement.Length]
//   - [IDOMHTMLFormElement.Method]
//   - [IDOMHTMLFormElement.SetMethod]
//   - [IDOMHTMLFormElement.Name]
//   - [IDOMHTMLFormElement.SetName]
//   - [IDOMHTMLFormElement.Target]
//   - [IDOMHTMLFormElement.SetTarget]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFormElement
type IDOMHTMLFormElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	AcceptCharset() string
	SetAcceptCharset(value string)
	Action() string
	SetAction(value string)
	Elements() IDOMHTMLCollection
	Encoding() string
	SetEncoding(value string)
	Enctype() string
	SetEnctype(value string)
	Length() int32
	Method() string
	SetMethod(value string)
	Name() string
	SetName(value string)
	Target() string
	SetTarget(value string)
}

// Init initializes the instance.
func (d DOMHTMLFormElement) Init() DOMHTMLFormElement {
	rv := objc.Send[DOMHTMLFormElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLFormElement) Autorelease() DOMHTMLFormElement {
	rv := objc.Send[DOMHTMLFormElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLFormElement creates a new DOMHTMLFormElement instance.
func NewDOMHTMLFormElement() DOMHTMLFormElement {
	class := getDOMHTMLFormElementClass()
	rv := objc.Send[DOMHTMLFormElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFormElement/acceptCharset
func (d DOMHTMLFormElement) AcceptCharset() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("acceptCharset"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFormElement) SetAcceptCharset(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAcceptCharset:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFormElement/action
func (d DOMHTMLFormElement) Action() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("action"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFormElement) SetAction(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAction:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFormElement/elements
func (d DOMHTMLFormElement) Elements() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("elements"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFormElement/encoding
func (d DOMHTMLFormElement) Encoding() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("encoding"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFormElement) SetEncoding(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setEncoding:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFormElement/enctype
func (d DOMHTMLFormElement) Enctype() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("enctype"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFormElement) SetEnctype(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setEnctype:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFormElement/length
func (d DOMHTMLFormElement) Length() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("length"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFormElement/method
func (d DOMHTMLFormElement) Method() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("method"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFormElement) SetMethod(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMethod:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFormElement/name
func (d DOMHTMLFormElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFormElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLFormElement/target
func (d DOMHTMLFormElement) Target() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("target"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLFormElement) SetTarget(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTarget:"), objc.String(value))
}
