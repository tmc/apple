// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLDocument] class.
var (
	_DOMHTMLDocumentClass     DOMHTMLDocumentClass
	_DOMHTMLDocumentClassOnce sync.Once
)

func getDOMHTMLDocumentClass() DOMHTMLDocumentClass {
	_DOMHTMLDocumentClassOnce.Do(func() {
		_DOMHTMLDocumentClass = DOMHTMLDocumentClass{class: objc.GetClass("DOMHTMLDocument")}
	})
	return _DOMHTMLDocumentClass
}

// GetDOMHTMLDocumentClass returns the class object for DOMHTMLDocument.
func GetDOMHTMLDocumentClass() DOMHTMLDocumentClass {
	return getDOMHTMLDocumentClass()
}

type DOMHTMLDocumentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLDocumentClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLDocumentClass) Alloc() DOMHTMLDocument {
	rv := objc.Send[DOMHTMLDocument](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLDocument.AlinkColor]
//   - [DOMHTMLDocument.SetAlinkColor]
//   - [DOMHTMLDocument.BgColor]
//   - [DOMHTMLDocument.SetBgColor]
//   - [DOMHTMLDocument.CompatMode]
//   - [DOMHTMLDocument.DesignMode]
//   - [DOMHTMLDocument.SetDesignMode]
//   - [DOMHTMLDocument.Dir]
//   - [DOMHTMLDocument.SetDir]
//   - [DOMHTMLDocument.Embeds]
//   - [DOMHTMLDocument.FgColor]
//   - [DOMHTMLDocument.SetFgColor]
//   - [DOMHTMLDocument.Height]
//   - [DOMHTMLDocument.LinkColor]
//   - [DOMHTMLDocument.SetLinkColor]
//   - [DOMHTMLDocument.Plugins]
//   - [DOMHTMLDocument.Scripts]
//   - [DOMHTMLDocument.VlinkColor]
//   - [DOMHTMLDocument.SetVlinkColor]
//   - [DOMHTMLDocument.Width]
//
// # Instance Methods
//
//   - [DOMHTMLDocument.CreateDocumentFragmentWithMarkupStringBaseURL]: Creates a document fragment containing the given HTML markup.
//   - [DOMHTMLDocument.CreateDocumentFragmentWithText]: Creates a document fragment containing the given text.
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument
type DOMHTMLDocument struct {
	DOMDocument
}

// DOMHTMLDocumentFromID constructs a [DOMHTMLDocument] from an objc.ID.
func DOMHTMLDocumentFromID(id objc.ID) DOMHTMLDocument {
	return DOMHTMLDocument{DOMDocument: DOMDocumentFromID(id)}
}

// NOTE: DOMHTMLDocument adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLDocument] class.
//
// # Instance Properties
//
//   - [IDOMHTMLDocument.AlinkColor]
//   - [IDOMHTMLDocument.SetAlinkColor]
//   - [IDOMHTMLDocument.BgColor]
//   - [IDOMHTMLDocument.SetBgColor]
//   - [IDOMHTMLDocument.CompatMode]
//   - [IDOMHTMLDocument.DesignMode]
//   - [IDOMHTMLDocument.SetDesignMode]
//   - [IDOMHTMLDocument.Dir]
//   - [IDOMHTMLDocument.SetDir]
//   - [IDOMHTMLDocument.Embeds]
//   - [IDOMHTMLDocument.FgColor]
//   - [IDOMHTMLDocument.SetFgColor]
//   - [IDOMHTMLDocument.Height]
//   - [IDOMHTMLDocument.LinkColor]
//   - [IDOMHTMLDocument.SetLinkColor]
//   - [IDOMHTMLDocument.Plugins]
//   - [IDOMHTMLDocument.Scripts]
//   - [IDOMHTMLDocument.VlinkColor]
//   - [IDOMHTMLDocument.SetVlinkColor]
//   - [IDOMHTMLDocument.Width]
//
// # Instance Methods
//
//   - [IDOMHTMLDocument.CreateDocumentFragmentWithMarkupStringBaseURL]: Creates a document fragment containing the given HTML markup.
//   - [IDOMHTMLDocument.CreateDocumentFragmentWithText]: Creates a document fragment containing the given text.
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument
type IDOMHTMLDocument interface {
	IDOMDocument

	// Topic: Instance Properties

	AlinkColor() string
	SetAlinkColor(value string)
	BgColor() string
	SetBgColor(value string)
	CompatMode() string
	DesignMode() string
	SetDesignMode(value string)
	Dir() string
	SetDir(value string)
	Embeds() IDOMHTMLCollection
	FgColor() string
	SetFgColor(value string)
	Height() int32
	LinkColor() string
	SetLinkColor(value string)
	Plugins() IDOMHTMLCollection
	Scripts() IDOMHTMLCollection
	VlinkColor() string
	SetVlinkColor(value string)
	Width() int32

	// Topic: Instance Methods

	// Creates a document fragment containing the given HTML markup.
	CreateDocumentFragmentWithMarkupStringBaseURL(markupString string, baseURL foundation.NSURL) IDOMDocumentFragment
	// Creates a document fragment containing the given text.
	CreateDocumentFragmentWithText(text string) IDOMDocumentFragment
}

// Init initializes the instance.
func (d DOMHTMLDocument) Init() DOMHTMLDocument {
	rv := objc.Send[DOMHTMLDocument](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLDocument) Autorelease() DOMHTMLDocument {
	rv := objc.Send[DOMHTMLDocument](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLDocument creates a new DOMHTMLDocument instance.
func NewDOMHTMLDocument() DOMHTMLDocument {
	class := getDOMHTMLDocumentClass()
	rv := objc.Send[DOMHTMLDocument](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Creates a document fragment containing the given HTML markup.
//
// markupString: The HTML content to parse into a DOM tree.
//
// baseURL: The URI from which the content originated. Used for interpreting relative
// URLs.
//
// # Return Value
//
// A [DOMDocumentFragment] derived from the original markup string.
//
// # Discussion
//
// This is a convenience method for the `createDocumentFragment` method in
// [DOMDocument]. It creates a fragment that has the HTML markup parsed into
// child nodes of the fragment using the `baseURL` to resolve any relative
// paths for images or other resources.
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/createDocumentFragment(withMarkupString:baseURL:)
func (d DOMHTMLDocument) CreateDocumentFragmentWithMarkupStringBaseURL(markupString string, baseURL foundation.NSURL) IDOMDocumentFragment {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("createDocumentFragmentWithMarkupString:baseURL:"), objc.String(markupString), baseURL)
	return DOMDocumentFragmentFromID(rv)
}

// Creates a document fragment containing the given text.
//
// text: The text to convert.
//
// # Return Value
//
// A [DOMDocumentFragment] object derived from the source text.
//
// # Discussion
//
// This is a convenience method for the `createDocumentFragment` method in
// [DOMDocument]. This method creates a fragment that contains the supplied
// plain text.
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/createDocumentFragment(withText:)
func (d DOMHTMLDocument) CreateDocumentFragmentWithText(text string) IDOMDocumentFragment {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("createDocumentFragmentWithText:"), objc.String(text))
	return DOMDocumentFragmentFromID(rv)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/alinkColor
func (d DOMHTMLDocument) AlinkColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("alinkColor"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLDocument) SetAlinkColor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAlinkColor:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/bgColor
func (d DOMHTMLDocument) BgColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("bgColor"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLDocument) SetBgColor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBgColor:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/compatMode
func (d DOMHTMLDocument) CompatMode() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("compatMode"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/designMode
func (d DOMHTMLDocument) DesignMode() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("designMode"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLDocument) SetDesignMode(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setDesignMode:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/dir
func (d DOMHTMLDocument) Dir() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("dir"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLDocument) SetDir(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setDir:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/embeds
func (d DOMHTMLDocument) Embeds() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("embeds"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/fgColor
func (d DOMHTMLDocument) FgColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("fgColor"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLDocument) SetFgColor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFgColor:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/height
func (d DOMHTMLDocument) Height() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("height"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/linkColor
func (d DOMHTMLDocument) LinkColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("linkColor"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLDocument) SetLinkColor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLinkColor:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/plugins
func (d DOMHTMLDocument) Plugins() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("plugins"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/scripts
func (d DOMHTMLDocument) Scripts() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("scripts"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/vlinkColor
func (d DOMHTMLDocument) VlinkColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("vlinkColor"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLDocument) SetVlinkColor(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setVlinkColor:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLDocument/width
func (d DOMHTMLDocument) Width() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("width"))
	return rv
}
