// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSFontFaceRule] class.
var (
	_DOMCSSFontFaceRuleClass     DOMCSSFontFaceRuleClass
	_DOMCSSFontFaceRuleClassOnce sync.Once
)

func getDOMCSSFontFaceRuleClass() DOMCSSFontFaceRuleClass {
	_DOMCSSFontFaceRuleClassOnce.Do(func() {
		_DOMCSSFontFaceRuleClass = DOMCSSFontFaceRuleClass{class: objc.GetClass("DOMCSSFontFaceRule")}
	})
	return _DOMCSSFontFaceRuleClass
}

// GetDOMCSSFontFaceRuleClass returns the class object for DOMCSSFontFaceRule.
func GetDOMCSSFontFaceRuleClass() DOMCSSFontFaceRuleClass {
	return getDOMCSSFontFaceRuleClass()
}

type DOMCSSFontFaceRuleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSFontFaceRuleClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSFontFaceRuleClass) Alloc() DOMCSSFontFaceRule {
	rv := objc.Send[DOMCSSFontFaceRule](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSFontFaceRule.Style]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSFontFaceRule
type DOMCSSFontFaceRule struct {
	DOMCSSRule
}

// DOMCSSFontFaceRuleFromID constructs a [DOMCSSFontFaceRule] from an objc.ID.
func DOMCSSFontFaceRuleFromID(id objc.ID) DOMCSSFontFaceRule {
	return DOMCSSFontFaceRule{DOMCSSRule: DOMCSSRuleFromID(id)}
}

// NOTE: DOMCSSFontFaceRule adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSFontFaceRule] class.
//
// # Instance Properties
//
//   - [IDOMCSSFontFaceRule.Style]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSFontFaceRule
type IDOMCSSFontFaceRule interface {
	IDOMCSSRule

	// Topic: Instance Properties

	Style() IDOMCSSStyleDeclaration
}

// Init initializes the instance.
func (d DOMCSSFontFaceRule) Init() DOMCSSFontFaceRule {
	rv := objc.Send[DOMCSSFontFaceRule](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSFontFaceRule) Autorelease() DOMCSSFontFaceRule {
	rv := objc.Send[DOMCSSFontFaceRule](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSFontFaceRule creates a new DOMCSSFontFaceRule instance.
func NewDOMCSSFontFaceRule() DOMCSSFontFaceRule {
	class := getDOMCSSFontFaceRuleClass()
	rv := objc.Send[DOMCSSFontFaceRule](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSFontFaceRule/style
func (d DOMCSSFontFaceRule) Style() IDOMCSSStyleDeclaration {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("style"))
	return DOMCSSStyleDeclarationFromID(objc.ID(rv))
}
