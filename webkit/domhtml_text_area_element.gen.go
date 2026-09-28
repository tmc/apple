// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLTextAreaElement] class.
var (
	_DOMHTMLTextAreaElementClass     DOMHTMLTextAreaElementClass
	_DOMHTMLTextAreaElementClassOnce sync.Once
)

func getDOMHTMLTextAreaElementClass() DOMHTMLTextAreaElementClass {
	_DOMHTMLTextAreaElementClassOnce.Do(func() {
		_DOMHTMLTextAreaElementClass = DOMHTMLTextAreaElementClass{class: objc.GetClass("DOMHTMLTextAreaElement")}
	})
	return _DOMHTMLTextAreaElementClass
}

// GetDOMHTMLTextAreaElementClass returns the class object for DOMHTMLTextAreaElement.
func GetDOMHTMLTextAreaElementClass() DOMHTMLTextAreaElementClass {
	return getDOMHTMLTextAreaElementClass()
}

type DOMHTMLTextAreaElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLTextAreaElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLTextAreaElementClass) Alloc() DOMHTMLTextAreaElement {
	rv := objc.Send[DOMHTMLTextAreaElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLTextAreaElement.Autofocus]
//   - [DOMHTMLTextAreaElement.SetAutofocus]
//   - [DOMHTMLTextAreaElement.Cols]
//   - [DOMHTMLTextAreaElement.SetCols]
//   - [DOMHTMLTextAreaElement.DefaultValue]
//   - [DOMHTMLTextAreaElement.SetDefaultValue]
//   - [DOMHTMLTextAreaElement.Disabled]
//   - [DOMHTMLTextAreaElement.SetDisabled]
//   - [DOMHTMLTextAreaElement.Form]
//   - [DOMHTMLTextAreaElement.Name]
//   - [DOMHTMLTextAreaElement.SetName]
//   - [DOMHTMLTextAreaElement.ReadOnly]
//   - [DOMHTMLTextAreaElement.SetReadOnly]
//   - [DOMHTMLTextAreaElement.Rows]
//   - [DOMHTMLTextAreaElement.SetRows]
//   - [DOMHTMLTextAreaElement.SelectionEnd]
//   - [DOMHTMLTextAreaElement.SetSelectionEnd]
//   - [DOMHTMLTextAreaElement.SelectionStart]
//   - [DOMHTMLTextAreaElement.SetSelectionStart]
//   - [DOMHTMLTextAreaElement.Type]
//   - [DOMHTMLTextAreaElement.Value]
//   - [DOMHTMLTextAreaElement.SetValue]
//   - [DOMHTMLTextAreaElement.WillValidate]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement
type DOMHTMLTextAreaElement struct {
	DOMHTMLElement
}

// DOMHTMLTextAreaElementFromID constructs a [DOMHTMLTextAreaElement] from an objc.ID.
func DOMHTMLTextAreaElementFromID(id objc.ID) DOMHTMLTextAreaElement {
	return DOMHTMLTextAreaElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLTextAreaElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLTextAreaElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLTextAreaElement.Autofocus]
//   - [IDOMHTMLTextAreaElement.SetAutofocus]
//   - [IDOMHTMLTextAreaElement.Cols]
//   - [IDOMHTMLTextAreaElement.SetCols]
//   - [IDOMHTMLTextAreaElement.DefaultValue]
//   - [IDOMHTMLTextAreaElement.SetDefaultValue]
//   - [IDOMHTMLTextAreaElement.Disabled]
//   - [IDOMHTMLTextAreaElement.SetDisabled]
//   - [IDOMHTMLTextAreaElement.Form]
//   - [IDOMHTMLTextAreaElement.Name]
//   - [IDOMHTMLTextAreaElement.SetName]
//   - [IDOMHTMLTextAreaElement.ReadOnly]
//   - [IDOMHTMLTextAreaElement.SetReadOnly]
//   - [IDOMHTMLTextAreaElement.Rows]
//   - [IDOMHTMLTextAreaElement.SetRows]
//   - [IDOMHTMLTextAreaElement.SelectionEnd]
//   - [IDOMHTMLTextAreaElement.SetSelectionEnd]
//   - [IDOMHTMLTextAreaElement.SelectionStart]
//   - [IDOMHTMLTextAreaElement.SetSelectionStart]
//   - [IDOMHTMLTextAreaElement.Type]
//   - [IDOMHTMLTextAreaElement.Value]
//   - [IDOMHTMLTextAreaElement.SetValue]
//   - [IDOMHTMLTextAreaElement.WillValidate]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement
type IDOMHTMLTextAreaElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Autofocus() bool
	SetAutofocus(value bool)
	Cols() int32
	SetCols(value int32)
	DefaultValue() string
	SetDefaultValue(value string)
	Disabled() bool
	SetDisabled(value bool)
	Form() IDOMHTMLFormElement
	Name() string
	SetName(value string)
	ReadOnly() bool
	SetReadOnly(value bool)
	Rows() int32
	SetRows(value int32)
	SelectionEnd() int32
	SetSelectionEnd(value int32)
	SelectionStart() int32
	SetSelectionStart(value int32)
	Type() string
	Value() string
	SetValue(value string)
	WillValidate() bool
}

// Init initializes the instance.
func (d DOMHTMLTextAreaElement) Init() DOMHTMLTextAreaElement {
	rv := objc.Send[DOMHTMLTextAreaElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLTextAreaElement) Autorelease() DOMHTMLTextAreaElement {
	rv := objc.Send[DOMHTMLTextAreaElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLTextAreaElement creates a new DOMHTMLTextAreaElement instance.
func NewDOMHTMLTextAreaElement() DOMHTMLTextAreaElement {
	class := getDOMHTMLTextAreaElementClass()
	rv := objc.Send[DOMHTMLTextAreaElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/autofocus
func (d DOMHTMLTextAreaElement) Autofocus() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("autofocus"))
	return rv
}
func (d DOMHTMLTextAreaElement) SetAutofocus(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setAutofocus:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/cols
func (d DOMHTMLTextAreaElement) Cols() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("cols"))
	return rv
}
func (d DOMHTMLTextAreaElement) SetCols(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setCols:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/defaultValue
func (d DOMHTMLTextAreaElement) DefaultValue() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("defaultValue"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTextAreaElement) SetDefaultValue(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setDefaultValue:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/disabled
func (d DOMHTMLTextAreaElement) Disabled() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("disabled"))
	return rv
}
func (d DOMHTMLTextAreaElement) SetDisabled(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDisabled:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/form
func (d DOMHTMLTextAreaElement) Form() IDOMHTMLFormElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("form"))
	return DOMHTMLFormElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/name
func (d DOMHTMLTextAreaElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTextAreaElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/readOnly
func (d DOMHTMLTextAreaElement) ReadOnly() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("readOnly"))
	return rv
}
func (d DOMHTMLTextAreaElement) SetReadOnly(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setReadOnly:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/rows
func (d DOMHTMLTextAreaElement) Rows() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("rows"))
	return rv
}
func (d DOMHTMLTextAreaElement) SetRows(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setRows:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/selectionEnd
func (d DOMHTMLTextAreaElement) SelectionEnd() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("selectionEnd"))
	return rv
}
func (d DOMHTMLTextAreaElement) SetSelectionEnd(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setSelectionEnd:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/selectionStart
func (d DOMHTMLTextAreaElement) SelectionStart() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("selectionStart"))
	return rv
}
func (d DOMHTMLTextAreaElement) SetSelectionStart(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setSelectionStart:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/type
func (d DOMHTMLTextAreaElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/value
func (d DOMHTMLTextAreaElement) Value() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("value"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLTextAreaElement) SetValue(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setValue:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLTextAreaElement/willValidate
func (d DOMHTMLTextAreaElement) WillValidate() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("willValidate"))
	return rv
}
