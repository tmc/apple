// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMDocument] class.
var (
	_DOMDocumentClass     DOMDocumentClass
	_DOMDocumentClassOnce sync.Once
)

func getDOMDocumentClass() DOMDocumentClass {
	_DOMDocumentClassOnce.Do(func() {
		_DOMDocumentClass = DOMDocumentClass{class: objc.GetClass("DOMDocument")}
	})
	return _DOMDocumentClass
}

// GetDOMDocumentClass returns the class object for DOMDocument.
func GetDOMDocumentClass() DOMDocumentClass {
	return getDOMDocumentClass()
}

type DOMDocumentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMDocumentClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMDocumentClass) Alloc() DOMDocument {
	rv := objc.Send[DOMDocument](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMDocument.ActiveElement]
//   - [DOMDocument.Anchors]
//   - [DOMDocument.Applets]
//   - [DOMDocument.Body]
//   - [DOMDocument.SetBody]
//   - [DOMDocument.CharacterSet]
//   - [DOMDocument.Charset]
//   - [DOMDocument.SetCharset]
//   - [DOMDocument.Cookie]
//   - [DOMDocument.SetCookie]
//   - [DOMDocument.DefaultCharset]
//   - [DOMDocument.DefaultView]
//   - [DOMDocument.Doctype]
//   - [DOMDocument.DocumentElement]
//   - [DOMDocument.DocumentURI]
//   - [DOMDocument.SetDocumentURI]
//   - [DOMDocument.Domain]
//   - [DOMDocument.Forms]
//   - [DOMDocument.Images]
//   - [DOMDocument.Implementation]
//   - [DOMDocument.InputEncoding]
//   - [DOMDocument.LastModified]
//   - [DOMDocument.Links]
//   - [DOMDocument.PreferredStylesheetSet]
//   - [DOMDocument.ReadyState]
//   - [DOMDocument.Referrer]
//   - [DOMDocument.SelectedStylesheetSet]
//   - [DOMDocument.SetSelectedStylesheetSet]
//   - [DOMDocument.StyleSheets]
//   - [DOMDocument.Title]
//   - [DOMDocument.SetTitle]
//   - [DOMDocument.URL]
//   - [DOMDocument.WebFrame]: The web frame associated with the DOM document.
//   - [DOMDocument.XmlEncoding]
//   - [DOMDocument.XmlStandalone]
//   - [DOMDocument.SetXmlStandalone]
//   - [DOMDocument.XmlVersion]
//   - [DOMDocument.SetXmlVersion]
//
// # Instance Methods
//
//   - [DOMDocument.URLWithAttributeString]: Constructs a URL given an attribute string.
//
// See: https://developer.apple.com/documentation/WebKit/DOMDocument
type DOMDocument struct {
	DOMNode
}

// DOMDocumentFromID constructs a [DOMDocument] from an objc.ID.
func DOMDocumentFromID(id objc.ID) DOMDocument {
	return DOMDocument{DOMNode: DOMNodeFromID(id)}
}

// NOTE: DOMDocument adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMDocument] class.
//
// # Instance Properties
//
//   - [IDOMDocument.ActiveElement]
//   - [IDOMDocument.Anchors]
//   - [IDOMDocument.Applets]
//   - [IDOMDocument.Body]
//   - [IDOMDocument.SetBody]
//   - [IDOMDocument.CharacterSet]
//   - [IDOMDocument.Charset]
//   - [IDOMDocument.SetCharset]
//   - [IDOMDocument.Cookie]
//   - [IDOMDocument.SetCookie]
//   - [IDOMDocument.DefaultCharset]
//   - [IDOMDocument.DefaultView]
//   - [IDOMDocument.Doctype]
//   - [IDOMDocument.DocumentElement]
//   - [IDOMDocument.DocumentURI]
//   - [IDOMDocument.SetDocumentURI]
//   - [IDOMDocument.Domain]
//   - [IDOMDocument.Forms]
//   - [IDOMDocument.Images]
//   - [IDOMDocument.Implementation]
//   - [IDOMDocument.InputEncoding]
//   - [IDOMDocument.LastModified]
//   - [IDOMDocument.Links]
//   - [IDOMDocument.PreferredStylesheetSet]
//   - [IDOMDocument.ReadyState]
//   - [IDOMDocument.Referrer]
//   - [IDOMDocument.SelectedStylesheetSet]
//   - [IDOMDocument.SetSelectedStylesheetSet]
//   - [IDOMDocument.StyleSheets]
//   - [IDOMDocument.Title]
//   - [IDOMDocument.SetTitle]
//   - [IDOMDocument.URL]
//   - [IDOMDocument.WebFrame]: The web frame associated with the DOM document.
//   - [IDOMDocument.XmlEncoding]
//   - [IDOMDocument.XmlStandalone]
//   - [IDOMDocument.SetXmlStandalone]
//   - [IDOMDocument.XmlVersion]
//   - [IDOMDocument.SetXmlVersion]
//
// # Instance Methods
//
//   - [IDOMDocument.URLWithAttributeString]: Constructs a URL given an attribute string.
//
// See: https://developer.apple.com/documentation/WebKit/DOMDocument
type IDOMDocument interface {
	IDOMNode

	// Topic: Instance Properties

	ActiveElement() IDOMElement
	Anchors() IDOMHTMLCollection
	Applets() IDOMHTMLCollection
	Body() IDOMHTMLElement
	SetBody(value IDOMHTMLElement)
	CharacterSet() string
	Charset() string
	SetCharset(value string)
	Cookie() string
	SetCookie(value string)
	DefaultCharset() string
	DefaultView() IDOMAbstractView
	Doctype() IDOMDocumentType
	DocumentElement() IDOMElement
	DocumentURI() string
	SetDocumentURI(value string)
	Domain() string
	Forms() IDOMHTMLCollection
	Images() IDOMHTMLCollection
	Implementation() IDOMImplementation
	InputEncoding() string
	LastModified() string
	Links() IDOMHTMLCollection
	PreferredStylesheetSet() string
	ReadyState() string
	Referrer() string
	SelectedStylesheetSet() string
	SetSelectedStylesheetSet(value string)
	StyleSheets() IDOMStyleSheetList
	Title() string
	SetTitle(value string)
	URL() string
	// The web frame associated with the DOM document.
	WebFrame() IWebFrame
	XmlEncoding() string
	XmlStandalone() bool
	SetXmlStandalone(value bool)
	XmlVersion() string
	SetXmlVersion(value string)

	// Topic: Instance Methods

	// Constructs a URL given an attribute string.
	URLWithAttributeString(string_ string) foundation.NSURL
}

// Init initializes the instance.
func (d DOMDocument) Init() DOMDocument {
	rv := objc.Send[DOMDocument](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMDocument) Autorelease() DOMDocument {
	rv := objc.Send[DOMDocument](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMDocument creates a new DOMDocument instance.
func NewDOMDocument() DOMDocument {
	class := getDOMDocumentClass()
	rv := objc.Send[DOMDocument](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Constructs a URL given an attribute string.
//
// string: The HTML attribute string to convert.
//
// # Return Value
//
// An [NSURL] object containing an absolute URL derived from the specified
// attribute string.
//
// # Discussion
//
// This method constructs a URL given the string value of an element
// attribute. Examples include the `href` attribute of a
// [DOMHTMLAnchorElement] object, or the `src` attribute of a
// [DOMHTMLImageElement] object. This method only applies to attributes that
// refer to URLs.
//
// This method is similar to [init(string:)] in the [NSURL] class, except that
// `URLWithAttributeString:` handles relative URLs automatically based on the
// current document’s location.
//
// See: https://developer.apple.com/documentation/WebKit/DOMDocument/url(withAttributeString:)
//
// [init(string:)]: https://developer.apple.com/documentation/Foundation/NSURL/init(string:)
func (d DOMDocument) URLWithAttributeString(string_ string) foundation.NSURL {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("URLWithAttributeString:"), objc.String(string_))
	return foundation.NSURLFromID(rv)
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/activeElement
func (d DOMDocument) ActiveElement() IDOMElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("activeElement"))
	return DOMElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/anchors
func (d DOMDocument) Anchors() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("anchors"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/applets
func (d DOMDocument) Applets() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("applets"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/body
func (d DOMDocument) Body() IDOMHTMLElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("body"))
	return DOMHTMLElementFromID(objc.ID(rv))
}
func (d DOMDocument) SetBody(value IDOMHTMLElement) {
	objc.Send[struct{}](d.ID, objc.Sel("setBody:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/characterSet
func (d DOMDocument) CharacterSet() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("characterSet"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/charset
func (d DOMDocument) Charset() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("charset"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMDocument) SetCharset(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCharset:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/cookie
func (d DOMDocument) Cookie() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cookie"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMDocument) SetCookie(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCookie:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/defaultCharset
func (d DOMDocument) DefaultCharset() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("defaultCharset"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/defaultView
func (d DOMDocument) DefaultView() IDOMAbstractView {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("defaultView"))
	return DOMAbstractViewFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/doctype
func (d DOMDocument) Doctype() IDOMDocumentType {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("doctype"))
	return DOMDocumentTypeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/documentElement
func (d DOMDocument) DocumentElement() IDOMElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("documentElement"))
	return DOMElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/documentURI
func (d DOMDocument) DocumentURI() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("documentURI"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMDocument) SetDocumentURI(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setDocumentURI:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/domain
func (d DOMDocument) Domain() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("domain"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/forms
func (d DOMDocument) Forms() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("forms"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/images
func (d DOMDocument) Images() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("images"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/implementation
func (d DOMDocument) Implementation() IDOMImplementation {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("implementation"))
	return DOMImplementationFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/inputEncoding
func (d DOMDocument) InputEncoding() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("inputEncoding"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/lastModified
func (d DOMDocument) LastModified() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("lastModified"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/links
func (d DOMDocument) Links() IDOMHTMLCollection {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("links"))
	return DOMHTMLCollectionFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/preferredStylesheetSet
func (d DOMDocument) PreferredStylesheetSet() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("preferredStylesheetSet"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/readyState
func (d DOMDocument) ReadyState() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("readyState"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/referrer
func (d DOMDocument) Referrer() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("referrer"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/selectedStylesheetSet
func (d DOMDocument) SelectedStylesheetSet() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("selectedStylesheetSet"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMDocument) SetSelectedStylesheetSet(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSelectedStylesheetSet:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/styleSheets
func (d DOMDocument) StyleSheets() IDOMStyleSheetList {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("styleSheets"))
	return DOMStyleSheetListFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/title
func (d DOMDocument) Title() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("title"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMDocument) SetTitle(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTitle:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/url
func (d DOMDocument) URL() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("URL"))
	return foundation.NSStringFromID(rv).String()
}

// The web frame associated with the DOM document.
//
// See: https://developer.apple.com/documentation/WebKit/DOMDocument/webFrame
func (d DOMDocument) WebFrame() IWebFrame {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("webFrame"))
	return WebFrameFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/xmlEncoding
func (d DOMDocument) XmlEncoding() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("xmlEncoding"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/xmlStandalone
func (d DOMDocument) XmlStandalone() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("xmlStandalone"))
	return rv
}
func (d DOMDocument) SetXmlStandalone(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setXmlStandalone:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocument/xmlVersion
func (d DOMDocument) XmlVersion() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("xmlVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMDocument) SetXmlVersion(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setXmlVersion:"), objc.String(value))
}
