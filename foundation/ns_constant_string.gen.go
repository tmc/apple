// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSConstantString] class.
var (
	_NSConstantStringClass     NSConstantStringClass
	_NSConstantStringClassOnce sync.Once
)

func getNSConstantStringClass() NSConstantStringClass {
	_NSConstantStringClassOnce.Do(func() {
		_NSConstantStringClass = NSConstantStringClass{class: objc.GetClass("NSConstantString")}
	})
	return _NSConstantStringClass
}

// GetNSConstantStringClass returns the class object for NSConstantString.
func GetNSConstantStringClass() NSConstantStringClass {
	return getNSConstantStringClass()
}

type NSConstantStringClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSConstantStringClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSConstantStringClass) Alloc() NSConstantString {
	rv := objc.Send[NSConstantString](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/Foundation/NSConstantString
type NSConstantString struct {
	NSSimpleCString
}

// NSConstantStringFromID constructs a [NSConstantString] from an objc.ID.
func NSConstantStringFromID(id objc.ID) NSConstantString {
	return NSConstantString{NSSimpleCString: NSSimpleCStringFromID(id)}
}

// Ensure NSConstantString implements INSConstantString.
var _ INSConstantString = NSConstantString{}

// An interface definition for the [NSConstantString] class.
//
// See: https://developer.apple.com/documentation/Foundation/NSConstantString
type INSConstantString interface {
	INSSimpleCString
}

// Init initializes the instance.
func (c NSConstantString) Init() NSConstantString {
	rv := objc.Send[NSConstantString](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c NSConstantString) Autorelease() NSConstantString {
	rv := objc.Send[NSConstantString](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSConstantString creates a new NSConstantString instance.
func NewNSConstantString() NSConstantString {
	class := getNSConstantStringClass()
	rv := objc.Send[NSConstantString](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSConstantString] instead.
//
//go:fix inline
func NewConstantString() NSConstantString {
	return NewNSConstantString()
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
func NewNSConstantStringWithBytesLengthEncoding(bytes []byte, encoding NSStringEncoding) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBytes:length:encoding:"), objc.BytesPointer(bytes), uint(len(bytes)), encoding)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithBytesLengthEncoding] instead.
//
//go:fix inline
func NewConstantStringWithBytesLengthEncoding(bytes []byte, encoding NSStringEncoding) NSConstantString {
	return NewNSConstantStringWithBytesLengthEncoding(bytes, encoding)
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
func NewNSConstantStringWithBytesNoCopyLengthEncodingFreeWhenDone(bytes unsafe.Pointer, len_ uint, encoding NSStringEncoding, freeBuffer bool) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBytesNoCopy:length:encoding:freeWhenDone:"), bytes, len_, encoding, freeBuffer)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithBytesNoCopyLengthEncodingFreeWhenDone] instead.
//
//go:fix inline
func NewConstantStringWithBytesNoCopyLengthEncodingFreeWhenDone(bytes unsafe.Pointer, len_ uint, encoding NSStringEncoding, freeBuffer bool) NSConstantString {
	return NewNSConstantStringWithBytesNoCopyLengthEncodingFreeWhenDone(bytes, len_, encoding, freeBuffer)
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
func NewNSConstantStringWithCString(bytes string) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCString:"), unsafe.Pointer(unsafe.StringData(bytes+"\x00")))
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithCString] instead.
//
//go:fix inline
func NewConstantStringWithCString(bytes string) NSConstantString {
	return NewNSConstantStringWithCString(bytes)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/init(cString:encoding:)-20f9h
func NewNSConstantStringWithCStringEncoding(nullTerminatedCString string, encoding NSStringEncoding) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCString:encoding:"), unsafe.Pointer(unsafe.StringData(nullTerminatedCString+"\x00")), encoding)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithCStringEncoding] instead.
//
//go:fix inline
func NewConstantStringWithCStringEncoding(nullTerminatedCString string, encoding NSStringEncoding) NSConstantString {
	return NewNSConstantStringWithCStringEncoding(nullTerminatedCString, encoding)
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
func NewNSConstantStringWithCStringLength(bytes *int8, length int) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCString:length:"), bytes, length)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithCStringLength] instead.
//
//go:fix inline
func NewConstantStringWithCStringLength(bytes *int8, length int) NSConstantString {
	return NewNSConstantStringWithCStringLength(bytes, length)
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
func NewNSConstantStringWithCStringNoCopyLengthFreeWhenDone(bytes *int8, length int, freeBuffer bool) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCStringNoCopy:length:freeWhenDone:"), bytes, length, freeBuffer)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithCStringNoCopyLengthFreeWhenDone] instead.
//
//go:fix inline
func NewConstantStringWithCStringNoCopyLengthFreeWhenDone(bytes *int8, length int, freeBuffer bool) NSConstantString {
	return NewNSConstantStringWithCStringNoCopyLengthFreeWhenDone(bytes, length, freeBuffer)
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
func NewNSConstantStringWithCharactersLength(characters Unichar, length uint) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCharacters:length:"), characters, length)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithCharactersLength] instead.
//
//go:fix inline
func NewConstantStringWithCharactersLength(characters Unichar, length uint) NSConstantString {
	return NewNSConstantStringWithCharactersLength(characters, length)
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
func NewNSConstantStringWithCharactersNoCopyLengthFreeWhenDone(characters Unichar, length uint, freeBuffer bool) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCharactersNoCopy:length:freeWhenDone:"), characters, length, freeBuffer)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithCharactersNoCopyLengthFreeWhenDone] instead.
//
//go:fix inline
func NewConstantStringWithCharactersNoCopyLengthFreeWhenDone(characters Unichar, length uint, freeBuffer bool) NSConstantString {
	return NewNSConstantStringWithCharactersNoCopyLengthFreeWhenDone(characters, length, freeBuffer)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/init(coder:)
func NewNSConstantStringWithCoder(coder INSCoder) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithCoder] instead.
//
//go:fix inline
func NewConstantStringWithCoder(coder INSCoder) NSConstantString {
	return NewNSConstantStringWithCoder(coder)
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
func NewNSConstantStringWithContentsOfFile(path string) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfFile:"), objc.String(path))
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithContentsOfFile] instead.
//
//go:fix inline
func NewConstantStringWithContentsOfFile(path string) NSConstantString {
	return NewNSConstantStringWithContentsOfFile(path)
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
func NewNSConstantStringWithContentsOfFileEncodingError(path string, enc NSStringEncoding) (NSConstantString, error) {
	var errorPtr objc.ID
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfFile:encoding:error:"), objc.String(path), enc, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSConstantString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSConstantString{}, objc.ErrInitFailed
	}
	return NSConstantStringFromID(rv), nil
}

// Deprecated: Use [NewNSConstantStringWithContentsOfFileEncodingError] instead.
//
//go:fix inline
func NewConstantStringWithContentsOfFileEncodingError(path string, enc NSStringEncoding) (NSConstantString, error) {
	return NewNSConstantStringWithContentsOfFileEncodingError(path, enc)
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
func NewNSConstantStringWithContentsOfFileUsedEncodingError(path string, enc *uint) (NSConstantString, error) {
	var errorPtr objc.ID
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfFile:usedEncoding:error:"), objc.String(path), unsafe.Pointer(enc), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSConstantString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSConstantString{}, objc.ErrInitFailed
	}
	return NSConstantStringFromID(rv), nil
}

// Deprecated: Use [NewNSConstantStringWithContentsOfFileUsedEncodingError] instead.
//
//go:fix inline
func NewConstantStringWithContentsOfFileUsedEncodingError(path string, enc *uint) (NSConstantString, error) {
	return NewNSConstantStringWithContentsOfFileUsedEncodingError(path, enc)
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
func NewNSConstantStringWithContentsOfURL(url INSURL) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfURL:"), url)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithContentsOfURL] instead.
//
//go:fix inline
func NewConstantStringWithContentsOfURL(url INSURL) NSConstantString {
	return NewNSConstantStringWithContentsOfURL(url)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/init(contentsOf:encoding:)
func NewNSConstantStringWithContentsOfURLEncodingError(url INSURL, enc NSStringEncoding) (NSConstantString, error) {
	var errorPtr objc.ID
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfURL:encoding:error:"), url, enc, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSConstantString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSConstantString{}, objc.ErrInitFailed
	}
	return NSConstantStringFromID(rv), nil
}

// Deprecated: Use [NewNSConstantStringWithContentsOfURLEncodingError] instead.
//
//go:fix inline
func NewConstantStringWithContentsOfURLEncodingError(url INSURL, enc NSStringEncoding) (NSConstantString, error) {
	return NewNSConstantStringWithContentsOfURLEncodingError(url, enc)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/init(contentsOf:usedEncoding:)
func NewNSConstantStringWithContentsOfURLUsedEncodingError(url INSURL, enc *uint) (NSConstantString, error) {
	var errorPtr objc.ID
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfURL:usedEncoding:error:"), url, unsafe.Pointer(enc), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSConstantString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSConstantString{}, objc.ErrInitFailed
	}
	return NSConstantStringFromID(rv), nil
}

// Deprecated: Use [NewNSConstantStringWithContentsOfURLUsedEncodingError] instead.
//
//go:fix inline
func NewConstantStringWithContentsOfURLUsedEncodingError(url INSURL, enc *uint) (NSConstantString, error) {
	return NewNSConstantStringWithContentsOfURLUsedEncodingError(url, enc)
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
func NewNSConstantStringWithDataEncoding(data INSData, encoding NSStringEncoding) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithData:encoding:"), data, encoding)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithDataEncoding] instead.
//
//go:fix inline
func NewConstantStringWithDataEncoding(data INSData, encoding NSStringEncoding) NSConstantString {
	return NewNSConstantStringWithDataEncoding(data, encoding)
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
func NewNSConstantStringWithFormat(format string) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFormat:"), objc.String(format))
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithFormat] instead.
//
//go:fix inline
func NewConstantStringWithFormat(format string) NSConstantString {
	return NewNSConstantStringWithFormat(format)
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
func NewNSConstantStringWithFormatArguments(format string, argList kernel.VaList) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFormat:arguments:"), objc.String(format), argList)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithFormatArguments] instead.
//
//go:fix inline
func NewConstantStringWithFormatArguments(format string, argList kernel.VaList) NSConstantString {
	return NewNSConstantStringWithFormatArguments(format, argList)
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
func NewNSConstantStringWithFormatLocale(format string, locale objectivec.IObject) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFormat:locale:"), objc.String(format), locale)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithFormatLocale] instead.
//
//go:fix inline
func NewConstantStringWithFormatLocale(format string, locale objectivec.IObject) NSConstantString {
	return NewNSConstantStringWithFormatLocale(format, locale)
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
func NewNSConstantStringWithFormatLocaleArguments(format string, locale objectivec.IObject, argList kernel.VaList) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFormat:locale:arguments:"), objc.String(format), locale, argList)
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithFormatLocaleArguments] instead.
//
//go:fix inline
func NewConstantStringWithFormatLocaleArguments(format string, locale objectivec.IObject, argList kernel.VaList) NSConstantString {
	return NewNSConstantStringWithFormatLocaleArguments(format, locale, argList)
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
func NewNSConstantStringWithString(aString string) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithString:"), objc.String(aString))
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithString] instead.
//
//go:fix inline
func NewConstantStringWithString(aString string) NSConstantString {
	return NewNSConstantStringWithString(aString)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/init(utf8String:)-vg2b
func NewNSConstantStringWithUTF8String(nullTerminatedCString string) NSConstantString {
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithUTF8String:"), unsafe.Pointer(unsafe.StringData(nullTerminatedCString+"\x00")))
	return NSConstantStringFromID(rv)
}

// Deprecated: Use [NewNSConstantStringWithUTF8String] instead.
//
//go:fix inline
func NewConstantStringWithUTF8String(nullTerminatedCString string) NSConstantString {
	return NewNSConstantStringWithUTF8String(nullTerminatedCString)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/initWithValidatedFormat:validFormatSpecifiers:arguments:error:
func NewNSConstantStringWithValidatedFormatValidFormatSpecifiersArgumentsError(format string, validFormatSpecifiers string, argList kernel.VaList) (NSConstantString, error) {
	var errorPtr objc.ID
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithValidatedFormat:validFormatSpecifiers:arguments:error:"), objc.String(format), objc.String(validFormatSpecifiers), argList, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSConstantString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSConstantString{}, objc.ErrInitFailed
	}
	return NSConstantStringFromID(rv), nil
}

// Deprecated: Use [NewNSConstantStringWithValidatedFormatValidFormatSpecifiersArgumentsError] instead.
//
//go:fix inline
func NewConstantStringWithValidatedFormatValidFormatSpecifiersArgumentsError(format string, validFormatSpecifiers string, argList kernel.VaList) (NSConstantString, error) {
	return NewNSConstantStringWithValidatedFormatValidFormatSpecifiersArgumentsError(format, validFormatSpecifiers, argList)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/initWithValidatedFormat:validFormatSpecifiers:error:
func NewNSConstantStringWithValidatedFormatValidFormatSpecifiersError(format string, validFormatSpecifiers string) (NSConstantString, error) {
	var errorPtr objc.ID
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithValidatedFormat:validFormatSpecifiers:error:"), objc.String(format), objc.String(validFormatSpecifiers), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSConstantString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSConstantString{}, objc.ErrInitFailed
	}
	return NSConstantStringFromID(rv), nil
}

// Deprecated: Use [NewNSConstantStringWithValidatedFormatValidFormatSpecifiersError] instead.
//
//go:fix inline
func NewConstantStringWithValidatedFormatValidFormatSpecifiersError(format string, validFormatSpecifiers string) (NSConstantString, error) {
	return NewNSConstantStringWithValidatedFormatValidFormatSpecifiersError(format, validFormatSpecifiers)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/initWithValidatedFormat:validFormatSpecifiers:locale:arguments:error:
func NewNSConstantStringWithValidatedFormatValidFormatSpecifiersLocaleArgumentsError(format string, validFormatSpecifiers string, locale objectivec.IObject, argList kernel.VaList) (NSConstantString, error) {
	var errorPtr objc.ID
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithValidatedFormat:validFormatSpecifiers:locale:arguments:error:"), objc.String(format), objc.String(validFormatSpecifiers), locale, argList, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSConstantString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSConstantString{}, objc.ErrInitFailed
	}
	return NSConstantStringFromID(rv), nil
}

// Deprecated: Use [NewNSConstantStringWithValidatedFormatValidFormatSpecifiersLocaleArgumentsError] instead.
//
//go:fix inline
func NewConstantStringWithValidatedFormatValidFormatSpecifiersLocaleArgumentsError(format string, validFormatSpecifiers string, locale objectivec.IObject, argList kernel.VaList) (NSConstantString, error) {
	return NewNSConstantStringWithValidatedFormatValidFormatSpecifiersLocaleArgumentsError(format, validFormatSpecifiers, locale, argList)
}

// See: https://developer.apple.com/documentation/Foundation/NSString/initWithValidatedFormat:validFormatSpecifiers:locale:error:
func NewNSConstantStringWithValidatedFormatValidFormatSpecifiersLocaleError(format string, validFormatSpecifiers string, locale objectivec.IObject) (NSConstantString, error) {
	var errorPtr objc.ID
	instance := getNSConstantStringClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithValidatedFormat:validFormatSpecifiers:locale:error:"), objc.String(format), objc.String(validFormatSpecifiers), locale, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSConstantString{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSConstantString{}, objc.ErrInitFailed
	}
	return NSConstantStringFromID(rv), nil
}

// Deprecated: Use [NewNSConstantStringWithValidatedFormatValidFormatSpecifiersLocaleError] instead.
//
//go:fix inline
func NewConstantStringWithValidatedFormatValidFormatSpecifiersLocaleError(format string, validFormatSpecifiers string, locale objectivec.IObject) (NSConstantString, error) {
	return NewNSConstantStringWithValidatedFormatValidFormatSpecifiersLocaleError(format, validFormatSpecifiers, locale)
}
