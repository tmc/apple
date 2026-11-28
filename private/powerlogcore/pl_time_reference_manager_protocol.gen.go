// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// PLTimeReferenceManager protocol.
type PLTimeReferenceManager interface {
	objectivec.IObject

	// CurrentTimeFromTimeReferenceToTimeReference protocol.
	CurrentTimeFromTimeReferenceToTimeReference(reference int64, reference2 int64) objectivec.IObject

	// HourBucketBaseSnapOffsetWithMonotonicTimeNow protocol.
	HourBucketBaseSnapOffsetWithMonotonicTimeNow(now int64) float64

	// InitialMonotonicTime protocol.
	InitialMonotonicTime() objectivec.IObject
}

// PLTimeReferenceManagerObject wraps an existing Objective-C object that conforms to the PLTimeReferenceManager protocol.
type PLTimeReferenceManagerObject struct {
	objectivec.Object
}

func (o PLTimeReferenceManagerObject) BaseObject() objectivec.Object {
	return o.Object
}

// PLTimeReferenceManagerObjectFromID constructs a [PLTimeReferenceManagerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func PLTimeReferenceManagerObjectFromID(id objc.ID) PLTimeReferenceManagerObject {
	return PLTimeReferenceManagerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o PLTimeReferenceManagerObject) CurrentTimeFromTimeReferenceToTimeReference(reference int64, reference2 int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("currentTimeFromTimeReference:toTimeReference:"), reference, reference2)
	return objectivec.Object{ID: rv}
}
func (o PLTimeReferenceManagerObject) HourBucketBaseSnapOffsetWithMonotonicTimeNow(now int64) float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("hourBucketBaseSnapOffsetWithMonotonicTimeNow:"), now)
	return rv
}
func (o PLTimeReferenceManagerObject) InitialMonotonicTime() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("initialMonotonicTime"))
	return objectivec.Object{ID: rv}
}
