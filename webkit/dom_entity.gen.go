// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMEntity] class.
var (
	_DOMEntityClass     DOMEntityClass
	_DOMEntityClassOnce sync.Once
)

func getDOMEntityClass() DOMEntityClass {
	_DOMEntityClassOnce.Do(func() {
		_DOMEntityClass = DOMEntityClass{class: objc.GetClass("DOMEntity")}
	})
	return _DOMEntityClass
}

// GetDOMEntityClass returns the class object for DOMEntity.
func GetDOMEntityClass() DOMEntityClass {
	return getDOMEntityClass()
}

type DOMEntityClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMEntityClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMEntityClass) Alloc() DOMEntity {
	rv := objc.Send[DOMEntity](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMEntity.NotationName]
//   - [DOMEntity.PublicId]
//   - [DOMEntity.SystemId]
//
// See: https://developer.apple.com/documentation/WebKit/DOMEntity
type DOMEntity struct {
	DOMNode
}

// DOMEntityFromID constructs a [DOMEntity] from an objc.ID.
func DOMEntityFromID(id objc.ID) DOMEntity {
	return DOMEntity{DOMNode: DOMNodeFromID(id)}
}

// NOTE: DOMEntity adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMEntity] class.
//
// # Instance Properties
//
//   - [IDOMEntity.NotationName]
//   - [IDOMEntity.PublicId]
//   - [IDOMEntity.SystemId]
//
// See: https://developer.apple.com/documentation/WebKit/DOMEntity
type IDOMEntity interface {
	IDOMNode

	// Topic: Instance Properties

	NotationName() string
	PublicId() string
	SystemId() string
}

// Init initializes the instance.
func (d DOMEntity) Init() DOMEntity {
	rv := objc.Send[DOMEntity](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMEntity) Autorelease() DOMEntity {
	rv := objc.Send[DOMEntity](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMEntity creates a new DOMEntity instance.
func NewDOMEntity() DOMEntity {
	class := getDOMEntityClass()
	rv := objc.Send[DOMEntity](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMEntity/notationName
func (d DOMEntity) NotationName() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("notationName"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMEntity/publicId
func (d DOMEntity) PublicId() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("publicId"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMEntity/systemId
func (d DOMEntity) SystemId() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("systemId"))
	return foundation.NSStringFromID(rv).String()
}
