// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTOSLogLoaderVisitor protocol.
type DTOSLogLoaderVisitor interface {
	objectivec.IObject

	// AddPidToExecEntriesFromMapping protocol.
	AddPidToExecEntriesFromMapping(mapping objectivec.IObject)

	// EncounteredBackdatedEvent protocol.
	EncounteredBackdatedEvent() bool

	// FailureReason protocol.
	FailureReason() objectivec.IObject

	// IsFetchComplete protocol.
	IsFetchComplete() bool

	// LastMachContinuousTime protocol.
	LastMachContinuousTime() uint64

	// LostEventsSinceLastVisit protocol.
	LostEventsSinceLastVisit() uint32

	// NextOutputBytes protocol.
	NextOutputBytes() objectivec.IObject

	// SetEncounteredBackdatedEvent protocol.
	SetEncounteredBackdatedEvent(event bool)

	// SetFailureReason protocol.
	SetFailureReason(reason objectivec.IObject)

	// SetFetchComplete protocol.
	SetFetchComplete(complete bool)

	// SetLastMachContinuousTime protocol.
	SetLastMachContinuousTime(time uint64)

	// SetLostEventsSinceLastVisit protocol.
	SetLostEventsSinceLastVisit(visit uint32)

	// SetNextOutputBytes protocol.
	SetNextOutputBytes(bytes objectivec.IObject)
}

// DTOSLogLoaderVisitorObject wraps an existing Objective-C object that conforms to the DTOSLogLoaderVisitor protocol.
type DTOSLogLoaderVisitorObject struct {
	objectivec.Object
}

func (o DTOSLogLoaderVisitorObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTOSLogLoaderVisitorObjectFromID constructs a [DTOSLogLoaderVisitorObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTOSLogLoaderVisitorObjectFromID(id objc.ID) DTOSLogLoaderVisitorObject {
	return DTOSLogLoaderVisitorObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTOSLogLoaderVisitorObject) AddPidToExecEntriesFromMapping(mapping objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addPidToExecEntriesFromMapping:"), mapping)
}
func (o DTOSLogLoaderVisitorObject) EncounteredBackdatedEvent() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("encounteredBackdatedEvent"))
	return rv
}
func (o DTOSLogLoaderVisitorObject) FailureReason() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("failureReason"))
	return objectivec.Object{ID: rv}
}
func (o DTOSLogLoaderVisitorObject) IsFetchComplete() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isFetchComplete"))
	return rv
}
func (o DTOSLogLoaderVisitorObject) LastMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("lastMachContinuousTime"))
	return rv
}
func (o DTOSLogLoaderVisitorObject) LostEventsSinceLastVisit() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("lostEventsSinceLastVisit"))
	return rv
}
func (o DTOSLogLoaderVisitorObject) NextOutputBytes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("nextOutputBytes"))
	return objectivec.Object{ID: rv}
}
func (o DTOSLogLoaderVisitorObject) SetEncounteredBackdatedEvent(event bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEncounteredBackdatedEvent:"), event)
}
func (o DTOSLogLoaderVisitorObject) SetFailureReason(reason objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setFailureReason:"), reason)
}
func (o DTOSLogLoaderVisitorObject) SetFetchComplete(complete bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setFetchComplete:"), complete)
}
func (o DTOSLogLoaderVisitorObject) SetLastMachContinuousTime(time uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setLastMachContinuousTime:"), time)
}
func (o DTOSLogLoaderVisitorObject) SetLostEventsSinceLastVisit(visit uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setLostEventsSinceLastVisit:"), visit)
}
func (o DTOSLogLoaderVisitorObject) SetNextOutputBytes(bytes objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setNextOutputBytes:"), bytes)
}
