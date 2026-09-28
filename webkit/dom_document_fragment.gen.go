// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMDocumentFragment] class.
var (
	_DOMDocumentFragmentClass     DOMDocumentFragmentClass
	_DOMDocumentFragmentClassOnce sync.Once
)

func getDOMDocumentFragmentClass() DOMDocumentFragmentClass {
	_DOMDocumentFragmentClassOnce.Do(func() {
		_DOMDocumentFragmentClass = DOMDocumentFragmentClass{class: objc.GetClass("DOMDocumentFragment")}
	})
	return _DOMDocumentFragmentClass
}

// GetDOMDocumentFragmentClass returns the class object for DOMDocumentFragment.
func GetDOMDocumentFragmentClass() DOMDocumentFragmentClass {
	return getDOMDocumentFragmentClass()
}

type DOMDocumentFragmentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMDocumentFragmentClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMDocumentFragmentClass) Alloc() DOMDocumentFragment {
	rv := objc.Send[DOMDocumentFragment](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMDocumentFragment
type DOMDocumentFragment struct {
	DOMNode
}

// DOMDocumentFragmentFromID constructs a [DOMDocumentFragment] from an objc.ID.
func DOMDocumentFragmentFromID(id objc.ID) DOMDocumentFragment {
	return DOMDocumentFragment{DOMNode: DOMNodeFromID(id)}
}

// NOTE: DOMDocumentFragment adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMDocumentFragment] class.
//
// See: https://developer.apple.com/documentation/WebKit/DOMDocumentFragment
type IDOMDocumentFragment interface {
	IDOMNode
}

// Init initializes the instance.
func (d DOMDocumentFragment) Init() DOMDocumentFragment {
	rv := objc.Send[DOMDocumentFragment](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMDocumentFragment) Autorelease() DOMDocumentFragment {
	rv := objc.Send[DOMDocumentFragment](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMDocumentFragment creates a new DOMDocumentFragment instance.
func NewDOMDocumentFragment() DOMDocumentFragment {
	class := getDOMDocumentFragmentClass()
	rv := objc.Send[DOMDocumentFragment](objc.ID(class.class), objc.Sel("new"))
	return rv
}
