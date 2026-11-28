// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSDraggingSource protocol.
type NSDraggingSource interface {
	objectivec.IObject

	// DraggingSessionEndedAtPointOperation protocol.
	DraggingSessionEndedAtPointOperation(session objectivec.IObject, point corefoundation.CGPoint, operation uint64)

	// DraggingSessionMovedToPoint protocol.
	DraggingSessionMovedToPoint(session objectivec.IObject, point corefoundation.CGPoint)

	// DraggingSessionSourceOperationMaskForDraggingContext protocol.
	DraggingSessionSourceOperationMaskForDraggingContext(session objectivec.IObject, context int64) uint64

	// DraggingSessionWillBeginAtPoint protocol.
	DraggingSessionWillBeginAtPoint(session objectivec.IObject, point corefoundation.CGPoint)

	// IgnoreModifierKeysForDraggingSession protocol.
	IgnoreModifierKeysForDraggingSession(session objectivec.IObject) bool
}

// NSDraggingSourceObject wraps an existing Objective-C object that conforms to the NSDraggingSource protocol.
type NSDraggingSourceObject struct {
	objectivec.Object
}

func (o NSDraggingSourceObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSDraggingSourceObjectFromID constructs a [NSDraggingSourceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSDraggingSourceObjectFromID(id objc.ID) NSDraggingSourceObject {
	return NSDraggingSourceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSDraggingSourceObject) DraggingSessionEndedAtPointOperation(session objectivec.IObject, point corefoundation.CGPoint, operation uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("draggingSession:endedAtPoint:operation:"), session, point, operation)
}
func (o NSDraggingSourceObject) DraggingSessionMovedToPoint(session objectivec.IObject, point corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("draggingSession:movedToPoint:"), session, point)
}
func (o NSDraggingSourceObject) DraggingSessionSourceOperationMaskForDraggingContext(session objectivec.IObject, context int64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("draggingSession:sourceOperationMaskForDraggingContext:"), session, context)
	return rv
}
func (o NSDraggingSourceObject) DraggingSessionWillBeginAtPoint(session objectivec.IObject, point corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("draggingSession:willBeginAtPoint:"), session, point)
}
func (o NSDraggingSourceObject) IgnoreModifierKeysForDraggingSession(session objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("ignoreModifierKeysForDraggingSession:"), session)
	return rv
}
