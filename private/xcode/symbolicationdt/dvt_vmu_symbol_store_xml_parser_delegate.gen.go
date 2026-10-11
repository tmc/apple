// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUSymbolStoreXMLParserDelegate] class.
var (
	_DvtVMUSymbolStoreXMLParserDelegateClass     DvtVMUSymbolStoreXMLParserDelegateClass
	_DvtVMUSymbolStoreXMLParserDelegateClassOnce sync.Once
)

func getDvtVMUSymbolStoreXMLParserDelegateClass() DvtVMUSymbolStoreXMLParserDelegateClass {
	_DvtVMUSymbolStoreXMLParserDelegateClassOnce.Do(func() {
		_DvtVMUSymbolStoreXMLParserDelegateClass = DvtVMUSymbolStoreXMLParserDelegateClass{class: objc.GetClass("DVT_VMUSymbolStoreXMLParserDelegate")}
	})
	return _DvtVMUSymbolStoreXMLParserDelegateClass
}

// GetDvtVMUSymbolStoreXMLParserDelegateClass returns the class object for DVT_VMUSymbolStoreXMLParserDelegate.
func GetDvtVMUSymbolStoreXMLParserDelegateClass() DvtVMUSymbolStoreXMLParserDelegateClass {
	return getDvtVMUSymbolStoreXMLParserDelegateClass()
}

type DvtVMUSymbolStoreXMLParserDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUSymbolStoreXMLParserDelegateClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUSymbolStoreXMLParserDelegateClass) Alloc() DvtVMUSymbolStoreXMLParserDelegate {
	rv := objc.SendIfResponds[DvtVMUSymbolStoreXMLParserDelegate](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUSymbolStoreXMLParserDelegate.ParserDidStartElementNamespaceURIQualifiedNameAttributes]
//   - [DvtVMUSymbolStoreXMLParserDelegate.ParserFoundCharacters]
//   - [DvtVMUSymbolStoreXMLParserDelegate.ParserDidEndElementNamespaceURIQualifiedName]
//   - [DvtVMUSymbolStoreXMLParserDelegate.ParsedResult]
//   - [DvtVMUSymbolStoreXMLParserDelegate.Hash]
//   - [DvtVMUSymbolStoreXMLParserDelegate.Superclass]
//   - [DvtVMUSymbolStoreXMLParserDelegate.Description]
//   - [DvtVMUSymbolStoreXMLParserDelegate.DebugDescription]
type DvtVMUSymbolStoreXMLParserDelegate struct {
	objectivec.Object
}

// DvtVMUSymbolStoreXMLParserDelegateFromID constructs a [DvtVMUSymbolStoreXMLParserDelegate] from an objc.ID.
func DvtVMUSymbolStoreXMLParserDelegateFromID(id objc.ID) DvtVMUSymbolStoreXMLParserDelegate {
	return DvtVMUSymbolStoreXMLParserDelegate{objectivec.Object{ID: id}}
}

// DVT_VMUSymbolStoreXMLParserDelegateFromID is an alias for [DvtVMUSymbolStoreXMLParserDelegateFromID] for cross-framework compatibility.
func DVT_VMUSymbolStoreXMLParserDelegateFromID(id objc.ID) DvtVMUSymbolStoreXMLParserDelegate {
	return DvtVMUSymbolStoreXMLParserDelegateFromID(id)
}

// Ensure DvtVMUSymbolStoreXMLParserDelegate implements IDvtVMUSymbolStoreXMLParserDelegate.
var _ IDvtVMUSymbolStoreXMLParserDelegate = DvtVMUSymbolStoreXMLParserDelegate{}

// An interface definition for the [DvtVMUSymbolStoreXMLParserDelegate] class.
//
// # Methods
//
//   - [IDvtVMUSymbolStoreXMLParserDelegate.ParserDidStartElementNamespaceURIQualifiedNameAttributes]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.ParserFoundCharacters]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.ParserDidEndElementNamespaceURIQualifiedName]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.ParsedResult]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.Hash]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.Superclass]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.Description]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.DebugDescription]
type IDvtVMUSymbolStoreXMLParserDelegate interface {
	objectivec.IObject

	// Topic: Methods

	ParserDidStartElementNamespaceURIQualifiedNameAttributes(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject, attributes objectivec.IObject)
	ParserFoundCharacters(parser objectivec.IObject, characters objectivec.IObject)
	ParserDidEndElementNamespaceURIQualifiedName(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject)
	ParsedResult() string
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (d DvtVMUSymbolStoreXMLParserDelegate) Init() DvtVMUSymbolStoreXMLParserDelegate {
	rv := objc.SendIfResponds[DvtVMUSymbolStoreXMLParserDelegate](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUSymbolStoreXMLParserDelegate) Autorelease() DvtVMUSymbolStoreXMLParserDelegate {
	rv := objc.SendIfResponds[DvtVMUSymbolStoreXMLParserDelegate](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUSymbolStoreXMLParserDelegate creates a new DvtVMUSymbolStoreXMLParserDelegate instance.
func NewDvtVMUSymbolStoreXMLParserDelegate() DvtVMUSymbolStoreXMLParserDelegate {
	class := getDvtVMUSymbolStoreXMLParserDelegateClass()
	rv := objc.SendIfResponds[DvtVMUSymbolStoreXMLParserDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMUSymbolStoreXMLParserDelegate) ParserDidStartElementNamespaceURIQualifiedNameAttributes(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject, attributes objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parser:didStartElement:namespaceURI:qualifiedName:attributes:"), parser, element, uri, name, attributes)
}
func (d DvtVMUSymbolStoreXMLParserDelegate) ParserFoundCharacters(parser objectivec.IObject, characters objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parser:foundCharacters:"), parser, characters)
}
func (d DvtVMUSymbolStoreXMLParserDelegate) ParserDidEndElementNamespaceURIQualifiedName(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parser:didEndElement:namespaceURI:qualifiedName:"), parser, element, uri, name)
}

func (d DvtVMUSymbolStoreXMLParserDelegate) ParsedResult() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parsedResult"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUSymbolStoreXMLParserDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DvtVMUSymbolStoreXMLParserDelegate) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](d.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (d DvtVMUSymbolStoreXMLParserDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUSymbolStoreXMLParserDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
