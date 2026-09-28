// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMNamedNodeMap] class.
var (
	_DOMNamedNodeMapClass     DOMNamedNodeMapClass
	_DOMNamedNodeMapClassOnce sync.Once
)

func getDOMNamedNodeMapClass() DOMNamedNodeMapClass {
	_DOMNamedNodeMapClassOnce.Do(func() {
		_DOMNamedNodeMapClass = DOMNamedNodeMapClass{class: objc.GetClass("DOMNamedNodeMap")}
	})
	return _DOMNamedNodeMapClass
}

// GetDOMNamedNodeMapClass returns the class object for DOMNamedNodeMap.
func GetDOMNamedNodeMapClass() DOMNamedNodeMapClass {
	return getDOMNamedNodeMapClass()
}

type DOMNamedNodeMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMNamedNodeMapClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMNamedNodeMapClass) Alloc() DOMNamedNodeMap {
	rv := objc.Send[DOMNamedNodeMap](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMNamedNodeMap.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMNamedNodeMap
type DOMNamedNodeMap struct {
	DOMObject
}

// DOMNamedNodeMapFromID constructs a [DOMNamedNodeMap] from an objc.ID.
func DOMNamedNodeMapFromID(id objc.ID) DOMNamedNodeMap {
	return DOMNamedNodeMap{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMNamedNodeMap adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMNamedNodeMap] class.
//
// # Instance Properties
//
//   - [IDOMNamedNodeMap.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMNamedNodeMap
type IDOMNamedNodeMap interface {
	IDOMObject

	// Topic: Instance Properties

	Length() uint32
}

// Init initializes the instance.
func (d DOMNamedNodeMap) Init() DOMNamedNodeMap {
	rv := objc.Send[DOMNamedNodeMap](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMNamedNodeMap) Autorelease() DOMNamedNodeMap {
	rv := objc.Send[DOMNamedNodeMap](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMNamedNodeMap creates a new DOMNamedNodeMap instance.
func NewDOMNamedNodeMap() DOMNamedNodeMap {
	class := getDOMNamedNodeMapClass()
	rv := objc.Send[DOMNamedNodeMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMNamedNodeMap/length
func (d DOMNamedNodeMap) Length() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("length"))
	return rv
}
