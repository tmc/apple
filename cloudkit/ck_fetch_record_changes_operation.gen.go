// Code generated from Apple documentation for CloudKit. DO NOT EDIT.

package cloudkit

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CKFetchRecordChangesOperation] class.
var (
	_CKFetchRecordChangesOperationClass     CKFetchRecordChangesOperationClass
	_CKFetchRecordChangesOperationClassOnce sync.Once
)

func getCKFetchRecordChangesOperationClass() CKFetchRecordChangesOperationClass {
	_CKFetchRecordChangesOperationClassOnce.Do(func() {
		_CKFetchRecordChangesOperationClass = CKFetchRecordChangesOperationClass{class: objc.GetClass("CKFetchRecordChangesOperation")}
	})
	return _CKFetchRecordChangesOperationClass
}

// GetCKFetchRecordChangesOperationClass returns the class object for CKFetchRecordChangesOperation.
func GetCKFetchRecordChangesOperationClass() CKFetchRecordChangesOperationClass {
	return getCKFetchRecordChangesOperationClass()
}

type CKFetchRecordChangesOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CKFetchRecordChangesOperationClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CKFetchRecordChangesOperationClass) Alloc() CKFetchRecordChangesOperation {
	rv := objc.Send[CKFetchRecordChangesOperation](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// An operation that reports on the changed and deleted records in the
// specified record zone.
//
// # Overview
//
// Use this type of operation object to optimize fetch operations for sets of
// records you manage locally. Specifically, use it when you maintain a local
// cache of your record data and need to synchronize that cache periodically
// with the server.
//
// To get the most benefit out of a [CKFetchRecordChangesOperation] object,
// you must maintain a local cache of the records from the specified zone.
// Each time you fetch changes from that zone, the server provides a token
// that identifies your request. With each subsequent fetch request, you
// initialize the operation object with the token from the previous request,
// and the server returns only the records with changes since that request.
//
// The blocks you assign to process the fetched records execute serially on an
// internal queue that the operation manages. You must provide blocks capable
// of executing on a background thread, so any tasks that require access to
// the main thread must redirect accordingly.
//
// If you assign a completion block to the [completionBlock] property of the
// operation object, the system calls the completion block after the operation
// executes and returns its results to you. You can use a completion block to
// perform housekeeping tasks for the operation, but don’t use it to process
// the results of the operation. Any completion block you specify should
// handle the failure of the operation to complete its task, whether due to an
// error or an explicit cancellation.
//
// # Configuring the Fetch Record Changes Operation
//
//   - [CKFetchRecordChangesOperation.RecordZoneID]: The ID of the record zone with the records you want to fetch.
//   - [CKFetchRecordChangesOperation.SetRecordZoneID]
//   - [CKFetchRecordChangesOperation.PreviousServerChangeToken]: The token that identifies the starting point for retrieving changes.
//   - [CKFetchRecordChangesOperation.SetPreviousServerChangeToken]
//   - [CKFetchRecordChangesOperation.DesiredKeys]: The fields to fetch for the requested records.
//   - [CKFetchRecordChangesOperation.SetDesiredKeys]
//   - [CKFetchRecordChangesOperation.ResultsLimit]: The maximum number of changed records to report with this operation object.
//   - [CKFetchRecordChangesOperation.SetResultsLimit]
//   - [CKFetchRecordChangesOperation.MoreComing]: A Boolean value that indicates whether more results are available.
//
// # Processing the Fetch Record Changes Results
//
//   - [CKFetchRecordChangesOperation.RecordChangedBlock]: The block to execute with the contents of a changed record.
//   - [CKFetchRecordChangesOperation.SetRecordChangedBlock]
//   - [CKFetchRecordChangesOperation.RecordWithIDWasDeletedBlock]: The block to execute with the ID of a deleted record.
//   - [CKFetchRecordChangesOperation.SetRecordWithIDWasDeletedBlock]
//   - [CKFetchRecordChangesOperation.FetchRecordChangesCompletionBlock]: The block to execute when the system finishes processing all changes.
//   - [CKFetchRecordChangesOperation.SetFetchRecordChangesCompletionBlock]
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordChangesOperation
//
// [completionBlock]: https://developer.apple.com/documentation/Foundation/Operation/completionBlock
type CKFetchRecordChangesOperation struct {
	CKDatabaseOperation
}

// CKFetchRecordChangesOperationFromID constructs a [CKFetchRecordChangesOperation] from an objc.ID.
//
// An operation that reports on the changed and deleted records in the
// specified record zone.
func CKFetchRecordChangesOperationFromID(id objc.ID) CKFetchRecordChangesOperation {
	return CKFetchRecordChangesOperation{CKDatabaseOperation: CKDatabaseOperationFromID(id)}
}

// NOTE: CKFetchRecordChangesOperation adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [CKFetchRecordChangesOperation] class.
//
// # Configuring the Fetch Record Changes Operation
//
//   - [ICKFetchRecordChangesOperation.RecordZoneID]: The ID of the record zone with the records you want to fetch.
//   - [ICKFetchRecordChangesOperation.SetRecordZoneID]
//   - [ICKFetchRecordChangesOperation.PreviousServerChangeToken]: The token that identifies the starting point for retrieving changes.
//   - [ICKFetchRecordChangesOperation.SetPreviousServerChangeToken]
//   - [ICKFetchRecordChangesOperation.DesiredKeys]: The fields to fetch for the requested records.
//   - [ICKFetchRecordChangesOperation.SetDesiredKeys]
//   - [ICKFetchRecordChangesOperation.ResultsLimit]: The maximum number of changed records to report with this operation object.
//   - [ICKFetchRecordChangesOperation.SetResultsLimit]
//   - [ICKFetchRecordChangesOperation.MoreComing]: A Boolean value that indicates whether more results are available.
//
// # Processing the Fetch Record Changes Results
//
//   - [ICKFetchRecordChangesOperation.RecordChangedBlock]: The block to execute with the contents of a changed record.
//   - [ICKFetchRecordChangesOperation.SetRecordChangedBlock]
//   - [ICKFetchRecordChangesOperation.RecordWithIDWasDeletedBlock]: The block to execute with the ID of a deleted record.
//   - [ICKFetchRecordChangesOperation.SetRecordWithIDWasDeletedBlock]
//   - [ICKFetchRecordChangesOperation.FetchRecordChangesCompletionBlock]: The block to execute when the system finishes processing all changes.
//   - [ICKFetchRecordChangesOperation.SetFetchRecordChangesCompletionBlock]
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordChangesOperation
type ICKFetchRecordChangesOperation interface {
	ICKDatabaseOperation

	// Topic: Configuring the Fetch Record Changes Operation

	// The ID of the record zone with the records you want to fetch.
	RecordZoneID() ICKRecordZoneID
	SetRecordZoneID(value ICKRecordZoneID)
	// The token that identifies the starting point for retrieving changes.
	PreviousServerChangeToken() ICKServerChangeToken
	SetPreviousServerChangeToken(value ICKServerChangeToken)
	// The fields to fetch for the requested records.
	DesiredKeys() []string
	SetDesiredKeys(value []string)
	// The maximum number of changed records to report with this operation object.
	ResultsLimit() uint
	SetResultsLimit(value uint)
	// A Boolean value that indicates whether more results are available.
	MoreComing() bool

	// Topic: Processing the Fetch Record Changes Results

	// The block to execute with the contents of a changed record.
	RecordChangedBlock() CKRecordHandler
	SetRecordChangedBlock(value CKRecordHandler)
	// The block to execute with the ID of a deleted record.
	RecordWithIDWasDeletedBlock() CKRecordIDHandler
	SetRecordWithIDWasDeletedBlock(value CKRecordIDHandler)
	// The block to execute when the system finishes processing all changes.
	FetchRecordChangesCompletionBlock() CKServerChangeTokenDataErrorHandler
	SetFetchRecordChangesCompletionBlock(value CKServerChangeTokenDataErrorHandler)
}

// Init initializes the instance.
func (c CKFetchRecordChangesOperation) Init() CKFetchRecordChangesOperation {
	rv := objc.Send[CKFetchRecordChangesOperation](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CKFetchRecordChangesOperation) Autorelease() CKFetchRecordChangesOperation {
	rv := objc.Send[CKFetchRecordChangesOperation](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCKFetchRecordChangesOperation creates a new CKFetchRecordChangesOperation instance.
func NewCKFetchRecordChangesOperation() CKFetchRecordChangesOperation {
	class := getCKFetchRecordChangesOperationClass()
	rv := objc.Send[CKFetchRecordChangesOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Creates an operation for fetching changes in the specified record zone.
//
// recordZoneID: The zone that contains the records you want to fetch. The zone can be a
// custom zone. The system doesn’t support syncing the default zone.
//
// previousServerChangeToken: The change token from a previous fetch operation. This is the token that
// the system passes to your
// [CKFetchRecordChangesOperation.FetchRecordChangesCompletionBlock] handler
// during a previous fetch operation. Use this token to limit the returned
// data to only those changes that occur after that fetch request. If you
// specify `nil` for this parameter, the operation object fetches all records
// and their contents.
//
// # Return Value
//
// An initialized operation object.
//
// # Discussion
//
// When initializing the operation object, use the token from a previous fetch
// request if you have one. You can archive tokens and write them to disk for
// later use.
//
// The returned operation object retrieves all changed fields of the record,
// including any assets in those fields. If you want to minimize the amount of
// data that returns even further, configure the
// [CKFetchRecordChangesOperation.DesiredKeys] property with the subset of
// keys that have values you want to fetch.
//
// After initializing the operation, associate at least one progress block
// with the operation object (excluding the completion block) to process the
// results.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordChangesOperation/init(recordZoneID:previousServerChangeToken:)
func NewCKFetchRecordChangesOperationWithRecordZoneIDPreviousServerChangeToken(recordZoneID ICKRecordZoneID, previousServerChangeToken ICKServerChangeToken) CKFetchRecordChangesOperation {
	instance := getCKFetchRecordChangesOperationClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithRecordZoneID:previousServerChangeToken:"), recordZoneID, previousServerChangeToken)
	return CKFetchRecordChangesOperationFromID(rv)
}

// The ID of the record zone with the records you want to fetch.
//
// # Discussion
//
// Typically, you set the value of this property when you initialize the
// operation object. If you intend to change the record zone, update the value
// before executing the operation or submitting it to a queue.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordChangesOperation/recordZoneID
func (c CKFetchRecordChangesOperation) RecordZoneID() ICKRecordZoneID {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("recordZoneID"))
	return CKRecordZoneIDFromID(objc.ID(rv))
}
func (c CKFetchRecordChangesOperation) SetRecordZoneID(value ICKRecordZoneID) {
	objc.Send[struct{}](c.ID, objc.Sel("setRecordZoneID:"), value)
}

// The token that identifies the starting point for retrieving changes.
//
// # Discussion
//
// Each fetch request returns a unique token in addition to any changes. The
// token passes as a parameter to your
// [CKFetchRecordChangesOperation.FetchRecordChangesCompletionBlock] handler.
// During a subsequent fetch request, providing the previous token causes the
// server to return only the changes that occur after the previous fetch
// request. Tokens are opaque data objects that you can write to disk safely
// and reuse later.
//
// Typically, you set the value of this property when you initialize the
// operation object. If you intend to change the record zone, update the value
// of the property before executing the operation or submitting it to a queue.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordChangesOperation/previousServerChangeToken
func (c CKFetchRecordChangesOperation) PreviousServerChangeToken() ICKServerChangeToken {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("previousServerChangeToken"))
	return CKServerChangeTokenFromID(objc.ID(rv))
}
func (c CKFetchRecordChangesOperation) SetPreviousServerChangeToken(value ICKServerChangeToken) {
	objc.Send[struct{}](c.ID, objc.Sel("setPreviousServerChangeToken:"), value)
}

// The fields to fetch for the requested records.
//
// # Discussion
//
// Use this property to limit the amount of data that the system retrieves for
// each record during the fetch operation. This property contains an array of
// strings, each of which contains the name of a field from the target
// records. When you retrieve a record, the returned records only include
// fields with names that match one of the keys in this property. The default
// value is `nil`, which causes the system to fetch all keys of the record.
//
// Because the records you fetch can be of different types, configure the
// array to include the merged set of all field names for the requested
// records and at least one field name from each record type.
//
// If you intend to specify the desired set of keys, set the value of this
// property before executing the operation or submitting it to a queue.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordChangesOperation/desiredKeys
func (c CKFetchRecordChangesOperation) DesiredKeys() []string {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("desiredKeys"))
	return objc.ConvertSliceToStrings(rv)
}
func (c CKFetchRecordChangesOperation) SetDesiredKeys(value []string) {
	objc.Send[struct{}](c.ID, objc.Sel("setDesiredKeys:"), objectivec.StringSliceToNSArray(value))
}

// The maximum number of changed records to report with this operation object.
//
// # Discussion
//
// Use this property to limit the number of results in situations where you
// expect the number of changed records to be large. The default value is 0,
// which causes the server to return an appropriate number of results using
// dynamic conditions.
//
// When the number of returned results exceeds the results limit, the
// operation object sets the [CKFetchRecordChangesOperation.MoreComing]
// property to true before executing the block in the
// [CKFetchRecordChangesOperation.FetchRecordChangesCompletionBlock] property.
// In your block, check the value of that property, and if it’s true, create
// a new [CKFetchRecordChangesOperation] object to fetch more results.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordChangesOperation/resultsLimit
func (c CKFetchRecordChangesOperation) ResultsLimit() uint {
	rv := objc.Send[uint](c.ID, objc.Sel("resultsLimit"))
	return rv
}
func (c CKFetchRecordChangesOperation) SetResultsLimit(value uint) {
	objc.Send[struct{}](c.ID, objc.Sel("setResultsLimit:"), value)
}

// A Boolean value that indicates whether more results are available.
//
// # Discussion
//
// If the server is unable to deliver all of the changed results with this
// operation object, it sets this property to true before executing the block
// in the [CKFetchRecordChangesOperation.FetchRecordChangesCompletionBlock]
// property. To fetch the remaining changes, create a new
// [CKFetchRecordChangesOperation] object using the change token that the
// server returns.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordChangesOperation/moreComing
func (c CKFetchRecordChangesOperation) MoreComing() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("moreComing"))
	return rv
}

// The block to execute with the contents of a changed record.
//
// # Discussion
//
// The block returns no value and takes the following parameters:
//
// `record`: The changed record. If you specify a value for the
// [CKFetchRecordChangesOperation.DesiredKeys] property, the record only
// contains the fields in the [CKFetchRecordChangesOperation.DesiredKeys]
// property.
//
// The operation object executes this block once for each record in the zone
// with changes since the previous fetch request. Each time the block
// executes, it executes serially with respect to the other progress blocks of
// the operation. If no records change, the block doesn’t execute.
//
// If you intend to use this block to process results, set it before executing
// the operation or submitting it to a queue.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordChangesOperation/recordChangedBlock
func (c CKFetchRecordChangesOperation) RecordChangedBlock() CKRecordHandler {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("recordChangedBlock"))
	_ = rv
	return nil
}
func (c CKFetchRecordChangesOperation) SetRecordChangedBlock(value CKRecordHandler) {
	block, cleanup := NewCKRecordBlock(value)
	defer cleanup()
	objc.Send[struct{}](c.ID, objc.Sel("setRecordChangedBlock:"), block)
}

// The block to execute with the ID of a deleted record.
//
// # Discussion
//
// The block returns no value and takes the following parameters:
//
// `recordID`: The ID of the deleted record.
//
// The operation object executes this block once for each record the server
// deletes in the record zone after the previous fetch request. Each time the
// block executes, it executes serially with respect to the other progress
// blocks of the operation. If there aren’t any deleted records, this block
// doesn’t execute.
//
// If you intend to use this block to process results, set it before executing
// the operation or submitting it to a queue.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordChangesOperation/recordWithIDWasDeletedBlock
func (c CKFetchRecordChangesOperation) RecordWithIDWasDeletedBlock() CKRecordIDHandler {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("recordWithIDWasDeletedBlock"))
	_ = rv
	return nil
}
func (c CKFetchRecordChangesOperation) SetRecordWithIDWasDeletedBlock(value CKRecordIDHandler) {
	block, cleanup := NewCKRecordIDBlock(value)
	defer cleanup()
	objc.Send[struct{}](c.ID, objc.Sel("setRecordWithIDWasDeletedBlock:"), block)
}

// The block to execute when the system finishes processing all changes.
//
// # Discussion
//
// The block returns no value and takes the following parameters:
//
// `serverChangeToken`: The new change token from the server. You can store
// this token locally and use it during subsequent fetch operations to limit
// the results to records that the system changes after executing the
// operation. `clientChangeToken`: The most recent client change token from
// the device. If the change token isn’t the most recent change token you
// provided, the server might not have received the associated changes.
// `operationError`: An error object that contains information about a
// problem, or `nil` if the system successfully retrieves the changes.
//
// When implementing this block, check the
// [CKFetchRecordChangesOperation.MoreComing] property of the operation object
// to ensure that the server was able to deliver all results. If that property
// is true, you must create another operation object using the value in the
// `serverChangeToken` parameter to fetch any remaining changes.
//
// The operation object executes this block only once at the conclusion of the
// operation. It executes after all individual change blocks, but before the
// operation’s completion block. The block executes serially with respect to
// the other progress blocks of the operation.
//
// If you intend to use this block to process results, set it before executing
// the operation or submitting the operation object to a queue.
//
// See: https://developer.apple.com/documentation/CloudKit/CKFetchRecordChangesOperation/fetchRecordChangesCompletionBlock
func (c CKFetchRecordChangesOperation) FetchRecordChangesCompletionBlock() CKServerChangeTokenDataErrorHandler {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("fetchRecordChangesCompletionBlock"))
	_ = rv
	return nil
}
func (c CKFetchRecordChangesOperation) SetFetchRecordChangesCompletionBlock(value CKServerChangeTokenDataErrorHandler) {
	block, cleanup := NewCKServerChangeTokenDataErrorBlock(value)
	defer cleanup()
	objc.Send[struct{}](c.ID, objc.Sel("setFetchRecordChangesCompletionBlock:"), block)
}
