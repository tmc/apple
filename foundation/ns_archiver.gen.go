// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [NSArchiver] class.
var (
	_NSArchiverClass     NSArchiverClass
	_NSArchiverClassOnce sync.Once
)

func getNSArchiverClass() NSArchiverClass {
	_NSArchiverClassOnce.Do(func() {
		_NSArchiverClass = NSArchiverClass{class: objc.GetClass("NSArchiver")}
	})
	return _NSArchiverClass
}

// GetNSArchiverClass returns the class object for NSArchiver.
func GetNSArchiverClass() NSArchiverClass {
	return getNSArchiverClass()
}

type NSArchiverClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSArchiverClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSArchiverClass) Alloc() NSArchiver {
	rv := objc.Send[NSArchiver](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A coder that stores an object’s data to an archive.
//
// # Overview
//
// [NSArchiver], a concrete subclass of [NSCoder], provides a way to encode
// objects into an architecture-independent format that can be stored in a
// file. When you archive a graph of objects, the class information and
// instance variables for each object are written to the archive. The
// companion class [NSUnarchiver] decodes the data in an archive and creates a
// graph of objects equivalent to the original set.
//
// [NSArchiver] stores the archive data in a mutable data object
// ([NSMutableData]). After encoding the objects, you can have the
// [NSArchiver] object write this mutable data object immediately to a file,
// or you can retrieve the mutable data object for some other use.
//
// In macOS 10.2 and later, [NSArchiver] and [NSUnarchiver] have been replaced
// by [NSKeyedArchiver] and [NSKeyedUnarchiver] respectively—see [Archives
// and Serializations Programming Guide].
//
// # Getting the archived data
//
//   - [NSArchiver.ArchiverData]: The receiver’s archive data.
//
// See: https://developer.apple.com/documentation/Foundation/NSArchiver
//
// [Archives and Serializations Programming Guide]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/Archiving/Archiving.html#//apple_ref/doc/uid/10000047i
type NSArchiver struct {
	NSCoder
}

// NSArchiverFromID constructs a [NSArchiver] from an objc.ID.
//
// A coder that stores an object’s data to an archive.
func NSArchiverFromID(id objc.ID) NSArchiver {
	return NSArchiver{NSCoder: NSCoderFromID(id)}
}

// NOTE: NSArchiver adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSArchiver] class.
//
// # Getting the archived data
//
//   - [INSArchiver.ArchiverData]: The receiver’s archive data.
//
// See: https://developer.apple.com/documentation/Foundation/NSArchiver
type INSArchiver interface {
	INSCoder

	// Topic: Getting the archived data

	// The receiver’s archive data.
	ArchiverData() INSMutableData
}

// Init initializes the instance.
func (a NSArchiver) Init() NSArchiver {
	rv := objc.Send[NSArchiver](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a NSArchiver) Autorelease() NSArchiver {
	rv := objc.Send[NSArchiver](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSArchiver creates a new NSArchiver instance.
func NewNSArchiver() NSArchiver {
	class := getNSArchiverClass()
	rv := objc.Send[NSArchiver](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSArchiver] instead.
//
//go:fix inline
func NewArchiver() NSArchiver {
	return NewNSArchiver()
}

// Returns an archiver, initialized to encode stream and version information
// into a given mutable data object.
//
// mdata: The mutable data object into which to write the archive. This value must
// not be `nil`.
//
// # Return Value
//
// An archiver object, initialized to encode stream and version information
// into `data`.
//
// # Discussion
//
// Raises an [NSInvalidArgumentException] if `data` is `nil`.
//
// See: https://developer.apple.com/documentation/Foundation/NSArchiver/init(forWritingWith:)
func NewNSArchiverForWritingWithMutableData(mdata INSMutableData) NSArchiver {
	instance := getNSArchiverClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initForWritingWithMutableData:"), mdata)
	return NSArchiverFromID(rv)
}

// Deprecated: Use [NewNSArchiverForWritingWithMutableData] instead.
//
//go:fix inline
func NewArchiverForWritingWithMutableData(mdata INSMutableData) NSArchiver {
	return NewNSArchiverForWritingWithMutableData(mdata)
}

// The receiver’s archive data.
//
// # Discussion
//
// The returned data object is the same one specified as the argument to
// [NSArchiver.InitForWritingWithMutableData]. It contains whatever data has
// been encoded thus far by invocations of the various encoding methods. It is
// safest not to invoke this method until after [encodeRootObject(_:)] has
// returned. In other words, although it is possible for a class to invoke
// this method from within its [EncodeWithCoder] method, that method must not
// alter the data.
//
// See: https://developer.apple.com/documentation/Foundation/NSArchiver/archiverData
//
// [encodeRootObject(_:)]: https://developer.apple.com/documentation/Foundation/NSArchiver/encodeRootObject(_:)
func (a NSArchiver) ArchiverData() INSMutableData {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("archiverData"))
	return NSMutableDataFromID(objc.ID(rv))
}
