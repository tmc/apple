// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
)

// The class instance for the [NSPurgeableData] class.
var (
	_NSPurgeableDataClass     NSPurgeableDataClass
	_NSPurgeableDataClassOnce sync.Once
)

func getNSPurgeableDataClass() NSPurgeableDataClass {
	_NSPurgeableDataClassOnce.Do(func() {
		_NSPurgeableDataClass = NSPurgeableDataClass{class: objc.GetClass("NSPurgeableData")}
	})
	return _NSPurgeableDataClass
}

// GetNSPurgeableDataClass returns the class object for NSPurgeableData.
func GetNSPurgeableDataClass() NSPurgeableDataClass {
	return getNSPurgeableDataClass()
}

type NSPurgeableDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSPurgeableDataClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSPurgeableDataClass) Alloc() NSPurgeableData {
	rv := objc.Send[NSPurgeableData](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A mutable data object containing bytes that can be discarded when they’re
// no longer needed.
//
// # Overview
//
// [NSPurgeableData] objects inherit their creation methods from their
// superclass, [NSMutableData] while providing a default implementation of the
// [NSDiscardableContent] protocol.
//
// All [NSPurgeableData] objects begin “accessed” to ensure that they are
// not instantly discarded. The [NSPurgeableData.BeginContentAccess] method marks the
// object’s bytes as “accessed,” thus protecting them from being
// discarded, and must be called before accessing the object, or else an
// exception will be raised. This method returns true if the bytes have not
// been discarded and if they have been successfully marked as “accessed”.
// Any method that directly or indirectly accesses these bytes or their length
// when they are not “accessed” will raise an exception. When you are done
// with the data, call [NSPurgeableData.EndContentAccess] to allow them to be discarded in
// order to quickly free up memory.
//
// You may use these objects by themselves, and do not necessarily have to use
// them in conjunction with [NSCache] to get the purging behavior. The
// [NSCache] class incorporates a caching mechanism with some auto-removal
// policies to ensure that its memory footprint does not get too large.
//
// [NSPurgeableData] objects should not be used as keys in hashing-based
// collections, because the value of the bytes pointer can change after every
// mutation of the data.
//
// See: https://developer.apple.com/documentation/Foundation/NSPurgeableData
type NSPurgeableData struct {
	NSMutableData
}

// NSPurgeableDataFromID constructs a [NSPurgeableData] from an objc.ID.
//
// A mutable data object containing bytes that can be discarded when they’re
// no longer needed.
func NSPurgeableDataFromID(id objc.ID) NSPurgeableData {
	return NSPurgeableData{NSMutableData: NSMutableDataFromID(id)}
}

// NOTE: NSPurgeableData adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSPurgeableData] class.
//
// See: https://developer.apple.com/documentation/Foundation/NSPurgeableData
type INSPurgeableData interface {
	INSMutableData

	// Returns a Boolean value indicating whether the discardable contents are still available and have been successfully accessed.
	BeginContentAccess() bool
	// Called to discard the contents of the receiver if the value of the accessed counter is 0.
	DiscardContentIfPossible()
	// Called if the discardable contents are no longer being accessed.
	EndContentAccess()
	// Returns a Boolean value indicating whether the content has been discarded.
	IsContentDiscarded() bool
}

// Init initializes the instance.
func (p NSPurgeableData) Init() NSPurgeableData {
	rv := objc.Send[NSPurgeableData](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p NSPurgeableData) Autorelease() NSPurgeableData {
	rv := objc.Send[NSPurgeableData](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSPurgeableData creates a new NSPurgeableData instance.
func NewNSPurgeableData() NSPurgeableData {
	class := getNSPurgeableDataClass()
	rv := objc.Send[NSPurgeableData](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSPurgeableData] instead.
//
//go:fix inline
func NewPurgeableData() NSPurgeableData {
	return NewNSPurgeableData()
}

// Initializes a data object with the given Base64 encoded data.
//
// base64Data: A Base64, UTF-8 encoded data object.
//
// options: A mask that specifies options for Base64 decoding the data. Possible values
// are given in [NSData.Base64DecodingOptions].
//
// # Return Value
//
// A data object containing the Base64 decoded data. Returns `nil` if the data
// object could not be decoded.
//
// # Discussion
//
// The default implementation of this method will reject non-alphabet
// characters, including line break characters. To support different encodings
// and ignore non-alphabet characters, specify an `options` value of
// [NSDataBase64DecodingIgnoreUnknownCharacters].
//
// See: https://developer.apple.com/documentation/Foundation/NSData/init(base64EncodedData:options:)
//
// [NSData.Base64DecodingOptions]: https://developer.apple.com/documentation/Foundation/NSData/Base64DecodingOptions
func NewNSPurgeableDataWithBase64EncodedDataOptions(base64Data INSData, options NSDataBase64DecodingOptions) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBase64EncodedData:options:"), base64Data, options)
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithBase64EncodedDataOptions] instead.
//
//go:fix inline
func NewPurgeableDataWithBase64EncodedDataOptions(base64Data INSData, options NSDataBase64DecodingOptions) NSPurgeableData {
	return NewNSPurgeableDataWithBase64EncodedDataOptions(base64Data, options)
}

// Initializes a data object with the given Base64 encoded string.
//
// base64String: A Base-64 encoded string.
//
// options: A mask that specifies options for Base-64 decoding the data. Possible
// values are given in [NSData.Base64DecodingOptions].
//
// # Return Value
//
// A data object built by Base64 decoding the provided string. Returns `nil`
// if the data object could not be decoded.
//
// # Discussion
//
// The default implementation of this method will reject non-alphabet
// characters, including line break characters. To support different encodings
// and ignore non-alphabet characters, specify an `options` value of
// [NSDataBase64DecodingIgnoreUnknownCharacters].
//
// See: https://developer.apple.com/documentation/Foundation/NSData/init(base64EncodedString:options:)
//
// [NSData.Base64DecodingOptions]: https://developer.apple.com/documentation/Foundation/NSData/Base64DecodingOptions
func NewNSPurgeableDataWithBase64EncodedStringOptions(base64String string, options NSDataBase64DecodingOptions) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBase64EncodedString:options:"), objc.String(base64String), options)
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithBase64EncodedStringOptions] instead.
//
//go:fix inline
func NewPurgeableDataWithBase64EncodedStringOptions(base64String string, options NSDataBase64DecodingOptions) NSPurgeableData {
	return NewNSPurgeableDataWithBase64EncodedStringOptions(base64String, options)
}

// Initializes a data object initialized with the given Base64 encoded string.
//
// base64String: A Base-64 encoded string.
//
// # Return Value
//
// A data object built by Base-64 decoding the provided string. Returns `nil`
// if the data object could not be decoded.
//
// # Discussion
//
// Although this method was only introduced publicly for iOS 7, it has existed
// since iOS 4; you can use it if your application needs to target an
// operating system prior to iOS 7. This method behaves like
// [NSPurgeableData.InitWithBase64EncodedStringOptions], but ignores all
// unknown characters.
//
// See: https://developer.apple.com/documentation/Foundation/NSData/init(base64Encoding:)
func NewNSPurgeableDataWithBase64Encoding(base64String string) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBase64Encoding:"), objc.String(base64String))
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithBase64Encoding] instead.
//
//go:fix inline
func NewPurgeableDataWithBase64Encoding(base64String string) NSPurgeableData {
	return NewNSPurgeableDataWithBase64Encoding(base64String)
}

// Initializes a data object filled with a given number of bytes copied from a
// given buffer.
//
// # Discussion
//
// A data object initialized by adding to it `length` bytes of data copied
// from the buffer `bytes`. The returned object might be different than the
// original receiver.
//
// See: https://developer.apple.com/documentation/Foundation/NSData/init(bytes:length:)
func NewNSPurgeableDataWithBytesLength(bytes []byte) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBytes:length:"), objc.BytesPointer(bytes), uint(len(bytes)))
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithBytesLength] instead.
//
//go:fix inline
func NewPurgeableDataWithBytesLength(bytes []byte) NSPurgeableData {
	return NewNSPurgeableDataWithBytesLength(bytes)
}

// Initializes a data object filled with a given number of bytes of data from
// a given buffer.
//
// bytes: A buffer containing data for the new object. `bytes` must point to a memory
// block allocated with `malloc`.
//
// length: The number of bytes to hold from `bytes`. This value must not exceed the
// length of `bytes`.
//
// # Return Value
//
// A data object initialized by adding to it `length` bytes of data from the
// buffer `bytes`. The returned object might be different than the original
// receiver.
//
// # Discussion
//
// The returned object takes ownership of the `bytes` pointer and frees it on
// deallocation. Therefore, `bytes` must point to a memory block allocated
// with `malloc`.
//
// See: https://developer.apple.com/documentation/Foundation/NSData/init(bytesNoCopy:length:)
func NewNSPurgeableDataWithBytesNoCopyLength(bytes unsafe.Pointer, length uint) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBytesNoCopy:length:"), bytes, length)
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithBytesNoCopyLength] instead.
//
//go:fix inline
func NewPurgeableDataWithBytesNoCopyLength(bytes unsafe.Pointer, length uint) NSPurgeableData {
	return NewNSPurgeableDataWithBytesNoCopyLength(bytes, length)
}

// Initializes a newly allocated data object by adding the given number of
// bytes from the given buffer.
//
// bytes: A buffer containing data for the new object. If `flag` is true, `bytes`
// must point to a memory block allocated with `malloc`.
//
// length: The number of bytes to hold from `bytes`. This value must not exceed the
// length of `bytes`.
//
// b: If true, the returned object takes ownership of the `bytes` pointer and
// frees it on deallocation.
//
// See: https://developer.apple.com/documentation/Foundation/NSData/init(bytesNoCopy:length:freeWhenDone:)
func NewNSPurgeableDataWithBytesNoCopyLengthFreeWhenDone(bytes unsafe.Pointer, length uint, b bool) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBytesNoCopy:length:freeWhenDone:"), bytes, length, b)
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithBytesNoCopyLengthFreeWhenDone] instead.
//
//go:fix inline
func NewPurgeableDataWithBytesNoCopyLengthFreeWhenDone(bytes unsafe.Pointer, length uint, b bool) NSPurgeableData {
	return NewNSPurgeableDataWithBytesNoCopyLengthFreeWhenDone(bytes, length, b)
}

// Returns an initialized mutable data object capable of holding the specified
// number of bytes.
//
// capacity: The number of bytes the data object can initially contain.
//
// # Return Value
//
// An initialized [NSMutableData] object capable of holding `capacity` bytes.
// The returned object has the same memory alignment guarantees as
// `malloc(_:)`.
//
// # Discussion
//
// This method doesn’t necessarily allocate the requested memory right away.
// Mutable data objects allocate additional memory as needed, so `capacity`
// simply establishes the object’s initial capacity. When it does allocate
// the initial memory, though, it allocates the specified amount. This method
// sets the length of the data object to `0`.
//
// If the capacity specified in `capacity` is greater than four memory pages
// in size, this method may round the amount of requested memory up to the
// nearest full page.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableData/init(capacity:)
func NewNSPurgeableDataWithCapacity(capacity uint) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCapacity:"), capacity)
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithCapacity] instead.
//
//go:fix inline
func NewPurgeableDataWithCapacity(capacity uint) NSPurgeableData {
	return NewNSPurgeableDataWithCapacity(capacity)
}

// See: https://developer.apple.com/documentation/Foundation/NSData/init(coder:)
func NewNSPurgeableDataWithCoder(coder INSCoder) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithCoder] instead.
//
//go:fix inline
func NewPurgeableDataWithCoder(coder INSCoder) NSPurgeableData {
	return NewNSPurgeableDataWithCoder(coder)
}

// Initializes a data object with the content of the file at a given path.
//
// path: The absolute path of the file from which to read data.
//
// # Return Value
//
// A data object initialized by reading into it the data from the file
// specified by `path`.
//
// # Discussion
//
// This method is equivalent to
// [NSPurgeableData.InitWithContentsOfFileOptionsError] with no options.
//
// See: https://developer.apple.com/documentation/Foundation/NSData/init(contentsOfFile:)
func NewNSPurgeableDataWithContentsOfFile(path string) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfFile:"), objc.String(path))
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithContentsOfFile] instead.
//
//go:fix inline
func NewPurgeableDataWithContentsOfFile(path string) NSPurgeableData {
	return NewNSPurgeableDataWithContentsOfFile(path)
}

// Initializes a data object with the content of the file at a given path.
//
// path: The absolute path of the file from which to read data.
//
// readOptionsMask: A mask that specifies options for reading the data. Constant components are
// described in [NSData.ReadingOptions].
//
// # Return Value
//
// A data object initialized by reading into it the data from the file
// specified by `path`.
//
// # Discussion
//
// See: https://developer.apple.com/documentation/Foundation/NSData/init(contentsOfFile:options:)
//
// [NSData.ReadingOptions]: https://developer.apple.com/documentation/Foundation/NSData/ReadingOptions
func NewNSPurgeableDataWithContentsOfFileOptionsError(path string, readOptionsMask NSDataReadingOptions) (NSPurgeableData, error) {
	var errorPtr objc.ID
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfFile:options:error:"), objc.String(path), readOptionsMask, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSPurgeableData{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSPurgeableData{}, objc.ErrInitFailed
	}
	return NSPurgeableDataFromID(rv), nil
}

// Deprecated: Use [NewNSPurgeableDataWithContentsOfFileOptionsError] instead.
//
//go:fix inline
func NewPurgeableDataWithContentsOfFileOptionsError(path string, readOptionsMask NSDataReadingOptions) (NSPurgeableData, error) {
	return NewNSPurgeableDataWithContentsOfFileOptionsError(path, readOptionsMask)
}

// Initializes a data object with the contents of the mapped file specified by
// a given path.
//
// path: The absolute path of the file from which to read data.
//
// # Return Value
//
// A data object initialized by reading into it the mapped file specified by
// `path`.
//
// See: https://developer.apple.com/documentation/Foundation/NSData/init(contentsOfMappedFile:)
func NewNSPurgeableDataWithContentsOfMappedFile(path string) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfMappedFile:"), objc.String(path))
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithContentsOfMappedFile] instead.
//
//go:fix inline
func NewPurgeableDataWithContentsOfMappedFile(path string) NSPurgeableData {
	return NewNSPurgeableDataWithContentsOfMappedFile(path)
}

// See: https://developer.apple.com/documentation/Foundation/NSData/init(contentsOf:)
func NewNSPurgeableDataWithContentsOfURL(url INSURL) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfURL:"), url)
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithContentsOfURL] instead.
//
//go:fix inline
func NewPurgeableDataWithContentsOfURL(url INSURL) NSPurgeableData {
	return NewNSPurgeableDataWithContentsOfURL(url)
}

// See: https://developer.apple.com/documentation/Foundation/NSData/init(contentsOf:options:)
func NewNSPurgeableDataWithContentsOfURLOptionsError(url INSURL, readOptionsMask NSDataReadingOptions) (NSPurgeableData, error) {
	var errorPtr objc.ID
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfURL:options:error:"), url, readOptionsMask, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSPurgeableData{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSPurgeableData{}, objc.ErrInitFailed
	}
	return NSPurgeableDataFromID(rv), nil
}

// Deprecated: Use [NewNSPurgeableDataWithContentsOfURLOptionsError] instead.
//
//go:fix inline
func NewPurgeableDataWithContentsOfURLOptionsError(url INSURL, readOptionsMask NSDataReadingOptions) (NSPurgeableData, error) {
	return NewNSPurgeableDataWithContentsOfURLOptionsError(url, readOptionsMask)
}

// Initializes a data object with the contents of another data object.
//
// data: A data object.
//
// # Return Value
//
// A data object initialized with the contents `data`.
//
// See: https://developer.apple.com/documentation/Foundation/NSData/init(data:)
func NewNSPurgeableDataWithData(data INSData) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithData:"), data)
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithData] instead.
//
//go:fix inline
func NewPurgeableDataWithData(data INSData) NSPurgeableData {
	return NewNSPurgeableDataWithData(data)
}

// Initializes and returns a mutable data object containing a given number of
// zeroed bytes.
//
// length: The number of bytes the object initially contains.
//
// # Return Value
//
// An initialized [NSMutableData] object containing `length` zeroed bytes. The
// returned object has the same memory alignment guarantees as `malloc(_:)`.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableData/init(length:)
func NewNSPurgeableDataWithLength(length uint) NSPurgeableData {
	instance := getNSPurgeableDataClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithLength:"), length)
	return NSPurgeableDataFromID(rv)
}

// Deprecated: Use [NewNSPurgeableDataWithLength] instead.
//
//go:fix inline
func NewPurgeableDataWithLength(length uint) NSPurgeableData {
	return NewNSPurgeableDataWithLength(length)
}

// Returns a Boolean value indicating whether the discardable contents are
// still available and have been successfully accessed.
//
// # Return Value
//
// YES if the discardable contents are still available and have now been
// successfully accessed; otherwise, false.
//
// # Discussion
//
// Call this method if the object’s memory is needed or is about to be used.
// This method increments the counter variable, thus protecting the object’s
// memory from possibly being discarded. The implementing class may decide
// that this method will try to recreate the contents if they have been
// discarded and return YES if the re-creation was successful. Implementors of
// this protocol should raise exceptions if the [NSDiscardableContent] objects
// are used when the `beginContentAccess` method has not been called on them.
//
// See: https://developer.apple.com/documentation/Foundation/NSDiscardableContent/beginContentAccess()
func (p NSPurgeableData) BeginContentAccess() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("beginContentAccess"))
	return rv
}

// Called to discard the contents of the receiver if the value of the accessed
// counter is 0.
//
// # Discussion
//
// This method should only discard the contents of the object if the value of
// the accessed counter is 0. Otherwise, it should do nothing.
//
// See: https://developer.apple.com/documentation/Foundation/NSDiscardableContent/discardContentIfPossible()
func (p NSPurgeableData) DiscardContentIfPossible() {
	objc.Send[struct{}](p.ID, objc.Sel("discardContentIfPossible"))
}

// Called if the discardable contents are no longer being accessed.
//
// # Discussion
//
// This method decrements the counter variable of the object, which will
// usually bring the value of the counter variable back down to 0, which
// allows the discardable contents of the object to be thrown away if
// necessary.
//
// See: https://developer.apple.com/documentation/Foundation/NSDiscardableContent/endContentAccess()
func (p NSPurgeableData) EndContentAccess() {
	objc.Send[struct{}](p.ID, objc.Sel("endContentAccess"))
}

// Returns a Boolean value indicating whether the content has been discarded.
//
// # Return Value
//
// true if the content has been discarded; otherwise, false.
//
// See: https://developer.apple.com/documentation/Foundation/NSDiscardableContent/isContentDiscarded()
func (p NSPurgeableData) IsContentDiscarded() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("isContentDiscarded"))
	return rv
}

// Protocol methods for NSDiscardableContent
