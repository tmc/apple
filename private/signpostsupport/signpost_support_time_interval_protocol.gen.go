// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SignpostSupportTimeInterval protocol.
type SignpostSupportTimeInterval interface {
	objectivec.IObject

	// EndMachContinuousTime protocol.
	EndMachContinuousTime() uint64

	// DurationSeconds protocol.
	DurationSeconds() float32

	// StartMachContinuousTime protocol.
	StartMachContinuousTime() uint64

	// DurationMachContinuousTime protocol.
	DurationMachContinuousTime() uint64

	// DurationMs protocol.
	DurationMs() float64

	// StartMs protocol.
	StartMs() float64

	// DurationNanoseconds protocol.
	DurationNanoseconds() uint64

	// EndMs protocol.
	EndMs() float64

	// EndNanoseconds protocol.
	EndNanoseconds() uint64

	// EndSeconds protocol.
	EndSeconds() float64

	// StartNanoseconds protocol.
	StartNanoseconds() uint64

	// StartSeconds protocol.
	StartSeconds() float64

	// TimebaseRatio protocol.
	TimebaseRatio() float64
}

// SignpostSupportTimeIntervalObject wraps an existing Objective-C object that conforms to the SignpostSupportTimeInterval protocol.
type SignpostSupportTimeIntervalObject struct {
	objectivec.Object
}

func (o SignpostSupportTimeIntervalObject) BaseObject() objectivec.Object {
	return o.Object
}

// SignpostSupportTimeIntervalObjectFromID constructs a [SignpostSupportTimeIntervalObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SignpostSupportTimeIntervalObjectFromID(id objc.ID) SignpostSupportTimeIntervalObject {
	return SignpostSupportTimeIntervalObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SignpostSupportTimeIntervalObject) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (o SignpostSupportTimeIntervalObject) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](o.ID, objc.Sel("durationSeconds"))
	return rv
}
func (o SignpostSupportTimeIntervalObject) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (o SignpostSupportTimeIntervalObject) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (o SignpostSupportTimeIntervalObject) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("durationMs"))
	return rv
}
func (o SignpostSupportTimeIntervalObject) StartMs() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("startMs"))
	return rv
}
func (o SignpostSupportTimeIntervalObject) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (o SignpostSupportTimeIntervalObject) EndMs() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("endMs"))
	return rv
}
func (o SignpostSupportTimeIntervalObject) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (o SignpostSupportTimeIntervalObject) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("endSeconds"))
	return rv
}
func (o SignpostSupportTimeIntervalObject) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (o SignpostSupportTimeIntervalObject) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("startSeconds"))
	return rv
}
func (o SignpostSupportTimeIntervalObject) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("timebaseRatio"))
	return rv
}
