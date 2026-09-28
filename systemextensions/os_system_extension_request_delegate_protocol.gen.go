// Code generated from Apple documentation for SystemExtensions. DO NOT EDIT.

package systemextensions

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A type that receives updates about the progress of a request.
//
// See: https://developer.apple.com/documentation/SystemExtensions/OSSystemExtensionRequestDelegate
type OSSystemExtensionRequestDelegate interface {
	objectivec.IObject

	// Tells the delegate that the manager completed the request.
	//
	// See: https://developer.apple.com/documentation/SystemExtensions/OSSystemExtensionRequestDelegate/request(_:didFinishWithResult:)
	RequestDidFinishWithResult(request IOSSystemExtensionRequest, result OSSystemExtensionRequestResult)

	// Tells the delegate the manager failed to complete the request.
	//
	// See: https://developer.apple.com/documentation/SystemExtensions/OSSystemExtensionRequestDelegate/request(_:didFailWithError:)
	RequestDidFailWithError(request IOSSystemExtensionRequest, error_ foundation.NSError)

	// Tells the delegate that the user must grant approval before the manager can activate the extension.
	//
	// See: https://developer.apple.com/documentation/SystemExtensions/OSSystemExtensionRequestDelegate/requestNeedsUserApproval(_:)
	RequestNeedsUserApproval(request IOSSystemExtensionRequest)

	// Tells the delegate that the user has a different version of the extension installed on their system.
	//
	// See: https://developer.apple.com/documentation/SystemExtensions/OSSystemExtensionRequestDelegate/request(_:actionForReplacingExtension:withExtension:)
	RequestActionForReplacingExtensionWithExtension(request IOSSystemExtensionRequest, existing IOSSystemExtensionProperties, ext IOSSystemExtensionProperties) OSSystemExtensionReplacementAction
}

// OSSystemExtensionRequestDelegateObject wraps an existing Objective-C object that conforms to the OSSystemExtensionRequestDelegate protocol.
type OSSystemExtensionRequestDelegateObject struct {
	objectivec.Object
}

func (o OSSystemExtensionRequestDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// OSSystemExtensionRequestDelegateObjectFromID constructs a [OSSystemExtensionRequestDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func OSSystemExtensionRequestDelegateObjectFromID(id objc.ID) OSSystemExtensionRequestDelegateObject {
	return OSSystemExtensionRequestDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that the manager completed the request.
//
// request: The request that completed.
//
// result: Additional information about the completion state.
//
// # Discussion
//
// If the request completes with the
// [OSSystemExtensionRequestWillCompleteAfterReboot] result, then the
// extension isn’t active until after the next restart. After restarting,
// the most recently-processed request determines the extension’s state.
// Consider the following scenarios:
//
// - Activate extension and restart: the extension is active upon restarting.
// - Activate extension, deactivate extension, and restart: the extension is
// inactive upon restarting.
//
// See: https://developer.apple.com/documentation/SystemExtensions/OSSystemExtensionRequestDelegate/request(_:didFinishWithResult:)
func (o OSSystemExtensionRequestDelegateObject) RequestDidFinishWithResult(request IOSSystemExtensionRequest, result OSSystemExtensionRequestResult) {
	objc.Send[struct{}](o.ID, objc.Sel("request:didFinishWithResult:"), request, result)
}

// Tells the delegate the manager failed to complete the request.
//
// request: The request that failed.
//
// error: The reason the request failed.
//
// See: https://developer.apple.com/documentation/SystemExtensions/OSSystemExtensionRequestDelegate/request(_:didFailWithError:)
func (o OSSystemExtensionRequestDelegateObject) RequestDidFailWithError(request IOSSystemExtensionRequest, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("request:didFailWithError:"), request, error_)
}

// Tells the delegate that the user must grant approval before the manager can
// activate the extension.
//
// # Discussion
//
// Activating an extension may require explicit user approval to proceed. For
// example, this occurs when the user hasn’t approved the extension. The
// manager calls this method to notify the delegate. Activation remains
// pending until the user grants or denies permission, or until the app quits.
//
// See: https://developer.apple.com/documentation/SystemExtensions/OSSystemExtensionRequestDelegate/requestNeedsUserApproval(_:)
func (o OSSystemExtensionRequestDelegateObject) RequestNeedsUserApproval(request IOSSystemExtensionRequest) {
	objc.Send[struct{}](o.ID, objc.Sel("requestNeedsUserApproval:"), request)
}

// Tells the delegate that the user has a different version of the extension
// installed on their system.
//
// request: The request that encountered a conflict.
//
// existing: A properties object that describes the installed version of the extension.
//
// ext: A properties object that describes the updated version of the extension.
//
// # Return Value
//
// A replacement action the manager should take to resolve the conflict.
//
// # Discussion
//
// The manager calls this method when it encounters an existing extension with
// the same team and bundle identifiers, but with different version
// identifiers. It uses the [CFBundleVersion] and [CFBundleShortVersionString]
// identifiers to determine if the existing and new versions differ. The
// delegate must make a decision on whether to replace the existing extension.
//
// Implement this method to return an
// [OSSystemExtensionRequest.ReplacementAction], which tells the manager what
// to do. If you return [OSSystemExtensionReplacementActionCancel], the
// manager aborts the installation and calls [RequestDidFailWithError], with
// the [OSSystemExtensionErrorRequestCanceled] error code.
//
// If the local system has System Extension developer mode enabled, the
// manager always calls this method when it finds an existing installation,
// even if the version identifiers match.
//
// See: https://developer.apple.com/documentation/SystemExtensions/OSSystemExtensionRequestDelegate/request(_:actionForReplacingExtension:withExtension:)
//
// [CFBundleShortVersionString]: https://developer.apple.com/documentation/BundleResources/Information-Property-List/CFBundleShortVersionString
// [CFBundleVersion]: https://developer.apple.com/documentation/BundleResources/Information-Property-List/CFBundleVersion
// [OSSystemExtensionRequest.ReplacementAction]: https://developer.apple.com/documentation/SystemExtensions/OSSystemExtensionRequest/ReplacementAction
func (o OSSystemExtensionRequestDelegateObject) RequestActionForReplacingExtensionWithExtension(request IOSSystemExtensionRequest, existing IOSSystemExtensionProperties, ext IOSSystemExtensionProperties) OSSystemExtensionReplacementAction {
	rv := objc.Send[OSSystemExtensionReplacementAction](o.ID, objc.Sel("request:actionForReplacingExtension:withExtension:"), request, existing, ext)
	return rv
}

// See: https://developer.apple.com/documentation/SystemExtensions/OSSystemExtensionRequestDelegate/request(_:foundProperties:)
func (o OSSystemExtensionRequestDelegateObject) RequestFoundProperties(request IOSSystemExtensionRequest, properties []OSSystemExtensionProperties) {
	objc.Send[struct{}](o.ID, objc.Sel("request:foundProperties:"), request, objectivec.IObjectSliceToNSArray(properties))
}

// OSSystemExtensionRequestDelegateConfig holds optional typed callbacks for [OSSystemExtensionRequestDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/systemextensions/ossystemextensionrequestdelegate
type OSSystemExtensionRequestDelegateConfig struct {

	// Handling Success and Failure
	// RequestDidFinishWithResult — Tells the delegate that the manager completed the request.
	RequestDidFinishWithResult func(request OSSystemExtensionRequest, result OSSystemExtensionRequestResult)
	// RequestDidFailWithError — Tells the delegate the manager failed to complete the request.
	RequestDidFailWithError func(request OSSystemExtensionRequest, error_ foundation.NSError)

	// Handling Indeterminate Installs
	// RequestNeedsUserApproval — Tells the delegate that the user must grant approval before the manager can activate the extension.
	RequestNeedsUserApproval func(request OSSystemExtensionRequest)
	// RequestActionForReplacingExtensionWithExtension — Tells the delegate that the user has a different version of the extension installed on their system.
	RequestActionForReplacingExtensionWithExtension func(request OSSystemExtensionRequest, existing OSSystemExtensionProperties, ext OSSystemExtensionProperties) OSSystemExtensionReplacementAction
}

// NewOSSystemExtensionRequestDelegate creates an Objective-C object implementing the [OSSystemExtensionRequestDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [OSSystemExtensionRequestDelegateObject] satisfies the [OSSystemExtensionRequestDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/systemextensions/ossystemextensionrequestdelegate
func NewOSSystemExtensionRequestDelegate(config OSSystemExtensionRequestDelegateConfig) OSSystemExtensionRequestDelegateObject {
	instance, err := delegateClassOSSystemExtensionRequestDelegate.New(&config, []bool{
		config.RequestDidFinishWithResult != nil,
		config.RequestDidFailWithError != nil,
		config.RequestNeedsUserApproval != nil,
		config.RequestActionForReplacingExtensionWithExtension != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewOSSystemExtensionRequestDelegate: %v", err))
	}
	return OSSystemExtensionRequestDelegateObjectFromID(instance)
}

// delegateClassOSSystemExtensionRequestDelegate holds the Objective-C classes behind
// [NewOSSystemExtensionRequestDelegate]. Its methods are shared by every object and find the
// object's [OSSystemExtensionRequestDelegateConfig] with [objc.DelegateConfig].
var delegateClassOSSystemExtensionRequestDelegate = objc.NewDelegateClass("OSSystemExtensionRequestDelegate",
	objc.DelegateMethod{
		Selector: "request:didFinishWithResult:",
		Fn: func(self objc.ID, _cmd objc.SEL, requestID objc.ID, result OSSystemExtensionRequestResult) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*OSSystemExtensionRequestDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RequestDidFinishWithResult == nil {
				return
			}
			fn := _delegateConfig.RequestDidFinishWithResult
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("OSSystemExtensionRequestDelegate", "request:didFinishWithResult:")
				}
			}()
			request := OSSystemExtensionRequestFromID(requestID)
			fn(request, result)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "request:didFailWithError:",
		Fn: func(self objc.ID, _cmd objc.SEL, requestID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*OSSystemExtensionRequestDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RequestDidFailWithError == nil {
				return
			}
			fn := _delegateConfig.RequestDidFailWithError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("OSSystemExtensionRequestDelegate", "request:didFailWithError:")
				}
			}()
			request := OSSystemExtensionRequestFromID(requestID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(request, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "requestNeedsUserApproval:",
		Fn: func(self objc.ID, _cmd objc.SEL, requestID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*OSSystemExtensionRequestDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RequestNeedsUserApproval == nil {
				return
			}
			fn := _delegateConfig.RequestNeedsUserApproval
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("OSSystemExtensionRequestDelegate", "requestNeedsUserApproval:")
				}
			}()
			request := OSSystemExtensionRequestFromID(requestID)
			fn(request)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "request:actionForReplacingExtension:withExtension:",
		Fn: func(self objc.ID, _cmd objc.SEL, requestID objc.ID, existingID objc.ID, extID objc.ID) (_delegateResult OSSystemExtensionReplacementAction) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*OSSystemExtensionRequestDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RequestActionForReplacingExtensionWithExtension == nil {
				return
			}
			fn := _delegateConfig.RequestActionForReplacingExtensionWithExtension
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("OSSystemExtensionRequestDelegate", "request:actionForReplacingExtension:withExtension:")
				}
			}()
			request := OSSystemExtensionRequestFromID(requestID)
			existing := OSSystemExtensionPropertiesFromID(existingID)
			ext := OSSystemExtensionPropertiesFromID(extID)
			_delegateResult = fn(request, existing, ext)
			_delegateDone = true
			return _delegateResult
		},
	},
)
