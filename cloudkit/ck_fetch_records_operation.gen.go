// Code generated from Apple documentation for CloudKit. DO NOT EDIT.

package cloudkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CKFetchRecordsOperation] class.
var (
	_CKFetchRecordsOperationClass     CKFetchRecordsOperationClass
	_CKFetchRecordsOperationClassOnce sync.Once
)

func getCKFetchRecordsOperationClass() CKFetchRecordsOperationClass {
	_CKFetchRecordsOperationClassOnce.Do(func() {
		_CKFetchRecordsOperationClass = CKFetchRecordsOperationClass{class: objc.GetClass("CKFetchRecordsOperation")}
	})
	return _CKFetchRecordsOperationClass
}

// GetCKFetchRecordsOperationClass returns the class object for CKFetchRecordsOperation.
func GetCKFetchRecordsOperationClass() CKFetchRecordsOperationClass {
	return getCKFetchRecordsOperationClass()
}

type CKFetchRecordsOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CKFetchRecordsOperationClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CKFetchRecordsOperationClass) Alloc() CKFetchRecordsOperation {
	rv := objc.Send[CKFetchRecordsOperation](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// An operation for retrieving records from a database.
//
// # Overview
//
// Use this operation to retrieve the entire contents of each record or only a
// subset of its contained values. As records become available, the operation
// object reports progress about the state of the operation to several
// different blocks, which you can use to process the results.
//
// Fetching records is a common use of CloudKit, even if your app doesn’t
// cache record IDs locally. For example, when you fetch a record related to
// the current record through a [CKReference] object, you use the ID in the
// reference to perform the fetch.
//
// The handlers you assign to process the fetched records execute serially on
// an internal queue that the fetch operation manages. You must provide
// handlers capable of executing on a background thread, so any tasks that
// require access to the main thread must redirect accordingly.
//
// In addition to data records, a fetch records operation can fetch the
// current user record. The
// [CKFetchRecordsOperationClass.FetchCurrentUserRecordOperation] method
// returns a specially configured operation object that retrieves the current
// user record. That record is a standard [CKRecord] object that has no
// content initially. You can add data to the user record and save it as
// necessary. Don’t store sensitive personal information, such as passwords,
// in the user record because other users of your app can access the
// discoverable user record in a public database. If you must store sensitive
// information about a user, do so in a separate record that is accessible
// only to that user.
//
// If you assign a closure to the [completionBlock] property of the operation
// object, CloudKit calls it after the operation executes and returns its
// results. Use a closure to perform any housekeeping tasks for the operation,
// but don’t use it to process the results of the operation. The closure you
// specify should handle the failure of the operation to complete its task,
// whether due to an error or an explicit cancellation.
//
// # Creating a Record Fetch Operation
//
//   - [CKFetchRecordsOperation.InitWithRecordIDs]: Creates a fetch operation for retrieving the records with the specified IDs.
//
// # Configuring a Record Fetch Operation
//
//   - [CKFetchRecordsOperation.RecordIDs]: The record IDs of the records to fetch.
//   - [CKFetchRecordsOperation.SetRecordIDs]
//   - [CKFetchRecordsOperation.DesiredKeys]: The fields of the records to fetch.
//   - [CKFetchRecordsOperation.SetDesiredKeys]
//
// # Processing Record Fetch Results
//
//   - [CKFetchRecordsOperation.PerRecordProgressBlock]: The closure to execute with progress information for individual records.
//   - [CKFetchRecordsOperation.SetPerRecordProgressBlock]
//   - [CKFetchRecordsOperation.PerRecordCompletionBlock]: The closure to execute when a record becomes available.
//   - [CKFetchRecordsOperation.SetPerRecordCompletionBlock]
//   - [CKFetchRecordsOperation.FetchRecordsCompletionBlock]: The closure to execute after CloudKit retrieves all of the records.
//   - [CKFetchRecordsOperation.SetFetchRecordsCompletionBlock]
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordsOperation
//
// [completionBlock]: https://developer.apple.com/documentation/Foundation/Operation/completionBlock
type CKFetchRecordsOperation struct {
	CKDatabaseOperation
}

// CKFetchRecordsOperationFromID constructs a [CKFetchRecordsOperation] from an objc.ID.
//
// An operation for retrieving records from a database.
func CKFetchRecordsOperationFromID(id objc.ID) CKFetchRecordsOperation {
	return CKFetchRecordsOperation{CKDatabaseOperation: CKDatabaseOperationFromID(id)}
}

// NOTE: CKFetchRecordsOperation adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [CKFetchRecordsOperation] class.
//
// # Creating a Record Fetch Operation
//
//   - [ICKFetchRecordsOperation.InitWithRecordIDs]: Creates a fetch operation for retrieving the records with the specified IDs.
//
// # Configuring a Record Fetch Operation
//
//   - [ICKFetchRecordsOperation.RecordIDs]: The record IDs of the records to fetch.
//   - [ICKFetchRecordsOperation.SetRecordIDs]
//   - [ICKFetchRecordsOperation.DesiredKeys]: The fields of the records to fetch.
//   - [ICKFetchRecordsOperation.SetDesiredKeys]
//
// # Processing Record Fetch Results
//
//   - [ICKFetchRecordsOperation.PerRecordProgressBlock]: The closure to execute with progress information for individual records.
//   - [ICKFetchRecordsOperation.SetPerRecordProgressBlock]
//   - [ICKFetchRecordsOperation.PerRecordCompletionBlock]: The closure to execute when a record becomes available.
//   - [ICKFetchRecordsOperation.SetPerRecordCompletionBlock]
//   - [ICKFetchRecordsOperation.FetchRecordsCompletionBlock]: The closure to execute after CloudKit retrieves all of the records.
//   - [ICKFetchRecordsOperation.SetFetchRecordsCompletionBlock]
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordsOperation
type ICKFetchRecordsOperation interface {
	ICKDatabaseOperation

	// Topic: Creating a Record Fetch Operation

	// Creates a fetch operation for retrieving the records with the specified IDs.
	InitWithRecordIDs(recordIDs []CKRecordID) CKFetchRecordsOperation

	// Topic: Configuring a Record Fetch Operation

	// The record IDs of the records to fetch.
	RecordIDs() []CKRecordID
	SetRecordIDs(value []CKRecordID)
	// The fields of the records to fetch.
	DesiredKeys() []CKRecordFieldKey
	SetDesiredKeys(value []CKRecordFieldKey)

	// Topic: Processing Record Fetch Results

	// The closure to execute with progress information for individual records.
	PerRecordProgressBlock() CKRecordIDFloat64Handler
	SetPerRecordProgressBlock(value CKRecordIDFloat64Handler)
	// The closure to execute when a record becomes available.
	PerRecordCompletionBlock() CKRecordCKRecordIDErrorHandler
	SetPerRecordCompletionBlock(value CKRecordCKRecordIDErrorHandler)
	// The closure to execute after CloudKit retrieves all of the records.
	FetchRecordsCompletionBlock() objectivec.IObject
	SetFetchRecordsCompletionBlock(value objc.ID)
}

// Init initializes the instance.
func (c CKFetchRecordsOperation) Init() CKFetchRecordsOperation {
	rv := objc.Send[CKFetchRecordsOperation](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CKFetchRecordsOperation) Autorelease() CKFetchRecordsOperation {
	rv := objc.Send[CKFetchRecordsOperation](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCKFetchRecordsOperation creates a new CKFetchRecordsOperation instance.
func NewCKFetchRecordsOperation() CKFetchRecordsOperation {
	class := getCKFetchRecordsOperationClass()
	rv := objc.Send[CKFetchRecordsOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Creates a fetch operation for retrieving the records with the specified
// IDs.
//
// recordIDs: An array of [CKRecordID] objects that represents the records you want to
// retrieve. If you provide an empty array, you must set the
// [CKFetchRecordsOperation.RecordIDs] property before you execute the
// operation.
//
// # Discussion
//
// A fetch operation retrieves all of a record’s fields, including any
// assets that those fields reference. If you want to minimize the amount of
// data that the operation returns, configure the [desiredKeys] property with
// only the keys that contain the values that you have an interest in.
//
// After initializing the operation, you must associate at least one progress
// handler with the operation (excluding the completion handler) to process
// the results.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordsOperation/init(recordIDs:)
//
// [desiredKeys]: https://developer.apple.com/documentation/CloudKit/CKFetchRecordsOperation/desiredKeys-34l1l
func NewCKFetchRecordsOperationWithRecordIDs(recordIDs []CKRecordID) CKFetchRecordsOperation {
	instance := getCKFetchRecordsOperationClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithRecordIDs:"), objectivec.IObjectSliceToNSArray(recordIDs))
	return CKFetchRecordsOperationFromID(rv)
}

// Creates a fetch operation for retrieving the records with the specified
// IDs.
//
// recordIDs: An array of [CKRecordID] objects that represents the records you want to
// retrieve. If you provide an empty array, you must set the
// [CKFetchRecordsOperation.RecordIDs] property before you execute the
// operation.
//
// # Discussion
//
// A fetch operation retrieves all of a record’s fields, including any
// assets that those fields reference. If you want to minimize the amount of
// data that the operation returns, configure the [desiredKeys] property with
// only the keys that contain the values that you have an interest in.
//
// After initializing the operation, you must associate at least one progress
// handler with the operation (excluding the completion handler) to process
// the results.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordsOperation/init(recordIDs:)
//
// [desiredKeys]: https://developer.apple.com/documentation/CloudKit/CKFetchRecordsOperation/desiredKeys-34l1l
func (c CKFetchRecordsOperation) InitWithRecordIDs(recordIDs []CKRecordID) CKFetchRecordsOperation {
	rv := objc.Send[CKFetchRecordsOperation](c.ID, objc.Sel("initWithRecordIDs:"), objectivec.IObjectSliceToNSArray(recordIDs))
	return rv
}

// Returns a fetch operation for retrieving the current user record.
//
// # Discussion
//
// The returned operation object searches for the single record that
// corresponds to the current user record. You must associate at least one
// progress handler with the operation object (excluding the completion
// handler) to process the results.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordsOperation/fetchCurrentUserRecordOperation()
func (_CKFetchRecordsOperationClass CKFetchRecordsOperationClass) FetchCurrentUserRecordOperation() CKFetchRecordsOperation {
	rv := objc.Send[objc.ID](objc.ID(_CKFetchRecordsOperationClass.class), objc.Sel("fetchCurrentUserRecordOperation"))
	return CKFetchRecordsOperationFromID(rv)
}

// The record IDs of the records to fetch.
//
// # Discussion
//
// Use this property to view or change the IDs of the records you want to
// retrieve. If you use the operation that
// [CKFetchRecordsOperationClass.FetchCurrentUserRecordOperation] returns,
// CloudKit ignores the contents of this property and sets its value to `nil`.
//
// If you intend to specify a value other than `nil`, do so before you execute
// the operation or add the operation to a queue. The records you fetch
// don’t need to be in the same record zone. The record ID for each record
// provides the zone information that CloudKit needs to fetch the
// corresponding record.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordsOperation/recordIDs
func (c CKFetchRecordsOperation) RecordIDs() []CKRecordID {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("recordIDs"))
	return objc.ConvertSlice(rv, func(id objc.ID) CKRecordID {
		return CKRecordIDFromID(id)
	})
}
func (c CKFetchRecordsOperation) SetRecordIDs(value []CKRecordID) {
	objc.Send[struct{}](c.ID, objc.Sel("setRecordIDs:"), objectivec.IObjectSliceToNSArray(value))
}

// The fields of the records to fetch.
//
// See: https://developer.apple.com/documentation/cloudkit/ckfetchrecordsoperation/desiredkeys-31bbq
func (c CKFetchRecordsOperation) DesiredKeys() []CKRecordFieldKey {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("desiredKeys"))
	return objc.ConvertSlice(rv, func(id objc.ID) CKRecordFieldKey {
		return CKRecordFieldKey(foundation.NSStringFromID(id).String())
	})
}
func (c CKFetchRecordsOperation) SetDesiredKeys(value []CKRecordFieldKey) {
	objc.Send[struct{}](c.ID, objc.Sel("setDesiredKeys:"), objectivec.StringSliceToNSArray(value))
}

// The closure to execute with progress information for individual records.
//
// # Discussion
//
// This property is a closure that returns no value and has the following
// parameters:
//
// - The ID of the record to retrieve. - The amount of data, as a percentage,
// that CloudKit downloads for the record. The range is `0.0` to `1.0`, where
// `0.0` indicates that CloudKit hasn’t downloaded anything, and `1.0` means
// the download is complete.
//
// The fetch operation executes this closure one or more times for each record
// ID in the [CKFetchRecordsOperation.RecordIDs] property. Each time the
// closure executes, it executes serially with respect to the other progress
// closures of the operation. You can use this closure to track the ongoing
// progress of the download operation.
//
// If you intend to use this closure to process results, set it before you
// execute the operation or add the operation to a queue.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordsOperation/perRecordProgressBlock
func (c CKFetchRecordsOperation) PerRecordProgressBlock() CKRecordIDFloat64Handler {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("perRecordProgressBlock"))
	_ = rv
	return nil
}
func (c CKFetchRecordsOperation) SetPerRecordProgressBlock(value CKRecordIDFloat64Handler) {
	block, cleanup := NewCKRecordIDFloat64Block(value)
	defer cleanup()
	objc.Send[struct{}](c.ID, objc.Sel("setPerRecordProgressBlock:"), block)
}

// The closure to execute when a record becomes available.
//
// # Discussion
//
// This property is a closure that returns no value and has the following
// parameters:
//
// - The record, or `nil` if CloudKit can’t retrieve the record. - The ID of
// the record. - If CloudKit can’t retrieve the record, an error that
// provides information about the failure; otherwise, `nil`.
//
// The fetch operation executes this closure once for each record ID in the
// [CKFetchRecordsOperation.RecordIDs] property. Each time the closure
// executes, it executes serially with respect to the other progress closures
// of the operation.
//
// If you intend to use this closure to process results, set it before you
// execute the operation or submit the operation to a queue.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordsOperation/perRecordCompletionBlock
func (c CKFetchRecordsOperation) PerRecordCompletionBlock() CKRecordCKRecordIDErrorHandler {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("perRecordCompletionBlock"))
	_ = rv
	return nil
}
func (c CKFetchRecordsOperation) SetPerRecordCompletionBlock(value CKRecordCKRecordIDErrorHandler) {
	block, cleanup := NewCKRecordCKRecordIDErrorBlock(value)
	defer cleanup()
	objc.Send[struct{}](c.ID, objc.Sel("setPerRecordCompletionBlock:"), block)
}

// The closure to execute after CloudKit retrieves all of the records.
//
// # Discussion
//
// This property is a closure that returns no value and has the following
// parameters:
//
// - A dictionary that contains the records that CloudKit retrieves. Each key
// in the dictionary is a [CKRecordID] object that corresponds to a record you
// request. The value of each key is the actual [CKRecord] object that
// CloudKit returns. - If CloudKit can’t retrieve any of the records, an
// error that provides information about the failure; otherwise, `nil`.
//
// The fetch operation executes this closure only once, and it’s your final
// opportunity to process the results. The closure executes after all of the
// individual progress closures, but before the operation’s completion
// closure. The closure executes serially with respect to the other progress
// closures of the operation.
//
// The closure reports an error of type [CKError.Code.partialFailure] when it
// retrieves only some of the records successfully. The [userInfo] dictionary
// of the error contains a [CKPartialErrorsByItemIDKey] key that has a
// dictionary as its value. The keys of the dictionary are the IDs of the
// records that the operation can’t retrieve, and the corresponding values
// are errors that contain information about the failures.
//
// If you intend to use this closure to process results, set it before you
// execute the operation or submit the operation to a queue.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordsOperation/fetchRecordsCompletionBlock
//
// [CKError.Code.partialFailure]: https://developer.apple.com/documentation/CloudKit/CKError/Code/partialFailure
// [CKPartialErrorsByItemIDKey]: https://developer.apple.com/documentation/CloudKit/CKPartialErrorsByItemIDKey
// [userInfo]: https://developer.apple.com/documentation/Foundation/NSError/userInfo
func (c CKFetchRecordsOperation) FetchRecordsCompletionBlock() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("fetchRecordsCompletionBlock"))
	return objectivec.Object{ID: rv}
}
func (c CKFetchRecordsOperation) SetFetchRecordsCompletionBlock(value objc.ID) {
	objc.Send[struct{}](c.ID, objc.Sel("setFetchRecordsCompletionBlock:"), value)
}
