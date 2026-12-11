// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// A protocol that defines the interface to load media data asynchronously.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousKeyValueLoading
type AVAsynchronousKeyValueLoading interface {
	objectivec.IObject

	// Tells the asset to load the values of all of the specified keys that aren’t already loaded.
	//
	// See: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousKeyValueLoading/loadValuesAsynchronously(forKeys:completionHandler:)
	LoadValuesAsynchronouslyForKeysCompletionHandler(keys []string, handler VoidHandler)

	// Returns a status that indicates whether a property value is immediately available without blocking the calling thread.
	//
	// See: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousKeyValueLoading/statusOfValue(forKey:error:)
	StatusOfValueForKeyError(key string) (AVKeyValueStatus, error)
}

// AVAsynchronousKeyValueLoadingObject wraps an existing Objective-C object that conforms to the AVAsynchronousKeyValueLoading protocol.
type AVAsynchronousKeyValueLoadingObject struct {
	objectivec.Object
}

func (o AVAsynchronousKeyValueLoadingObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVAsynchronousKeyValueLoadingObjectFromID constructs a [AVAsynchronousKeyValueLoadingObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVAsynchronousKeyValueLoadingObjectFromID(id objc.ID) AVAsynchronousKeyValueLoadingObject {
	return AVAsynchronousKeyValueLoadingObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the asset to load the values of all of the specified keys that
// aren’t already loaded.
//
// keys: An array of strings containing the keys to load. The keys are the property
// names of a class that adopts the protocol.
//
// handler: The closure the system calls when the load request completes.
//
// # Discussion
//
// Regardless of the number of keys specified, the system calls the completion
// handler only once per invocation of this method. The system calls this
// method:
//
// - Synchronously if the asset already loaded the specified keys, or if an
// I/O error or other format-related error occurs immediately. -
// Asynchronously when the values of the specified keys become loaded, if a
// loading error occurs at a later stage of processing, or you cancel loading.
// The system calls the closure on a background queue, so you should dispatch
// control back to the main queue before performing any user interface-related
// operations.
//
// The completion states of the specified keys aren’t necessarily the
// same—some may return loaded, and others may have failed. Check the status
// of each key individually using the [StatusOfValueForKeyError] method.
//
// The following example shows how to use this method to load an asset’s
// [AVAsset.Playable] key:
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousKeyValueLoading/loadValuesAsynchronously(forKeys:completionHandler:)
func (o AVAsynchronousKeyValueLoadingObject) LoadValuesAsynchronouslyForKeysCompletionHandler(keys []string, handler VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(handler)
	defer _cleanup1()
	objc.Send[struct{}](o.ID, objc.Sel("loadValuesAsynchronouslyForKeys:completionHandler:"), keys, _block1)
}

// Returns a status that indicates whether a property value is immediately
// available without blocking the calling thread.
//
// key: The property whose status you want.
//
// outError: If the status of the value for the `key` is [AVKeyValueStatusFailed], the
// system sets this pointer to an [NSError] object that describes the failure.
//
// # Return Value
//
// The current status of the requested key.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousKeyValueLoading/statusOfValue(forKey:error:)
//
// [NSError]: https://developer.apple.com/documentation/Foundation/NSError
func (o AVAsynchronousKeyValueLoadingObject) StatusOfValueForKeyError(key string) (AVKeyValueStatus, error) {
	rv, err := objc.SendWithError[AVKeyValueStatus](o.ID, objc.Sel("statusOfValueForKey:error:"), objc.String(key))
	if err != nil {
		return *new(AVKeyValueStatus), err
	}
	return rv, nil
}
