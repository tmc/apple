// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMAbstractView] class.
var (
	_DOMAbstractViewClass     DOMAbstractViewClass
	_DOMAbstractViewClassOnce sync.Once
)

func getDOMAbstractViewClass() DOMAbstractViewClass {
	_DOMAbstractViewClassOnce.Do(func() {
		_DOMAbstractViewClass = DOMAbstractViewClass{class: objc.GetClass("DOMAbstractView")}
	})
	return _DOMAbstractViewClass
}

// GetDOMAbstractViewClass returns the class object for DOMAbstractView.
func GetDOMAbstractViewClass() DOMAbstractViewClass {
	return getDOMAbstractViewClass()
}

type DOMAbstractViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMAbstractViewClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMAbstractViewClass) Alloc() DOMAbstractView {
	rv := objc.Send[DOMAbstractView](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMAbstractView.Document]
//
// See: https://developer.apple.com/documentation/WebKit/DOMAbstractView
type DOMAbstractView struct {
	DOMObject
}

// DOMAbstractViewFromID constructs a [DOMAbstractView] from an objc.ID.
func DOMAbstractViewFromID(id objc.ID) DOMAbstractView {
	return DOMAbstractView{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMAbstractView adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMAbstractView] class.
//
// # Instance Properties
//
//   - [IDOMAbstractView.Document]
//
// See: https://developer.apple.com/documentation/WebKit/DOMAbstractView
type IDOMAbstractView interface {
	IDOMObject

	// Topic: Instance Properties

	Document() IDOMDocument
}

// Init initializes the instance.
func (d DOMAbstractView) Init() DOMAbstractView {
	rv := objc.Send[DOMAbstractView](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMAbstractView) Autorelease() DOMAbstractView {
	rv := objc.Send[DOMAbstractView](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMAbstractView creates a new DOMAbstractView instance.
func NewDOMAbstractView() DOMAbstractView {
	class := getDOMAbstractViewClass()
	rv := objc.Send[DOMAbstractView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMAbstractView/document
func (d DOMAbstractView) Document() IDOMDocument {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("document"))
	return DOMDocumentFromID(objc.ID(rv))
}
