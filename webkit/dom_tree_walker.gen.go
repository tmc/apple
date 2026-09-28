// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMTreeWalker] class.
var (
	_DOMTreeWalkerClass     DOMTreeWalkerClass
	_DOMTreeWalkerClassOnce sync.Once
)

func getDOMTreeWalkerClass() DOMTreeWalkerClass {
	_DOMTreeWalkerClassOnce.Do(func() {
		_DOMTreeWalkerClass = DOMTreeWalkerClass{class: objc.GetClass("DOMTreeWalker")}
	})
	return _DOMTreeWalkerClass
}

// GetDOMTreeWalkerClass returns the class object for DOMTreeWalker.
func GetDOMTreeWalkerClass() DOMTreeWalkerClass {
	return getDOMTreeWalkerClass()
}

type DOMTreeWalkerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMTreeWalkerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMTreeWalkerClass) Alloc() DOMTreeWalker {
	rv := objc.Send[DOMTreeWalker](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMTreeWalker.CurrentNode]
//   - [DOMTreeWalker.SetCurrentNode]
//   - [DOMTreeWalker.ExpandEntityReferences]
//   - [DOMTreeWalker.Filter]
//   - [DOMTreeWalker.Root]
//   - [DOMTreeWalker.WhatToShow]
//
// See: https://developer.apple.com/documentation/WebKit/DOMTreeWalker
type DOMTreeWalker struct {
	DOMObject
}

// DOMTreeWalkerFromID constructs a [DOMTreeWalker] from an objc.ID.
func DOMTreeWalkerFromID(id objc.ID) DOMTreeWalker {
	return DOMTreeWalker{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMTreeWalker adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMTreeWalker] class.
//
// # Instance Properties
//
//   - [IDOMTreeWalker.CurrentNode]
//   - [IDOMTreeWalker.SetCurrentNode]
//   - [IDOMTreeWalker.ExpandEntityReferences]
//   - [IDOMTreeWalker.Filter]
//   - [IDOMTreeWalker.Root]
//   - [IDOMTreeWalker.WhatToShow]
//
// See: https://developer.apple.com/documentation/WebKit/DOMTreeWalker
type IDOMTreeWalker interface {
	IDOMObject

	// Topic: Instance Properties

	CurrentNode() IDOMNode
	SetCurrentNode(value IDOMNode)
	ExpandEntityReferences() bool
	Filter() DOMNodeFilter
	Root() IDOMNode
	WhatToShow() uint32
}

// Init initializes the instance.
func (d DOMTreeWalker) Init() DOMTreeWalker {
	rv := objc.Send[DOMTreeWalker](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMTreeWalker) Autorelease() DOMTreeWalker {
	rv := objc.Send[DOMTreeWalker](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMTreeWalker creates a new DOMTreeWalker instance.
func NewDOMTreeWalker() DOMTreeWalker {
	class := getDOMTreeWalkerClass()
	rv := objc.Send[DOMTreeWalker](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMTreeWalker/currentNode
func (d DOMTreeWalker) CurrentNode() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("currentNode"))
	return DOMNodeFromID(objc.ID(rv))
}
func (d DOMTreeWalker) SetCurrentNode(value IDOMNode) {
	objc.Send[struct{}](d.ID, objc.Sel("setCurrentNode:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMTreeWalker/expandEntityReferences
func (d DOMTreeWalker) ExpandEntityReferences() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("expandEntityReferences"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMTreeWalker/filter
func (d DOMTreeWalker) Filter() DOMNodeFilter {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("filter"))
	return DOMNodeFilterObjectFromID(rv)
}

// See: https://developer.apple.com/documentation/WebKit/DOMTreeWalker/root
func (d DOMTreeWalker) Root() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("root"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMTreeWalker/whatToShow
func (d DOMTreeWalker) WhatToShow() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("whatToShow"))
	return rv
}
