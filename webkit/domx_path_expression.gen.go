// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMXPathExpression] class.
var (
	_DOMXPathExpressionClass     DOMXPathExpressionClass
	_DOMXPathExpressionClassOnce sync.Once
)

func getDOMXPathExpressionClass() DOMXPathExpressionClass {
	_DOMXPathExpressionClassOnce.Do(func() {
		_DOMXPathExpressionClass = DOMXPathExpressionClass{class: objc.GetClass("DOMXPathExpression")}
	})
	return _DOMXPathExpressionClass
}

// GetDOMXPathExpressionClass returns the class object for DOMXPathExpression.
func GetDOMXPathExpressionClass() DOMXPathExpressionClass {
	return getDOMXPathExpressionClass()
}

type DOMXPathExpressionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMXPathExpressionClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMXPathExpressionClass) Alloc() DOMXPathExpression {
	rv := objc.Send[DOMXPathExpression](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMXPathExpression
type DOMXPathExpression struct {
	DOMObject
}

// DOMXPathExpressionFromID constructs a [DOMXPathExpression] from an objc.ID.
func DOMXPathExpressionFromID(id objc.ID) DOMXPathExpression {
	return DOMXPathExpression{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMXPathExpression adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMXPathExpression] class.
//
// See: https://developer.apple.com/documentation/WebKit/DOMXPathExpression
type IDOMXPathExpression interface {
	IDOMObject
}

// Init initializes the instance.
func (d DOMXPathExpression) Init() DOMXPathExpression {
	rv := objc.Send[DOMXPathExpression](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMXPathExpression) Autorelease() DOMXPathExpression {
	rv := objc.Send[DOMXPathExpression](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMXPathExpression creates a new DOMXPathExpression instance.
func NewDOMXPathExpression() DOMXPathExpression {
	class := getDOMXPathExpressionClass()
	rv := objc.Send[DOMXPathExpression](objc.ID(class.class), objc.Sel("new"))
	return rv
}
