// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// _SignpostAggregationValue protocol.
type SignpostAggregationValue interface {
	objectivec.IObject

	// _initWithParser protocol.
	_initWithParser(parser objectivec.IObject) objectivec.IObject
}

// SignpostAggregationValueObject wraps an existing Objective-C object that conforms to the SignpostAggregationValue protocol.
type SignpostAggregationValueObject struct {
	objectivec.Object
}

func (o SignpostAggregationValueObject) BaseObject() objectivec.Object {
	return o.Object
}

// SignpostAggregationValueObjectFromID constructs a [SignpostAggregationValueObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SignpostAggregationValueObjectFromID(id objc.ID) SignpostAggregationValueObject {
	return SignpostAggregationValueObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SignpostAggregationValueObject) _initWithParser(parser objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("_initWithParser:"), parser)
	return objectivec.Object{ID: rv}
}
