// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMText] class.
var (
	_DOMTextClass     DOMTextClass
	_DOMTextClassOnce sync.Once
)

func getDOMTextClass() DOMTextClass {
	_DOMTextClassOnce.Do(func() {
		_DOMTextClass = DOMTextClass{class: objc.GetClass("DOMText")}
	})
	return _DOMTextClass
}

// GetDOMTextClass returns the class object for DOMText.
func GetDOMTextClass() DOMTextClass {
	return getDOMTextClass()
}

type DOMTextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMTextClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMTextClass) Alloc() DOMText {
	rv := objc.Send[DOMText](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMText.WholeText]
//
// See: https://developer.apple.com/documentation/WebKit/DOMText
type DOMText struct {
	DOMCharacterData
}

// DOMTextFromID constructs a [DOMText] from an objc.ID.
func DOMTextFromID(id objc.ID) DOMText {
	return DOMText{DOMCharacterData: DOMCharacterDataFromID(id)}
}

// NOTE: DOMText adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMText] class.
//
// # Instance Properties
//
//   - [IDOMText.WholeText]
//
// See: https://developer.apple.com/documentation/WebKit/DOMText
type IDOMText interface {
	IDOMCharacterData

	// Topic: Instance Properties

	WholeText() string
}

// Init initializes the instance.
func (d DOMText) Init() DOMText {
	rv := objc.Send[DOMText](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMText) Autorelease() DOMText {
	rv := objc.Send[DOMText](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMText creates a new DOMText instance.
func NewDOMText() DOMText {
	class := getDOMTextClass()
	rv := objc.Send[DOMText](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMText/wholeText
func (d DOMText) WholeText() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("wholeText"))
	return foundation.NSStringFromID(rv).String()
}
