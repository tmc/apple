// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLCommandEncoder protocol.
type MTLCommandEncoder interface {
	objectivec.IObject

	// EndEncoding protocol.
	EndEncoding()

	// BarrierAfterQueueStagesBeforeStages protocol.
	BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64)

	// InsertDebugSignpost protocol.
	InsertDebugSignpost(signpost objectivec.IObject)

	// PushDebugGroup protocol.
	PushDebugGroup(group objectivec.IObject)

	// PopDebugGroup protocol.
	PopDebugGroup()
}

// MTLCommandEncoderObject wraps an existing Objective-C object that conforms to the MTLCommandEncoder protocol.
type MTLCommandEncoderObject struct {
	objectivec.Object
}

func (o MTLCommandEncoderObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLCommandEncoderObjectFromID constructs a [MTLCommandEncoderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLCommandEncoderObjectFromID(id objc.ID) MTLCommandEncoderObject {
	return MTLCommandEncoderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLCommandEncoderObject) EndEncoding() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("endEncoding"))
}
func (o MTLCommandEncoderObject) BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("barrierAfterQueueStages:beforeStages:"), stages, stages2)
}
func (o MTLCommandEncoderObject) InsertDebugSignpost(signpost objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("insertDebugSignpost:"), signpost)
}
func (o MTLCommandEncoderObject) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pushDebugGroup:"), group)
}
func (o MTLCommandEncoderObject) PopDebugGroup() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("popDebugGroup"))
}
