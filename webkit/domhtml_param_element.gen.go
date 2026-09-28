// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLParamElement] class.
var (
	_DOMHTMLParamElementClass     DOMHTMLParamElementClass
	_DOMHTMLParamElementClassOnce sync.Once
)

func getDOMHTMLParamElementClass() DOMHTMLParamElementClass {
	_DOMHTMLParamElementClassOnce.Do(func() {
		_DOMHTMLParamElementClass = DOMHTMLParamElementClass{class: objc.GetClass("DOMHTMLParamElement")}
	})
	return _DOMHTMLParamElementClass
}

// GetDOMHTMLParamElementClass returns the class object for DOMHTMLParamElement.
func GetDOMHTMLParamElementClass() DOMHTMLParamElementClass {
	return getDOMHTMLParamElementClass()
}

type DOMHTMLParamElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLParamElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLParamElementClass) Alloc() DOMHTMLParamElement {
	rv := objc.Send[DOMHTMLParamElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLParamElement.Name]
//   - [DOMHTMLParamElement.SetName]
//   - [DOMHTMLParamElement.Type]
//   - [DOMHTMLParamElement.SetType]
//   - [DOMHTMLParamElement.Value]
//   - [DOMHTMLParamElement.SetValue]
//   - [DOMHTMLParamElement.ValueType]
//   - [DOMHTMLParamElement.SetValueType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLParamElement
type DOMHTMLParamElement struct {
	DOMHTMLElement
}

// DOMHTMLParamElementFromID constructs a [DOMHTMLParamElement] from an objc.ID.
func DOMHTMLParamElementFromID(id objc.ID) DOMHTMLParamElement {
	return DOMHTMLParamElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLParamElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLParamElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLParamElement.Name]
//   - [IDOMHTMLParamElement.SetName]
//   - [IDOMHTMLParamElement.Type]
//   - [IDOMHTMLParamElement.SetType]
//   - [IDOMHTMLParamElement.Value]
//   - [IDOMHTMLParamElement.SetValue]
//   - [IDOMHTMLParamElement.ValueType]
//   - [IDOMHTMLParamElement.SetValueType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLParamElement
type IDOMHTMLParamElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Name() string
	SetName(value string)
	Type() string
	SetType(value string)
	Value() string
	SetValue(value string)
	ValueType() string
	SetValueType(value string)
}

// Init initializes the instance.
func (d DOMHTMLParamElement) Init() DOMHTMLParamElement {
	rv := objc.Send[DOMHTMLParamElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLParamElement) Autorelease() DOMHTMLParamElement {
	rv := objc.Send[DOMHTMLParamElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLParamElement creates a new DOMHTMLParamElement instance.
func NewDOMHTMLParamElement() DOMHTMLParamElement {
	class := getDOMHTMLParamElementClass()
	rv := objc.Send[DOMHTMLParamElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLParamElement/name
func (d DOMHTMLParamElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLParamElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLParamElement/type
func (d DOMHTMLParamElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLParamElement) SetType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLParamElement/value
func (d DOMHTMLParamElement) Value() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("value"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLParamElement) SetValue(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setValue:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLParamElement/valueType
func (d DOMHTMLParamElement) ValueType() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("valueType"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLParamElement) SetValueType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setValueType:"), objc.String(value))
}
