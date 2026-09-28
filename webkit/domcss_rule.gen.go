// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSRule] class.
var (
	_DOMCSSRuleClass     DOMCSSRuleClass
	_DOMCSSRuleClassOnce sync.Once
)

func getDOMCSSRuleClass() DOMCSSRuleClass {
	_DOMCSSRuleClassOnce.Do(func() {
		_DOMCSSRuleClass = DOMCSSRuleClass{class: objc.GetClass("DOMCSSRule")}
	})
	return _DOMCSSRuleClass
}

// GetDOMCSSRuleClass returns the class object for DOMCSSRule.
func GetDOMCSSRuleClass() DOMCSSRuleClass {
	return getDOMCSSRuleClass()
}

type DOMCSSRuleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSRuleClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSRuleClass) Alloc() DOMCSSRule {
	rv := objc.Send[DOMCSSRule](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSRule.CssText]
//   - [DOMCSSRule.SetCssText]
//   - [DOMCSSRule.ParentRule]
//   - [DOMCSSRule.ParentStyleSheet]
//   - [DOMCSSRule.Type]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSRule
type DOMCSSRule struct {
	DOMObject
}

// DOMCSSRuleFromID constructs a [DOMCSSRule] from an objc.ID.
func DOMCSSRuleFromID(id objc.ID) DOMCSSRule {
	return DOMCSSRule{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMCSSRule adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSRule] class.
//
// # Instance Properties
//
//   - [IDOMCSSRule.CssText]
//   - [IDOMCSSRule.SetCssText]
//   - [IDOMCSSRule.ParentRule]
//   - [IDOMCSSRule.ParentStyleSheet]
//   - [IDOMCSSRule.Type]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSRule
type IDOMCSSRule interface {
	IDOMObject

	// Topic: Instance Properties

	CssText() string
	SetCssText(value string)
	ParentRule() IDOMCSSRule
	ParentStyleSheet() IDOMCSSStyleSheet
	Type() uint16
}

// Init initializes the instance.
func (d DOMCSSRule) Init() DOMCSSRule {
	rv := objc.Send[DOMCSSRule](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSRule) Autorelease() DOMCSSRule {
	rv := objc.Send[DOMCSSRule](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSRule creates a new DOMCSSRule instance.
func NewDOMCSSRule() DOMCSSRule {
	class := getDOMCSSRuleClass()
	rv := objc.Send[DOMCSSRule](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSRule/cssText
func (d DOMCSSRule) CssText() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cssText"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMCSSRule) SetCssText(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCssText:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSRule/parent
func (d DOMCSSRule) ParentRule() IDOMCSSRule {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("parentRule"))
	return DOMCSSRuleFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSRule/parentStyleSheet
func (d DOMCSSRule) ParentStyleSheet() IDOMCSSStyleSheet {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("parentStyleSheet"))
	return DOMCSSStyleSheetFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSRule/type
func (d DOMCSSRule) Type() uint16 {
	rv := objc.Send[uint16](d.ID, objc.Sel("type"))
	return rv
}
