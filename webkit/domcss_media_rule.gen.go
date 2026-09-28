// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSMediaRule] class.
var (
	_DOMCSSMediaRuleClass     DOMCSSMediaRuleClass
	_DOMCSSMediaRuleClassOnce sync.Once
)

func getDOMCSSMediaRuleClass() DOMCSSMediaRuleClass {
	_DOMCSSMediaRuleClassOnce.Do(func() {
		_DOMCSSMediaRuleClass = DOMCSSMediaRuleClass{class: objc.GetClass("DOMCSSMediaRule")}
	})
	return _DOMCSSMediaRuleClass
}

// GetDOMCSSMediaRuleClass returns the class object for DOMCSSMediaRule.
func GetDOMCSSMediaRuleClass() DOMCSSMediaRuleClass {
	return getDOMCSSMediaRuleClass()
}

type DOMCSSMediaRuleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSMediaRuleClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSMediaRuleClass) Alloc() DOMCSSMediaRule {
	rv := objc.Send[DOMCSSMediaRule](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSMediaRule.CssRules]
//   - [DOMCSSMediaRule.Media]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSMediaRule
type DOMCSSMediaRule struct {
	DOMCSSRule
}

// DOMCSSMediaRuleFromID constructs a [DOMCSSMediaRule] from an objc.ID.
func DOMCSSMediaRuleFromID(id objc.ID) DOMCSSMediaRule {
	return DOMCSSMediaRule{DOMCSSRule: DOMCSSRuleFromID(id)}
}

// NOTE: DOMCSSMediaRule adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSMediaRule] class.
//
// # Instance Properties
//
//   - [IDOMCSSMediaRule.CssRules]
//   - [IDOMCSSMediaRule.Media]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSMediaRule
type IDOMCSSMediaRule interface {
	IDOMCSSRule

	// Topic: Instance Properties

	CssRules() IDOMCSSRuleList
	Media() IDOMMediaList
}

// Init initializes the instance.
func (d DOMCSSMediaRule) Init() DOMCSSMediaRule {
	rv := objc.Send[DOMCSSMediaRule](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSMediaRule) Autorelease() DOMCSSMediaRule {
	rv := objc.Send[DOMCSSMediaRule](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSMediaRule creates a new DOMCSSMediaRule instance.
func NewDOMCSSMediaRule() DOMCSSMediaRule {
	class := getDOMCSSMediaRuleClass()
	rv := objc.Send[DOMCSSMediaRule](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSMediaRule/cssRules
func (d DOMCSSMediaRule) CssRules() IDOMCSSRuleList {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cssRules"))
	return DOMCSSRuleListFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSMediaRule/media
func (d DOMCSSMediaRule) Media() IDOMMediaList {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("media"))
	return DOMMediaListFromID(objc.ID(rv))
}
