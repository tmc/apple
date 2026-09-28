// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLSelectElement] class.
var (
	_DOMHTMLSelectElementClass     DOMHTMLSelectElementClass
	_DOMHTMLSelectElementClassOnce sync.Once
)

func getDOMHTMLSelectElementClass() DOMHTMLSelectElementClass {
	_DOMHTMLSelectElementClassOnce.Do(func() {
		_DOMHTMLSelectElementClass = DOMHTMLSelectElementClass{class: objc.GetClass("DOMHTMLSelectElement")}
	})
	return _DOMHTMLSelectElementClass
}

// GetDOMHTMLSelectElementClass returns the class object for DOMHTMLSelectElement.
func GetDOMHTMLSelectElementClass() DOMHTMLSelectElementClass {
	return getDOMHTMLSelectElementClass()
}

type DOMHTMLSelectElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLSelectElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLSelectElementClass) Alloc() DOMHTMLSelectElement {
	rv := objc.Send[DOMHTMLSelectElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLSelectElement.Autofocus]
//   - [DOMHTMLSelectElement.SetAutofocus]
//   - [DOMHTMLSelectElement.Disabled]
//   - [DOMHTMLSelectElement.SetDisabled]
//   - [DOMHTMLSelectElement.Form]
//   - [DOMHTMLSelectElement.Length]
//   - [DOMHTMLSelectElement.Multiple]
//   - [DOMHTMLSelectElement.SetMultiple]
//   - [DOMHTMLSelectElement.Name]
//   - [DOMHTMLSelectElement.SetName]
//   - [DOMHTMLSelectElement.Options]
//   - [DOMHTMLSelectElement.SelectedIndex]
//   - [DOMHTMLSelectElement.SetSelectedIndex]
//   - [DOMHTMLSelectElement.Size]
//   - [DOMHTMLSelectElement.SetSize]
//   - [DOMHTMLSelectElement.Type]
//   - [DOMHTMLSelectElement.Value]
//   - [DOMHTMLSelectElement.SetValue]
//   - [DOMHTMLSelectElement.WillValidate]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement
type DOMHTMLSelectElement struct {
	DOMHTMLElement
}

// DOMHTMLSelectElementFromID constructs a [DOMHTMLSelectElement] from an objc.ID.
func DOMHTMLSelectElementFromID(id objc.ID) DOMHTMLSelectElement {
	return DOMHTMLSelectElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLSelectElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLSelectElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLSelectElement.Autofocus]
//   - [IDOMHTMLSelectElement.SetAutofocus]
//   - [IDOMHTMLSelectElement.Disabled]
//   - [IDOMHTMLSelectElement.SetDisabled]
//   - [IDOMHTMLSelectElement.Form]
//   - [IDOMHTMLSelectElement.Length]
//   - [IDOMHTMLSelectElement.Multiple]
//   - [IDOMHTMLSelectElement.SetMultiple]
//   - [IDOMHTMLSelectElement.Name]
//   - [IDOMHTMLSelectElement.SetName]
//   - [IDOMHTMLSelectElement.Options]
//   - [IDOMHTMLSelectElement.SelectedIndex]
//   - [IDOMHTMLSelectElement.SetSelectedIndex]
//   - [IDOMHTMLSelectElement.Size]
//   - [IDOMHTMLSelectElement.SetSize]
//   - [IDOMHTMLSelectElement.Type]
//   - [IDOMHTMLSelectElement.Value]
//   - [IDOMHTMLSelectElement.SetValue]
//   - [IDOMHTMLSelectElement.WillValidate]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement
type IDOMHTMLSelectElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Autofocus() bool
	SetAutofocus(value bool)
	Disabled() bool
	SetDisabled(value bool)
	Form() IDOMHTMLFormElement
	Length() int32
	Multiple() bool
	SetMultiple(value bool)
	Name() string
	SetName(value string)
	Options() IDOMHTMLOptionsCollection
	SelectedIndex() int32
	SetSelectedIndex(value int32)
	Size() int32
	SetSize(value int32)
	Type() string
	Value() string
	SetValue(value string)
	WillValidate() bool
}

// Init initializes the instance.
func (d DOMHTMLSelectElement) Init() DOMHTMLSelectElement {
	rv := objc.Send[DOMHTMLSelectElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLSelectElement) Autorelease() DOMHTMLSelectElement {
	rv := objc.Send[DOMHTMLSelectElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLSelectElement creates a new DOMHTMLSelectElement instance.
func NewDOMHTMLSelectElement() DOMHTMLSelectElement {
	class := getDOMHTMLSelectElementClass()
	rv := objc.Send[DOMHTMLSelectElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement/autofocus
func (d DOMHTMLSelectElement) Autofocus() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("autofocus"))
	return rv
}
func (d DOMHTMLSelectElement) SetAutofocus(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setAutofocus:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement/disabled
func (d DOMHTMLSelectElement) Disabled() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("disabled"))
	return rv
}
func (d DOMHTMLSelectElement) SetDisabled(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDisabled:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement/form
func (d DOMHTMLSelectElement) Form() IDOMHTMLFormElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("form"))
	return DOMHTMLFormElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement/length
func (d DOMHTMLSelectElement) Length() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("length"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement/multiple
func (d DOMHTMLSelectElement) Multiple() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("multiple"))
	return rv
}
func (d DOMHTMLSelectElement) SetMultiple(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setMultiple:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement/name
func (d DOMHTMLSelectElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLSelectElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement/options
func (d DOMHTMLSelectElement) Options() IDOMHTMLOptionsCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("options"))
	return DOMHTMLOptionsCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement/selectedIndex
func (d DOMHTMLSelectElement) SelectedIndex() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("selectedIndex"))
	return rv
}
func (d DOMHTMLSelectElement) SetSelectedIndex(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setSelectedIndex:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement/size
func (d DOMHTMLSelectElement) Size() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("size"))
	return rv
}
func (d DOMHTMLSelectElement) SetSize(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setSize:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement/type
func (d DOMHTMLSelectElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement/value
func (d DOMHTMLSelectElement) Value() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("value"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLSelectElement) SetValue(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setValue:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLSelectElement/willValidate
func (d DOMHTMLSelectElement) WillValidate() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("willValidate"))
	return rv
}
