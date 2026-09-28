// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLElement] class.
var (
	_DOMHTMLElementClass     DOMHTMLElementClass
	_DOMHTMLElementClassOnce sync.Once
)

func getDOMHTMLElementClass() DOMHTMLElementClass {
	_DOMHTMLElementClassOnce.Do(func() {
		_DOMHTMLElementClass = DOMHTMLElementClass{class: objc.GetClass("DOMHTMLElement")}
	})
	return _DOMHTMLElementClass
}

// GetDOMHTMLElementClass returns the class object for DOMHTMLElement.
func GetDOMHTMLElementClass() DOMHTMLElementClass {
	return getDOMHTMLElementClass()
}

type DOMHTMLElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLElementClass) Alloc() DOMHTMLElement {
	rv := objc.Send[DOMHTMLElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLElement.AccessKey]
//   - [DOMHTMLElement.SetAccessKey]
//   - [DOMHTMLElement.Children]
//   - [DOMHTMLElement.ContentEditable]
//   - [DOMHTMLElement.SetContentEditable]
//   - [DOMHTMLElement.Dir]
//   - [DOMHTMLElement.SetDir]
//   - [DOMHTMLElement.IdName]
//   - [DOMHTMLElement.SetIdName]
//   - [DOMHTMLElement.SetInnerText]
//   - [DOMHTMLElement.Lang]
//   - [DOMHTMLElement.SetLang]
//   - [DOMHTMLElement.OuterText]
//   - [DOMHTMLElement.SetOuterText]
//   - [DOMHTMLElement.TabIndex]
//   - [DOMHTMLElement.SetTabIndex]
//   - [DOMHTMLElement.Title]
//   - [DOMHTMLElement.SetTitle]
//   - [DOMHTMLElement.TitleDisplayString]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement
type DOMHTMLElement struct {
	DOMElement
}

// DOMHTMLElementFromID constructs a [DOMHTMLElement] from an objc.ID.
func DOMHTMLElementFromID(id objc.ID) DOMHTMLElement {
	return DOMHTMLElement{DOMElement: DOMElementFromID(id)}
}

// NOTE: DOMHTMLElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLElement.AccessKey]
//   - [IDOMHTMLElement.SetAccessKey]
//   - [IDOMHTMLElement.Children]
//   - [IDOMHTMLElement.ContentEditable]
//   - [IDOMHTMLElement.SetContentEditable]
//   - [IDOMHTMLElement.Dir]
//   - [IDOMHTMLElement.SetDir]
//   - [IDOMHTMLElement.IdName]
//   - [IDOMHTMLElement.SetIdName]
//   - [IDOMHTMLElement.SetInnerText]
//   - [IDOMHTMLElement.Lang]
//   - [IDOMHTMLElement.SetLang]
//   - [IDOMHTMLElement.OuterText]
//   - [IDOMHTMLElement.SetOuterText]
//   - [IDOMHTMLElement.TabIndex]
//   - [IDOMHTMLElement.SetTabIndex]
//   - [IDOMHTMLElement.Title]
//   - [IDOMHTMLElement.SetTitle]
//   - [IDOMHTMLElement.TitleDisplayString]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement
type IDOMHTMLElement interface {
	IDOMElement

	// Topic: Instance Properties

	AccessKey() string
	SetAccessKey(value string)
	Children() IDOMHTMLCollection
	ContentEditable() string
	SetContentEditable(value string)
	Dir() string
	SetDir(value string)
	IdName() string
	SetIdName(value string)
	SetInnerText(value string)
	Lang() string
	SetLang(value string)
	OuterText() string
	SetOuterText(value string)
	TabIndex() int32
	SetTabIndex(value int32)
	Title() string
	SetTitle(value string)
	TitleDisplayString() string
}

// Init initializes the instance.
func (d DOMHTMLElement) Init() DOMHTMLElement {
	rv := objc.Send[DOMHTMLElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLElement) Autorelease() DOMHTMLElement {
	rv := objc.Send[DOMHTMLElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLElement creates a new DOMHTMLElement instance.
func NewDOMHTMLElement() DOMHTMLElement {
	class := getDOMHTMLElementClass()
	rv := objc.Send[DOMHTMLElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement/accessKey
func (d DOMHTMLElement) AccessKey() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("accessKey"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLElement) SetAccessKey(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAccessKey:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement/children
func (d DOMHTMLElement) Children() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("children"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement/contentEditable
func (d DOMHTMLElement) ContentEditable() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("contentEditable"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLElement) SetContentEditable(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setContentEditable:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement/dir
func (d DOMHTMLElement) Dir() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("dir"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLElement) SetDir(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setDir:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement/idName
func (d DOMHTMLElement) IdName() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("idName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLElement) SetIdName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setIdName:"), objc.String(value))
}

// SetInnerText sets the innerText property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement/innerText
func (d DOMHTMLElement) SetInnerText(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setInnerText:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement/lang
func (d DOMHTMLElement) Lang() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("lang"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLElement) SetLang(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLang:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement/outerText
func (d DOMHTMLElement) OuterText() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("outerText"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLElement) SetOuterText(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setOuterText:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement/tabIndex
func (d DOMHTMLElement) TabIndex() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("tabIndex"))
	return rv
}
func (d DOMHTMLElement) SetTabIndex(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setTabIndex:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement/title
func (d DOMHTMLElement) Title() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("title"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLElement) SetTitle(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTitle:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLElement/titleDisplayString
func (d DOMHTMLElement) TitleDisplayString() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("titleDisplayString"))
	return foundation.NSStringFromID(rv).String()
}
