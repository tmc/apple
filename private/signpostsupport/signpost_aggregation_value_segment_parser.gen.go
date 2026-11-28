// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAggregationValueSegmentParser] class.
var (
	_SignpostAggregationValueSegmentParserClass     SignpostAggregationValueSegmentParserClass
	_SignpostAggregationValueSegmentParserClassOnce sync.Once
)

func getSignpostAggregationValueSegmentParserClass() SignpostAggregationValueSegmentParserClass {
	_SignpostAggregationValueSegmentParserClassOnce.Do(func() {
		_SignpostAggregationValueSegmentParserClass = SignpostAggregationValueSegmentParserClass{class: objc.GetClass("_SignpostAggregationValueSegmentParser")}
	})
	return _SignpostAggregationValueSegmentParserClass
}

// GetSignpostAggregationValueSegmentParserClass returns the class object for _SignpostAggregationValueSegmentParser.
func GetSignpostAggregationValueSegmentParserClass() SignpostAggregationValueSegmentParserClass {
	return getSignpostAggregationValueSegmentParserClass()
}

type SignpostAggregationValueSegmentParserClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAggregationValueSegmentParserClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAggregationValueSegmentParserClass) Alloc() SignpostAggregationValueSegmentParser {
	rv := objc.SendIfResponds[SignpostAggregationValueSegmentParser](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAggregationValueSegmentParser._clearFields]
//   - [SignpostAggregationValueSegmentParser.Group]
//   - [SignpostAggregationValueSegmentParser.SetGroup]
//   - [SignpostAggregationValueSegmentParser.ProcessSegmentPlaceholderType]
//   - [SignpostAggregationValueSegmentParser.TelemetryEnabled]
//   - [SignpostAggregationValueSegmentParser.SetTelemetryEnabled]
//   - [SignpostAggregationValueSegmentParser.Type]
//   - [SignpostAggregationValueSegmentParser.SetType]
//   - [SignpostAggregationValueSegmentParser.Unit]
//   - [SignpostAggregationValueSegmentParser.SetUnit]
//   - [SignpostAggregationValueSegmentParser.Value]
//   - [SignpostAggregationValueSegmentParser.SetValue]
type SignpostAggregationValueSegmentParser struct {
	objectivec.Object
}

// SignpostAggregationValueSegmentParserFromID constructs a [SignpostAggregationValueSegmentParser] from an objc.ID.
func SignpostAggregationValueSegmentParserFromID(id objc.ID) SignpostAggregationValueSegmentParser {
	return SignpostAggregationValueSegmentParser{objectivec.Object{ID: id}}
}

// Ensure SignpostAggregationValueSegmentParser implements ISignpostAggregationValueSegmentParser.
var _ ISignpostAggregationValueSegmentParser = SignpostAggregationValueSegmentParser{}

// An interface definition for the [SignpostAggregationValueSegmentParser] class.
//
// # Methods
//
//   - [ISignpostAggregationValueSegmentParser._clearFields]
//   - [ISignpostAggregationValueSegmentParser.Group]
//   - [ISignpostAggregationValueSegmentParser.SetGroup]
//   - [ISignpostAggregationValueSegmentParser.ProcessSegmentPlaceholderType]
//   - [ISignpostAggregationValueSegmentParser.TelemetryEnabled]
//   - [ISignpostAggregationValueSegmentParser.SetTelemetryEnabled]
//   - [ISignpostAggregationValueSegmentParser.Type]
//   - [ISignpostAggregationValueSegmentParser.SetType]
//   - [ISignpostAggregationValueSegmentParser.Unit]
//   - [ISignpostAggregationValueSegmentParser.SetUnit]
//   - [ISignpostAggregationValueSegmentParser.Value]
//   - [ISignpostAggregationValueSegmentParser.SetValue]
type ISignpostAggregationValueSegmentParser interface {
	objectivec.IObject

	// Topic: Methods

	_clearFields()
	Group() string
	SetGroup(value string)
	ProcessSegmentPlaceholderType(segment objectivec.IObject, type_ byte) objectivec.IObject
	TelemetryEnabled() bool
	SetTelemetryEnabled(value bool)
	Type() string
	SetType(value string)
	Unit() string
	SetUnit(value string)
	Value() foundation.NSNumber
	SetValue(value foundation.NSNumber)
}

// Init initializes the instance.
func (s SignpostAggregationValueSegmentParser) Init() SignpostAggregationValueSegmentParser {
	rv := objc.SendIfResponds[SignpostAggregationValueSegmentParser](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAggregationValueSegmentParser) Autorelease() SignpostAggregationValueSegmentParser {
	rv := objc.SendIfResponds[SignpostAggregationValueSegmentParser](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAggregationValueSegmentParser creates a new SignpostAggregationValueSegmentParser instance.
func NewSignpostAggregationValueSegmentParser() SignpostAggregationValueSegmentParser {
	class := getSignpostAggregationValueSegmentParserClass()
	rv := objc.SendIfResponds[SignpostAggregationValueSegmentParser](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostAggregationValueSegmentParser) _clearFields() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_clearFields"))
}

// ClearFields is an exported wrapper for the private method _clearFields.
func (s SignpostAggregationValueSegmentParser) ClearFields() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_clearFields")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_clearFields"}
		return err
	}
	s._clearFields()
	return nil
}

// CanClearFields reports whether the receiver responds to the private selector _clearFields.
func (s SignpostAggregationValueSegmentParser) CanClearFields() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_clearFields"))
}
func (s SignpostAggregationValueSegmentParser) ProcessSegmentPlaceholderType(segment objectivec.IObject, type_ byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processSegment:placeholderType:"), segment, type_)
	return objectivec.Object{ID: rv}
}

func (s SignpostAggregationValueSegmentParser) Group() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("group"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationValueSegmentParser) SetGroup(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setGroup:"), objc.String(value))
}
func (s SignpostAggregationValueSegmentParser) TelemetryEnabled() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("telemetryEnabled"))
	return rv
}
func (s SignpostAggregationValueSegmentParser) SetTelemetryEnabled(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTelemetryEnabled:"), value)
}
func (s SignpostAggregationValueSegmentParser) Type() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationValueSegmentParser) SetType(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setType:"), objc.String(value))
}
func (s SignpostAggregationValueSegmentParser) Unit() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("unit"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationValueSegmentParser) SetUnit(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUnit:"), objc.String(value))
}
func (s SignpostAggregationValueSegmentParser) Value() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("value"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationValueSegmentParser) SetValue(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setValue:"), value)
}
