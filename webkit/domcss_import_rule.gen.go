// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSImportRule] class.
var (
	_DOMCSSImportRuleClass     DOMCSSImportRuleClass
	_DOMCSSImportRuleClassOnce sync.Once
)

func getDOMCSSImportRuleClass() DOMCSSImportRuleClass {
	_DOMCSSImportRuleClassOnce.Do(func() {
		_DOMCSSImportRuleClass = DOMCSSImportRuleClass{class: objc.GetClass("DOMCSSImportRule")}
	})
	return _DOMCSSImportRuleClass
}

// GetDOMCSSImportRuleClass returns the class object for DOMCSSImportRule.
func GetDOMCSSImportRuleClass() DOMCSSImportRuleClass {
	return getDOMCSSImportRuleClass()
}

type DOMCSSImportRuleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSImportRuleClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSImportRuleClass) Alloc() DOMCSSImportRule {
	rv := objc.Send[DOMCSSImportRule](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSImportRule.Href]
//   - [DOMCSSImportRule.Media]
//   - [DOMCSSImportRule.StyleSheet]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSImportRule
type DOMCSSImportRule struct {
	DOMCSSRule
}

// DOMCSSImportRuleFromID constructs a [DOMCSSImportRule] from an objc.ID.
func DOMCSSImportRuleFromID(id objc.ID) DOMCSSImportRule {
	return DOMCSSImportRule{DOMCSSRule: DOMCSSRuleFromID(id)}
}

// NOTE: DOMCSSImportRule adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSImportRule] class.
//
// # Instance Properties
//
//   - [IDOMCSSImportRule.Href]
//   - [IDOMCSSImportRule.Media]
//   - [IDOMCSSImportRule.StyleSheet]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSImportRule
type IDOMCSSImportRule interface {
	IDOMCSSRule

	// Topic: Instance Properties

	Href() string
	Media() IDOMMediaList
	StyleSheet() IDOMCSSStyleSheet
}

// Init initializes the instance.
func (d DOMCSSImportRule) Init() DOMCSSImportRule {
	rv := objc.Send[DOMCSSImportRule](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSImportRule) Autorelease() DOMCSSImportRule {
	rv := objc.Send[DOMCSSImportRule](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSImportRule creates a new DOMCSSImportRule instance.
func NewDOMCSSImportRule() DOMCSSImportRule {
	class := getDOMCSSImportRuleClass()
	rv := objc.Send[DOMCSSImportRule](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSImportRule/href
func (d DOMCSSImportRule) Href() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("href"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSImportRule/media
func (d DOMCSSImportRule) Media() IDOMMediaList {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("media"))
	return DOMMediaListFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSImportRule/styleSheet
func (d DOMCSSImportRule) StyleSheet() IDOMCSSStyleSheet {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("styleSheet"))
	return DOMCSSStyleSheetFromID(objc.ID(rv))
}
