// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTDebugServiceObserver protocol.
type GTDebugServiceObserver interface {
	objectivec.IObject

	// DidEmitWarning protocol.
	DidEmitWarning(warning objectivec.IObject)

	// OperationDidComplete protocol.
	OperationDidComplete(complete int32)

	// ProfileStateDidChangeMessage protocol.
	ProfileStateDidChangeMessage(change int64, message objectivec.IObject)

	// ReplayerStateDidChange protocol.
	ReplayerStateDidChange(change objectivec.IObject)

	// SessionWillTerminate protocol.
	SessionWillTerminate(terminate int64)
}

// GTDebugServiceObserverObject wraps an existing Objective-C object that conforms to the GTDebugServiceObserver protocol.
type GTDebugServiceObserverObject struct {
	objectivec.Object
}

func (o GTDebugServiceObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTDebugServiceObserverObjectFromID constructs a [GTDebugServiceObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTDebugServiceObserverObjectFromID(id objc.ID) GTDebugServiceObserverObject {
	return GTDebugServiceObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTDebugServiceObserverObject) DidEmitWarning(warning objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("didEmitWarning:"), warning)
}
func (o GTDebugServiceObserverObject) OperationDidComplete(complete int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("operationDidComplete:"), complete)
}
func (o GTDebugServiceObserverObject) ProfileStateDidChangeMessage(change int64, message objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("profileStateDidChange:message:"), change, message)
}
func (o GTDebugServiceObserverObject) ReplayerStateDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("replayerStateDidChange:"), change)
}
func (o GTDebugServiceObserverObject) SessionWillTerminate(terminate int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sessionWillTerminate:"), terminate)
}
