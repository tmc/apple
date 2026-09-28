// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [NSUnarchiver] class.
var (
	_NSUnarchiverClass     NSUnarchiverClass
	_NSUnarchiverClassOnce sync.Once
)

func getNSUnarchiverClass() NSUnarchiverClass {
	_NSUnarchiverClassOnce.Do(func() {
		_NSUnarchiverClass = NSUnarchiverClass{class: objc.GetClass("NSUnarchiver")}
	})
	return _NSUnarchiverClass
}

// GetNSUnarchiverClass returns the class object for NSUnarchiver.
func GetNSUnarchiverClass() NSUnarchiverClass {
	return getNSUnarchiverClass()
}

type NSUnarchiverClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSUnarchiverClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSUnarchiverClass) Alloc() NSUnarchiver {
	rv := objc.Send[NSUnarchiver](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A decoder that restores data from an archive.
//
// # Overview
//
// [NSUnarchiver], a concrete subclass of [NSCoder], defines methods for
// decoding a set of Objective-C objects from an archive. Such archives are
// produced by objects of the [NSArchiver] class.
//
// In macOS 10.2 and later, [NSArchiver] and [NSUnarchiver] have been replaced
// by [NSKeyedArchiver] and [NSKeyedUnarchiver] respectively—see [Archives
// and Serializations Programming Guide].
//
// # Managing an NSUnarchiver
//
//   - [NSUnarchiver.IsAtEnd]: A Boolean value that indicates whether the receiver has reached the end of the encoded data while decoding.
//
// See: https://developer.apple.com/documentation/Foundation/NSUnarchiver
//
// [Archives and Serializations Programming Guide]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/Archiving/Archiving.html#//apple_ref/doc/uid/10000047i
type NSUnarchiver struct {
	NSCoder
}

// NSUnarchiverFromID constructs a [NSUnarchiver] from an objc.ID.
//
// A decoder that restores data from an archive.
func NSUnarchiverFromID(id objc.ID) NSUnarchiver {
	return NSUnarchiver{NSCoder: NSCoderFromID(id)}
}

// NOTE: NSUnarchiver adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSUnarchiver] class.
//
// # Managing an NSUnarchiver
//
//   - [INSUnarchiver.IsAtEnd]: A Boolean value that indicates whether the receiver has reached the end of the encoded data while decoding.
//
// See: https://developer.apple.com/documentation/Foundation/NSUnarchiver
type INSUnarchiver interface {
	INSCoder

	// Topic: Managing an NSUnarchiver

	// A Boolean value that indicates whether the receiver has reached the end of the encoded data while decoding.
	IsAtEnd() bool
}

// Init initializes the instance.
func (u NSUnarchiver) Init() NSUnarchiver {
	rv := objc.Send[NSUnarchiver](u.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (u NSUnarchiver) Autorelease() NSUnarchiver {
	rv := objc.Send[NSUnarchiver](u.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSUnarchiver creates a new NSUnarchiver instance.
func NewNSUnarchiver() NSUnarchiver {
	class := getNSUnarchiverClass()
	rv := objc.Send[NSUnarchiver](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSUnarchiver] instead.
//
//go:fix inline
func NewUnarchiver() NSUnarchiver {
	return NewNSUnarchiver()
}

// Returns an [NSUnarchiver] object initialized to read an archive from a
// given data object.
//
// data: The archive data.
//
// # Return Value
//
// An [NSUnarchiver] object initialized to read an archive from `data`.
// Returns `nil` if `data` is not a valid archive.
//
// # Discussion
//
// The method decodes the system version number that was archived in `data`
// prepares the [NSUnarchiver] object for a subsequent invocation of
// [NSCoder.DecodeObject].
//
// Raises an [NSInvalidArgumentException] if `data` is `nil`.
//
// See: https://developer.apple.com/documentation/Foundation/NSUnarchiver/init(forReadingWith:)
func NewNSUnarchiverForReadingWithData(data INSData) NSUnarchiver {
	instance := getNSUnarchiverClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initForReadingWithData:"), data)
	return NSUnarchiverFromID(rv)
}

// Deprecated: Use [NewNSUnarchiverForReadingWithData] instead.
//
//go:fix inline
func NewUnarchiverForReadingWithData(data INSData) NSUnarchiver {
	return NewNSUnarchiverForReadingWithData(data)
}

// A Boolean value that indicates whether the receiver has reached the end of
// the encoded data while decoding.
//
// # Discussion
//
// true if the receiver has reached the end of the encoded data while
// decoding, otherwise false.
//
// You can invoke this method after invoking `decodeObject` to discover
// whether the archive contains extra data following the encoded object graph.
// If it does, you can either ignore this anomaly or consider it an error.
//
// See: https://developer.apple.com/documentation/Foundation/NSUnarchiver/isAtEnd
func (u NSUnarchiver) IsAtEnd() bool {
	rv := objc.Send[bool](u.ID, objc.Sel("isAtEnd"))
	return rv
}
