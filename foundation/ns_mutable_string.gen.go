// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSMutableString] class.
var (
	_NSMutableStringClass     NSMutableStringClass
	_NSMutableStringClassOnce sync.Once
)

func getNSMutableStringClass() NSMutableStringClass {
	_NSMutableStringClassOnce.Do(func() {
		_NSMutableStringClass = NSMutableStringClass{class: objc.GetClass("NSMutableString")}
	})
	return _NSMutableStringClass
}

// GetNSMutableStringClass returns the class object for NSMutableString.
func GetNSMutableStringClass() NSMutableStringClass {
	return getNSMutableStringClass()
}

type NSMutableStringClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSMutableStringClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSMutableStringClass) Alloc() NSMutableString {
	rv := objc.Send[NSMutableString](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A dynamic plain-text Unicode string object.
//
// # Overview
//
// In Swift, you can use this type instead of a [String] in cases that require
// reference semantics.
//
// The [NSMutableString] class declares the programmatic interface to an
// object that manages a mutable string—that is, a string whose contents can
// be edited—that conceptually represents an array of Unicode characters. To
// construct and manage an immutable string—or a string that cannot be
// changed after it has been created—use an object of the [NSString] class.
//
// The [NSMutableString] class adds one primitive
// method—[NSMutableString.ReplaceCharactersInRangeWithString]—to the
// basic string-handling behavior inherited from [NSString]. All other methods
// that modify a string work through this method. For example,
// [NSMutableString.InsertStringAtIndex] simply replaces the characters in a
// range of `0` length, while [NSMutableString.DeleteCharactersInRange]
// replaces the characters in a given range with no characters.
//
// NSMutableString is “toll-free bridged” with its Core Foundation
// counterpart, [CFMutableString]. See [Toll-Free Bridging] for more
// information.
//
// # Creating and Initializing a Mutable String
//
//   - [NSMutableString.InitWithCapacity]: Returns an [NSMutableString] object initialized with initial storage for a given number of characters,
//
// # Modifying a String
//
//   - [NSMutableString.AppendString]: Adds to the end of the receiver the characters of a given string.
//   - [NSMutableString.ApplyTransformReverseRangeUpdatedRange]: Transliterates the receiver by applying a specified ICU string transform.
//   - [NSMutableString.DeleteCharactersInRange]: Removes from the receiver the characters in a given range.
//   - [NSMutableString.InsertStringAtIndex]: Inserts into the receiver the characters of a given string at a given location.
//   - [NSMutableString.ReplaceCharactersInRangeWithString]: Replaces the characters from `range` with those in `aString`.
//   - [NSMutableString.ReplaceOccurrencesOfStringWithStringOptionsRange]: Replaces all occurrences of a given string in a given range with another given string, returning the number of replacements.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableString
//
// [CFMutableString]: https://developer.apple.com/documentation/CoreFoundation/CFMutableString
// [String]: https://developer.apple.com/documentation/Swift/String
// [Toll-Free Bridging]: https://developer.apple.com/library/archive/documentation/General/Conceptual/CocoaEncyclopedia/Toll-FreeBridgin/Toll-FreeBridgin.html#//apple_ref/doc/uid/TP40010810-CH2
type NSMutableString struct {
	NSString
}

// NSMutableStringFromID constructs a [NSMutableString] from an objc.ID.
//
// A dynamic plain-text Unicode string object.
func NSMutableStringFromID(id objc.ID) NSMutableString {
	return NSMutableString{NSString: NSStringFromID(id)}
}

// NOTE: NSMutableString adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSMutableString] class.
//
// # Creating and Initializing a Mutable String
//
//   - [INSMutableString.InitWithCapacity]: Returns an [NSMutableString] object initialized with initial storage for a given number of characters,
//
// # Modifying a String
//
//   - [INSMutableString.AppendString]: Adds to the end of the receiver the characters of a given string.
//   - [INSMutableString.ApplyTransformReverseRangeUpdatedRange]: Transliterates the receiver by applying a specified ICU string transform.
//   - [INSMutableString.DeleteCharactersInRange]: Removes from the receiver the characters in a given range.
//   - [INSMutableString.InsertStringAtIndex]: Inserts into the receiver the characters of a given string at a given location.
//   - [INSMutableString.ReplaceCharactersInRangeWithString]: Replaces the characters from `range` with those in `aString`.
//   - [INSMutableString.ReplaceOccurrencesOfStringWithStringOptionsRange]: Replaces all occurrences of a given string in a given range with another given string, returning the number of replacements.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableString
type INSMutableString interface {
	INSString

	// Topic: Creating and Initializing a Mutable String

	// Returns an [NSMutableString] object initialized with initial storage for a given number of characters,
	InitWithCapacity(capacity uint) NSMutableString

	// Topic: Modifying a String

	// Adds to the end of the receiver the characters of a given string.
	AppendString(aString string)
	// Transliterates the receiver by applying a specified ICU string transform.
	ApplyTransformReverseRangeUpdatedRange(transform NSStringTransform, reverse bool, range_ NSRange, resultingRange NSRangePointer) bool
	// Removes from the receiver the characters in a given range.
	DeleteCharactersInRange(range_ NSRange)
	// Inserts into the receiver the characters of a given string at a given location.
	InsertStringAtIndex(aString string, loc uint)
	// Replaces the characters from `range` with those in `aString`.
	ReplaceCharactersInRangeWithString(range_ NSRange, aString string)
	// Replaces all occurrences of a given string in a given range with another given string, returning the number of replacements.
	ReplaceOccurrencesOfStringWithStringOptionsRange(target string, replacement string, options NSStringCompareOptions, searchRange NSRange) uint

	// Adds a constructed string to the receiver.
	AppendFormat(format string)
}

// Init initializes the instance.
func (m NSMutableString) Init() NSMutableString {
	rv := objc.Send[NSMutableString](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m NSMutableString) Autorelease() NSMutableString {
	rv := objc.Send[NSMutableString](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSMutableString creates a new NSMutableString instance.
func NewNSMutableString() NSMutableString {
	class := getNSMutableStringClass()
	rv := objc.Send[NSMutableString](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSMutableString] instead.
//
//go:fix inline
func NewMutableString() NSMutableString {
	return NewNSMutableString()
}

// Returns an initialized [NSString] object containing a given number of bytes
// from a given buffer of bytes interpreted in a given encoding.
//
// bytes: A buffer of bytes interpreted in the encoding specified by `encoding`.
//
// len: The number of bytes to use from `bytes`.
//
// encoding: The character encoding applied to `bytes`. For possible values, see
// [NSStringEncoding].
//
// # Return Value
//
// An initialized [NSString] object containing `length` bytes from `bytes`
// interpreted using the encoding `encoding`. The returned object may be
// different from the original receiver. The return byte strings are allowed
// to be unterminated. If the length of the byte string is greater than the
// specified length a `nil` value is returned.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(bytes:length:encoding:)
func NewNSMutableStringWithBytesLengthEncoding(bytes []byte, encoding NSStringEncoding) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBytes:length:encoding:"), objc.BytesPointer(bytes), uint(len(bytes)), encoding)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithBytesLengthEncoding] instead.
//
//go:fix inline
func NewMutableStringWithBytesLengthEncoding(bytes []byte, encoding NSStringEncoding) NSMutableString {
	return NewNSMutableStringWithBytesLengthEncoding(bytes, encoding)
}

// Returns an initialized [NSString] object that contains a given number of
// bytes from a given buffer of bytes interpreted in a given encoding, and
// optionally frees the buffer.
//
// bytes: A buffer of bytes interpreted in the encoding specified by `encoding`.
//
// len: The number of bytes to use from `bytes`.
//
// encoding: The character encoding of `bytes`. For possible values, see
// [NSStringEncoding].
//
// freeBuffer: If true, the receiver releases the memory with `free()` when it no longer
// needs the data; if false it won’t.
//
// # Return Value
//
// An initialized [NSString] object containing `length` bytes from `bytes`
// interpreted using the encoding `encoding`. The returned object may be
// different from the original receiver.
//
// # Discussion
//
// If an error occurs during the creation of the string, then `bytes` isn’t
// freed even if `flag` is true. In this case, the caller is responsible for
// freeing the buffer. This allows the caller to continue trying to create a
// string with the buffer, without having the buffer deallocated.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(bytesNoCopy:length:encoding:freeWhenDone:)
func NewNSMutableStringWithBytesNoCopyLengthEncodingFreeWhenDone(bytes unsafe.Pointer, len_ uint, encoding NSStringEncoding, freeBuffer bool) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBytesNoCopy:length:encoding:freeWhenDone:"), bytes, len_, encoding, freeBuffer)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithBytesNoCopyLengthEncodingFreeWhenDone] instead.
//
//go:fix inline
func NewMutableStringWithBytesNoCopyLengthEncodingFreeWhenDone(bytes unsafe.Pointer, len_ uint, encoding NSStringEncoding, freeBuffer bool) NSMutableString {
	return NewNSMutableStringWithBytesNoCopyLengthEncodingFreeWhenDone(bytes, len_, encoding, freeBuffer)
}

// Initializes the receiver, a newly allocated [NSString] object, by
// converting the data in a given C-string from the default C-string encoding
// into the Unicode character encoding.
//
// # Discussion
//
// `cString` must be a zero-terminated C string in the default C string
// encoding, and may not be [NULL]. Returns an initialized object, which might
// be different from the original receiver.
//
// To create an immutable string from an immutable C string buffer, do not
// attempt to use this method. Instead, use
// [NSString.InitWithCStringNoCopyLengthFreeWhenDone].
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(CString:)-vkuo
func NewNSMutableStringWithCString(bytes string) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCString:"), unsafe.Pointer(unsafe.StringData(bytes+"\x00")))
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithCString] instead.
//
//go:fix inline
func NewMutableStringWithCString(bytes string) NSMutableString {
	return NewNSMutableStringWithCString(bytes)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/init(cString:encoding:)-20f9h
func NewNSMutableStringWithCStringEncoding(nullTerminatedCString string, encoding NSStringEncoding) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCString:encoding:"), unsafe.Pointer(unsafe.StringData(nullTerminatedCString+"\x00")), encoding)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithCStringEncoding] instead.
//
//go:fix inline
func NewMutableStringWithCStringEncoding(nullTerminatedCString string, encoding NSStringEncoding) NSMutableString {
	return NewNSMutableStringWithCStringEncoding(nullTerminatedCString, encoding)
}

// Initializes the receiver, a newly allocated [NSString] object, by
// converting the data in a given C-string from the default C-string encoding
// into the Unicode character encoding.
//
// # Discussion
//
// This method converts `length` * `sizeof(char)` bytes from `cString` and
// doesn’t stop short at a zero character. `cString` must contain bytes in
// the default C-string encoding and may not be [NULL]. Returns an initialized
// object, which might be different from the original receiver.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(CString:length:)-5ure3
func NewNSMutableStringWithCStringLength(bytes *int8, length int) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCString:length:"), bytes, length)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithCStringLength] instead.
//
//go:fix inline
func NewMutableStringWithCStringLength(bytes *int8, length int) NSMutableString {
	return NewNSMutableStringWithCStringLength(bytes, length)
}

// Initializes the receiver, a newly allocated [NSString] object, by
// converting the data in a given C-string from the default C-string encoding
// into the Unicode character encoding.
//
// # Discussion
//
// This method converts `length` * `sizeof(char)` bytes from `cString` and
// doesn’t stop short at a zero character. `cString` must contain data in
// the default C-string encoding and may not be [NULL]. The receiver becomes
// the owner of `cString`; if `flag` is true it will free the memory when it
// no longer needs it, but if `flag` is false it won’t. Returns an
// initialized object, which might be different from the original receiver.
//
// You can use this method to create an immutable string from an immutable
// (`const char *`) C-string buffer. If you receive a warning message, you can
// disregard it; its purpose is simply to warn you that the C string passed as
// the method’s first argument may be modified. If you make certain the
// `freeWhenDone` argument to `initWithStringNoCopy` is false, the C string
// passed as the method’s first argument cannot be modified, so you can
// safely use `initWithStringNoCopy` to create an immutable string from an
// immutable (`const char *`) C-string buffer.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(CStringNoCopy:length:freeWhenDone:)-86dm2
func NewNSMutableStringWithCStringNoCopyLengthFreeWhenDone(bytes *int8, length int, freeBuffer bool) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCStringNoCopy:length:freeWhenDone:"), bytes, length, freeBuffer)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithCStringNoCopyLengthFreeWhenDone] instead.
//
//go:fix inline
func NewMutableStringWithCStringNoCopyLengthFreeWhenDone(bytes *int8, length int, freeBuffer bool) NSMutableString {
	return NewNSMutableStringWithCStringNoCopyLengthFreeWhenDone(bytes, length, freeBuffer)
}

// Returns an [NSMutableString] object initialized with initial storage for a
// given number of characters,
//
// capacity: The number of characters the string is expected to initially contain.
//
// # Return Value
//
// An initialized [NSMutableString] object with initial storage for `capacity`
// characters. The returned object might be different than the original
// receiver.
//
// # Discussion
//
// The number of characters indicated by `capacity` is simply a hint to
// increase the efficiency of data storage. The value does not limit the
// length of the string.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableString/init(capacity:)
func NewNSMutableStringWithCapacity(capacity uint) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCapacity:"), capacity)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithCapacity] instead.
//
//go:fix inline
func NewMutableStringWithCapacity(capacity uint) NSMutableString {
	return NewNSMutableStringWithCapacity(capacity)
}

// Returns an initialized [NSString] object that contains a given number of
// characters from a given C array of UTF-16 code units.
//
// characters: A C array of UTF-16 code units; the value must not be [NULL].
//
// length: The number of characters to use from `characters`.
//
// # Return Value
//
// An initialized [NSString] object containing `length` characters taken from
// `characters`. The returned object may be different from the original
// receiver.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(characters:length:)
func NewNSMutableStringWithCharactersLength(characters Unichar, length uint) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCharacters:length:"), characters, length)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithCharactersLength] instead.
//
//go:fix inline
func NewMutableStringWithCharactersLength(characters Unichar, length uint) NSMutableString {
	return NewNSMutableStringWithCharactersLength(characters, length)
}

// Returns an initialized [NSString] object that contains a given number of
// characters from a given C array of UTF-16 code units.
//
// characters: A C array of UTF-16 code units.
//
// length: The number of characters to use from `characters`.
//
// freeBuffer: If true, the receiver releases the memory with `free()` when it no longer
// needs the data; if false it won’t.
//
// # Return Value
//
// An initialized [NSString] object that contains `length` characters from
// `characters`. The returned object may be different from the original
// receiver.
//
// # Discussion
//
// If an error occurs during the creation of the string, then `bytes` is not
// freed even if `flag` is true. In this case, the caller is responsible for
// freeing the buffer. This allows the caller to continue trying to create a
// string with the buffer, without having the buffer deallocated.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(charactersNoCopy:length:freeWhenDone:)
func NewNSMutableStringWithCharactersNoCopyLengthFreeWhenDone(characters Unichar, length uint, freeBuffer bool) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCharactersNoCopy:length:freeWhenDone:"), characters, length, freeBuffer)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithCharactersNoCopyLengthFreeWhenDone] instead.
//
//go:fix inline
func NewMutableStringWithCharactersNoCopyLengthFreeWhenDone(characters Unichar, length uint, freeBuffer bool) NSMutableString {
	return NewNSMutableStringWithCharactersNoCopyLengthFreeWhenDone(characters, length, freeBuffer)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/init(coder:)
func NewNSMutableStringWithCoder(coder INSCoder) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithCoder] instead.
//
//go:fix inline
func NewMutableStringWithCoder(coder INSCoder) NSMutableString {
	return NewNSMutableStringWithCoder(coder)
}

// Initializes the receiver, a newly allocated [NSString] object, by reading
// data from the file named by `path`.
//
// # Discussion
//
// Initializes the receiver, a newly allocated [NSString] object, by reading
// data from the file named by `path`. If the contents begin with a byte-order
// mark (`U+FEFF` or `U+FFFE`), interprets the contents as UTF-16 code units;
// otherwise interprets the contents as data in the default C string encoding.
// Returns an initialized object, which might be different from the original
// receiver, or `nil` if the file can’t be opened.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(contentsOfFile:)
func NewNSMutableStringWithContentsOfFile(path string) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfFile:"), objc.String(path))
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithContentsOfFile] instead.
//
//go:fix inline
func NewMutableStringWithContentsOfFile(path string) NSMutableString {
	return NewNSMutableStringWithContentsOfFile(path)
}

// Returns an [NSString] object initialized by reading data from the file at a
// given path using a given encoding.
//
// path: A path to a file.
//
// enc: The encoding of the file at `path`. For possible values, see
// [NSStringEncoding].
//
// # Return Value
//
// An [NSString] object initialized by reading data from the file named by
// `path` using the encoding, `enc`. The returned object may be different from
// the original receiver. If the file can’t be opened or there is an
// encoding error, returns `nil`.
//
// # Discussion
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(contentsOfFile:encoding:)
func NewNSMutableStringWithContentsOfFileEncodingError(path string, enc NSStringEncoding) (NSMutableString, error) {
	var errorPtr objc.ID
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfFile:encoding:error:"), objc.String(path), enc, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSMutableString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSMutableString{}, objc.ErrInitFailed
	}
	return NSMutableStringFromID(rv), nil
}

// Deprecated: Use [NewNSMutableStringWithContentsOfFileEncodingError] instead.
//
//go:fix inline
func NewMutableStringWithContentsOfFileEncodingError(path string, enc NSStringEncoding) (NSMutableString, error) {
	return NewNSMutableStringWithContentsOfFileEncodingError(path, enc)
}

// Returns an [NSString] object initialized by reading data from the file at a
// given path and returns by reference the encoding used to interpret the
// characters.
//
// path: A path to a file.
//
// enc: Upon return, if the file is read successfully, contains the encoding used
// to interpret the file at `path`. For possible values, see
// [NSStringEncoding].
//
// # Return Value
//
// An [NSString] object initialized by reading data from the file named by
// `path`. The returned object may be different from the original receiver. If
// the file can’t be opened or there is an encoding error, returns `nil`.
//
// # Discussion
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(contentsOfFile:usedEncoding:)
func NewNSMutableStringWithContentsOfFileUsedEncodingError(path string, enc *uint) (NSMutableString, error) {
	var errorPtr objc.ID
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfFile:usedEncoding:error:"), objc.String(path), unsafe.Pointer(enc), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSMutableString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSMutableString{}, objc.ErrInitFailed
	}
	return NSMutableStringFromID(rv), nil
}

// Deprecated: Use [NewNSMutableStringWithContentsOfFileUsedEncodingError] instead.
//
//go:fix inline
func NewMutableStringWithContentsOfFileUsedEncodingError(path string, enc *uint) (NSMutableString, error) {
	return NewNSMutableStringWithContentsOfFileUsedEncodingError(path, enc)
}

// Initializes the receiver, a newly allocated [NSString] object, by reading
// data from the location named by a given URL.
//
// # Discussion
//
// Initializes the receiver, a newly allocated [NSString] object, by reading
// data from the location named by `aURL`. If the contents begin with a
// byte-order mark (`U+FEFF` or `U+FFFE`), interprets the contents as UTF-16
// code units; otherwise interprets the contents as data in the default C
// string encoding. Returns an initialized object, which might be different
// from the original receiver, or `nil` if the location can’t be opened.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(contentsOfURL:)
func NewNSMutableStringWithContentsOfURL(url INSURL) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfURL:"), url)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithContentsOfURL] instead.
//
//go:fix inline
func NewMutableStringWithContentsOfURL(url INSURL) NSMutableString {
	return NewNSMutableStringWithContentsOfURL(url)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/init(contentsOf:encoding:)
func NewNSMutableStringWithContentsOfURLEncodingError(url INSURL, enc NSStringEncoding) (NSMutableString, error) {
	var errorPtr objc.ID
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfURL:encoding:error:"), url, enc, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSMutableString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSMutableString{}, objc.ErrInitFailed
	}
	return NSMutableStringFromID(rv), nil
}

// Deprecated: Use [NewNSMutableStringWithContentsOfURLEncodingError] instead.
//
//go:fix inline
func NewMutableStringWithContentsOfURLEncodingError(url INSURL, enc NSStringEncoding) (NSMutableString, error) {
	return NewNSMutableStringWithContentsOfURLEncodingError(url, enc)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/init(contentsOf:usedEncoding:)
func NewNSMutableStringWithContentsOfURLUsedEncodingError(url INSURL, enc *uint) (NSMutableString, error) {
	var errorPtr objc.ID
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfURL:usedEncoding:error:"), url, unsafe.Pointer(enc), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSMutableString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSMutableString{}, objc.ErrInitFailed
	}
	return NSMutableStringFromID(rv), nil
}

// Deprecated: Use [NewNSMutableStringWithContentsOfURLUsedEncodingError] instead.
//
//go:fix inline
func NewMutableStringWithContentsOfURLUsedEncodingError(url INSURL, enc *uint) (NSMutableString, error) {
	return NewNSMutableStringWithContentsOfURLUsedEncodingError(url, enc)
}

// Returns an [NSString] object initialized by converting given data into
// UTF-16 code units using a given encoding.
//
// data: An [NSData] object containing bytes in `encoding` and the default plain
// text format (that is, pure content with no attributes or other markups) for
// that encoding.
//
// encoding: The encoding used by `data`. For possible values, see [NSStringEncoding].
//
// # Return Value
//
// An [NSString] object initialized by converting the bytes in `data` into
// UTF-16 code units using `encoding`. The returned object may be different
// from the original receiver. Returns `nil` if the initialization fails for
// some reason (for example if `data` does not represent valid data for
// `encoding`).
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(data:encoding:)
func NewNSMutableStringWithDataEncoding(data INSData, encoding NSStringEncoding) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithData:encoding:"), data, encoding)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithDataEncoding] instead.
//
//go:fix inline
func NewMutableStringWithDataEncoding(data INSData, encoding NSStringEncoding) NSMutableString {
	return NewNSMutableStringWithDataEncoding(data, encoding)
}

// Returns an [NSString] object initialized by using a given format string as
// a template into which the remaining argument values are substituted.
//
// format: A format string. See [Formatting String Objects] for examples of how to use
// this method, and [String Format Specifiers] for a list of format
// specifiers. This value must not be `nil`.
//
// # Return Value
//
// An [NSString] object initialized by using `format` as a template into which
// the remaining argument values are substituted according to the system
// locale. The returned object may be different from the original receiver.
//
// # Discussion
//
// Pass a comma-separated list of variadic arguments to substitute into
// `format`.
//
// This method invokes [NSString.InitWithFormatLocaleArguments] without
// applying any localization. This is useful, for example, when working with
// fixed-format representations of information that is written out and read
// back in at a later time.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/initWithFormat:
//
// [Formatting String Objects]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/Strings/Articles/FormatStrings.html#//apple_ref/doc/uid/20000943
// [String Format Specifiers]: https://developer.apple.com/library/archive/documentation/CoreFoundation/Conceptual/CFStrings/formatSpecifiers.html#//apple_ref/doc/uid/TP40004265
func NewNSMutableStringWithFormat(format string) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFormat:"), objc.String(format))
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithFormat] instead.
//
//go:fix inline
func NewMutableStringWithFormat(format string) NSMutableString {
	return NewNSMutableStringWithFormat(format)
}

// Returns an [NSString] object initialized by using a given format string as
// a template into which the remaining argument values are substituted without
// any localization.
//
// format: A format string. See [Formatting String Objects] for examples of how to use
// this method, and [String Format Specifiers] for a list of format
// specifiers. This value must not be `nil`.
//
// argList: A list of arguments to substitute into `format`.
//
// # Return Value
//
// An [NSString] object initialized by using `format` as a template into which
// the values in `argList` are substituted according to the current locale.
// The returned object may be different from the original receiver.
//
// # Discussion
//
// This method is meant to be called from within a variadic function, where
// the argument list will be available.
//
// This method invokes [NSString.InitWithFormatLocaleArguments] without
// applying any localization. This is useful, for example, when working with
// fixed-format representations of information that is written out and read
// back in at a later time.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(format:arguments:)
//
// [Formatting String Objects]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/Strings/Articles/FormatStrings.html#//apple_ref/doc/uid/20000943
// [String Format Specifiers]: https://developer.apple.com/library/archive/documentation/CoreFoundation/Conceptual/CFStrings/formatSpecifiers.html#//apple_ref/doc/uid/TP40004265
func NewNSMutableStringWithFormatArguments(format string, argList kernel.VaList) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFormat:arguments:"), objc.String(format), argList)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithFormatArguments] instead.
//
//go:fix inline
func NewMutableStringWithFormatArguments(format string, argList kernel.VaList) NSMutableString {
	return NewNSMutableStringWithFormatArguments(format, argList)
}

// Returns an [NSString] object initialized by using a given format string as
// a template into which the remaining argument values are substituted
// according to given locale.
//
// format: A format string. See [Formatting String Objects] for examples of how to use
// this method, and [String Format Specifiers] for a list of format
// specifiers. This value must not be `nil`.
//
// locale: An [NSLocale] object specifying the locale to use. To use the current
// locale, pass `[NSLocale currentLocale]`. To use the system locale, pass
// `nil`.
//
// For legacy support, this may be an instance of [NSDictionary] containing
// locale information.
//
// # Discussion
//
// Pass comma-separated list of trailing variadic arguments to substitute into
// `format`.
//
// Invokes [NSString.InitWithFormatLocaleArguments] with `locale` as the
// locale.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/initWithFormat:locale:
//
// [Formatting String Objects]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/Strings/Articles/FormatStrings.html#//apple_ref/doc/uid/20000943
// [String Format Specifiers]: https://developer.apple.com/library/archive/documentation/CoreFoundation/Conceptual/CFStrings/formatSpecifiers.html#//apple_ref/doc/uid/TP40004265
func NewNSMutableStringWithFormatLocale(format string, locale objectivec.IObject) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFormat:locale:"), objc.String(format), locale)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithFormatLocale] instead.
//
//go:fix inline
func NewMutableStringWithFormatLocale(format string, locale objectivec.IObject) NSMutableString {
	return NewNSMutableStringWithFormatLocale(format, locale)
}

// Returns an [NSString] object initialized by using a given format string as
// a template into which the remaining argument values are substituted
// according to given locale information. This method is meant to be called
// from within a variadic function, where the argument list will be available.
//
// format: A format string. See [Formatting String Objects] for examples of how to use
// this method, and [String Format Specifiers] for a list of format
// specifiers. This value must not be `nil`.
//
// locale: An [NSLocale] object specifying the locale to use. To use the current
// locale (specified by user preferences), pass [NSLocale]
// [NSLocaleClass.CurrentLocale]]. To use the system locale, pass `nil`.
//
// For legacy support, this may be an instance of [NSDictionary] containing
// locale information.
//
// argList: A list of arguments to substitute into `format`.
//
// # Return Value
//
// An [NSString] object initialized by using `format` as a template into which
// values in `argList` are substituted according the locale information in
// `locale`. The returned object may be different from the original receiver.
//
// # Discussion
//
// The following Objective-C code fragment illustrates how to create a string
// from `myArgs`, which is derived from a string object with the value
// “Cost:” and an int with the value 32:
//
// The resulting string has the value “`Cost: 32\n`”.
//
// See [String Programming Guide] for more information.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(format:locale:arguments:)
//
// [Formatting String Objects]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/Strings/Articles/FormatStrings.html#//apple_ref/doc/uid/20000943
// [String Format Specifiers]: https://developer.apple.com/library/archive/documentation/CoreFoundation/Conceptual/CFStrings/formatSpecifiers.html#//apple_ref/doc/uid/TP40004265
// [String Programming Guide]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/Strings/introStrings.html#//apple_ref/doc/uid/10000035i
func NewNSMutableStringWithFormatLocaleArguments(format string, locale objectivec.IObject, argList kernel.VaList) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFormat:locale:arguments:"), objc.String(format), locale, argList)
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithFormatLocaleArguments] instead.
//
//go:fix inline
func NewMutableStringWithFormatLocaleArguments(format string, locale objectivec.IObject, argList kernel.VaList) NSMutableString {
	return NewNSMutableStringWithFormatLocaleArguments(format, locale, argList)
}

// Returns an [NSString] object initialized by copying the characters from
// another given string.
//
// aString: The string from which to copy characters. This value must not be `nil`.
//
// # Return Value
//
// An [NSString] object initialized by copying the characters from `aString`.
// The returned object may be different from the original receiver.
//
// See: https://developer.apple.com/documentation/Foundation/NSString/init(string:)-210xa
func NewNSMutableStringWithString(aString string) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithString:"), objc.String(aString))
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithString] instead.
//
//go:fix inline
func NewMutableStringWithString(aString string) NSMutableString {
	return NewNSMutableStringWithString(aString)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/init(utf8String:)-vg2b
func NewNSMutableStringWithUTF8String(nullTerminatedCString string) NSMutableString {
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithUTF8String:"), unsafe.Pointer(unsafe.StringData(nullTerminatedCString+"\x00")))
	return NSMutableStringFromID(rv)
}

// Deprecated: Use [NewNSMutableStringWithUTF8String] instead.
//
//go:fix inline
func NewMutableStringWithUTF8String(nullTerminatedCString string) NSMutableString {
	return NewNSMutableStringWithUTF8String(nullTerminatedCString)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/initWithValidatedFormat:validFormatSpecifiers:arguments:error:
func NewNSMutableStringWithValidatedFormatValidFormatSpecifiersArgumentsError(format string, validFormatSpecifiers string, argList kernel.VaList) (NSMutableString, error) {
	var errorPtr objc.ID
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithValidatedFormat:validFormatSpecifiers:arguments:error:"), objc.String(format), objc.String(validFormatSpecifiers), argList, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSMutableString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSMutableString{}, objc.ErrInitFailed
	}
	return NSMutableStringFromID(rv), nil
}

// Deprecated: Use [NewNSMutableStringWithValidatedFormatValidFormatSpecifiersArgumentsError] instead.
//
//go:fix inline
func NewMutableStringWithValidatedFormatValidFormatSpecifiersArgumentsError(format string, validFormatSpecifiers string, argList kernel.VaList) (NSMutableString, error) {
	return NewNSMutableStringWithValidatedFormatValidFormatSpecifiersArgumentsError(format, validFormatSpecifiers, argList)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/initWithValidatedFormat:validFormatSpecifiers:error:
func NewNSMutableStringWithValidatedFormatValidFormatSpecifiersError(format string, validFormatSpecifiers string) (NSMutableString, error) {
	var errorPtr objc.ID
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithValidatedFormat:validFormatSpecifiers:error:"), objc.String(format), objc.String(validFormatSpecifiers), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSMutableString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSMutableString{}, objc.ErrInitFailed
	}
	return NSMutableStringFromID(rv), nil
}

// Deprecated: Use [NewNSMutableStringWithValidatedFormatValidFormatSpecifiersError] instead.
//
//go:fix inline
func NewMutableStringWithValidatedFormatValidFormatSpecifiersError(format string, validFormatSpecifiers string) (NSMutableString, error) {
	return NewNSMutableStringWithValidatedFormatValidFormatSpecifiersError(format, validFormatSpecifiers)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/initWithValidatedFormat:validFormatSpecifiers:locale:arguments:error:
func NewNSMutableStringWithValidatedFormatValidFormatSpecifiersLocaleArgumentsError(format string, validFormatSpecifiers string, locale objectivec.IObject, argList kernel.VaList) (NSMutableString, error) {
	var errorPtr objc.ID
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithValidatedFormat:validFormatSpecifiers:locale:arguments:error:"), objc.String(format), objc.String(validFormatSpecifiers), locale, argList, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSMutableString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSMutableString{}, objc.ErrInitFailed
	}
	return NSMutableStringFromID(rv), nil
}

// Deprecated: Use [NewNSMutableStringWithValidatedFormatValidFormatSpecifiersLocaleArgumentsError] instead.
//
//go:fix inline
func NewMutableStringWithValidatedFormatValidFormatSpecifiersLocaleArgumentsError(format string, validFormatSpecifiers string, locale objectivec.IObject, argList kernel.VaList) (NSMutableString, error) {
	return NewNSMutableStringWithValidatedFormatValidFormatSpecifiersLocaleArgumentsError(format, validFormatSpecifiers, locale, argList)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/initWithValidatedFormat:validFormatSpecifiers:locale:error:
func NewNSMutableStringWithValidatedFormatValidFormatSpecifiersLocaleError(format string, validFormatSpecifiers string, locale objectivec.IObject) (NSMutableString, error) {
	var errorPtr objc.ID
	instance := getNSMutableStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithValidatedFormat:validFormatSpecifiers:locale:error:"), objc.String(format), objc.String(validFormatSpecifiers), locale, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSMutableString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSMutableString{}, objc.ErrInitFailed
	}
	return NSMutableStringFromID(rv), nil
}

// Deprecated: Use [NewNSMutableStringWithValidatedFormatValidFormatSpecifiersLocaleError] instead.
//
//go:fix inline
func NewMutableStringWithValidatedFormatValidFormatSpecifiersLocaleError(format string, validFormatSpecifiers string, locale objectivec.IObject) (NSMutableString, error) {
	return NewNSMutableStringWithValidatedFormatValidFormatSpecifiersLocaleError(format, validFormatSpecifiers, locale)
}

// Returns an [NSMutableString] object initialized with initial storage for a
// given number of characters,
//
// capacity: The number of characters the string is expected to initially contain.
//
// # Return Value
//
// An initialized [NSMutableString] object with initial storage for `capacity`
// characters. The returned object might be different than the original
// receiver.
//
// # Discussion
//
// The number of characters indicated by `capacity` is simply a hint to
// increase the efficiency of data storage. The value does not limit the
// length of the string.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableString/init(capacity:)
func (m NSMutableString) InitWithCapacity(capacity uint) NSMutableString {
	rv := objc.Send[NSMutableString](m.ID, objc.Sel("initWithCapacity:"), capacity)
	return rv
}

// Adds to the end of the receiver the characters of a given string.
//
// aString: The string to append to the receiver. `aString` must not be `nil`
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableString/append(_:)
func (m NSMutableString) AppendString(aString string) {
	objc.Send[struct{}](m.ID, objc.Sel("appendString:"), objc.String(aString))
}

// Transliterates the receiver by applying a specified ICU string transform.
//
// transform: The transformation to apply. For a list of possible values, see [String
// Transformations]. If the specified transform does not exist, the receiver
// is not modified, and this method returns false.
//
// reverse: Whether an inverse transform should be used. If the specified transform
// does not have an inverse, the receiver is not modified, and this method
// returns false.
//
// range: The range of the string to transform. `range` must not exceed the bounds of
// the receiver.
//
// resultingRange: If the transform was successfully applied, upon return contains the range
// of the transformed string.
//
// # Return Value
//
// true if the transform was successfully applied. Otherwise, false.
//
// # Discussion
//
// In addition to the provided transformation constants, you may use any valid
// ICU transform ID as defined in the [ICU User Guide]. However, arbitrary ICU
// transform rules are not supported.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableString/applyTransform(_:reverse:range:updatedRange:)
//
// [String Transformations]: https://developer.apple.com/documentation/Foundation/string-transformations
// [ICU User Guide]: http://userguide.icu-project.org/transforms/general
func (m NSMutableString) ApplyTransformReverseRangeUpdatedRange(transform NSStringTransform, reverse bool, range_ NSRange, resultingRange NSRangePointer) bool {
	rv := objc.Send[bool](m.ID, objc.Sel("applyTransform:reverse:range:updatedRange:"), objc.String(string(transform)), reverse, range_, resultingRange)
	return rv
}

// Removes from the receiver the characters in a given range.
//
// range: The range of characters to delete. `range` must not exceed the bounds of
// the receiver.
//
// # Discussion
//
// This method treats the length of the string as a valid range value that
// returns an empty string.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableString/deleteCharacters(in:)
func (m NSMutableString) DeleteCharactersInRange(range_ NSRange) {
	objc.Send[struct{}](m.ID, objc.Sel("deleteCharactersInRange:"), range_)
}

// Inserts into the receiver the characters of a given string at a given
// location.
//
// aString: The string to insert into the receiver. `aString` must not be `nil`.
//
// loc: The location at which `aString` is inserted. The location must not exceed
// the bounds of the receiver.
//
// # Discussion
//
// The new characters begin at `loc` and the existing characters from `loc` to
// the end are shifted by the length of `aString`.
//
// This method treats the length of the string as a valid index value that
// returns an empty string.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableString/insert(_:at:)
func (m NSMutableString) InsertStringAtIndex(aString string, loc uint) {
	objc.Send[struct{}](m.ID, objc.Sel("insertString:atIndex:"), objc.String(aString), loc)
}

// Replaces the characters from `range` with those in `aString`.
//
// range: The range of characters to replace. `range` must not exceed the bounds of
// the receiver.
//
// aString: The string with which to replace the characters in `range`. `aString` must
// not be `nil`.
//
// # Discussion
//
// This method treats the length of the string as a valid range value that
// returns an empty string.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableString/replaceCharacters(in:with:)
func (m NSMutableString) ReplaceCharactersInRangeWithString(range_ NSRange, aString string) {
	objc.Send[struct{}](m.ID, objc.Sel("replaceCharactersInRange:withString:"), range_, objc.String(aString))
}

// Replaces all occurrences of a given string in a given range with another
// given string, returning the number of replacements.
//
// target: The string to replace.
//
// replacement: The string with which to replace `target`.
//
// options: A mask specifying search options. See [String Programming Guide] for
// details.
//
// If `opts` is [NSBackwardsSearch], the search is done from the end of the
// range. If `opts` is [NSAnchoredSearch], only anchored (but potentially
// multiple) instances are replaced. [NSLiteralSearch] and
// [NSCaseInsensitiveSearch] also apply.
//
// searchRange: The range of characters to replace. `searchRange` must not exceed the
// bounds of the receiver. Specify `searchRange` as `NSMakeRange(0, [receiver
// length])` to process the entire string.
//
// # Return Value
//
// The number of replacements made.
//
// # Discussion
//
// This method treats the length of the string as a valid range value that
// returns an empty string.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableString/replaceOccurrences(of:with:options:range:)
//
// [String Programming Guide]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/Strings/introStrings.html#//apple_ref/doc/uid/10000035i
func (m NSMutableString) ReplaceOccurrencesOfStringWithStringOptionsRange(target string, replacement string, options NSStringCompareOptions, searchRange NSRange) uint {
	rv := objc.Send[uint](m.ID, objc.Sel("replaceOccurrencesOfString:withString:options:range:"), objc.String(target), objc.String(replacement), options, searchRange)
	return rv
}

// Adds a constructed string to the receiver.
//
// format: A format string. See [Formatting String Objects] for more information. This
// value must not be `nil`.
//
// # Discussion
//
// Pass a comma-separated list of trailing variadic arguments to substitute
// into `format`.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableString/appendFormat:
//
// [Formatting String Objects]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/Strings/Articles/FormatStrings.html#//apple_ref/doc/uid/20000943
func (m NSMutableString) AppendFormat(format string) {
	objc.Send[struct{}](m.ID, objc.Sel("appendFormat:"), objc.String(format))
}

// Returns an empty [NSMutableString] object with initial storage for a given
// number of characters.
//
// capacity: The number of characters the string is expected to initially contain.
//
// # Return Value
//
// An empty [NSMutableString] object with initial storage for `capacity`
// characters.
//
// # Discussion
//
// The number of characters indicated by `capacity` is simply a hint to
// increase the efficiency of data storage. The value does not limit the
// length of the string.
//
// See: https://developer.apple.com/documentation/Foundation/NSMutableString/stringWithCapacity:
func (_NSMutableStringClass NSMutableStringClass) StringWithCapacity(capacity uint) NSMutableString {
	rv := objc.Send[objc.ID](objc.ID(_NSMutableStringClass.class), objc.Sel("stringWithCapacity:"), capacity)
	return NSMutableStringFromID(rv)
}
