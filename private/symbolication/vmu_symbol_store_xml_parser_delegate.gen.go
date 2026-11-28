// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUSymbolStoreXMLParserDelegate] class.
var (
	_VMUSymbolStoreXMLParserDelegateClass     VMUSymbolStoreXMLParserDelegateClass
	_VMUSymbolStoreXMLParserDelegateClassOnce sync.Once
)

func getVMUSymbolStoreXMLParserDelegateClass() VMUSymbolStoreXMLParserDelegateClass {
	_VMUSymbolStoreXMLParserDelegateClassOnce.Do(func() {
		_VMUSymbolStoreXMLParserDelegateClass = VMUSymbolStoreXMLParserDelegateClass{class: objc.GetClass("VMUSymbolStoreXMLParserDelegate")}
	})
	return _VMUSymbolStoreXMLParserDelegateClass
}

// GetVMUSymbolStoreXMLParserDelegateClass returns the class object for VMUSymbolStoreXMLParserDelegate.
func GetVMUSymbolStoreXMLParserDelegateClass() VMUSymbolStoreXMLParserDelegateClass {
	return getVMUSymbolStoreXMLParserDelegateClass()
}

type VMUSymbolStoreXMLParserDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUSymbolStoreXMLParserDelegateClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUSymbolStoreXMLParserDelegateClass) Alloc() VMUSymbolStoreXMLParserDelegate {
	rv := objc.SendIfResponds[VMUSymbolStoreXMLParserDelegate](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUSymbolStoreXMLParserDelegate.ParsedResult]
//   - [VMUSymbolStoreXMLParserDelegate.ParserDidEndElementNamespaceURIQualifiedName]
//   - [VMUSymbolStoreXMLParserDelegate.ParserDidStartElementNamespaceURIQualifiedNameAttributes]
//   - [VMUSymbolStoreXMLParserDelegate.ParserFoundCharacters]
//   - [VMUSymbolStoreXMLParserDelegate.DebugDescription]
//   - [VMUSymbolStoreXMLParserDelegate.Description]
//   - [VMUSymbolStoreXMLParserDelegate.Hash]
//   - [VMUSymbolStoreXMLParserDelegate.Superclass]
type VMUSymbolStoreXMLParserDelegate struct {
	objectivec.Object
}

// VMUSymbolStoreXMLParserDelegateFromID constructs a [VMUSymbolStoreXMLParserDelegate] from an objc.ID.
func VMUSymbolStoreXMLParserDelegateFromID(id objc.ID) VMUSymbolStoreXMLParserDelegate {
	return VMUSymbolStoreXMLParserDelegate{objectivec.Object{ID: id}}
}

// Ensure VMUSymbolStoreXMLParserDelegate implements IVMUSymbolStoreXMLParserDelegate.
var _ IVMUSymbolStoreXMLParserDelegate = VMUSymbolStoreXMLParserDelegate{}

// An interface definition for the [VMUSymbolStoreXMLParserDelegate] class.
//
// # Methods
//
//   - [IVMUSymbolStoreXMLParserDelegate.ParsedResult]
//   - [IVMUSymbolStoreXMLParserDelegate.ParserDidEndElementNamespaceURIQualifiedName]
//   - [IVMUSymbolStoreXMLParserDelegate.ParserDidStartElementNamespaceURIQualifiedNameAttributes]
//   - [IVMUSymbolStoreXMLParserDelegate.ParserFoundCharacters]
//   - [IVMUSymbolStoreXMLParserDelegate.DebugDescription]
//   - [IVMUSymbolStoreXMLParserDelegate.Description]
//   - [IVMUSymbolStoreXMLParserDelegate.Hash]
//   - [IVMUSymbolStoreXMLParserDelegate.Superclass]
type IVMUSymbolStoreXMLParserDelegate interface {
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
func (v VMUSymbolStoreXMLParserDelegate) Init() VMUSymbolStoreXMLParserDelegate {
	rv := objc.SendIfResponds[VMUSymbolStoreXMLParserDelegate](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUSymbolStoreXMLParserDelegate) Autorelease() VMUSymbolStoreXMLParserDelegate {
	rv := objc.SendIfResponds[VMUSymbolStoreXMLParserDelegate](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUSymbolStoreXMLParserDelegate creates a new VMUSymbolStoreXMLParserDelegate instance.
func NewVMUSymbolStoreXMLParserDelegate() VMUSymbolStoreXMLParserDelegate {
	class := getVMUSymbolStoreXMLParserDelegateClass()
	rv := objc.SendIfResponds[VMUSymbolStoreXMLParserDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMUSymbolStoreXMLParserDelegate) ParserDidEndElementNamespaceURIQualifiedName(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("parser:didEndElement:namespaceURI:qualifiedName:"), parser, element, uri, name)
}
func (v VMUSymbolStoreXMLParserDelegate) ParserDidStartElementNamespaceURIQualifiedNameAttributes(parser objectivec.IObject, element objectivec.IObject, uri objectivec.IObject, name objectivec.IObject, attributes objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("parser:didStartElement:namespaceURI:qualifiedName:attributes:"), parser, element, uri, name, attributes)
}
func (v VMUSymbolStoreXMLParserDelegate) ParserFoundCharacters(parser objectivec.IObject, characters objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("parser:foundCharacters:"), parser, characters)
}

func (v VMUSymbolStoreXMLParserDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUSymbolStoreXMLParserDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUSymbolStoreXMLParserDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}
func (v VMUSymbolStoreXMLParserDelegate) ParsedResult() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("parsedResult"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUSymbolStoreXMLParserDelegate) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
