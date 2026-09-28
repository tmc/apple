// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLCollection] class.
var (
	_DOMHTMLCollectionClass     DOMHTMLCollectionClass
	_DOMHTMLCollectionClassOnce sync.Once
)

func getDOMHTMLCollectionClass() DOMHTMLCollectionClass {
	_DOMHTMLCollectionClassOnce.Do(func() {
		_DOMHTMLCollectionClass = DOMHTMLCollectionClass{class: objc.GetClass("DOMHTMLCollection")}
	})
	return _DOMHTMLCollectionClass
}

// GetDOMHTMLCollectionClass returns the class object for DOMHTMLCollection.
func GetDOMHTMLCollectionClass() DOMHTMLCollectionClass {
	return getDOMHTMLCollectionClass()
}

type DOMHTMLCollectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLCollectionClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLCollectionClass) Alloc() DOMHTMLCollection {
	rv := objc.Send[DOMHTMLCollection](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLCollection.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLCollection
type DOMHTMLCollection struct {
	DOMObject
}

// DOMHTMLCollectionFromID constructs a [DOMHTMLCollection] from an objc.ID.
func DOMHTMLCollectionFromID(id objc.ID) DOMHTMLCollection {
	return DOMHTMLCollection{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMHTMLCollection adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLCollection] class.
//
// # Instance Properties
//
//   - [IDOMHTMLCollection.Length]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLCollection
type IDOMHTMLCollection interface {
	IDOMObject

	// Topic: Instance Properties

	Length() uint32
}

// Init initializes the instance.
func (d DOMHTMLCollection) Init() DOMHTMLCollection {
	rv := objc.Send[DOMHTMLCollection](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLCollection) Autorelease() DOMHTMLCollection {
	rv := objc.Send[DOMHTMLCollection](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLCollection creates a new DOMHTMLCollection instance.
func NewDOMHTMLCollection() DOMHTMLCollection {
	class := getDOMHTMLCollectionClass()
	rv := objc.Send[DOMHTMLCollection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLCollection/length
func (d DOMHTMLCollection) Length() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("length"))
	return rv
}
