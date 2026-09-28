// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCounter] class.
var (
	_DOMCounterClass     DOMCounterClass
	_DOMCounterClassOnce sync.Once
)

func getDOMCounterClass() DOMCounterClass {
	_DOMCounterClassOnce.Do(func() {
		_DOMCounterClass = DOMCounterClass{class: objc.GetClass("DOMCounter")}
	})
	return _DOMCounterClass
}

// GetDOMCounterClass returns the class object for DOMCounter.
func GetDOMCounterClass() DOMCounterClass {
	return getDOMCounterClass()
}

type DOMCounterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCounterClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCounterClass) Alloc() DOMCounter {
	rv := objc.Send[DOMCounter](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCounter.Identifier]
//   - [DOMCounter.ListStyle]
//   - [DOMCounter.Separator]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCounter
type DOMCounter struct {
	DOMObject
}

// DOMCounterFromID constructs a [DOMCounter] from an objc.ID.
func DOMCounterFromID(id objc.ID) DOMCounter {
	return DOMCounter{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMCounter adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCounter] class.
//
// # Instance Properties
//
//   - [IDOMCounter.Identifier]
//   - [IDOMCounter.ListStyle]
//   - [IDOMCounter.Separator]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCounter
type IDOMCounter interface {
	IDOMObject

	// Topic: Instance Properties

	Identifier() string
	ListStyle() string
	Separator() string
}

// Init initializes the instance.
func (d DOMCounter) Init() DOMCounter {
	rv := objc.Send[DOMCounter](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCounter) Autorelease() DOMCounter {
	rv := objc.Send[DOMCounter](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCounter creates a new DOMCounter instance.
func NewDOMCounter() DOMCounter {
	class := getDOMCounterClass()
	rv := objc.Send[DOMCounter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCounter/identifier
func (d DOMCounter) Identifier() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("identifier"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCounter/listStyle
func (d DOMCounter) ListStyle() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("listStyle"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCounter/separator
func (d DOMCounter) Separator() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("separator"))
	return foundation.NSStringFromID(rv).String()
}
