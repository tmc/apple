// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSPageRule] class.
var (
	_DOMCSSPageRuleClass     DOMCSSPageRuleClass
	_DOMCSSPageRuleClassOnce sync.Once
)

func getDOMCSSPageRuleClass() DOMCSSPageRuleClass {
	_DOMCSSPageRuleClassOnce.Do(func() {
		_DOMCSSPageRuleClass = DOMCSSPageRuleClass{class: objc.GetClass("DOMCSSPageRule")}
	})
	return _DOMCSSPageRuleClass
}

// GetDOMCSSPageRuleClass returns the class object for DOMCSSPageRule.
func GetDOMCSSPageRuleClass() DOMCSSPageRuleClass {
	return getDOMCSSPageRuleClass()
}

type DOMCSSPageRuleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSPageRuleClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSPageRuleClass) Alloc() DOMCSSPageRule {
	rv := objc.Send[DOMCSSPageRule](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSPageRule.SelectorText]
//   - [DOMCSSPageRule.SetSelectorText]
//   - [DOMCSSPageRule.Style]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSPageRule
type DOMCSSPageRule struct {
	DOMCSSRule
}

// DOMCSSPageRuleFromID constructs a [DOMCSSPageRule] from an objc.ID.
func DOMCSSPageRuleFromID(id objc.ID) DOMCSSPageRule {
	return DOMCSSPageRule{DOMCSSRule: DOMCSSRuleFromID(id)}
}

// NOTE: DOMCSSPageRule adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSPageRule] class.
//
// # Instance Properties
//
//   - [IDOMCSSPageRule.SelectorText]
//   - [IDOMCSSPageRule.SetSelectorText]
//   - [IDOMCSSPageRule.Style]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSPageRule
type IDOMCSSPageRule interface {
	IDOMCSSRule

	// Topic: Instance Properties

	SelectorText() string
	SetSelectorText(value string)
	Style() IDOMCSSStyleDeclaration
}

// Init initializes the instance.
func (d DOMCSSPageRule) Init() DOMCSSPageRule {
	rv := objc.Send[DOMCSSPageRule](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSPageRule) Autorelease() DOMCSSPageRule {
	rv := objc.Send[DOMCSSPageRule](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSPageRule creates a new DOMCSSPageRule instance.
func NewDOMCSSPageRule() DOMCSSPageRule {
	class := getDOMCSSPageRuleClass()
	rv := objc.Send[DOMCSSPageRule](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSPageRule/selectorText
func (d DOMCSSPageRule) SelectorText() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("selectorText"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMCSSPageRule) SetSelectorText(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSelectorText:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSPageRule/style
func (d DOMCSSPageRule) Style() IDOMCSSStyleDeclaration {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("style"))
	return DOMCSSStyleDeclarationFromID(objc.ID(rv))
}
