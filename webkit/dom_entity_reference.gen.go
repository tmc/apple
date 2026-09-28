// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMEntityReference] class.
var (
	_DOMEntityReferenceClass     DOMEntityReferenceClass
	_DOMEntityReferenceClassOnce sync.Once
)

func getDOMEntityReferenceClass() DOMEntityReferenceClass {
	_DOMEntityReferenceClassOnce.Do(func() {
		_DOMEntityReferenceClass = DOMEntityReferenceClass{class: objc.GetClass("DOMEntityReference")}
	})
	return _DOMEntityReferenceClass
}

// GetDOMEntityReferenceClass returns the class object for DOMEntityReference.
func GetDOMEntityReferenceClass() DOMEntityReferenceClass {
	return getDOMEntityReferenceClass()
}

type DOMEntityReferenceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMEntityReferenceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMEntityReferenceClass) Alloc() DOMEntityReference {
	rv := objc.Send[DOMEntityReference](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMEntityReference
type DOMEntityReference struct {
	DOMNode
}

// DOMEntityReferenceFromID constructs a [DOMEntityReference] from an objc.ID.
func DOMEntityReferenceFromID(id objc.ID) DOMEntityReference {
	return DOMEntityReference{DOMNode: DOMNodeFromID(id)}
}

// NOTE: DOMEntityReference adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMEntityReference] class.
//
// See: https://developer.apple.com/documentation/WebKit/DOMEntityReference
type IDOMEntityReference interface {
	IDOMNode
}

// Init initializes the instance.
func (d DOMEntityReference) Init() DOMEntityReference {
	rv := objc.Send[DOMEntityReference](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMEntityReference) Autorelease() DOMEntityReference {
	rv := objc.Send[DOMEntityReference](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMEntityReference creates a new DOMEntityReference instance.
func NewDOMEntityReference() DOMEntityReference {
	class := getDOMEntityReferenceClass()
	rv := objc.Send[DOMEntityReference](objc.ID(class.class), objc.Sel("new"))
	return rv
}
