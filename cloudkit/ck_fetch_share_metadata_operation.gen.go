// Code generated from Apple documentation for CloudKit. DO NOT EDIT.

package cloudkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CKFetchShareMetadataOperation] class.
var (
	_CKFetchShareMetadataOperationClass     CKFetchShareMetadataOperationClass
	_CKFetchShareMetadataOperationClassOnce sync.Once
)

func getCKFetchShareMetadataOperationClass() CKFetchShareMetadataOperationClass {
	_CKFetchShareMetadataOperationClassOnce.Do(func() {
		_CKFetchShareMetadataOperationClass = CKFetchShareMetadataOperationClass{class: objc.GetClass("CKFetchShareMetadataOperation")}
	})
	return _CKFetchShareMetadataOperationClass
}

// GetCKFetchShareMetadataOperationClass returns the class object for CKFetchShareMetadataOperation.
func GetCKFetchShareMetadataOperationClass() CKFetchShareMetadataOperationClass {
	return getCKFetchShareMetadataOperationClass()
}

type CKFetchShareMetadataOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CKFetchShareMetadataOperationClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CKFetchShareMetadataOperationClass) Alloc() CKFetchShareMetadataOperation {
	rv := objc.Send[CKFetchShareMetadataOperation](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// An operation that fetches metadata for one or more shares.
//
// # Overview
//
// Use this operation to fetch the metadata for one or more shares. A
// share’s metadata contains the share and details about the user’s
// participation. Fetch metadata when you want to manually accept
// participation in a share using [CKAcceptSharesOperation].
//
// For a shared record hierarchy, the fetched metadata includes the record ID
// of the share’s root record. Set
// [CKFetchShareMetadataOperation.ShouldFetchRootRecord] to true to fetch the
// entire root record. You can further customize this behavior using
// [CKFetchShareMetadataOperation.RootRecordDesiredKeys] to specify which
// fields you want to include in your fetch. This functionality isn’t
// applicable for a shared record zone because, unlike a shared record
// hierarchy, it doesn’t have a nominated root record.
//
// To run the operation, add it to any container’s operation queue. Returned
// metadata includes the ID of the container that stores the share. The
// operation executes its callbacks on a private serial queue.
//
// The operation calls [CKFetchShareMetadataOperation.PerShareMetadataBlock]
// once for each URL you provide, and CloudKit returns the metadata, or an
// error if the fetch fails. CloudKit also batches per-URL errors. If the
// operation completes with errors, it returns a [partialFailure] error. The
// error stores individual errors in its [userInfo] dictionary. Use the
// [CKPartialErrorsByItemIDKey] key to extract them.
//
// When all of the following conditions are true, CloudKit returns a
// [participantMayNeedVerification] error:
//
// - There are pending participants that don’t have matched iCloud accounts.
// - The current user has an active iCloud account and isn’t an existing
// participant (pending or otherwise).
//
// On receipt of this error, call [open(_:options:completionHandler:)] with
// the share’s URL to allow CloudKit to verify the user.
//
// The following example demonstrates how to create the operation, configure
// it, and then execute it using the default container’s operation queue:
//
// # Creating an Operation
//
//   - [CKFetchShareMetadataOperation.InitWithShareURLs]: Creates an operation for fetching the metadata for the specified shares.
//
// # Configuring the Operation
//
//   - [CKFetchShareMetadataOperation.ShareURLs]: The URLs of the shares to fetch.
//   - [CKFetchShareMetadataOperation.SetShareURLs]
//   - [CKFetchShareMetadataOperation.ShouldFetchRootRecord]: A Boolean value that indicates whether to retrieve the root record.
//   - [CKFetchShareMetadataOperation.SetShouldFetchRootRecord]
//
// # Processing the Operation’s Results
//
//   - [CKFetchShareMetadataOperation.PerShareMetadataBlock]: The closure to execute as the operation fetches individual shares.
//   - [CKFetchShareMetadataOperation.SetPerShareMetadataBlock]
//   - [CKFetchShareMetadataOperation.FetchShareMetadataCompletionBlock]: The closure to execute when the operation finishes.
//   - [CKFetchShareMetadataOperation.SetFetchShareMetadataCompletionBlock]
//
// # Instance Properties
//
//   - [CKFetchShareMetadataOperation.RootRecordDesiredKeys]: The fields to return when fetching the root record.
//   - [CKFetchShareMetadataOperation.SetRootRecordDesiredKeys]
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchShareMetadataOperation
//
// [CKPartialErrorsByItemIDKey]: https://developer.apple.com/documentation/CloudKit/CKPartialErrorsByItemIDKey
// [open(_:options:completionHandler:)]: https://developer.apple.com/documentation/UIKit/UIApplication/open(_:options:completionHandler:)
// [partialFailure]: https://developer.apple.com/documentation/CloudKit/CKError/partialFailure
// [participantMayNeedVerification]: https://developer.apple.com/documentation/CloudKit/CKError/participantMayNeedVerification
// [userInfo]: https://developer.apple.com/documentation/Foundation/NSError/userInfo
type CKFetchShareMetadataOperation struct {
	CKOperation
}

// CKFetchShareMetadataOperationFromID constructs a [CKFetchShareMetadataOperation] from an objc.ID.
//
// An operation that fetches metadata for one or more shares.
func CKFetchShareMetadataOperationFromID(id objc.ID) CKFetchShareMetadataOperation {
	return CKFetchShareMetadataOperation{CKOperation: CKOperationFromID(id)}
}

// NOTE: CKFetchShareMetadataOperation adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [CKFetchShareMetadataOperation] class.
//
// # Creating an Operation
//
//   - [ICKFetchShareMetadataOperation.InitWithShareURLs]: Creates an operation for fetching the metadata for the specified shares.
//
// # Configuring the Operation
//
//   - [ICKFetchShareMetadataOperation.ShareURLs]: The URLs of the shares to fetch.
//   - [ICKFetchShareMetadataOperation.SetShareURLs]
//   - [ICKFetchShareMetadataOperation.ShouldFetchRootRecord]: A Boolean value that indicates whether to retrieve the root record.
//   - [ICKFetchShareMetadataOperation.SetShouldFetchRootRecord]
//
// # Processing the Operation’s Results
//
//   - [ICKFetchShareMetadataOperation.PerShareMetadataBlock]: The closure to execute as the operation fetches individual shares.
//   - [ICKFetchShareMetadataOperation.SetPerShareMetadataBlock]
//   - [ICKFetchShareMetadataOperation.FetchShareMetadataCompletionBlock]: The closure to execute when the operation finishes.
//   - [ICKFetchShareMetadataOperation.SetFetchShareMetadataCompletionBlock]
//
// # Instance Properties
//
//   - [ICKFetchShareMetadataOperation.RootRecordDesiredKeys]: The fields to return when fetching the root record.
//   - [ICKFetchShareMetadataOperation.SetRootRecordDesiredKeys]
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchShareMetadataOperation
type ICKFetchShareMetadataOperation interface {
	ICKOperation

	// Topic: Creating an Operation

	// Creates an operation for fetching the metadata for the specified shares.
	InitWithShareURLs(shareURLs []foundation.NSURL) CKFetchShareMetadataOperation

	// Topic: Configuring the Operation

	// The URLs of the shares to fetch.
	ShareURLs() []foundation.NSURL
	SetShareURLs(value []foundation.NSURL)
	// A Boolean value that indicates whether to retrieve the root record.
	ShouldFetchRootRecord() bool
	SetShouldFetchRootRecord(value bool)

	// Topic: Processing the Operation’s Results

	// The closure to execute as the operation fetches individual shares.
	PerShareMetadataBlock() URLCKShareMetadataErrorHandler
	SetPerShareMetadataBlock(value URLCKShareMetadataErrorHandler)
	// The closure to execute when the operation finishes.
	FetchShareMetadataCompletionBlock() ErrorHandler
	SetFetchShareMetadataCompletionBlock(value ErrorHandler)

	// Topic: Instance Properties

	// The fields to return when fetching the root record.
	RootRecordDesiredKeys() []CKRecordFieldKey
	SetRootRecordDesiredKeys(value []CKRecordFieldKey)
}

// Init initializes the instance.
func (c CKFetchShareMetadataOperation) Init() CKFetchShareMetadataOperation {
	rv := objc.Send[CKFetchShareMetadataOperation](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CKFetchShareMetadataOperation) Autorelease() CKFetchShareMetadataOperation {
	rv := objc.Send[CKFetchShareMetadataOperation](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCKFetchShareMetadataOperation creates a new CKFetchShareMetadataOperation instance.
func NewCKFetchShareMetadataOperation() CKFetchShareMetadataOperation {
	class := getCKFetchShareMetadataOperationClass()
	rv := objc.Send[CKFetchShareMetadataOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Creates an operation for fetching the metadata for the specified shares.
//
// shareURLs: The URLs of the shares. If you specify `nil`, you must assign a value to
// the [CKFetchShareMetadataOperation.ShareURLs] property before you execute
// the operation.
//
// # Discussion
//
// After creating the operation, assign a handler to the
// [CKFetchShareMetadataOperation.FetchShareMetadataCompletionBlock] property
// to process the results.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchShareMetadataOperation/init(shareURLs:)
func NewCKFetchShareMetadataOperationWithShareURLs(shareURLs []foundation.NSURL) CKFetchShareMetadataOperation {
	instance := getCKFetchShareMetadataOperationClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithShareURLs:"), objectivec.IObjectSliceToNSArray(shareURLs))
	return CKFetchShareMetadataOperationFromID(rv)
}

// Creates an operation for fetching the metadata for the specified shares.
//
// shareURLs: The URLs of the shares. If you specify `nil`, you must assign a value to
// the [CKFetchShareMetadataOperation.ShareURLs] property before you execute
// the operation.
//
// # Discussion
//
// After creating the operation, assign a handler to the
// [CKFetchShareMetadataOperation.FetchShareMetadataCompletionBlock] property
// to process the results.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchShareMetadataOperation/init(shareURLs:)
func (c CKFetchShareMetadataOperation) InitWithShareURLs(shareURLs []foundation.NSURL) CKFetchShareMetadataOperation {
	rv := objc.Send[CKFetchShareMetadataOperation](c.ID, objc.Sel("initWithShareURLs:"), objectivec.IObjectSliceToNSArray(shareURLs))
	return rv
}

// The URLs of the shares to fetch.
//
// # Discussion
//
// Use this property to view or change the URLs of the shares to fetch. If you
// intend to specify or change this property’s value, do so before you
// execute the operation or submit it to a queue.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchShareMetadataOperation/shareURLs
func (c CKFetchShareMetadataOperation) ShareURLs() []foundation.NSURL {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("shareURLs"))
	return objc.ConvertSlice(rv, func(id objc.ID) foundation.NSURL {
		return foundation.NSURLFromID(id)
	})
}
func (c CKFetchShareMetadataOperation) SetShareURLs(value []foundation.NSURL) {
	objc.Send[struct{}](c.ID, objc.Sel("setShareURLs:"), objectivec.IObjectSliceToNSArray(value))
}

// A Boolean value that indicates whether to retrieve the root record.
//
// # Discussion
//
// For a shared record hierarchy, set this property to true to include the
// root record in the fetched share metadata. CloudKit ignores this property
// for a shared record zone because, unlike a shared record hierarchy, it
// doesn’t have a nominated root record.
//
// The default value is false.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchShareMetadataOperation/shouldFetchRootRecord
func (c CKFetchShareMetadataOperation) ShouldFetchRootRecord() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("shouldFetchRootRecord"))
	return rv
}
func (c CKFetchShareMetadataOperation) SetShouldFetchRootRecord(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setShouldFetchRootRecord:"), value)
}

// The closure to execute as the operation fetches individual shares.
//
// # Discussion
//
// The closure returns no value and takes the following parameters:
//
// - The share’s URL. - The share metadata, or `nil` if CloudKit can’t
// fetch the metadata. - If CloudKit can’t fetch the share metadata, this
// parameter provides information about the failure; otherwise, it’s `nil`.
//
// The operation executes this closure once for each URL in the
// [CKFetchShareMetadataOperation.ShareURLs] property. Each time the closure
// executes, it executes serially with respect to the other closures of the
// operation.
//
// If you intend to use this closure to process results, set it before you
// execute the operation or submit the operation to a queue.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchShareMetadataOperation/perShareMetadataBlock
func (c CKFetchShareMetadataOperation) PerShareMetadataBlock() URLCKShareMetadataErrorHandler {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("perShareMetadataBlock"))
	_ = rv
	return nil
}
func (c CKFetchShareMetadataOperation) SetPerShareMetadataBlock(value URLCKShareMetadataErrorHandler) {
	block, cleanup := NewURLCKShareMetadataErrorBlock(value)
	defer cleanup()
	objc.Send[struct{}](c.ID, objc.Sel("setPerShareMetadataBlock:"), block)
}

// The closure to execute when the operation finishes.
//
// # Discussion
//
// The closure returns no value and takes the following parameter:
//
// - An error that contains information about a problem, or `nil` if CloudKit
// successfully fetches the metadatas.
//
// The operation executes this closure only once. The closure executes on a
// background queue, so any tasks that require access to the main queue must
// dispatch accordingly.
//
// The closure reports an error of type [CKError.Code.partialFailure] when it
// can’t fetch some of the metadatas. The `userInfo` dictionary of the error
// contains a [CKPartialErrorsByItemIDKey] key that has a dictionary as its
// value. The keys of the dictionary identify the metadatas that CloudKit
// can’t fetch, and the corresponding values are errors that contain
// information about the failures.
//
// Set this property’s value before you execute the operation or submit it
// to a queue.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchShareMetadataOperation/fetchShareMetadataCompletionBlock
//
// [CKError.Code.partialFailure]: https://developer.apple.com/documentation/CloudKit/CKError/Code/partialFailure
// [CKPartialErrorsByItemIDKey]: https://developer.apple.com/documentation/CloudKit/CKPartialErrorsByItemIDKey
func (c CKFetchShareMetadataOperation) FetchShareMetadataCompletionBlock() ErrorHandler {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("fetchShareMetadataCompletionBlock"))
	_ = rv
	return nil
}
func (c CKFetchShareMetadataOperation) SetFetchShareMetadataCompletionBlock(value ErrorHandler) {
	block, cleanup := NewErrorBlock(value)
	defer cleanup()
	objc.Send[struct{}](c.ID, objc.Sel("setFetchShareMetadataCompletionBlock:"), block)
}

// The fields to return when fetching the root record.
//
// See: https://developer.apple.com/documentation/cloudkit/ckfetchsharemetadataoperation/rootrecorddesiredkeys-3xrex
func (c CKFetchShareMetadataOperation) RootRecordDesiredKeys() []CKRecordFieldKey {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("rootRecordDesiredKeys"))
	return objc.ConvertSlice(rv, func(id objc.ID) CKRecordFieldKey {
		return CKRecordFieldKey(foundation.NSStringFromID(id).String())
	})
}
func (c CKFetchShareMetadataOperation) SetRootRecordDesiredKeys(value []CKRecordFieldKey) {
	objc.Send[struct{}](c.ID, objc.Sel("setRootRecordDesiredKeys:"), objectivec.StringSliceToNSArray(value))
}
