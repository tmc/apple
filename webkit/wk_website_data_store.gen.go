// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WKWebsiteDataStore] class.
var (
	_WKWebsiteDataStoreClass     WKWebsiteDataStoreClass
	_WKWebsiteDataStoreClassOnce sync.Once
)

func getWKWebsiteDataStoreClass() WKWebsiteDataStoreClass {
	_WKWebsiteDataStoreClassOnce.Do(func() {
		_WKWebsiteDataStoreClass = WKWebsiteDataStoreClass{class: objc.GetClass("WKWebsiteDataStore")}
	})
	return _WKWebsiteDataStoreClass
}

// GetWKWebsiteDataStoreClass returns the class object for WKWebsiteDataStore.
func GetWKWebsiteDataStoreClass() WKWebsiteDataStoreClass {
	return getWKWebsiteDataStoreClass()
}

type WKWebsiteDataStoreClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WKWebsiteDataStoreClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WKWebsiteDataStoreClass) Alloc() WKWebsiteDataStore {
	rv := objc.Send[WKWebsiteDataStore](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// An object that manages cookies, disk and memory caches, and other types of
// data for a web view.
//
// # Overview
//
// Use a [WKWebsiteDataStore] object to configure and manage web site data.
// Specifically, use this object to:
//
// - Manage cookies that your web site uses - Learn about the types of data
// that websites store - Remove unwanted web site data
//
// Create a data store object and assign it to the
// [WKWebViewConfiguration.WebsiteDataStore] property of a
// [WKWebViewConfiguration] object before you create your web view.
//
// By default, [WKWebViewConfiguration] uses the default data store returned
// by the [WKWebsiteDataStoreClass.DefaultDataStore] method, which saves
// website data persistently to disk.
//
// To implement private browsing, create a nonpersistent data store using the
// [WKWebsiteDataStoreClass.NonPersistentDataStore] method instead.
//
// To implement profile browsing, create a persistent data store using the
// [WKWebsiteDataStoreClass.DataStoreForIdentifier] method, passing an
// identifier that you use to identify the data store.
//
// # Inspecting data store properties
//
//   - [WKWebsiteDataStore.Identifier]: An identifier that uniquely identifies a data store.
//   - [WKWebsiteDataStore.IsPersistent]: A Boolean value that indicates whether this object stores data to disk.
//
// # Retrieving a cookie store
//
//   - [WKWebsiteDataStore.HttpCookieStore]: The object that manages the HTTP cookies for your website.
//
// # Retrieving specific types of data
//
//   - [WKWebsiteDataStore.FetchDataRecordsOfTypesCompletionHandler]: Fetches the specified types of records from the data store.
//
// # Removing specific types of data
//
//   - [WKWebsiteDataStore.RemoveDataOfTypesForDataRecordsCompletionHandler]: Removes the specified types of website data from one or more data records.
//   - [WKWebsiteDataStore.RemoveDataOfTypesModifiedSinceCompletionHandler]: Removes website data that changed after the specified date.
//
// # Instance Properties
//
//   - [WKWebsiteDataStore.ProxyConfigurations]
//   - [WKWebsiteDataStore.SetProxyConfigurations]
//
// # Instance Methods
//
//   - [WKWebsiteDataStore.FetchDataOfTypesCompletionHandler]
//   - [WKWebsiteDataStore.RestoreDataCompletionHandler]
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore
type WKWebsiteDataStore struct {
	objectivec.Object
}

// WKWebsiteDataStoreFromID constructs a [WKWebsiteDataStore] from an objc.ID.
//
// An object that manages cookies, disk and memory caches, and other types of
// data for a web view.
func WKWebsiteDataStoreFromID(id objc.ID) WKWebsiteDataStore {
	return WKWebsiteDataStore{objectivec.Object{ID: id}}
}

// NOTE: WKWebsiteDataStore adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WKWebsiteDataStore] class.
//
// # Inspecting data store properties
//
//   - [IWKWebsiteDataStore.Identifier]: An identifier that uniquely identifies a data store.
//   - [IWKWebsiteDataStore.IsPersistent]: A Boolean value that indicates whether this object stores data to disk.
//
// # Retrieving a cookie store
//
//   - [IWKWebsiteDataStore.HttpCookieStore]: The object that manages the HTTP cookies for your website.
//
// # Retrieving specific types of data
//
//   - [IWKWebsiteDataStore.FetchDataRecordsOfTypesCompletionHandler]: Fetches the specified types of records from the data store.
//
// # Removing specific types of data
//
//   - [IWKWebsiteDataStore.RemoveDataOfTypesForDataRecordsCompletionHandler]: Removes the specified types of website data from one or more data records.
//   - [IWKWebsiteDataStore.RemoveDataOfTypesModifiedSinceCompletionHandler]: Removes website data that changed after the specified date.
//
// # Instance Properties
//
//   - [IWKWebsiteDataStore.ProxyConfigurations]
//   - [IWKWebsiteDataStore.SetProxyConfigurations]
//
// # Instance Methods
//
//   - [IWKWebsiteDataStore.FetchDataOfTypesCompletionHandler]
//   - [IWKWebsiteDataStore.RestoreDataCompletionHandler]
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore
type IWKWebsiteDataStore interface {
	objectivec.IObject

	// Topic: Inspecting data store properties

	// An identifier that uniquely identifies a data store.
	Identifier() foundation.NSUUID
	// A Boolean value that indicates whether this object stores data to disk.
	IsPersistent() bool

	// Topic: Retrieving a cookie store

	// The object that manages the HTTP cookies for your website.
	HttpCookieStore() IWKHTTPCookieStore

	// Topic: Retrieving specific types of data

	// Fetches the specified types of records from the data store.
	FetchDataRecordsOfTypesCompletionHandler(dataTypes foundation.INSSet, completionHandler WKWebsiteDataRecordArrayHandler)

	// Topic: Removing specific types of data

	// Removes the specified types of website data from one or more data records.
	RemoveDataOfTypesForDataRecordsCompletionHandler(dataTypes foundation.INSSet, dataRecords []WKWebsiteDataRecord, completionHandler VoidHandler)
	// Removes website data that changed after the specified date.
	RemoveDataOfTypesModifiedSinceCompletionHandler(dataTypes foundation.INSSet, date foundation.NSDate, completionHandler VoidHandler)

	// Topic: Instance Properties

	ProxyConfigurations() []objectivec.Object
	SetProxyConfigurations(value []objectivec.Object)

	// Topic: Instance Methods

	FetchDataOfTypesCompletionHandler(dataTypes foundation.INSSet, completionHandler DataErrorHandler)
	RestoreDataCompletionHandler(data foundation.NSData, completionHandler ErrorHandler)

	InitWithCoder(coder foundation.INSCoder) WKWebsiteDataStore
	EncodeWithCoder(coder foundation.INSCoder)
}

// Init initializes the instance.
func (w WKWebsiteDataStore) Init() WKWebsiteDataStore {
	rv := objc.Send[WKWebsiteDataStore](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WKWebsiteDataStore) Autorelease() WKWebsiteDataStore {
	rv := objc.Send[WKWebsiteDataStore](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWKWebsiteDataStore creates a new WKWebsiteDataStore instance.
func NewWKWebsiteDataStore() WKWebsiteDataStore {
	class := getWKWebsiteDataStoreClass()
	rv := objc.Send[WKWebsiteDataStore](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewWKWebsiteDataStore] instead.
//
//go:fix inline
func NewWebsiteDataStore() WKWebsiteDataStore {
	return NewWKWebsiteDataStore()
}

// Returns the persistent data store with the unique identifier you provide.
//
// identifier: An identifier that uniquely identifies a data store.
//
// # Discussion
//
// If the data store for the unique identifier you provide does not exist, the
// system creates and returns it. Use this method to get a data store for a
// profile.
//
// This method throws an exception if the identifier is not valid.
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/init(forIdentifier:)
func NewWKWebsiteDataStoreForIdentifier(identifier foundation.NSUUID) WKWebsiteDataStore {
	rv := objc.Send[objc.ID](objc.ID(getWKWebsiteDataStoreClass().class), objc.Sel("dataStoreForIdentifier:"), identifier)
	return WKWebsiteDataStoreFromID(rv)
}

// Deprecated: Use [NewWKWebsiteDataStoreForIdentifier] instead.
//
//go:fix inline
func NewWebsiteDataStoreForIdentifier(identifier foundation.NSUUID) WKWebsiteDataStore {
	return NewWKWebsiteDataStoreForIdentifier(identifier)
}

// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/init(coder:)
func NewWKWebsiteDataStoreWithCoder(coder foundation.INSCoder) WKWebsiteDataStore {
	instance := getWKWebsiteDataStoreClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return WKWebsiteDataStoreFromID(rv)
}

// Deprecated: Use [NewWKWebsiteDataStoreWithCoder] instead.
//
//go:fix inline
func NewWebsiteDataStoreWithCoder(coder foundation.INSCoder) WKWebsiteDataStore {
	return NewWKWebsiteDataStoreWithCoder(coder)
}

// Fetches the specified types of records from the data store.
//
// dataTypes: The types of records to fetch. For a list of all possible types, see [Data
// Store Record Types]. To specify all types, specify the set returned by the
// [WKWebsiteDataStoreClass.AllWebsiteDataTypes] method.
//
// completionHandler: The completion handler block to execute asynchronously with the results.
// This block has no return value and takes the following parameter:
//
// dataRecordArray: An array of [WKWebsiteDataRecord] objects. Each object in
// this array corresponds to data for one of the requested types. If no
// records of the requested types exist, this array is empty.
//
// # Discussion
//
// Call this method to retrieve information about the types of data that the
// website saves. The returned records don’t include the data itself, but
// contain information that you can convey to the user. For example, you might
// use the returned data records to display the cookies a website uses, or to
// show which websites cache data.
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/fetchDataRecords(ofTypes:completionHandler:)
//
// [Data Store Record Types]: https://developer.apple.com/documentation/WebKit/data-store-record-types
func (w WKWebsiteDataStore) FetchDataRecordsOfTypesCompletionHandler(dataTypes foundation.INSSet, completionHandler WKWebsiteDataRecordArrayHandler) {
	_block1, _cleanup1 := NewWKWebsiteDataRecordArrayBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](w.ID, objc.Sel("fetchDataRecordsOfTypes:completionHandler:"), dataTypes, _block1)
}

// Removes the specified types of website data from one or more data records.
//
// dataTypes: The website data types to remove from the records.
//
// dataRecords: The records that contain the data.
//
// completionHandler: The completion handler block to execute asynchronously after the web view
// removes the specified data. This block has no return value and takes no
// parameters.
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/removeData(ofTypes:for:completionHandler:)
func (w WKWebsiteDataStore) RemoveDataOfTypesForDataRecordsCompletionHandler(dataTypes foundation.INSSet, dataRecords []WKWebsiteDataRecord, completionHandler VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(completionHandler)
	defer _cleanup2()
	objc.Send[struct{}](w.ID, objc.Sel("removeDataOfTypes:forDataRecords:completionHandler:"), dataTypes, dataRecords, _block2)
}

// Removes website data that changed after the specified date.
//
// dataTypes: The website data types to remove.
//
// date: The target date for the data removal. The data store removes data that a
// website changed after this date.
//
// completionHandler: The completion handler block to execute asynchronously after the web view
// removes the specified data. This block has no return value and takes no
// parameters.
//
// # Discussion
//
// This method removes the specified data type from all records, but only if a
// website modified the record’s data after the specified `date`.
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/removeData(ofTypes:modifiedSince:completionHandler:)
func (w WKWebsiteDataStore) RemoveDataOfTypesModifiedSinceCompletionHandler(dataTypes foundation.INSSet, date foundation.NSDate, completionHandler VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(completionHandler)
	defer _cleanup2()
	objc.Send[struct{}](w.ID, objc.Sel("removeDataOfTypes:modifiedSince:completionHandler:"), dataTypes, date, _block2)
}

// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/fetchData(of:completionHandler:)
func (w WKWebsiteDataStore) FetchDataOfTypesCompletionHandler(dataTypes foundation.INSSet, completionHandler DataErrorHandler) {
	_block1, _cleanup1 := NewDataErrorBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](w.ID, objc.Sel("fetchDataOfTypes:completionHandler:"), dataTypes, _block1)
}

// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/restoreData(_:completionHandler:)
func (w WKWebsiteDataStore) RestoreDataCompletionHandler(data foundation.NSData, completionHandler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](w.ID, objc.Sel("restoreData:completionHandler:"), data, _block1)
}

// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/init(coder:)
func (w WKWebsiteDataStore) InitWithCoder(coder foundation.INSCoder) WKWebsiteDataStore {
	rv := objc.Send[WKWebsiteDataStore](w.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (w WKWebsiteDataStore) EncodeWithCoder(coder foundation.INSCoder) {
	objc.Send[struct{}](w.ID, objc.Sel("encodeWithCoder:"), coder)
}

// Returns the default data store, which stores data persistently to disk.
//
// # Return Value
//
// The default data store for websites.
//
// # Discussion
//
// A web view configured with the default data store saves website data
// persistenly to disk. Use this data store to retain the state of web content
// between browsing sessions.
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/default()
func (_WKWebsiteDataStoreClass WKWebsiteDataStoreClass) DefaultDataStore() WKWebsiteDataStore {
	rv := objc.Send[objc.ID](objc.ID(_WKWebsiteDataStoreClass.class), objc.Sel("defaultDataStore"))
	return WKWebsiteDataStoreFromID(rv)
}

// Creates a new data store object that stores website data in memory, and
// doesn’t write that data to disk.
//
// # Return Value
//
// A new data store object that doesn’t save data to disk.
//
// # Discussion
//
// Use a nonpersistent data store to implement private browsing in your web
// view. This method creates a new data store that stores data only in memory,
// and doesn’t write that data to disk.
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/nonPersistent()
func (_WKWebsiteDataStoreClass WKWebsiteDataStoreClass) NonPersistentDataStore() WKWebsiteDataStore {
	rv := objc.Send[objc.ID](objc.ID(_WKWebsiteDataStoreClass.class), objc.Sel("nonPersistentDataStore"))
	return WKWebsiteDataStoreFromID(rv)
}

// Fetches an array of identifiers from existing data stores that have
// identifiers.
//
// completionHandler: A block to invoke with the fetched list of unique identifiers.
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/fetchAllDataStoreIdentifiers(_:)
func (_WKWebsiteDataStoreClass WKWebsiteDataStoreClass) FetchAllDataStoreIdentifiers(completionHandler NSUUIDArrayHandler) {
	_block0, _cleanup0 := NewNSUUIDArrayBlock(completionHandler)
	defer _cleanup0()
	objc.Send[struct{}](objc.ID(_WKWebsiteDataStoreClass.class), objc.Sel("fetchAllDataStoreIdentifiers:"), _block0)
}

// Returns the set of all the available data types.
//
// # Discussion
//
// Potential values in the set are [WKWebsiteDataRecord] constants.
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/allWebsiteDataTypes()
func (_WKWebsiteDataStoreClass WKWebsiteDataStoreClass) AllWebsiteDataTypes() foundation.INSSet {
	rv := objc.Send[objc.ID](objc.ID(_WKWebsiteDataStoreClass.class), objc.Sel("allWebsiteDataTypes"))
	return foundation.NSSetFromID(rv)
}

// Removes the data store that matches the identifier you provide.
//
// identifier: An identifier that uniquely identifies a data store.
//
// completionHandler: A block the system invokes after it removes the data store. This block has
// no return value, and takes the following parameter:
//
// error: An error, if the system could not remove the data store.
//
// # Discussion
//
// Call this method to remove the data store for the unique identifier.
// Release any [WKWebView] instances using the data store before you call this
// method. If the system cannot complete removal of the data store, this
// throws an error.
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/remove(forIdentifier:completionHandler:)
func (_WKWebsiteDataStoreClass WKWebsiteDataStoreClass) RemoveDataStoreForIdentifierCompletionHandler(identifier foundation.NSUUID, completionHandler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](objc.ID(_WKWebsiteDataStoreClass.class), objc.Sel("removeDataStoreForIdentifier:completionHandler:"), identifier, _block1)
}

// An identifier that uniquely identifies a data store.
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/identifier
func (w WKWebsiteDataStore) Identifier() foundation.NSUUID {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("identifier"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// A Boolean value that indicates whether this object stores data to disk.
//
// # Discussion
//
// The value of this property is true if the data store writes data to disk,
// or false if it doesn’t.
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/isPersistent
func (w WKWebsiteDataStore) IsPersistent() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("isPersistent"))
	return rv
}

// The object that manages the HTTP cookies for your website.
//
// # Discussion
//
// Use the [WKHTTPCookieStore] object in this property to manage your
// website’s cookies. A cookie store object contains methods to add new
// cookies, and to remove cookies that don’t apply to your content. For
// example, you might initially use this object to add a cookie for the
// user’s login credentials and then delete that cookie when the user logs
// out.
//
// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/httpCookieStore
func (w WKWebsiteDataStore) HttpCookieStore() IWKHTTPCookieStore {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("httpCookieStore"))
	return WKHTTPCookieStoreFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/WKWebsiteDataStore/proxyConfigurations-6g21z
func (w WKWebsiteDataStore) ProxyConfigurations() []objectivec.Object {
	rv := objc.Send[[]objc.ID](w.ID, objc.Sel("proxyConfigurations"))
	return objc.ConvertSlice(rv, func(id objc.ID) objectivec.Object {
		return objectivec.ObjectFromID(id)
	})
}
func (w WKWebsiteDataStore) SetProxyConfigurations(value []objectivec.Object) {
	objc.Send[struct{}](w.ID, objc.Sel("setProxyConfigurations:"), objectivec.IObjectSliceToNSArray(value))
}

// FetchAllDataStoreIdentifiersSync is a synchronous wrapper around [WKWebsiteDataStore.FetchAllDataStoreIdentifiers].
// It blocks until the completion handler fires or the context is cancelled.
func (wc WKWebsiteDataStoreClass) FetchAllDataStoreIdentifiersSync(ctx context.Context) ([]foundation.NSUUID, error) {
	done := objcresult.New(func(*[]foundation.NSUUID) {})
	wc.FetchAllDataStoreIdentifiers(func(val *[]foundation.NSUUID) {
		var out []foundation.NSUUID
		if val != nil {
			out = append(out, (*val)...)
		}
		done.Deliver(&out)
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return *_res, nil
}

// FetchDataRecordsOfTypes is a synchronous wrapper around [WKWebsiteDataStore.FetchDataRecordsOfTypesCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (w WKWebsiteDataStore) FetchDataRecordsOfTypes(ctx context.Context, dataTypes foundation.INSSet) ([]WKWebsiteDataRecord, error) {
	done := objcresult.New(func(*[]WKWebsiteDataRecord) {})
	w.FetchDataRecordsOfTypesCompletionHandler(dataTypes, func(val *[]WKWebsiteDataRecord) {
		var out []WKWebsiteDataRecord
		if val != nil {
			out = append(out, (*val)...)
		}
		done.Deliver(&out)
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return *_res, nil
}

// RemoveDataOfTypesModifiedSince is a synchronous wrapper around [WKWebsiteDataStore.RemoveDataOfTypesModifiedSinceCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (w WKWebsiteDataStore) RemoveDataOfTypesModifiedSince(ctx context.Context, dataTypes foundation.INSSet, date foundation.NSDate) error {
	done := objcresult.New(func(*struct{}) {})
	w.RemoveDataOfTypesModifiedSinceCompletionHandler(dataTypes, date, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RemoveDataStoreForIdentifier is a synchronous wrapper around [WKWebsiteDataStore.RemoveDataStoreForIdentifierCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (wc WKWebsiteDataStoreClass) RemoveDataStoreForIdentifier(ctx context.Context, identifier foundation.NSUUID) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	wc.RemoveDataStoreForIdentifierCompletionHandler(identifier, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// FetchDataOfTypes is a synchronous wrapper around [WKWebsiteDataStore.FetchDataOfTypesCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (w WKWebsiteDataStore) FetchDataOfTypes(ctx context.Context, dataTypes foundation.INSSet) (*foundation.NSData, error) {
	type result struct {
		val *foundation.NSData
		err error
	}
	done := objcresult.New(func(r *result) {
		if r.val != nil {
			if rel, ok := any(r.val).(interface{ Release() }); ok {
				rel.Release()
			}
		}
		if r.err != nil {
			if rel, ok := r.err.(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	w.FetchDataOfTypesCompletionHandler(dataTypes, func(val *foundation.NSData, err error) {
		done.Deliver(&result{val, err})
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return _res.val, _res.err
}

// RestoreData is a synchronous wrapper around [WKWebsiteDataStore.RestoreDataCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (w WKWebsiteDataStore) RestoreData(ctx context.Context, data foundation.NSData) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	w.RestoreDataCompletionHandler(data, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
