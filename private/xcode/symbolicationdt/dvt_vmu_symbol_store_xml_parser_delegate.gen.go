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
//   - [DvtVMUSymbolStoreXMLParserDelegate.ParsedResult]
//   - [DvtVMUSymbolStoreXMLParserDelegate.ParserDidEndElementNamespaceURIQualifiedName]
//   - [DvtVMUSymbolStoreXMLParserDelegate.ParserDidStartElementNamespaceURIQualifiedNameAttributes]
//   - [DvtVMUSymbolStoreXMLParserDelegate.ParserFoundCharacters]
//   - [DvtVMUSymbolStoreXMLParserDelegate.DebugDescription]
//   - [DvtVMUSymbolStoreXMLParserDelegate.Description]
//   - [DvtVMUSymbolStoreXMLParserDelegate.Hash]
//   - [DvtVMUSymbolStoreXMLParserDelegate.Superclass]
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
//   - [IDvtVMUSymbolStoreXMLParserDelegate.ParsedResult]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.ParserDidEndElementNamespaceURIQualifiedName]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.ParserDidStartElementNamespaceURIQualifiedNameAttributes]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.ParserFoundCharacters]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.DebugDescription]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.Description]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.Hash]
//   - [IDvtVMUSymbolStoreXMLParserDelegate.Superclass]
type IDvtVMUSymbolStoreXMLParserDelegate interface {
	objectivec.IObject

	// Topic: Methods

	ParsedResult() string
	ParserDidEndElementNamespaceURIQualifiedName(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject)
	ParserDidStartElementNamespaceURIQualifiedNameAttributes(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject, attributes objectivec.IObject)
	ParserFoundCharacters(parser objectivec.IObject, characters objectivec.IObject)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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

func (d DvtVMUSymbolStoreXMLParserDelegate) ParserDidEndElementNamespaceURIQualifiedName(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("parser:didEndElement:namespaceURI:qualifiedName:"), parser, element, uri, name)
}
func (d DvtVMUSymbolStoreXMLParserDelegate) ParserDidStartElementNamespaceURIQualifiedNameAttributes(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject, attributes objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("parser:didStartElement:namespaceURI:qualifiedName:attributes:"), parser, element, uri, name, attributes)
}
func (d DvtVMUSymbolStoreXMLParserDelegate) ParserFoundCharacters(parser objectivec.IObject, characters objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("parser:foundCharacters:"), parser, characters)
}

func (d DvtVMUSymbolStoreXMLParserDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUSymbolStoreXMLParserDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUSymbolStoreXMLParserDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DvtVMUSymbolStoreXMLParserDelegate) ParsedResult() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parsedResult"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUSymbolStoreXMLParserDelegate) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
