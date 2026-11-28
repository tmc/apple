// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// _SignpostAggregationCAPayloadGenerator protocol.
type SignpostAggregationCAPayloadGenerator interface {
	objectivec.IObject

	// _coreAnalyticsMaxFieldName protocol.
	_coreAnalyticsMaxFieldName() objectivec.IObject

	// _coreAnalyticsMinFieldName protocol.
	_coreAnalyticsMinFieldName() objectivec.IObject

	// _coreAnalyticsStdDevFieldName protocol.
	_coreAnalyticsStdDevFieldName() objectivec.IObject

	// _coreAnalyticsTotalFieldName protocol.
	_coreAnalyticsTotalFieldName() objectivec.IObject

	// GroupName protocol.
	GroupName() objectivec.IObject

	// Max protocol.
	Max() objectivec.IObject

	// Min protocol.
	Min() objectivec.IObject

	// ShouldAdd protocol.
	ShouldAdd() bool

	// Stddev protocol.
	Stddev() objectivec.IObject

	// Total protocol.
	Total() objectivec.IObject

	// Type protocol.
	Type() objectivec.IObject

	// Unit protocol.
	Unit() objectivec.IObject
}

// SignpostAggregationCAPayloadGeneratorObject wraps an existing Objective-C object that conforms to the SignpostAggregationCAPayloadGenerator protocol.
type SignpostAggregationCAPayloadGeneratorObject struct {
	objectivec.Object
}

func (o SignpostAggregationCAPayloadGeneratorObject) BaseObject() objectivec.Object {
	return o.Object
}

// SignpostAggregationCAPayloadGeneratorObjectFromID constructs a [SignpostAggregationCAPayloadGeneratorObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SignpostAggregationCAPayloadGeneratorObjectFromID(id objc.ID) SignpostAggregationCAPayloadGeneratorObject {
	return SignpostAggregationCAPayloadGeneratorObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SignpostAggregationCAPayloadGeneratorObject) _coreAnalyticsMaxFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("_coreAnalyticsMaxFieldName"))
	return objectivec.Object{ID: rv}
}
func (o SignpostAggregationCAPayloadGeneratorObject) _coreAnalyticsMinFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("_coreAnalyticsMinFieldName"))
	return objectivec.Object{ID: rv}
}
func (o SignpostAggregationCAPayloadGeneratorObject) _coreAnalyticsStdDevFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("_coreAnalyticsStdDevFieldName"))
	return objectivec.Object{ID: rv}
}
func (o SignpostAggregationCAPayloadGeneratorObject) _coreAnalyticsTotalFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("_coreAnalyticsTotalFieldName"))
	return objectivec.Object{ID: rv}
}
func (o SignpostAggregationCAPayloadGeneratorObject) GroupName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("groupName"))
	return objectivec.Object{ID: rv}
}
func (o SignpostAggregationCAPayloadGeneratorObject) Max() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("max"))
	return objectivec.Object{ID: rv}
}
func (o SignpostAggregationCAPayloadGeneratorObject) Min() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("min"))
	return objectivec.Object{ID: rv}
}
func (o SignpostAggregationCAPayloadGeneratorObject) ShouldAdd() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("shouldAdd"))
	return rv
}
func (o SignpostAggregationCAPayloadGeneratorObject) Stddev() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("stddev"))
	return objectivec.Object{ID: rv}
}
func (o SignpostAggregationCAPayloadGeneratorObject) Total() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("total"))
	return objectivec.Object{ID: rv}
}
func (o SignpostAggregationCAPayloadGeneratorObject) Type() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("type"))
	return objectivec.Object{ID: rv}
}
func (o SignpostAggregationCAPayloadGeneratorObject) Unit() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("unit"))
	return objectivec.Object{ID: rv}
}
