// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTServiceProvider protocol.
type GTServiceProvider interface {
	objectivec.IObject

	// AllServices protocol.
	AllServices() objectivec.IObject

	// DeregisterService protocol.
	DeregisterService(service uint64)

	// RegisterServiceForProcess protocol.
	RegisterServiceForProcess(service objectivec.IObject, process objectivec.IObject)

	// WaitForServiceCompletionHandler protocol.
	WaitForServiceCompletionHandler(service objectivec.IObject, handler ErrorHandler)

	// WaitForServiceError protocol.
	WaitForServiceError(service objectivec.IObject) (bool, error)
}

// GTServiceProviderObject wraps an existing Objective-C object that conforms to the GTServiceProvider protocol.
type GTServiceProviderObject struct {
	objectivec.Object
}

func (o GTServiceProviderObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTServiceProviderObjectFromID constructs a [GTServiceProviderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTServiceProviderObjectFromID(id objc.ID) GTServiceProviderObject {
	return GTServiceProviderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTServiceProviderObject) AllServices() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("allServices"))
	return objectivec.Object{ID: rv}
}
func (o GTServiceProviderObject) DeregisterService(service uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deregisterService:"), service)
}
func (o GTServiceProviderObject) RegisterServiceForProcess(service objectivec.IObject, process objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("registerService:forProcess:"), service, process)
}
func (o GTServiceProviderObject) WaitForServiceCompletionHandler(service objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitForService:completionHandler:"), service, _block1)
}
func (o GTServiceProviderObject) WaitForServiceError(service objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("waitForService:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "waitForService:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("waitForService:error:"), service)
	if err != nil {
		return false, err
	}
	return rv, nil
}
