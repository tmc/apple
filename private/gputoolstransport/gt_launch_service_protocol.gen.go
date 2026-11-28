// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTLaunchService protocol.
type GTLaunchService interface {
	objectivec.IObject

	// ForegroundServiceError protocol.
	ForegroundServiceError(service uint64) (bool, error)

	// LaunchReplayServiceError protocol.
	LaunchReplayServiceError(service objectivec.IObject) (bool, error)

	// ProcessStateForServiceCompletionHandler protocol.
	ProcessStateForServiceCompletionHandler(service uint64, handler GTProcessStateErrorHandler)

	// ResumeServiceError protocol.
	ResumeServiceError(service uint64) (bool, error)

	// SymbolicatorForServiceCompletionHandler protocol.
	SymbolicatorForServiceCompletionHandler(service uint64, handler DataHandler)
}

// GTLaunchServiceObject wraps an existing Objective-C object that conforms to the GTLaunchService protocol.
type GTLaunchServiceObject struct {
	objectivec.Object
}

func (o GTLaunchServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTLaunchServiceObjectFromID constructs a [GTLaunchServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTLaunchServiceObjectFromID(id objc.ID) GTLaunchServiceObject {
	return GTLaunchServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTLaunchServiceObject) ForegroundServiceError(service uint64) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("foregroundService:error:"), service)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GTLaunchServiceObject) LaunchReplayServiceError(service objectivec.IObject) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("launchReplayService:error:"), service)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GTLaunchServiceObject) ProcessStateForServiceCompletionHandler(service uint64, handler GTProcessStateErrorHandler) {
	_block1, _ := NewGTProcessStateErrorBlock(handler)
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("processStateForService:completionHandler:"), service, _block1)
}
func (o GTLaunchServiceObject) ResumeServiceError(service uint64) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("resumeService:error:"), service)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GTLaunchServiceObject) SymbolicatorForServiceCompletionHandler(service uint64, handler DataHandler) {
	_block1, _ := NewDataBlock(handler)
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("symbolicatorForService:completionHandler:"), service, _block1)
}
