// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMBlob] class.
var (
	_DOMBlobClass     DOMBlobClass
	_DOMBlobClassOnce sync.Once
)

func getDOMBlobClass() DOMBlobClass {
	_DOMBlobClassOnce.Do(func() {
		_DOMBlobClass = DOMBlobClass{class: objc.GetClass("DOMBlob")}
	})
	return _DOMBlobClass
}

// GetDOMBlobClass returns the class object for DOMBlob.
func GetDOMBlobClass() DOMBlobClass {
	return getDOMBlobClass()
}

type DOMBlobClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMBlobClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMBlobClass) Alloc() DOMBlob {
	rv := objc.Send[DOMBlob](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMBlob.Size]
//
// See: https://developer.apple.com/documentation/WebKit/DOMBlob
type DOMBlob struct {
	DOMObject
}

// DOMBlobFromID constructs a [DOMBlob] from an objc.ID.
func DOMBlobFromID(id objc.ID) DOMBlob {
	return DOMBlob{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMBlob adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMBlob] class.
//
// # Instance Properties
//
//   - [IDOMBlob.Size]
//
// See: https://developer.apple.com/documentation/WebKit/DOMBlob
type IDOMBlob interface {
	IDOMObject

	// Topic: Instance Properties

	Size() uint64
}

// Init initializes the instance.
func (d DOMBlob) Init() DOMBlob {
	rv := objc.Send[DOMBlob](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMBlob) Autorelease() DOMBlob {
	rv := objc.Send[DOMBlob](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMBlob creates a new DOMBlob instance.
func NewDOMBlob() DOMBlob {
	class := getDOMBlobClass()
	rv := objc.Send[DOMBlob](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMBlob/size
func (d DOMBlob) Size() uint64 {
	rv := objc.Send[uint64](d.ID, objc.Sel("size"))
	return rv
}
