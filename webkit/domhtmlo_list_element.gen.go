// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMHTMLOListElement] class.
var (
	_DOMHTMLOListElementClass     DOMHTMLOListElementClass
	_DOMHTMLOListElementClassOnce sync.Once
)

func getDOMHTMLOListElementClass() DOMHTMLOListElementClass {
	_DOMHTMLOListElementClassOnce.Do(func() {
		_DOMHTMLOListElementClass = DOMHTMLOListElementClass{class: objc.GetClass("DOMHTMLOListElement")}
	})
	return _DOMHTMLOListElementClass
}

// GetDOMHTMLOListElementClass returns the class object for DOMHTMLOListElement.
func GetDOMHTMLOListElementClass() DOMHTMLOListElementClass {
	return getDOMHTMLOListElementClass()
}

type DOMHTMLOListElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMHTMLOListElementClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMHTMLOListElementClass) Alloc() DOMHTMLOListElement {
	rv := objc.Send[DOMHTMLOListElement](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMHTMLOListElement.Compact]
//   - [DOMHTMLOListElement.SetCompact]
//   - [DOMHTMLOListElement.Start]
//   - [DOMHTMLOListElement.SetStart]
//   - [DOMHTMLOListElement.Type]
//   - [DOMHTMLOListElement.SetType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOListElement
type DOMHTMLOListElement struct {
	DOMHTMLElement
}

// DOMHTMLOListElementFromID constructs a [DOMHTMLOListElement] from an objc.ID.
func DOMHTMLOListElementFromID(id objc.ID) DOMHTMLOListElement {
	return DOMHTMLOListElement{DOMHTMLElement: DOMHTMLElementFromID(id)}
}

// NOTE: DOMHTMLOListElement adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMHTMLOListElement] class.
//
// # Instance Properties
//
//   - [IDOMHTMLOListElement.Compact]
//   - [IDOMHTMLOListElement.SetCompact]
//   - [IDOMHTMLOListElement.Start]
//   - [IDOMHTMLOListElement.SetStart]
//   - [IDOMHTMLOListElement.Type]
//   - [IDOMHTMLOListElement.SetType]
//
// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOListElement
type IDOMHTMLOListElement interface {
	IDOMHTMLElement

	// Topic: Instance Properties

	Compact() bool
	SetCompact(value bool)
	Start() int32
	SetStart(value int32)
	Type() string
	SetType(value string)
}

// Init initializes the instance.
func (d DOMHTMLOListElement) Init() DOMHTMLOListElement {
	rv := objc.Send[DOMHTMLOListElement](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMHTMLOListElement) Autorelease() DOMHTMLOListElement {
	rv := objc.Send[DOMHTMLOListElement](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMHTMLOListElement creates a new DOMHTMLOListElement instance.
func NewDOMHTMLOListElement() DOMHTMLOListElement {
	class := getDOMHTMLOListElementClass()
	rv := objc.Send[DOMHTMLOListElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOListElement/compact
func (d DOMHTMLOListElement) Compact() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("compact"))
	return rv
}
func (d DOMHTMLOListElement) SetCompact(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setCompact:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOListElement/start
func (d DOMHTMLOListElement) Start() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("start"))
	return rv
}
func (d DOMHTMLOListElement) SetStart(value int32) {
	objc.Send[struct{}](d.ID, objc.Sel("setStart:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMHTMLOListElement/type
func (d DOMHTMLOListElement) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMHTMLOListElement) SetType(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setType:"), objc.String(value))
}
