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

	// LaunchDebugServiceError protocol.
	LaunchDebugServiceError(service objectivec.IObject) (bool, error)

	// LaunchMLReplayServiceError protocol.
	LaunchMLReplayServiceError(service objectivec.IObject) (bool, error)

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
	if !objc.RespondsToSelector(o.ID, objc.Sel("foregroundService:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "foregroundService:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("foregroundService:error:"), service)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GTLaunchServiceObject) LaunchDebugServiceError(service objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("launchDebugService:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "launchDebugService:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("launchDebugService:error:"), service)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GTLaunchServiceObject) LaunchMLReplayServiceError(service objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("launchMLReplayService:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "launchMLReplayService:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("launchMLReplayService:error:"), service)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GTLaunchServiceObject) LaunchReplayServiceError(service objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("launchReplayService:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "launchReplayService:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("launchReplayService:error:"), service)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GTLaunchServiceObject) ProcessStateForServiceCompletionHandler(service uint64, handler GTProcessStateErrorHandler) {
	_block1, _cleanup1 := NewGTProcessStateErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("processStateForService:completionHandler:"), service, _block1)
}
func (o GTLaunchServiceObject) ResumeServiceError(service uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("resumeService:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "resumeService:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("resumeService:error:"), service)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GTLaunchServiceObject) SymbolicatorForServiceCompletionHandler(service uint64, handler DataHandler) {
	_block1, _cleanup1 := NewDataBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("symbolicatorForService:completionHandler:"), service, _block1)
}
