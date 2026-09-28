// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMXPathResult] class.
var (
	_DOMXPathResultClass     DOMXPathResultClass
	_DOMXPathResultClassOnce sync.Once
)

func getDOMXPathResultClass() DOMXPathResultClass {
	_DOMXPathResultClassOnce.Do(func() {
		_DOMXPathResultClass = DOMXPathResultClass{class: objc.GetClass("DOMXPathResult")}
	})
	return _DOMXPathResultClass
}

// GetDOMXPathResultClass returns the class object for DOMXPathResult.
func GetDOMXPathResultClass() DOMXPathResultClass {
	return getDOMXPathResultClass()
}

type DOMXPathResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMXPathResultClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMXPathResultClass) Alloc() DOMXPathResult {
	rv := objc.Send[DOMXPathResult](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMXPathResult.BooleanValue]
//   - [DOMXPathResult.InvalidIteratorState]
//   - [DOMXPathResult.NumberValue]
//   - [DOMXPathResult.ResultType]
//   - [DOMXPathResult.SingleNodeValue]
//   - [DOMXPathResult.SnapshotLength]
//   - [DOMXPathResult.StringValue]
//
// See: https://developer.apple.com/documentation/WebKit/DOMXPathResult
type DOMXPathResult struct {
	DOMObject
}

// DOMXPathResultFromID constructs a [DOMXPathResult] from an objc.ID.
func DOMXPathResultFromID(id objc.ID) DOMXPathResult {
	return DOMXPathResult{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMXPathResult adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMXPathResult] class.
//
// # Instance Properties
//
//   - [IDOMXPathResult.BooleanValue]
//   - [IDOMXPathResult.InvalidIteratorState]
//   - [IDOMXPathResult.NumberValue]
//   - [IDOMXPathResult.ResultType]
//   - [IDOMXPathResult.SingleNodeValue]
//   - [IDOMXPathResult.SnapshotLength]
//   - [IDOMXPathResult.StringValue]
//
// See: https://developer.apple.com/documentation/WebKit/DOMXPathResult
type IDOMXPathResult interface {
	IDOMObject

	// Topic: Instance Properties

	BooleanValue() bool
	InvalidIteratorState() bool
	NumberValue() float64
	ResultType() uint16
	SingleNodeValue() IDOMNode
	SnapshotLength() uint32
	StringValue() string
}

// Init initializes the instance.
func (d DOMXPathResult) Init() DOMXPathResult {
	rv := objc.Send[DOMXPathResult](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMXPathResult) Autorelease() DOMXPathResult {
	rv := objc.Send[DOMXPathResult](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMXPathResult creates a new DOMXPathResult instance.
func NewDOMXPathResult() DOMXPathResult {
	class := getDOMXPathResultClass()
	rv := objc.Send[DOMXPathResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMXPathResult/booleanValue
func (d DOMXPathResult) BooleanValue() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("booleanValue"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMXPathResult/invalidIteratorState
func (d DOMXPathResult) InvalidIteratorState() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("invalidIteratorState"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMXPathResult/numberValue
func (d DOMXPathResult) NumberValue() float64 {
	rv := objc.Send[float64](d.ID, objc.Sel("numberValue"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMXPathResult/resultType
func (d DOMXPathResult) ResultType() uint16 {
	rv := objc.Send[uint16](d.ID, objc.Sel("resultType"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMXPathResult/singleNodeValue
func (d DOMXPathResult) SingleNodeValue() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("singleNodeValue"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMXPathResult/snapshotLength
func (d DOMXPathResult) SnapshotLength() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("snapshotLength"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMXPathResult/stringValue
func (d DOMXPathResult) StringValue() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("stringValue"))
	return foundation.NSStringFromID(rv).String()
}
