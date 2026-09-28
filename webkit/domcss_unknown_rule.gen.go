// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSUnknownRule] class.
var (
	_DOMCSSUnknownRuleClass     DOMCSSUnknownRuleClass
	_DOMCSSUnknownRuleClassOnce sync.Once
)

func getDOMCSSUnknownRuleClass() DOMCSSUnknownRuleClass {
	_DOMCSSUnknownRuleClassOnce.Do(func() {
		_DOMCSSUnknownRuleClass = DOMCSSUnknownRuleClass{class: objc.GetClass("DOMCSSUnknownRule")}
	})
	return _DOMCSSUnknownRuleClass
}

// GetDOMCSSUnknownRuleClass returns the class object for DOMCSSUnknownRule.
func GetDOMCSSUnknownRuleClass() DOMCSSUnknownRuleClass {
	return getDOMCSSUnknownRuleClass()
}

type DOMCSSUnknownRuleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSUnknownRuleClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSUnknownRuleClass) Alloc() DOMCSSUnknownRule {
	rv := objc.Send[DOMCSSUnknownRule](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSUnknownRule
type DOMCSSUnknownRule struct {
	DOMCSSRule
}

// DOMCSSUnknownRuleFromID constructs a [DOMCSSUnknownRule] from an objc.ID.
func DOMCSSUnknownRuleFromID(id objc.ID) DOMCSSUnknownRule {
	return DOMCSSUnknownRule{DOMCSSRule: DOMCSSRuleFromID(id)}
}

// NOTE: DOMCSSUnknownRule adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSUnknownRule] class.
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSUnknownRule
type IDOMCSSUnknownRule interface {
	IDOMCSSRule
}

// Init initializes the instance.
func (d DOMCSSUnknownRule) Init() DOMCSSUnknownRule {
	rv := objc.Send[DOMCSSUnknownRule](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSUnknownRule) Autorelease() DOMCSSUnknownRule {
	rv := objc.Send[DOMCSSUnknownRule](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSUnknownRule creates a new DOMCSSUnknownRule instance.
func NewDOMCSSUnknownRule() DOMCSSUnknownRule {
	class := getDOMCSSUnknownRuleClass()
	rv := objc.Send[DOMCSSUnknownRule](objc.ID(class.class), objc.Sel("new"))
	return rv
}
