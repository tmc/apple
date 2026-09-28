// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMObject] class.
var (
	_DOMObjectClass     DOMObjectClass
	_DOMObjectClassOnce sync.Once
)

func getDOMObjectClass() DOMObjectClass {
	_DOMObjectClassOnce.Do(func() {
		_DOMObjectClass = DOMObjectClass{class: objc.GetClass("DOMObject")}
	})
	return _DOMObjectClass
}

// GetDOMObjectClass returns the class object for DOMObject.
func GetDOMObjectClass() DOMObjectClass {
	return getDOMObjectClass()
}

type DOMObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMObjectClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMObjectClass) Alloc() DOMObject {
	rv := objc.Send[DOMObject](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMObject.Sheet]
//
// See: https://developer.apple.com/documentation/WebKit/DOMObject
type DOMObject struct {
	WebScriptObject
}

// DOMObjectFromID constructs a [DOMObject] from an objc.ID.
func DOMObjectFromID(id objc.ID) DOMObject {
	return DOMObject{WebScriptObject: WebScriptObjectFromID(id)}
}

// NOTE: DOMObject adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMObject] class.
//
// # Instance Properties
//
//   - [IDOMObject.Sheet]
//
// See: https://developer.apple.com/documentation/WebKit/DOMObject
type IDOMObject interface {
	IWebScriptObject

	// Topic: Instance Properties

	Sheet() IDOMStyleSheet
}

// Init initializes the instance.
func (d DOMObject) Init() DOMObject {
	rv := objc.Send[DOMObject](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMObject) Autorelease() DOMObject {
	rv := objc.Send[DOMObject](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMObject creates a new DOMObject instance.
func NewDOMObject() DOMObject {
	class := getDOMObjectClass()
	rv := objc.Send[DOMObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMObject/sheet
func (d DOMObject) Sheet() IDOMStyleSheet {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("sheet"))
	return DOMStyleSheetFromID(objc.ID(rv))
}
