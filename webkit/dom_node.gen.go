// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMNode] class.
var (
	_DOMNodeClass     DOMNodeClass
	_DOMNodeClassOnce sync.Once
)

func getDOMNodeClass() DOMNodeClass {
	_DOMNodeClassOnce.Do(func() {
		_DOMNodeClass = DOMNodeClass{class: objc.GetClass("DOMNode")}
	})
	return _DOMNodeClass
}

// GetDOMNodeClass returns the class object for DOMNode.
func GetDOMNodeClass() DOMNodeClass {
	return getDOMNodeClass()
}

type DOMNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMNodeClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMNodeClass) Alloc() DOMNode {
	rv := objc.Send[DOMNode](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMNode.Attributes]
//   - [DOMNode.BaseURI]
//   - [DOMNode.ChildNodes]
//   - [DOMNode.FirstChild]
//   - [DOMNode.IsContentEditable]
//   - [DOMNode.LastChild]
//   - [DOMNode.LocalName]
//   - [DOMNode.NamespaceURI]
//   - [DOMNode.NextSibling]
//   - [DOMNode.NodeName]
//   - [DOMNode.NodeType]
//   - [DOMNode.NodeValue]
//   - [DOMNode.SetNodeValue]
//   - [DOMNode.OwnerDocument]
//   - [DOMNode.ParentNode]
//   - [DOMNode.ParentElement]
//   - [DOMNode.Prefix]
//   - [DOMNode.SetPrefix]
//   - [DOMNode.PreviousSibling]
//   - [DOMNode.TextContent]
//   - [DOMNode.SetTextContent]
//   - [DOMNode.WebArchive]: A web archive of the content of the node and its children.
//
// # Instance Methods
//
//   - [DOMNode.BoundingBox]: Returns a rectangle that bounds the onscreen rendering of the node.
//   - [DOMNode.LineBoxRects]: Returns the rectangles that bound each line of text in the node.
//
// See: https://developer.apple.com/documentation/WebKit/DOMNode
type DOMNode struct {
	DOMObject
}

// DOMNodeFromID constructs a [DOMNode] from an objc.ID.
func DOMNodeFromID(id objc.ID) DOMNode {
	return DOMNode{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMNode adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMNode] class.
//
// # Instance Properties
//
//   - [IDOMNode.Attributes]
//   - [IDOMNode.BaseURI]
//   - [IDOMNode.ChildNodes]
//   - [IDOMNode.FirstChild]
//   - [IDOMNode.IsContentEditable]
//   - [IDOMNode.LastChild]
//   - [IDOMNode.LocalName]
//   - [IDOMNode.NamespaceURI]
//   - [IDOMNode.NextSibling]
//   - [IDOMNode.NodeName]
//   - [IDOMNode.NodeType]
//   - [IDOMNode.NodeValue]
//   - [IDOMNode.SetNodeValue]
//   - [IDOMNode.OwnerDocument]
//   - [IDOMNode.ParentNode]
//   - [IDOMNode.ParentElement]
//   - [IDOMNode.Prefix]
//   - [IDOMNode.SetPrefix]
//   - [IDOMNode.PreviousSibling]
//   - [IDOMNode.TextContent]
//   - [IDOMNode.SetTextContent]
//   - [IDOMNode.WebArchive]: A web archive of the content of the node and its children.
//
// # Instance Methods
//
//   - [IDOMNode.BoundingBox]: Returns a rectangle that bounds the onscreen rendering of the node.
//   - [IDOMNode.LineBoxRects]: Returns the rectangles that bound each line of text in the node.
//
// See: https://developer.apple.com/documentation/WebKit/DOMNode
type IDOMNode interface {
	IDOMObject

	// Topic: Instance Properties

	Attributes() IDOMNamedNodeMap
	BaseURI() string
	ChildNodes() IDOMNodeList
	FirstChild() IDOMNode
	IsContentEditable() bool
	LastChild() IDOMNode
	LocalName() string
	NamespaceURI() string
	NextSibling() IDOMNode
	NodeName() string
	NodeType() uint16
	NodeValue() string
	SetNodeValue(value string)
	OwnerDocument() IDOMDocument
	ParentNode() IDOMNode
	ParentElement() IDOMElement
	Prefix() string
	SetPrefix(value string)
	PreviousSibling() IDOMNode
	TextContent() string
	SetTextContent(value string)
	// A web archive of the content of the node and its children.
	WebArchive() IWebArchive

	// Topic: Instance Methods

	// Returns a rectangle that bounds the onscreen rendering of the node.
	BoundingBox() corefoundation.CGRect
	// Returns the rectangles that bound each line of text in the node.
	LineBoxRects() foundation.INSArray
}

// Init initializes the instance.
func (d DOMNode) Init() DOMNode {
	rv := objc.Send[DOMNode](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMNode) Autorelease() DOMNode {
	rv := objc.Send[DOMNode](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMNode creates a new DOMNode instance.
func NewDOMNode() DOMNode {
	class := getDOMNodeClass()
	rv := objc.Send[DOMNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Returns a rectangle that bounds the onscreen rendering of the node.
//
// # Return Value
//
// The rectangle that represents the bounding box of the onscreen rendering of
// the node.
//
// See: https://developer.apple.com/documentation/WebKit/DOMNode/boundingBox()
func (d DOMNode) BoundingBox() corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](d.ID, objc.Sel("boundingBox"))
	return corefoundation.CGRect(rv)
}

// Returns the rectangles that bound each line of text in the node.
//
// # Return Value
//
// An array of rectangles, in which each rectangle represents the bounding box
// of a line of text in the node.
//
// See: https://developer.apple.com/documentation/WebKit/DOMNode/lineBoxRects()
func (d DOMNode) LineBoxRects() foundation.INSArray {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("lineBoxRects"))
	return foundation.NSArrayFromID(rv)
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/attributes
func (d DOMNode) Attributes() IDOMNamedNodeMap {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("attributes"))
	return DOMNamedNodeMapFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/baseURI
func (d DOMNode) BaseURI() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("baseURI"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/childNodes
func (d DOMNode) ChildNodes() IDOMNodeList {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("childNodes"))
	return DOMNodeListFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/firstChild
func (d DOMNode) FirstChild() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("firstChild"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/isContentEditable
func (d DOMNode) IsContentEditable() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("isContentEditable"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/lastChild
func (d DOMNode) LastChild() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("lastChild"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/localName
func (d DOMNode) LocalName() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("localName"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/namespaceURI
func (d DOMNode) NamespaceURI() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("namespaceURI"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/nextSibling
func (d DOMNode) NextSibling() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("nextSibling"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/nodeName
func (d DOMNode) NodeName() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("nodeName"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/nodeType
func (d DOMNode) NodeType() uint16 {
	rv := objc.Send[uint16](d.ID, objc.Sel("nodeType"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/nodeValue
func (d DOMNode) NodeValue() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("nodeValue"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMNode) SetNodeValue(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setNodeValue:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/ownerDocument
func (d DOMNode) OwnerDocument() IDOMDocument {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("ownerDocument"))
	return DOMDocumentFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/parent
func (d DOMNode) ParentNode() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("parentNode"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/parentElement
func (d DOMNode) ParentElement() IDOMElement {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("parentElement"))
	return DOMElementFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/prefix
func (d DOMNode) Prefix() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("prefix"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMNode) SetPrefix(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPrefix:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/previousSibling
func (d DOMNode) PreviousSibling() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("previousSibling"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNode/textContent
func (d DOMNode) TextContent() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("textContent"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMNode) SetTextContent(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTextContent:"), objc.String(value))
}

// A web archive of the content of the node and its children.
//
// See: https://developer.apple.com/documentation/WebKit/DOMNode/webArchive
func (d DOMNode) WebArchive() IWebArchive {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("webArchive"))
	return WebArchiveFromID(objc.ID(rv))
}

// Protocol methods for DOMEventTarget
