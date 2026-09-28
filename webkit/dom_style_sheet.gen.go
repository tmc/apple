// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMStyleSheet] class.
var (
	_DOMStyleSheetClass     DOMStyleSheetClass
	_DOMStyleSheetClassOnce sync.Once
)

func getDOMStyleSheetClass() DOMStyleSheetClass {
	_DOMStyleSheetClassOnce.Do(func() {
		_DOMStyleSheetClass = DOMStyleSheetClass{class: objc.GetClass("DOMStyleSheet")}
	})
	return _DOMStyleSheetClass
}

// GetDOMStyleSheetClass returns the class object for DOMStyleSheet.
func GetDOMStyleSheetClass() DOMStyleSheetClass {
	return getDOMStyleSheetClass()
}

type DOMStyleSheetClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMStyleSheetClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMStyleSheetClass) Alloc() DOMStyleSheet {
	rv := objc.Send[DOMStyleSheet](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMStyleSheet.Disabled]
//   - [DOMStyleSheet.SetDisabled]
//   - [DOMStyleSheet.Href]
//   - [DOMStyleSheet.Media]
//   - [DOMStyleSheet.OwnerNode]
//   - [DOMStyleSheet.ParentStyleSheet]
//   - [DOMStyleSheet.Title]
//   - [DOMStyleSheet.Type]
//
// See: https://developer.apple.com/documentation/WebKit/DOMStyleSheet
type DOMStyleSheet struct {
	DOMObject
}

// DOMStyleSheetFromID constructs a [DOMStyleSheet] from an objc.ID.
func DOMStyleSheetFromID(id objc.ID) DOMStyleSheet {
	return DOMStyleSheet{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMStyleSheet adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMStyleSheet] class.
//
// # Instance Properties
//
//   - [IDOMStyleSheet.Disabled]
//   - [IDOMStyleSheet.SetDisabled]
//   - [IDOMStyleSheet.Href]
//   - [IDOMStyleSheet.Media]
//   - [IDOMStyleSheet.OwnerNode]
//   - [IDOMStyleSheet.ParentStyleSheet]
//   - [IDOMStyleSheet.Title]
//   - [IDOMStyleSheet.Type]
//
// See: https://developer.apple.com/documentation/WebKit/DOMStyleSheet
type IDOMStyleSheet interface {
	IDOMObject

	// Topic: Instance Properties

	Disabled() bool
	SetDisabled(value bool)
	Href() string
	Media() IDOMMediaList
	OwnerNode() IDOMNode
	ParentStyleSheet() IDOMStyleSheet
	Title() string
	Type() string
}

// Init initializes the instance.
func (d DOMStyleSheet) Init() DOMStyleSheet {
	rv := objc.Send[DOMStyleSheet](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMStyleSheet) Autorelease() DOMStyleSheet {
	rv := objc.Send[DOMStyleSheet](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMStyleSheet creates a new DOMStyleSheet instance.
func NewDOMStyleSheet() DOMStyleSheet {
	class := getDOMStyleSheetClass()
	rv := objc.Send[DOMStyleSheet](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMStyleSheet/disabled
func (d DOMStyleSheet) Disabled() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("disabled"))
	return rv
}
func (d DOMStyleSheet) SetDisabled(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setDisabled:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMStyleSheet/href
func (d DOMStyleSheet) Href() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("href"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMStyleSheet/media
func (d DOMStyleSheet) Media() IDOMMediaList {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("media"))
	return DOMMediaListFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMStyleSheet/ownerNode
func (d DOMStyleSheet) OwnerNode() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("ownerNode"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMStyleSheet/parent
func (d DOMStyleSheet) ParentStyleSheet() IDOMStyleSheet {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("parentStyleSheet"))
	return DOMStyleSheetFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMStyleSheet/title
func (d DOMStyleSheet) Title() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("title"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMStyleSheet/type
func (d DOMStyleSheet) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
