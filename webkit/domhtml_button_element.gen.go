// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLButtonElement] class.
var (
	_DOMHTMLButtonElementClass     DOMHTMLButtonElementClass
	_DOMHTMLButtonElementClassOnce sync.Once
)

func getDOMHTMLButtonElementClass() DOMHTMLButtonElementClass {
	_DOMHTMLButtonElementClassOnce.Do(func() {
		_DOMHTMLButtonElementClass = DOMHTMLButtonElementClass{class: objc.GetClass("DOMHTMLButtonElement")}
	})
	return _DOMHTMLButtonElementClass
}

// GetDOMHTMLButtonElementClass returns the class object for DOMHTMLButtonElement.
func GetDOMHTMLButtonElementClass() DOMHTMLButtonElementClass {
	return getDOMHTMLButtonElementClass()
}

type DOMHTMLButtonElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLButtonElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLButtonElementClass) Alloc() DOMHTMLButtonElement {
	rv := objc.Send[DOMHTMLButtonElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLButtonElement.Autofocus]
//   - [DOMHTMLButtonElement.SetAutofocus]
//   - [DOMHTMLButtonElement.Disabled]
//   - [DOMHTMLButtonElement.SetDisabled]
//   - [DOMHTMLButtonElement.Form]
//   - [DOMHTMLButtonElement.Name]
//   - [DOMHTMLButtonElement.SetName]
//   - [DOMHTMLButtonElement.Type]
//   - [DOMHTMLButtonElement.SetType]
//   - [DOMHTMLButtonElement.Value]
//   - [DOMHTMLButtonElement.SetValue]
//   - [DOMHTMLButtonElement.WillValidate]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLButtonElement
type DOMHTMLButtonElement struct {
	DOMHTMLElement
}

// DOMHTMLButtonElementFromID constructs a [DOMHTMLButtonElement] from an objc.ID.
func DOMHTMLButtonElementFromID(id objc.ID) DOMHTMLButtonElement {
	return DOMHTMLButtonElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLButtonElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLButtonElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLButtonElement.Autofocus]
//   - [IDOMHTMLButtonElement.SetAutofocus]
//   - [IDOMHTMLButtonElement.Disabled]
//   - [IDOMHTMLButtonElement.SetDisabled]
//   - [IDOMHTMLButtonElement.Form]
//   - [IDOMHTMLButtonElement.Name]
//   - [IDOMHTMLButtonElement.SetName]
//   - [IDOMHTMLButtonElement.Type]
//   - [IDOMHTMLButtonElement.SetType]
//   - [IDOMHTMLButtonElement.Value]
//   - [IDOMHTMLButtonElement.SetValue]
//   - [IDOMHTMLButtonElement.WillValidate]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLButtonElement
type IDOMHTMLButtonElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Autofocus() bool
	SetAutofocus(value bool)
	Disabled() bool
	SetDisabled(value bool)
	Form() IDOMHTMLFormElement
	Name() string
	SetName(value string)
	Type() string
	SetType(value string)
	Value() string
	SetValue(value string)
	WillValidate() bool
}

// Init initializes the instance.
func (d DOMHTMLButtonElement) Init() DOMHTMLButtonElement {
	rv := objc.Send[DOMHTMLButtonElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLButtonElement) Autorelease() DOMHTMLButtonElement {
	rv := objc.Send[DOMHTMLButtonElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLButtonElement creates a new DOMHTMLButtonElement instance.
func NewDOMHTMLButtonElement() DOMHTMLButtonElement {
	class := getDOMHTMLButtonElementClass()
	rv := objc.Send[DOMHTMLButtonElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLButtonElement/autofocus
func (d DOMHTMLButtonElement) Autofocus() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("autofocus"))
	return rv
}
func (d DOMHTMLButtonElement) SetAutofocus(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setAutofocus:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLButtonElement/disabled
func (d DOMHTMLButtonElement) Disabled() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("disabled"))
	return rv
}
func (d DOMHTMLButtonElement) SetDisabled(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDisabled:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLButtonElement/form
func (d DOMHTMLButtonElement) Form() IDOMHTMLFormElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("form"))
	return DOMHTMLFormElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLButtonElement/name
func (d DOMHTMLButtonElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLButtonElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLButtonElement/type
func (d DOMHTMLButtonElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLButtonElement) SetType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLButtonElement/value
func (d DOMHTMLButtonElement) Value() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("value"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLButtonElement) SetValue(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setValue:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLButtonElement/willValidate
func (d DOMHTMLButtonElement) WillValidate() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("willValidate"))
	return rv
}
