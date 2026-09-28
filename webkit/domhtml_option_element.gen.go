// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLOptionElement] class.
var (
	_DOMHTMLOptionElementClass     DOMHTMLOptionElementClass
	_DOMHTMLOptionElementClassOnce sync.Once
)

func getDOMHTMLOptionElementClass() DOMHTMLOptionElementClass {
	_DOMHTMLOptionElementClassOnce.Do(func() {
		_DOMHTMLOptionElementClass = DOMHTMLOptionElementClass{class: objc.GetClass("DOMHTMLOptionElement")}
	})
	return _DOMHTMLOptionElementClass
}

// GetDOMHTMLOptionElementClass returns the class object for DOMHTMLOptionElement.
func GetDOMHTMLOptionElementClass() DOMHTMLOptionElementClass {
	return getDOMHTMLOptionElementClass()
}

type DOMHTMLOptionElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLOptionElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLOptionElementClass) Alloc() DOMHTMLOptionElement {
	rv := objc.Send[DOMHTMLOptionElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLOptionElement.DefaultSelected]
//   - [DOMHTMLOptionElement.SetDefaultSelected]
//   - [DOMHTMLOptionElement.Disabled]
//   - [DOMHTMLOptionElement.SetDisabled]
//   - [DOMHTMLOptionElement.Form]
//   - [DOMHTMLOptionElement.Index]
//   - [DOMHTMLOptionElement.Label]
//   - [DOMHTMLOptionElement.SetLabel]
//   - [DOMHTMLOptionElement.Selected]
//   - [DOMHTMLOptionElement.SetSelected]
//   - [DOMHTMLOptionElement.Text]
//   - [DOMHTMLOptionElement.Value]
//   - [DOMHTMLOptionElement.SetValue]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionElement
type DOMHTMLOptionElement struct {
	DOMHTMLElement
}

// DOMHTMLOptionElementFromID constructs a [DOMHTMLOptionElement] from an objc.ID.
func DOMHTMLOptionElementFromID(id objc.ID) DOMHTMLOptionElement {
	return DOMHTMLOptionElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLOptionElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLOptionElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLOptionElement.DefaultSelected]
//   - [IDOMHTMLOptionElement.SetDefaultSelected]
//   - [IDOMHTMLOptionElement.Disabled]
//   - [IDOMHTMLOptionElement.SetDisabled]
//   - [IDOMHTMLOptionElement.Form]
//   - [IDOMHTMLOptionElement.Index]
//   - [IDOMHTMLOptionElement.Label]
//   - [IDOMHTMLOptionElement.SetLabel]
//   - [IDOMHTMLOptionElement.Selected]
//   - [IDOMHTMLOptionElement.SetSelected]
//   - [IDOMHTMLOptionElement.Text]
//   - [IDOMHTMLOptionElement.Value]
//   - [IDOMHTMLOptionElement.SetValue]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionElement
type IDOMHTMLOptionElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	DefaultSelected() bool
	SetDefaultSelected(value bool)
	Disabled() bool
	SetDisabled(value bool)
	Form() IDOMHTMLFormElement
	Index() int32
	Label() string
	SetLabel(value string)
	Selected() bool
	SetSelected(value bool)
	Text() string
	Value() string
	SetValue(value string)
}

// Init initializes the instance.
func (d DOMHTMLOptionElement) Init() DOMHTMLOptionElement {
	rv := objc.Send[DOMHTMLOptionElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLOptionElement) Autorelease() DOMHTMLOptionElement {
	rv := objc.Send[DOMHTMLOptionElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLOptionElement creates a new DOMHTMLOptionElement instance.
func NewDOMHTMLOptionElement() DOMHTMLOptionElement {
	class := getDOMHTMLOptionElementClass()
	rv := objc.Send[DOMHTMLOptionElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionElement/defaultSelected
func (d DOMHTMLOptionElement) DefaultSelected() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("defaultSelected"))
	return rv
}
func (d DOMHTMLOptionElement) SetDefaultSelected(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDefaultSelected:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionElement/disabled
func (d DOMHTMLOptionElement) Disabled() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("disabled"))
	return rv
}
func (d DOMHTMLOptionElement) SetDisabled(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDisabled:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionElement/form
func (d DOMHTMLOptionElement) Form() IDOMHTMLFormElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("form"))
	return DOMHTMLFormElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionElement/index
func (d DOMHTMLOptionElement) Index() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("index"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionElement/label
func (d DOMHTMLOptionElement) Label() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLOptionElement) SetLabel(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLabel:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionElement/selected
func (d DOMHTMLOptionElement) Selected() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("selected"))
	return rv
}
func (d DOMHTMLOptionElement) SetSelected(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setSelected:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionElement/text
func (d DOMHTMLOptionElement) Text() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("text"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionElement/value
func (d DOMHTMLOptionElement) Value() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("value"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLOptionElement) SetValue(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setValue:"), objc.String(value))
}
