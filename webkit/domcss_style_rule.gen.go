// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSStyleRule] class.
var (
	_DOMCSSStyleRuleClass     DOMCSSStyleRuleClass
	_DOMCSSStyleRuleClassOnce sync.Once
)

func getDOMCSSStyleRuleClass() DOMCSSStyleRuleClass {
	_DOMCSSStyleRuleClassOnce.Do(func() {
		_DOMCSSStyleRuleClass = DOMCSSStyleRuleClass{class: objc.GetClass("DOMCSSStyleRule")}
	})
	return _DOMCSSStyleRuleClass
}

// GetDOMCSSStyleRuleClass returns the class object for DOMCSSStyleRule.
func GetDOMCSSStyleRuleClass() DOMCSSStyleRuleClass {
	return getDOMCSSStyleRuleClass()
}

type DOMCSSStyleRuleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSStyleRuleClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSStyleRuleClass) Alloc() DOMCSSStyleRule {
	rv := objc.Send[DOMCSSStyleRule](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSStyleRule.SelectorText]
//   - [DOMCSSStyleRule.SetSelectorText]
//   - [DOMCSSStyleRule.Style]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleRule
type DOMCSSStyleRule struct {
	DOMCSSRule
}

// DOMCSSStyleRuleFromID constructs a [DOMCSSStyleRule] from an objc.ID.
func DOMCSSStyleRuleFromID(id objc.ID) DOMCSSStyleRule {
	return DOMCSSStyleRule{DOMCSSRule: DOMCSSRuleFromID(id)}
}

// NOTE: DOMCSSStyleRule adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSStyleRule] class.
//
// # Instance Properties
//
//   - [IDOMCSSStyleRule.SelectorText]
//   - [IDOMCSSStyleRule.SetSelectorText]
//   - [IDOMCSSStyleRule.Style]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleRule
type IDOMCSSStyleRule interface {
	IDOMCSSRule

	// Topic: Instance Properties

	SelectorText() string
	SetSelectorText(value string)
	Style() IDOMCSSStyleDeclaration
}

// Init initializes the instance.
func (d DOMCSSStyleRule) Init() DOMCSSStyleRule {
	rv := objc.Send[DOMCSSStyleRule](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSStyleRule) Autorelease() DOMCSSStyleRule {
	rv := objc.Send[DOMCSSStyleRule](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSStyleRule creates a new DOMCSSStyleRule instance.
func NewDOMCSSStyleRule() DOMCSSStyleRule {
	class := getDOMCSSStyleRuleClass()
	rv := objc.Send[DOMCSSStyleRule](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleRule/selectorText
func (d DOMCSSStyleRule) SelectorText() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("selectorText"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMCSSStyleRule) SetSelectorText(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSelectorText:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleRule/style
func (d DOMCSSStyleRule) Style() IDOMCSSStyleDeclaration {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("style"))
	return DOMCSSStyleDeclarationFromID(objc.ID(rv))
}
