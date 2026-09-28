// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLAreaElement] class.
var (
	_DOMHTMLAreaElementClass     DOMHTMLAreaElementClass
	_DOMHTMLAreaElementClassOnce sync.Once
)

func getDOMHTMLAreaElementClass() DOMHTMLAreaElementClass {
	_DOMHTMLAreaElementClassOnce.Do(func() {
		_DOMHTMLAreaElementClass = DOMHTMLAreaElementClass{class: objc.GetClass("DOMHTMLAreaElement")}
	})
	return _DOMHTMLAreaElementClass
}

// GetDOMHTMLAreaElementClass returns the class object for DOMHTMLAreaElement.
func GetDOMHTMLAreaElementClass() DOMHTMLAreaElementClass {
	return getDOMHTMLAreaElementClass()
}

type DOMHTMLAreaElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLAreaElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLAreaElementClass) Alloc() DOMHTMLAreaElement {
	rv := objc.Send[DOMHTMLAreaElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLAreaElement.AbsoluteLinkURL]
//   - [DOMHTMLAreaElement.Alt]
//   - [DOMHTMLAreaElement.SetAlt]
//   - [DOMHTMLAreaElement.Coords]
//   - [DOMHTMLAreaElement.SetCoords]
//   - [DOMHTMLAreaElement.HashName]
//   - [DOMHTMLAreaElement.Host]
//   - [DOMHTMLAreaElement.Hostname]
//   - [DOMHTMLAreaElement.Href]
//   - [DOMHTMLAreaElement.SetHref]
//   - [DOMHTMLAreaElement.NoHref]
//   - [DOMHTMLAreaElement.SetNoHref]
//   - [DOMHTMLAreaElement.Pathname]
//   - [DOMHTMLAreaElement.Port]
//   - [DOMHTMLAreaElement.Protocol]
//   - [DOMHTMLAreaElement.Search]
//   - [DOMHTMLAreaElement.Shape]
//   - [DOMHTMLAreaElement.SetShape]
//   - [DOMHTMLAreaElement.Target]
//   - [DOMHTMLAreaElement.SetTarget]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement
type DOMHTMLAreaElement struct {
	DOMHTMLElement
}

// DOMHTMLAreaElementFromID constructs a [DOMHTMLAreaElement] from an objc.ID.
func DOMHTMLAreaElementFromID(id objc.ID) DOMHTMLAreaElement {
	return DOMHTMLAreaElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLAreaElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLAreaElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLAreaElement.AbsoluteLinkURL]
//   - [IDOMHTMLAreaElement.Alt]
//   - [IDOMHTMLAreaElement.SetAlt]
//   - [IDOMHTMLAreaElement.Coords]
//   - [IDOMHTMLAreaElement.SetCoords]
//   - [IDOMHTMLAreaElement.HashName]
//   - [IDOMHTMLAreaElement.Host]
//   - [IDOMHTMLAreaElement.Hostname]
//   - [IDOMHTMLAreaElement.Href]
//   - [IDOMHTMLAreaElement.SetHref]
//   - [IDOMHTMLAreaElement.NoHref]
//   - [IDOMHTMLAreaElement.SetNoHref]
//   - [IDOMHTMLAreaElement.Pathname]
//   - [IDOMHTMLAreaElement.Port]
//   - [IDOMHTMLAreaElement.Protocol]
//   - [IDOMHTMLAreaElement.Search]
//   - [IDOMHTMLAreaElement.Shape]
//   - [IDOMHTMLAreaElement.SetShape]
//   - [IDOMHTMLAreaElement.Target]
//   - [IDOMHTMLAreaElement.SetTarget]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement
type IDOMHTMLAreaElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	AbsoluteLinkURL() foundation.NSURL
	Alt() string
	SetAlt(value string)
	Coords() string
	SetCoords(value string)
	HashName() string
	Host() string
	Hostname() string
	Href() string
	SetHref(value string)
	NoHref() bool
	SetNoHref(value bool)
	Pathname() string
	Port() string
	Protocol() string
	Search() string
	Shape() string
	SetShape(value string)
	Target() string
	SetTarget(value string)
}

// Init initializes the instance.
func (d DOMHTMLAreaElement) Init() DOMHTMLAreaElement {
	rv := objc.Send[DOMHTMLAreaElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLAreaElement) Autorelease() DOMHTMLAreaElement {
	rv := objc.Send[DOMHTMLAreaElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLAreaElement creates a new DOMHTMLAreaElement instance.
func NewDOMHTMLAreaElement() DOMHTMLAreaElement {
	class := getDOMHTMLAreaElementClass()
	rv := objc.Send[DOMHTMLAreaElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/absoluteLinkURL
func (d DOMHTMLAreaElement) AbsoluteLinkURL() foundation.NSURL {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("absoluteLinkURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/alt
func (d DOMHTMLAreaElement) Alt() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("alt"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAreaElement) SetAlt(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlt:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/coords
func (d DOMHTMLAreaElement) Coords() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("coords"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAreaElement) SetCoords(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCoords:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/hashName
func (d DOMHTMLAreaElement) HashName() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("hashName"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/host
func (d DOMHTMLAreaElement) Host() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("host"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/hostname
func (d DOMHTMLAreaElement) Hostname() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("hostname"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/href
func (d DOMHTMLAreaElement) Href() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("href"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAreaElement) SetHref(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHref:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/noHref
func (d DOMHTMLAreaElement) NoHref() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("noHref"))
	return rv
}
func (d DOMHTMLAreaElement) SetNoHref(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setNoHref:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/pathname
func (d DOMHTMLAreaElement) Pathname() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("pathname"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/port
func (d DOMHTMLAreaElement) Port() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("port"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/protocol
func (d DOMHTMLAreaElement) Protocol() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("protocol"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/search
func (d DOMHTMLAreaElement) Search() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("search"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/shape
func (d DOMHTMLAreaElement) Shape() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("shape"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAreaElement) SetShape(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setShape:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAreaElement/target
func (d DOMHTMLAreaElement) Target() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("target"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAreaElement) SetTarget(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTarget:"), objc.String(value))
}
