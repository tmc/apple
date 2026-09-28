// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCDATASection] class.
var (
	_DOMCDATASectionClass     DOMCDATASectionClass
	_DOMCDATASectionClassOnce sync.Once
)

func getDOMCDATASectionClass() DOMCDATASectionClass {
	_DOMCDATASectionClassOnce.Do(func() {
		_DOMCDATASectionClass = DOMCDATASectionClass{class: objc.GetClass("DOMCDATASection")}
	})
	return _DOMCDATASectionClass
}

// GetDOMCDATASectionClass returns the class object for DOMCDATASection.
func GetDOMCDATASectionClass() DOMCDATASectionClass {
	return getDOMCDATASectionClass()
}

type DOMCDATASectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCDATASectionClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCDATASectionClass) Alloc() DOMCDATASection {
	rv := objc.Send[DOMCDATASection](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCDATASection
type DOMCDATASection struct {
	DOMText
}

// DOMCDATASectionFromID constructs a [DOMCDATASection] from an objc.ID.
func DOMCDATASectionFromID(id objc.ID) DOMCDATASection {
	return DOMCDATASection{DOMText: DOMTextFromID(id)}
}

// NOTE: DOMCDATASection adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCDATASection] class.
//
// See: https://developer.apple.com/documentation/WebKit/DOMCDATASection
type IDOMCDATASection interface {
	IDOMText
}

// Init initializes the instance.
func (d DOMCDATASection) Init() DOMCDATASection {
	rv := objc.Send[DOMCDATASection](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCDATASection) Autorelease() DOMCDATASection {
	rv := objc.Send[DOMCDATASection](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCDATASection creates a new DOMCDATASection instance.
func NewDOMCDATASection() DOMCDATASection {
	class := getDOMCDATASectionClass()
	rv := objc.Send[DOMCDATASection](objc.ID(class.class), objc.Sel("new"))
	return rv
}
