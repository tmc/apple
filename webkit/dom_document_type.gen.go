// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMDocumentType] class.
var (
	_DOMDocumentTypeClass     DOMDocumentTypeClass
	_DOMDocumentTypeClassOnce sync.Once
)

func getDOMDocumentTypeClass() DOMDocumentTypeClass {
	_DOMDocumentTypeClassOnce.Do(func() {
		_DOMDocumentTypeClass = DOMDocumentTypeClass{class: objc.GetClass("DOMDocumentType")}
	})
	return _DOMDocumentTypeClass
}

// GetDOMDocumentTypeClass returns the class object for DOMDocumentType.
func GetDOMDocumentTypeClass() DOMDocumentTypeClass {
	return getDOMDocumentTypeClass()
}

type DOMDocumentTypeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMDocumentTypeClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMDocumentTypeClass) Alloc() DOMDocumentType {
	rv := objc.Send[DOMDocumentType](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMDocumentType.Entities]
//   - [DOMDocumentType.InternalSubset]
//   - [DOMDocumentType.Name]
//   - [DOMDocumentType.Notations]
//   - [DOMDocumentType.PublicId]
//   - [DOMDocumentType.SystemId]
//
// See: https://developer.apple.com/documentation/WebKit/DOMDocumentType
type DOMDocumentType struct {
	DOMNode
}

// DOMDocumentTypeFromID constructs a [DOMDocumentType] from an objc.ID.
func DOMDocumentTypeFromID(id objc.ID) DOMDocumentType {
	return DOMDocumentType{DOMNode: DOMNodeFromID(id)}
}

// NOTE: DOMDocumentType adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMDocumentType] class.
//
// # Instance Properties
//
//   - [IDOMDocumentType.Entities]
//   - [IDOMDocumentType.InternalSubset]
//   - [IDOMDocumentType.Name]
//   - [IDOMDocumentType.Notations]
//   - [IDOMDocumentType.PublicId]
//   - [IDOMDocumentType.SystemId]
//
// See: https://developer.apple.com/documentation/WebKit/DOMDocumentType
type IDOMDocumentType interface {
	IDOMNode

	// Topic: Instance Properties

	Entities() IDOMNamedNodeMap
	InternalSubset() string
	Name() string
	Notations() IDOMNamedNodeMap
	PublicId() string
	SystemId() string
}

// Init initializes the instance.
func (d DOMDocumentType) Init() DOMDocumentType {
	rv := objc.Send[DOMDocumentType](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMDocumentType) Autorelease() DOMDocumentType {
	rv := objc.Send[DOMDocumentType](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMDocumentType creates a new DOMDocumentType instance.
func NewDOMDocumentType() DOMDocumentType {
	class := getDOMDocumentTypeClass()
	rv := objc.Send[DOMDocumentType](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocumentType/entities
func (d DOMDocumentType) Entities() IDOMNamedNodeMap {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("entities"))
	return DOMNamedNodeMapFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocumentType/internalSubset
func (d DOMDocumentType) InternalSubset() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("internalSubset"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocumentType/name
func (d DOMDocumentType) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocumentType/notations
func (d DOMDocumentType) Notations() IDOMNamedNodeMap {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("notations"))
	return DOMNamedNodeMapFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocumentType/publicId
func (d DOMDocumentType) PublicId() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("publicId"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocumentType/systemId
func (d DOMDocumentType) SystemId() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("systemId"))
	return foundation.NSStringFromID(rv).String()
}
