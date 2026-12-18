// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of methods that provides the name of the promised file and writes the file to the destination directory when the file promise is fulfilled.
//
// See: https://developer.apple.com/documentation/AppKit/NSFilePromiseProviderDelegate
type NSFilePromiseProviderDelegate interface {
	objectivec.IObject

	// Provides the drag destination file’s name.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSFilePromiseProviderDelegate/filePromiseProvider(_:fileNameForType:)
	FilePromiseProviderFileNameForType(filePromiseProvider INSFilePromiseProvider, fileType string) string

	// Writes the contents of a promise to the specified URL.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSFilePromiseProviderDelegate/filePromiseProvider(_:writePromiseTo:completionHandler:)
	FilePromiseProviderWritePromiseToURLCompletionHandler(filePromiseProvider INSFilePromiseProvider, url foundation.NSURL, completionHandler ErrorHandler)
}

// NSFilePromiseProviderDelegateObject wraps an existing Objective-C object that conforms to the NSFilePromiseProviderDelegate protocol.
type NSFilePromiseProviderDelegateObject struct {
	objectivec.Object
}

func (o NSFilePromiseProviderDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSFilePromiseProviderDelegateObjectFromID constructs a [NSFilePromiseProviderDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSFilePromiseProviderDelegateObjectFromID(id objc.ID) NSFilePromiseProviderDelegateObject {
	return NSFilePromiseProviderDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Provides the drag destination file’s name.
//
// filePromiseProvider: The file promise provider.
//
// fileType: A string describing the type of file being provided.
//
// # Discussion
//
// This method is called when the drag destination fulfills the file promise.
// Determine and return the final filename (a base filename, not a full path).
//
// See: https://developer.apple.com/documentation/AppKit/NSFilePromiseProviderDelegate/filePromiseProvider(_:fileNameForType:)
func (o NSFilePromiseProviderDelegateObject) FilePromiseProviderFileNameForType(filePromiseProvider INSFilePromiseProvider, fileType string) string {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("filePromiseProvider:fileNameForType:"), filePromiseProvider, objc.String(fileType))
	return foundation.NSStringFromID(rv).String()
}

// Writes the contents of a promise to the specified URL.
//
// filePromiseProvider: The file promise provider.
//
// url: The destination URL to write to.
//
// completionHandler: A completion handler to execute after the file has been written.
//
// # Discussion
//
// This method is called after the drag is complete. The request executes on
// the [OperationQueue] supplied by [OperationQueueForFilePromiseProvider].
//
// Call the completion handler with the file contents wrapped in
// [NSFileCoordinator]. Be sure to write your file to the input `url`
// parameter.
//
// See: https://developer.apple.com/documentation/AppKit/NSFilePromiseProviderDelegate/filePromiseProvider(_:writePromiseTo:completionHandler:)
//
// [NSFileCoordinator]: https://developer.apple.com/documentation/Foundation/NSFileCoordinator
// [OperationQueue]: https://developer.apple.com/documentation/Foundation/OperationQueue
func (o NSFilePromiseProviderDelegateObject) FilePromiseProviderWritePromiseToURLCompletionHandler(filePromiseProvider INSFilePromiseProvider, url foundation.NSURL, completionHandler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(completionHandler)
	defer _cleanup2()
	objc.Send[struct{}](o.ID, objc.Sel("filePromiseProvider:writePromiseToURL:completionHandler:"), filePromiseProvider, url, _block2)
}

// Returns the operation queue from which to issue the write request.
//
// filePromiseProvider: The file promise provider for the operation queue.
//
// # Discussion
//
// If this method isn’t implemented, the main operation queue is used.
// Although this method is optional, to avoid blocking your main thread,
// provide an operation queue other than the main operation queue.
//
// See: https://developer.apple.com/documentation/AppKit/NSFilePromiseProviderDelegate/operationQueue(for:)
func (o NSFilePromiseProviderDelegateObject) OperationQueueForFilePromiseProvider(filePromiseProvider INSFilePromiseProvider) foundation.OperationQueue {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("operationQueueForFilePromiseProvider:"), filePromiseProvider)
	return foundation.NSOperationQueueFromID(rv)
}

// NSFilePromiseProviderDelegateConfig holds optional typed callbacks for [NSFilePromiseProviderDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsfilepromiseproviderdelegate
type NSFilePromiseProviderDelegateConfig struct {

	// Other Methods
	// OperationQueueForFilePromiseProvider — Returns the operation queue from which to issue the write request.
	OperationQueueForFilePromiseProvider func(filePromiseProvider NSFilePromiseProvider) foundation.NSOperationQueue
}

// NewNSFilePromiseProviderDelegate creates an Objective-C object implementing the [NSFilePromiseProviderDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSFilePromiseProviderDelegateObject] satisfies the [NSFilePromiseProviderDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsfilepromiseproviderdelegate
func NewNSFilePromiseProviderDelegate(config NSFilePromiseProviderDelegateConfig) NSFilePromiseProviderDelegateObject {
	instance, err := delegateClassNSFilePromiseProviderDelegate.New(&config, []bool{
		config.OperationQueueForFilePromiseProvider != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSFilePromiseProviderDelegate: %v", err))
	}
	return NSFilePromiseProviderDelegateObjectFromID(instance)
}

// delegateClassNSFilePromiseProviderDelegate holds the Objective-C classes behind
// [NewNSFilePromiseProviderDelegate]. Its methods are shared by every object and find the
// object's [NSFilePromiseProviderDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSFilePromiseProviderDelegate = objc.NewDelegateClass("NSFilePromiseProviderDelegate",
	objc.DelegateMethod{
		Selector: "operationQueueForFilePromiseProvider:",
		Fn: func(self objc.ID, _cmd objc.SEL, filePromiseProviderID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSFilePromiseProviderDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.OperationQueueForFilePromiseProvider == nil {
				return
			}
			fn := _delegateConfig.OperationQueueForFilePromiseProvider
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSFilePromiseProviderDelegate", "operationQueueForFilePromiseProvider:")
				}
			}()
			filePromiseProvider := NSFilePromiseProviderFromID(filePromiseProviderID)
			_delegateResult = fn(filePromiseProvider).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
)
