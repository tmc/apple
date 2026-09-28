// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSCharsetRule] class.
var (
	_DOMCSSCharsetRuleClass     DOMCSSCharsetRuleClass
	_DOMCSSCharsetRuleClassOnce sync.Once
)

func getDOMCSSCharsetRuleClass() DOMCSSCharsetRuleClass {
	_DOMCSSCharsetRuleClassOnce.Do(func() {
		_DOMCSSCharsetRuleClass = DOMCSSCharsetRuleClass{class: objc.GetClass("DOMCSSCharsetRule")}
	})
	return _DOMCSSCharsetRuleClass
}

// GetDOMCSSCharsetRuleClass returns the class object for DOMCSSCharsetRule.
func GetDOMCSSCharsetRuleClass() DOMCSSCharsetRuleClass {
	return getDOMCSSCharsetRuleClass()
}

type DOMCSSCharsetRuleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSCharsetRuleClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSCharsetRuleClass) Alloc() DOMCSSCharsetRule {
	rv := objc.Send[DOMCSSCharsetRule](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSCharsetRule.Encoding]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSCharsetRule
type DOMCSSCharsetRule struct {
	DOMCSSRule
}

// DOMCSSCharsetRuleFromID constructs a [DOMCSSCharsetRule] from an objc.ID.
func DOMCSSCharsetRuleFromID(id objc.ID) DOMCSSCharsetRule {
	return DOMCSSCharsetRule{DOMCSSRule: DOMCSSRuleFromID(id)}
}

// NOTE: DOMCSSCharsetRule adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSCharsetRule] class.
//
// # Instance Properties
//
//   - [IDOMCSSCharsetRule.Encoding]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSCharsetRule
type IDOMCSSCharsetRule interface {
	IDOMCSSRule

	// Topic: Instance Properties

	Encoding() string
}

// Init initializes the instance.
func (d DOMCSSCharsetRule) Init() DOMCSSCharsetRule {
	rv := objc.Send[DOMCSSCharsetRule](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSCharsetRule) Autorelease() DOMCSSCharsetRule {
	rv := objc.Send[DOMCSSCharsetRule](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSCharsetRule creates a new DOMCSSCharsetRule instance.
func NewDOMCSSCharsetRule() DOMCSSCharsetRule {
	class := getDOMCSSCharsetRuleClass()
	rv := objc.Send[DOMCSSCharsetRule](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSCharsetRule/encoding
func (d DOMCSSCharsetRule) Encoding() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("encoding"))
	return foundation.NSStringFromID(rv).String()
}
