// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLInputElement] class.
var (
	_DOMHTMLInputElementClass     DOMHTMLInputElementClass
	_DOMHTMLInputElementClassOnce sync.Once
)

func getDOMHTMLInputElementClass() DOMHTMLInputElementClass {
	_DOMHTMLInputElementClassOnce.Do(func() {
		_DOMHTMLInputElementClass = DOMHTMLInputElementClass{class: objc.GetClass("DOMHTMLInputElement")}
	})
	return _DOMHTMLInputElementClass
}

// GetDOMHTMLInputElementClass returns the class object for DOMHTMLInputElement.
func GetDOMHTMLInputElementClass() DOMHTMLInputElementClass {
	return getDOMHTMLInputElementClass()
}

type DOMHTMLInputElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLInputElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLInputElementClass) Alloc() DOMHTMLInputElement {
	rv := objc.Send[DOMHTMLInputElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLInputElement.AbsoluteImageURL]
//   - [DOMHTMLInputElement.Accept]
//   - [DOMHTMLInputElement.SetAccept]
//   - [DOMHTMLInputElement.Align]
//   - [DOMHTMLInputElement.SetAlign]
//   - [DOMHTMLInputElement.Alt]
//   - [DOMHTMLInputElement.SetAlt]
//   - [DOMHTMLInputElement.AltDisplayString]
//   - [DOMHTMLInputElement.Autofocus]
//   - [DOMHTMLInputElement.SetAutofocus]
//   - [DOMHTMLInputElement.Checked]
//   - [DOMHTMLInputElement.SetChecked]
//   - [DOMHTMLInputElement.DefaultChecked]
//   - [DOMHTMLInputElement.SetDefaultChecked]
//   - [DOMHTMLInputElement.DefaultValue]
//   - [DOMHTMLInputElement.SetDefaultValue]
//   - [DOMHTMLInputElement.Disabled]
//   - [DOMHTMLInputElement.SetDisabled]
//   - [DOMHTMLInputElement.Files]
//   - [DOMHTMLInputElement.SetFiles]
//   - [DOMHTMLInputElement.Form]
//   - [DOMHTMLInputElement.Indeterminate]
//   - [DOMHTMLInputElement.SetIndeterminate]
//   - [DOMHTMLInputElement.MaxLength]
//   - [DOMHTMLInputElement.SetMaxLength]
//   - [DOMHTMLInputElement.Multiple]
//   - [DOMHTMLInputElement.SetMultiple]
//   - [DOMHTMLInputElement.Name]
//   - [DOMHTMLInputElement.SetName]
//   - [DOMHTMLInputElement.ReadOnly]
//   - [DOMHTMLInputElement.SetReadOnly]
//   - [DOMHTMLInputElement.SelectionEnd]
//   - [DOMHTMLInputElement.SetSelectionEnd]
//   - [DOMHTMLInputElement.SelectionStart]
//   - [DOMHTMLInputElement.SetSelectionStart]
//   - [DOMHTMLInputElement.Size]
//   - [DOMHTMLInputElement.SetSize]
//   - [DOMHTMLInputElement.Src]
//   - [DOMHTMLInputElement.SetSrc]
//   - [DOMHTMLInputElement.Type]
//   - [DOMHTMLInputElement.SetType]
//   - [DOMHTMLInputElement.UseMap]
//   - [DOMHTMLInputElement.SetUseMap]
//   - [DOMHTMLInputElement.Value]
//   - [DOMHTMLInputElement.SetValue]
//   - [DOMHTMLInputElement.WillValidate]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement
type DOMHTMLInputElement struct {
	DOMHTMLElement
}

// DOMHTMLInputElementFromID constructs a [DOMHTMLInputElement] from an objc.ID.
func DOMHTMLInputElementFromID(id objc.ID) DOMHTMLInputElement {
	return DOMHTMLInputElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLInputElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLInputElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLInputElement.AbsoluteImageURL]
//   - [IDOMHTMLInputElement.Accept]
//   - [IDOMHTMLInputElement.SetAccept]
//   - [IDOMHTMLInputElement.Align]
//   - [IDOMHTMLInputElement.SetAlign]
//   - [IDOMHTMLInputElement.Alt]
//   - [IDOMHTMLInputElement.SetAlt]
//   - [IDOMHTMLInputElement.AltDisplayString]
//   - [IDOMHTMLInputElement.Autofocus]
//   - [IDOMHTMLInputElement.SetAutofocus]
//   - [IDOMHTMLInputElement.Checked]
//   - [IDOMHTMLInputElement.SetChecked]
//   - [IDOMHTMLInputElement.DefaultChecked]
//   - [IDOMHTMLInputElement.SetDefaultChecked]
//   - [IDOMHTMLInputElement.DefaultValue]
//   - [IDOMHTMLInputElement.SetDefaultValue]
//   - [IDOMHTMLInputElement.Disabled]
//   - [IDOMHTMLInputElement.SetDisabled]
//   - [IDOMHTMLInputElement.Files]
//   - [IDOMHTMLInputElement.SetFiles]
//   - [IDOMHTMLInputElement.Form]
//   - [IDOMHTMLInputElement.Indeterminate]
//   - [IDOMHTMLInputElement.SetIndeterminate]
//   - [IDOMHTMLInputElement.MaxLength]
//   - [IDOMHTMLInputElement.SetMaxLength]
//   - [IDOMHTMLInputElement.Multiple]
//   - [IDOMHTMLInputElement.SetMultiple]
//   - [IDOMHTMLInputElement.Name]
//   - [IDOMHTMLInputElement.SetName]
//   - [IDOMHTMLInputElement.ReadOnly]
//   - [IDOMHTMLInputElement.SetReadOnly]
//   - [IDOMHTMLInputElement.SelectionEnd]
//   - [IDOMHTMLInputElement.SetSelectionEnd]
//   - [IDOMHTMLInputElement.SelectionStart]
//   - [IDOMHTMLInputElement.SetSelectionStart]
//   - [IDOMHTMLInputElement.Size]
//   - [IDOMHTMLInputElement.SetSize]
//   - [IDOMHTMLInputElement.Src]
//   - [IDOMHTMLInputElement.SetSrc]
//   - [IDOMHTMLInputElement.Type]
//   - [IDOMHTMLInputElement.SetType]
//   - [IDOMHTMLInputElement.UseMap]
//   - [IDOMHTMLInputElement.SetUseMap]
//   - [IDOMHTMLInputElement.Value]
//   - [IDOMHTMLInputElement.SetValue]
//   - [IDOMHTMLInputElement.WillValidate]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement
type IDOMHTMLInputElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	AbsoluteImageURL() foundation.NSURL
	Accept() string
	SetAccept(value string)
	Align() string
	SetAlign(value string)
	Alt() string
	SetAlt(value string)
	AltDisplayString() string
	Autofocus() bool
	SetAutofocus(value bool)
	Checked() bool
	SetChecked(value bool)
	DefaultChecked() bool
	SetDefaultChecked(value bool)
	DefaultValue() string
	SetDefaultValue(value string)
	Disabled() bool
	SetDisabled(value bool)
	Files() IDOMFileList
	SetFiles(value IDOMFileList)
	Form() IDOMHTMLFormElement
	Indeterminate() bool
	SetIndeterminate(value bool)
	MaxLength() int32
	SetMaxLength(value int32)
	Multiple() bool
	SetMultiple(value bool)
	Name() string
	SetName(value string)
	ReadOnly() bool
	SetReadOnly(value bool)
	SelectionEnd() int32
	SetSelectionEnd(value int32)
	SelectionStart() int32
	SetSelectionStart(value int32)
	Size() string
	SetSize(value string)
	Src() string
	SetSrc(value string)
	Type() string
	SetType(value string)
	UseMap() string
	SetUseMap(value string)
	Value() string
	SetValue(value string)
	WillValidate() bool
}

// Init initializes the instance.
func (d DOMHTMLInputElement) Init() DOMHTMLInputElement {
	rv := objc.Send[DOMHTMLInputElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLInputElement) Autorelease() DOMHTMLInputElement {
	rv := objc.Send[DOMHTMLInputElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLInputElement creates a new DOMHTMLInputElement instance.
func NewDOMHTMLInputElement() DOMHTMLInputElement {
	class := getDOMHTMLInputElementClass()
	rv := objc.Send[DOMHTMLInputElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/absoluteImageURL
func (d DOMHTMLInputElement) AbsoluteImageURL() foundation.NSURL {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("absoluteImageURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/accept
func (d DOMHTMLInputElement) Accept() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("accept"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLInputElement) SetAccept(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAccept:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/align
func (d DOMHTMLInputElement) Align() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("align"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLInputElement) SetAlign(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlign:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/alt
func (d DOMHTMLInputElement) Alt() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("alt"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLInputElement) SetAlt(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlt:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/altDisplayString
func (d DOMHTMLInputElement) AltDisplayString() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("altDisplayString"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/autofocus
func (d DOMHTMLInputElement) Autofocus() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("autofocus"))
	return rv
}
func (d DOMHTMLInputElement) SetAutofocus(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setAutofocus:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/checked
func (d DOMHTMLInputElement) Checked() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("checked"))
	return rv
}
func (d DOMHTMLInputElement) SetChecked(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setChecked:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/defaultChecked
func (d DOMHTMLInputElement) DefaultChecked() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("defaultChecked"))
	return rv
}
func (d DOMHTMLInputElement) SetDefaultChecked(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDefaultChecked:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/defaultValue
func (d DOMHTMLInputElement) DefaultValue() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("defaultValue"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLInputElement) SetDefaultValue(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setDefaultValue:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/disabled
func (d DOMHTMLInputElement) Disabled() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("disabled"))
	return rv
}
func (d DOMHTMLInputElement) SetDisabled(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDisabled:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/files
func (d DOMHTMLInputElement) Files() IDOMFileList {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("files"))
	return DOMFileListFromID(objc.ID(rv))
}
func (d DOMHTMLInputElement) SetFiles(value IDOMFileList) {
	objc.Send[struct{}](d.ID, objc.Sel("setFiles:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/form
func (d DOMHTMLInputElement) Form() IDOMHTMLFormElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("form"))
	return DOMHTMLFormElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/indeterminate
func (d DOMHTMLInputElement) Indeterminate() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("indeterminate"))
	return rv
}
func (d DOMHTMLInputElement) SetIndeterminate(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setIndeterminate:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/maxLength
func (d DOMHTMLInputElement) MaxLength() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("maxLength"))
	return rv
}
func (d DOMHTMLInputElement) SetMaxLength(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setMaxLength:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/multiple
func (d DOMHTMLInputElement) Multiple() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("multiple"))
	return rv
}
func (d DOMHTMLInputElement) SetMultiple(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setMultiple:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/name
func (d DOMHTMLInputElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLInputElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/readOnly
func (d DOMHTMLInputElement) ReadOnly() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("readOnly"))
	return rv
}
func (d DOMHTMLInputElement) SetReadOnly(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setReadOnly:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/selectionEnd
func (d DOMHTMLInputElement) SelectionEnd() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("selectionEnd"))
	return rv
}
func (d DOMHTMLInputElement) SetSelectionEnd(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setSelectionEnd:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/selectionStart
func (d DOMHTMLInputElement) SelectionStart() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("selectionStart"))
	return rv
}
func (d DOMHTMLInputElement) SetSelectionStart(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setSelectionStart:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/size
func (d DOMHTMLInputElement) Size() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("size"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLInputElement) SetSize(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSize:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/src
func (d DOMHTMLInputElement) Src() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("src"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLInputElement) SetSrc(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSrc:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/type
func (d DOMHTMLInputElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLInputElement) SetType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/useMap
func (d DOMHTMLInputElement) UseMap() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("useMap"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLInputElement) SetUseMap(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setUseMap:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/value
func (d DOMHTMLInputElement) Value() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("value"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLInputElement) SetValue(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setValue:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLInputElement/willValidate
func (d DOMHTMLInputElement) WillValidate() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("willValidate"))
	return rv
}
