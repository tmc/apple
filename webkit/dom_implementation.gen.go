// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMImplementation] class.
var (
	_DOMImplementationClass     DOMImplementationClass
	_DOMImplementationClassOnce sync.Once
)

func getDOMImplementationClass() DOMImplementationClass {
	_DOMImplementationClassOnce.Do(func() {
		_DOMImplementationClass = DOMImplementationClass{class: objc.GetClass("DOMImplementation")}
	})
	return _DOMImplementationClass
}

// GetDOMImplementationClass returns the class object for DOMImplementation.
func GetDOMImplementationClass() DOMImplementationClass {
	return getDOMImplementationClass()
}

type DOMImplementationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMImplementationClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMImplementationClass) Alloc() DOMImplementation {
	rv := objc.Send[DOMImplementation](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMImplementation
type DOMImplementation struct {
	DOMObject
}

// DOMImplementationFromID constructs a [DOMImplementation] from an objc.ID.
func DOMImplementationFromID(id objc.ID) DOMImplementation {
	return DOMImplementation{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMImplementation adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMImplementation] class.
//
// See: https://developer.apple.com/documentation/WebKit/DOMImplementation
type IDOMImplementation interface {
	IDOMObject
}

// Init initializes the instance.
func (d DOMImplementation) Init() DOMImplementation {
	rv := objc.Send[DOMImplementation](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMImplementation) Autorelease() DOMImplementation {
	rv := objc.Send[DOMImplementation](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMImplementation creates a new DOMImplementation instance.
func NewDOMImplementation() DOMImplementation {
	class := getDOMImplementationClass()
	rv := objc.Send[DOMImplementation](objc.ID(class.class), objc.Sel("new"))
	return rv
}
