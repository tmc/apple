// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSStyleSheet] class.
var (
	_DOMCSSStyleSheetClass     DOMCSSStyleSheetClass
	_DOMCSSStyleSheetClassOnce sync.Once
)

func getDOMCSSStyleSheetClass() DOMCSSStyleSheetClass {
	_DOMCSSStyleSheetClassOnce.Do(func() {
		_DOMCSSStyleSheetClass = DOMCSSStyleSheetClass{class: objc.GetClass("DOMCSSStyleSheet")}
	})
	return _DOMCSSStyleSheetClass
}

// GetDOMCSSStyleSheetClass returns the class object for DOMCSSStyleSheet.
func GetDOMCSSStyleSheetClass() DOMCSSStyleSheetClass {
	return getDOMCSSStyleSheetClass()
}

type DOMCSSStyleSheetClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSStyleSheetClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSStyleSheetClass) Alloc() DOMCSSStyleSheet {
	rv := objc.Send[DOMCSSStyleSheet](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSStyleSheet.CssRules]
//   - [DOMCSSStyleSheet.OwnerRule]
//   - [DOMCSSStyleSheet.Rules]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleSheet
type DOMCSSStyleSheet struct {
	DOMStyleSheet
}

// DOMCSSStyleSheetFromID constructs a [DOMCSSStyleSheet] from an objc.ID.
func DOMCSSStyleSheetFromID(id objc.ID) DOMCSSStyleSheet {
	return DOMCSSStyleSheet{DOMStyleSheet: DOMStyleSheetFromID(id)}
}

// NOTE: DOMCSSStyleSheet adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSStyleSheet] class.
//
// # Instance Properties
//
//   - [IDOMCSSStyleSheet.CssRules]
//   - [IDOMCSSStyleSheet.OwnerRule]
//   - [IDOMCSSStyleSheet.Rules]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleSheet
type IDOMCSSStyleSheet interface {
	IDOMStyleSheet

	// Topic: Instance Properties

	CssRules() IDOMCSSRuleList
	OwnerRule() IDOMCSSRule
	Rules() IDOMCSSRuleList
}

// Init initializes the instance.
func (d DOMCSSStyleSheet) Init() DOMCSSStyleSheet {
	rv := objc.Send[DOMCSSStyleSheet](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSStyleSheet) Autorelease() DOMCSSStyleSheet {
	rv := objc.Send[DOMCSSStyleSheet](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSStyleSheet creates a new DOMCSSStyleSheet instance.
func NewDOMCSSStyleSheet() DOMCSSStyleSheet {
	class := getDOMCSSStyleSheetClass()
	rv := objc.Send[DOMCSSStyleSheet](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleSheet/cssRules
func (d DOMCSSStyleSheet) CssRules() IDOMCSSRuleList {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cssRules"))
	return DOMCSSRuleListFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleSheet/ownerRule
func (d DOMCSSStyleSheet) OwnerRule() IDOMCSSRule {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("ownerRule"))
	return DOMCSSRuleFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleSheet/rules
func (d DOMCSSStyleSheet) Rules() IDOMCSSRuleList {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("rules"))
	return DOMCSSRuleListFromID(objc.ID(rv))
}
