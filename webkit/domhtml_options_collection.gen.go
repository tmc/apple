// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLOptionsCollection] class.
var (
	_DOMHTMLOptionsCollectionClass     DOMHTMLOptionsCollectionClass
	_DOMHTMLOptionsCollectionClassOnce sync.Once
)

func getDOMHTMLOptionsCollectionClass() DOMHTMLOptionsCollectionClass {
	_DOMHTMLOptionsCollectionClassOnce.Do(func() {
		_DOMHTMLOptionsCollectionClass = DOMHTMLOptionsCollectionClass{class: objc.GetClass("DOMHTMLOptionsCollection")}
	})
	return _DOMHTMLOptionsCollectionClass
}

// GetDOMHTMLOptionsCollectionClass returns the class object for DOMHTMLOptionsCollection.
func GetDOMHTMLOptionsCollectionClass() DOMHTMLOptionsCollectionClass {
	return getDOMHTMLOptionsCollectionClass()
}

type DOMHTMLOptionsCollectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLOptionsCollectionClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLOptionsCollectionClass) Alloc() DOMHTMLOptionsCollection {
	rv := objc.Send[DOMHTMLOptionsCollection](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLOptionsCollection.Length]
//   - [DOMHTMLOptionsCollection.SetLength]
//   - [DOMHTMLOptionsCollection.SelectedIndex]
//   - [DOMHTMLOptionsCollection.SetSelectedIndex]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionsCollection
type DOMHTMLOptionsCollection struct {
	DOMObject
}

// DOMHTMLOptionsCollectionFromID constructs a [DOMHTMLOptionsCollection] from an objc.ID.
func DOMHTMLOptionsCollectionFromID(id objc.ID) DOMHTMLOptionsCollection {
	return DOMHTMLOptionsCollection{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMHTMLOptionsCollection adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLOptionsCollection] class.
//
// # Instance Properties
//
//   - [IDOMHTMLOptionsCollection.Length]
//   - [IDOMHTMLOptionsCollection.SetLength]
//   - [IDOMHTMLOptionsCollection.SelectedIndex]
//   - [IDOMHTMLOptionsCollection.SetSelectedIndex]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionsCollection
type IDOMHTMLOptionsCollection interface {
	IDOMObject

	// Topic: Instance Properties

	Length() uint32
	SetLength(value uint32)
	SelectedIndex() int32
	SetSelectedIndex(value int32)
}

// Init initializes the instance.
func (d DOMHTMLOptionsCollection) Init() DOMHTMLOptionsCollection {
	rv := objc.Send[DOMHTMLOptionsCollection](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLOptionsCollection) Autorelease() DOMHTMLOptionsCollection {
	rv := objc.Send[DOMHTMLOptionsCollection](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLOptionsCollection creates a new DOMHTMLOptionsCollection instance.
func NewDOMHTMLOptionsCollection() DOMHTMLOptionsCollection {
	class := getDOMHTMLOptionsCollectionClass()
	rv := objc.Send[DOMHTMLOptionsCollection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionsCollection/length
func (d DOMHTMLOptionsCollection) Length() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("length"))
	return rv
}
func (d DOMHTMLOptionsCollection) SetLength(value uint32) {
	objc.Send[struct{}](d.ID, objc.Sel("setLength:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOptionsCollection/selectedIndex
func (d DOMHTMLOptionsCollection) SelectedIndex() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("selectedIndex"))
	return rv
}
func (d DOMHTMLOptionsCollection) SetSelectedIndex(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setSelectedIndex:"), value)
}
