// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMNodeIterator] class.
var (
	_DOMNodeIteratorClass     DOMNodeIteratorClass
	_DOMNodeIteratorClassOnce sync.Once
)

func getDOMNodeIteratorClass() DOMNodeIteratorClass {
	_DOMNodeIteratorClassOnce.Do(func() {
		_DOMNodeIteratorClass = DOMNodeIteratorClass{class: objc.GetClass("DOMNodeIterator")}
	})
	return _DOMNodeIteratorClass
}

// GetDOMNodeIteratorClass returns the class object for DOMNodeIterator.
func GetDOMNodeIteratorClass() DOMNodeIteratorClass {
	return getDOMNodeIteratorClass()
}

type DOMNodeIteratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMNodeIteratorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMNodeIteratorClass) Alloc() DOMNodeIterator {
	rv := objc.Send[DOMNodeIterator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMNodeIterator.ExpandEntityReferences]
//   - [DOMNodeIterator.Filter]
//   - [DOMNodeIterator.PointerBeforeReferenceNode]
//   - [DOMNodeIterator.ReferenceNode]
//   - [DOMNodeIterator.Root]
//   - [DOMNodeIterator.WhatToShow]
//
// See: https://developer.apple.com/documentation/WebKit/DOMNodeIterator
type DOMNodeIterator struct {
	DOMObject
}

// DOMNodeIteratorFromID constructs a [DOMNodeIterator] from an objc.ID.
func DOMNodeIteratorFromID(id objc.ID) DOMNodeIterator {
	return DOMNodeIterator{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMNodeIterator adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMNodeIterator] class.
//
// # Instance Properties
//
//   - [IDOMNodeIterator.ExpandEntityReferences]
//   - [IDOMNodeIterator.Filter]
//   - [IDOMNodeIterator.PointerBeforeReferenceNode]
//   - [IDOMNodeIterator.ReferenceNode]
//   - [IDOMNodeIterator.Root]
//   - [IDOMNodeIterator.WhatToShow]
//
// See: https://developer.apple.com/documentation/WebKit/DOMNodeIterator
type IDOMNodeIterator interface {
	IDOMObject

	// Topic: Instance Properties

	ExpandEntityReferences() bool
	Filter() DOMNodeFilter
	PointerBeforeReferenceNode() bool
	ReferenceNode() IDOMNode
	Root() IDOMNode
	WhatToShow() uint32
}

// Init initializes the instance.
func (d DOMNodeIterator) Init() DOMNodeIterator {
	rv := objc.Send[DOMNodeIterator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMNodeIterator) Autorelease() DOMNodeIterator {
	rv := objc.Send[DOMNodeIterator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMNodeIterator creates a new DOMNodeIterator instance.
func NewDOMNodeIterator() DOMNodeIterator {
	class := getDOMNodeIteratorClass()
	rv := objc.Send[DOMNodeIterator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMNodeIterator/expandEntityReferences
func (d DOMNodeIterator) ExpandEntityReferences() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("expandEntityReferences"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMNodeIterator/filter
func (d DOMNodeIterator) Filter() DOMNodeFilter {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("filter"))
	return DOMNodeFilterObjectFromID(rv)
}

// See: https://developer.apple.com/documentation/WebKit/DOMNodeIterator/pointerBeforeReferenceNode
func (d DOMNodeIterator) PointerBeforeReferenceNode() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("pointerBeforeReferenceNode"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMNodeIterator/referenceNode
func (d DOMNodeIterator) ReferenceNode() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("referenceNode"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNodeIterator/root
func (d DOMNodeIterator) Root() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("root"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMNodeIterator/whatToShow
func (d DOMNodeIterator) WhatToShow() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("whatToShow"))
	return rv
}
