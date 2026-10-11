// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SignpostPredicateProducer protocol.
type SignpostPredicateProducer interface {
	objectivec.IObject
}

// SignpostPredicateProducerObject wraps an existing Objective-C object that conforms to the SignpostPredicateProducer protocol.
type SignpostPredicateProducerObject struct {
	objectivec.Object
}

func (o SignpostPredicateProducerObject) BaseObject() objectivec.Object {
	return o.Object
}

// SignpostPredicateProducerObjectFromID constructs a [SignpostPredicateProducerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SignpostPredicateProducerObjectFromID(id objc.ID) SignpostPredicateProducerObject {
	return SignpostPredicateProducerObject{
		Object: objectivec.ObjectFromID(id),
	}
}
