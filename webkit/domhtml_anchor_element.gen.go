// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLAnchorElement] class.
var (
	_DOMHTMLAnchorElementClass     DOMHTMLAnchorElementClass
	_DOMHTMLAnchorElementClassOnce sync.Once
)

func getDOMHTMLAnchorElementClass() DOMHTMLAnchorElementClass {
	_DOMHTMLAnchorElementClassOnce.Do(func() {
		_DOMHTMLAnchorElementClass = DOMHTMLAnchorElementClass{class: objc.GetClass("DOMHTMLAnchorElement")}
	})
	return _DOMHTMLAnchorElementClass
}

// GetDOMHTMLAnchorElementClass returns the class object for DOMHTMLAnchorElement.
func GetDOMHTMLAnchorElementClass() DOMHTMLAnchorElementClass {
	return getDOMHTMLAnchorElementClass()
}

type DOMHTMLAnchorElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLAnchorElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLAnchorElementClass) Alloc() DOMHTMLAnchorElement {
	rv := objc.Send[DOMHTMLAnchorElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLAnchorElement.AbsoluteLinkURL]
//   - [DOMHTMLAnchorElement.Charset]
//   - [DOMHTMLAnchorElement.SetCharset]
//   - [DOMHTMLAnchorElement.Coords]
//   - [DOMHTMLAnchorElement.SetCoords]
//   - [DOMHTMLAnchorElement.HashName]
//   - [DOMHTMLAnchorElement.Host]
//   - [DOMHTMLAnchorElement.Hostname]
//   - [DOMHTMLAnchorElement.Href]
//   - [DOMHTMLAnchorElement.SetHref]
//   - [DOMHTMLAnchorElement.Hreflang]
//   - [DOMHTMLAnchorElement.SetHreflang]
//   - [DOMHTMLAnchorElement.Name]
//   - [DOMHTMLAnchorElement.SetName]
//   - [DOMHTMLAnchorElement.Pathname]
//   - [DOMHTMLAnchorElement.Port]
//   - [DOMHTMLAnchorElement.Protocol]
//   - [DOMHTMLAnchorElement.Rel]
//   - [DOMHTMLAnchorElement.SetRel]
//   - [DOMHTMLAnchorElement.Rev]
//   - [DOMHTMLAnchorElement.SetRev]
//   - [DOMHTMLAnchorElement.Search]
//   - [DOMHTMLAnchorElement.Shape]
//   - [DOMHTMLAnchorElement.SetShape]
//   - [DOMHTMLAnchorElement.Target]
//   - [DOMHTMLAnchorElement.SetTarget]
//   - [DOMHTMLAnchorElement.Text]
//   - [DOMHTMLAnchorElement.Type]
//   - [DOMHTMLAnchorElement.SetType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement
type DOMHTMLAnchorElement struct {
	DOMHTMLElement
}

// DOMHTMLAnchorElementFromID constructs a [DOMHTMLAnchorElement] from an objc.ID.
func DOMHTMLAnchorElementFromID(id objc.ID) DOMHTMLAnchorElement {
	return DOMHTMLAnchorElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLAnchorElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLAnchorElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLAnchorElement.AbsoluteLinkURL]
//   - [IDOMHTMLAnchorElement.Charset]
//   - [IDOMHTMLAnchorElement.SetCharset]
//   - [IDOMHTMLAnchorElement.Coords]
//   - [IDOMHTMLAnchorElement.SetCoords]
//   - [IDOMHTMLAnchorElement.HashName]
//   - [IDOMHTMLAnchorElement.Host]
//   - [IDOMHTMLAnchorElement.Hostname]
//   - [IDOMHTMLAnchorElement.Href]
//   - [IDOMHTMLAnchorElement.SetHref]
//   - [IDOMHTMLAnchorElement.Hreflang]
//   - [IDOMHTMLAnchorElement.SetHreflang]
//   - [IDOMHTMLAnchorElement.Name]
//   - [IDOMHTMLAnchorElement.SetName]
//   - [IDOMHTMLAnchorElement.Pathname]
//   - [IDOMHTMLAnchorElement.Port]
//   - [IDOMHTMLAnchorElement.Protocol]
//   - [IDOMHTMLAnchorElement.Rel]
//   - [IDOMHTMLAnchorElement.SetRel]
//   - [IDOMHTMLAnchorElement.Rev]
//   - [IDOMHTMLAnchorElement.SetRev]
//   - [IDOMHTMLAnchorElement.Search]
//   - [IDOMHTMLAnchorElement.Shape]
//   - [IDOMHTMLAnchorElement.SetShape]
//   - [IDOMHTMLAnchorElement.Target]
//   - [IDOMHTMLAnchorElement.SetTarget]
//   - [IDOMHTMLAnchorElement.Text]
//   - [IDOMHTMLAnchorElement.Type]
//   - [IDOMHTMLAnchorElement.SetType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement
type IDOMHTMLAnchorElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	AbsoluteLinkURL() foundation.NSURL
	Charset() string
	SetCharset(value string)
	Coords() string
	SetCoords(value string)
	HashName() string
	Host() string
	Hostname() string
	Href() string
	SetHref(value string)
	Hreflang() string
	SetHreflang(value string)
	Name() string
	SetName(value string)
	Pathname() string
	Port() string
	Protocol() string
	Rel() string
	SetRel(value string)
	Rev() string
	SetRev(value string)
	Search() string
	Shape() string
	SetShape(value string)
	Target() string
	SetTarget(value string)
	Text() string
	Type() string
	SetType(value string)
}

// Init initializes the instance.
func (d DOMHTMLAnchorElement) Init() DOMHTMLAnchorElement {
	rv := objc.Send[DOMHTMLAnchorElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLAnchorElement) Autorelease() DOMHTMLAnchorElement {
	rv := objc.Send[DOMHTMLAnchorElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLAnchorElement creates a new DOMHTMLAnchorElement instance.
func NewDOMHTMLAnchorElement() DOMHTMLAnchorElement {
	class := getDOMHTMLAnchorElementClass()
	rv := objc.Send[DOMHTMLAnchorElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/absoluteLinkURL
func (d DOMHTMLAnchorElement) AbsoluteLinkURL() foundation.NSURL {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("absoluteLinkURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/charset
func (d DOMHTMLAnchorElement) Charset() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("charset"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAnchorElement) SetCharset(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCharset:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/coords
func (d DOMHTMLAnchorElement) Coords() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("coords"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAnchorElement) SetCoords(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCoords:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/hashName
func (d DOMHTMLAnchorElement) HashName() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("hashName"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/host
func (d DOMHTMLAnchorElement) Host() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("host"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/hostname
func (d DOMHTMLAnchorElement) Hostname() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("hostname"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/href
func (d DOMHTMLAnchorElement) Href() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("href"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAnchorElement) SetHref(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHref:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/hreflang
func (d DOMHTMLAnchorElement) Hreflang() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("hreflang"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAnchorElement) SetHreflang(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHreflang:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/name
func (d DOMHTMLAnchorElement) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAnchorElement) SetName(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/pathname
func (d DOMHTMLAnchorElement) Pathname() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("pathname"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/port
func (d DOMHTMLAnchorElement) Port() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("port"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/protocol
func (d DOMHTMLAnchorElement) Protocol() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("protocol"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/rel
func (d DOMHTMLAnchorElement) Rel() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("rel"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAnchorElement) SetRel(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setRel:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/rev
func (d DOMHTMLAnchorElement) Rev() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("rev"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAnchorElement) SetRev(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setRev:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/search
func (d DOMHTMLAnchorElement) Search() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("search"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/shape
func (d DOMHTMLAnchorElement) Shape() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("shape"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAnchorElement) SetShape(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setShape:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/target
func (d DOMHTMLAnchorElement) Target() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("target"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAnchorElement) SetTarget(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTarget:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/text
func (d DOMHTMLAnchorElement) Text() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("text"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLAnchorElement/type
func (d DOMHTMLAnchorElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLAnchorElement) SetType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}
