// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLLinkElement] class.
var (
	_DOMHTMLLinkElementClass     DOMHTMLLinkElementClass
	_DOMHTMLLinkElementClassOnce sync.Once
)

func getDOMHTMLLinkElementClass() DOMHTMLLinkElementClass {
	_DOMHTMLLinkElementClassOnce.Do(func() {
		_DOMHTMLLinkElementClass = DOMHTMLLinkElementClass{class: objc.GetClass("DOMHTMLLinkElement")}
	})
	return _DOMHTMLLinkElementClass
}

// GetDOMHTMLLinkElementClass returns the class object for DOMHTMLLinkElement.
func GetDOMHTMLLinkElementClass() DOMHTMLLinkElementClass {
	return getDOMHTMLLinkElementClass()
}

type DOMHTMLLinkElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLLinkElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLLinkElementClass) Alloc() DOMHTMLLinkElement {
	rv := objc.Send[DOMHTMLLinkElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLLinkElement.AbsoluteLinkURL]
//   - [DOMHTMLLinkElement.Charset]
//   - [DOMHTMLLinkElement.SetCharset]
//   - [DOMHTMLLinkElement.Disabled]
//   - [DOMHTMLLinkElement.SetDisabled]
//   - [DOMHTMLLinkElement.Href]
//   - [DOMHTMLLinkElement.SetHref]
//   - [DOMHTMLLinkElement.Hreflang]
//   - [DOMHTMLLinkElement.SetHreflang]
//   - [DOMHTMLLinkElement.Media]
//   - [DOMHTMLLinkElement.SetMedia]
//   - [DOMHTMLLinkElement.Rel]
//   - [DOMHTMLLinkElement.SetRel]
//   - [DOMHTMLLinkElement.Rev]
//   - [DOMHTMLLinkElement.SetRev]
//   - [DOMHTMLLinkElement.Target]
//   - [DOMHTMLLinkElement.SetTarget]
//   - [DOMHTMLLinkElement.Type]
//   - [DOMHTMLLinkElement.SetType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLinkElement
type DOMHTMLLinkElement struct {
	DOMHTMLElement
}

// DOMHTMLLinkElementFromID constructs a [DOMHTMLLinkElement] from an objc.ID.
func DOMHTMLLinkElementFromID(id objc.ID) DOMHTMLLinkElement {
	return DOMHTMLLinkElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLLinkElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLLinkElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLLinkElement.AbsoluteLinkURL]
//   - [IDOMHTMLLinkElement.Charset]
//   - [IDOMHTMLLinkElement.SetCharset]
//   - [IDOMHTMLLinkElement.Disabled]
//   - [IDOMHTMLLinkElement.SetDisabled]
//   - [IDOMHTMLLinkElement.Href]
//   - [IDOMHTMLLinkElement.SetHref]
//   - [IDOMHTMLLinkElement.Hreflang]
//   - [IDOMHTMLLinkElement.SetHreflang]
//   - [IDOMHTMLLinkElement.Media]
//   - [IDOMHTMLLinkElement.SetMedia]
//   - [IDOMHTMLLinkElement.Rel]
//   - [IDOMHTMLLinkElement.SetRel]
//   - [IDOMHTMLLinkElement.Rev]
//   - [IDOMHTMLLinkElement.SetRev]
//   - [IDOMHTMLLinkElement.Target]
//   - [IDOMHTMLLinkElement.SetTarget]
//   - [IDOMHTMLLinkElement.Type]
//   - [IDOMHTMLLinkElement.SetType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLinkElement
type IDOMHTMLLinkElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	AbsoluteLinkURL() foundation.NSURL
	Charset() string
	SetCharset(value string)
	Disabled() bool
	SetDisabled(value bool)
	Href() string
	SetHref(value string)
	Hreflang() string
	SetHreflang(value string)
	Media() string
	SetMedia(value string)
	Rel() string
	SetRel(value string)
	Rev() string
	SetRev(value string)
	Target() string
	SetTarget(value string)
	Type() string
	SetType(value string)
}

// Init initializes the instance.
func (d DOMHTMLLinkElement) Init() DOMHTMLLinkElement {
	rv := objc.Send[DOMHTMLLinkElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLLinkElement) Autorelease() DOMHTMLLinkElement {
	rv := objc.Send[DOMHTMLLinkElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLLinkElement creates a new DOMHTMLLinkElement instance.
func NewDOMHTMLLinkElement() DOMHTMLLinkElement {
	class := getDOMHTMLLinkElementClass()
	rv := objc.Send[DOMHTMLLinkElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLinkElement/absoluteLinkURL
func (d DOMHTMLLinkElement) AbsoluteLinkURL() foundation.NSURL {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("absoluteLinkURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLinkElement/charset
func (d DOMHTMLLinkElement) Charset() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("charset"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLLinkElement) SetCharset(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCharset:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLinkElement/disabled
func (d DOMHTMLLinkElement) Disabled() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("disabled"))
	return rv
}
func (d DOMHTMLLinkElement) SetDisabled(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDisabled:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLinkElement/href
func (d DOMHTMLLinkElement) Href() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("href"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLLinkElement) SetHref(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHref:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLinkElement/hreflang
func (d DOMHTMLLinkElement) Hreflang() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("hreflang"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLLinkElement) SetHreflang(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHreflang:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLinkElement/media
func (d DOMHTMLLinkElement) Media() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("media"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLLinkElement) SetMedia(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMedia:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLinkElement/rel
func (d DOMHTMLLinkElement) Rel() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("rel"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLLinkElement) SetRel(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setRel:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLinkElement/rev
func (d DOMHTMLLinkElement) Rev() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("rev"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLLinkElement) SetRev(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setRev:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLinkElement/target
func (d DOMHTMLLinkElement) Target() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("target"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLLinkElement) SetTarget(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTarget:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLLinkElement/type
func (d DOMHTMLLinkElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLLinkElement) SetType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}
