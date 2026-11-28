// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSFileSecurity] class.
var (
	_NSFileSecurityClass     NSFileSecurityClass
	_NSFileSecurityClassOnce sync.Once
)

func getNSFileSecurityClass() NSFileSecurityClass {
	_NSFileSecurityClassOnce.Do(func() {
		_NSFileSecurityClass = NSFileSecurityClass{class: objc.GetClass("NSFileSecurity")}
	})
	return _NSFileSecurityClass
}

// GetNSFileSecurityClass returns the class object for NSFileSecurity.
func GetNSFileSecurityClass() NSFileSecurityClass {
	return getNSFileSecurityClass()
}

type NSFileSecurityClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSFileSecurityClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSFileSecurityClass) Alloc() NSFileSecurity {
	rv := objc.Send[NSFileSecurity](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A stub class that encapsulates security information about a file.
//
// # Overview
//
// [NSFileSecurity] contains no methods of its own. Instead, it is
// transparently bridged to [CFFileSecurity].
//
// # Initializers
//
//   - [NSFileSecurity.InitWithCoder]
//
// See: https://developer.apple.com/documentation/Foundation/NSFileSecurity
//
// [CFFileSecurity]: https://developer.apple.com/documentation/CoreFoundation/CFFileSecurity
type NSFileSecurity struct {
	objectivec.Object
}

// NSFileSecurityFromID constructs a [NSFileSecurity] from an objc.ID.
//
// A stub class that encapsulates security information about a file.
func NSFileSecurityFromID(id objc.ID) NSFileSecurity {
	return NSFileSecurity{objectivec.Object{ID: id}}
}

// NOTE: NSFileSecurity adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSFileSecurity] class.
//
// # Initializers
//
//   - [INSFileSecurity.InitWithCoder]
//
// See: https://developer.apple.com/documentation/Foundation/NSFileSecurity
type INSFileSecurity interface {
	objectivec.IObject

	// Topic: Initializers

	InitWithCoder(coder INSCoder) NSFileSecurity

	// Encodes the receiver using a given archiver.
	EncodeWithCoder(coder INSCoder)
}

// Init initializes the instance.
func (f NSFileSecurity) Init() NSFileSecurity {
	rv := objc.Send[NSFileSecurity](f.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (f NSFileSecurity) Autorelease() NSFileSecurity {
	rv := objc.Send[NSFileSecurity](f.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSFileSecurity creates a new NSFileSecurity instance.
func NewNSFileSecurity() NSFileSecurity {
	class := getNSFileSecurityClass()
	rv := objc.Send[NSFileSecurity](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSFileSecurity] instead.
//
//go:fix inline
func NewFileSecurity() NSFileSecurity {
	return NewNSFileSecurity()
}

// See: https://developer.apple.com/documentation/Foundation/NSFileSecurity/init(coder:)
func NewNSFileSecurityWithCoder(coder INSCoder) NSFileSecurity {
	instance := getNSFileSecurityClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSFileSecurityFromID(rv)
}

// Deprecated: Use [NewNSFileSecurityWithCoder] instead.
//
//go:fix inline
func NewFileSecurityWithCoder(coder INSCoder) NSFileSecurity {
	return NewNSFileSecurityWithCoder(coder)
}

// See: https://developer.apple.com/documentation/Foundation/NSFileSecurity/init(coder:)
func (f NSFileSecurity) InitWithCoder(coder INSCoder) NSFileSecurity {
	rv := objc.Send[NSFileSecurity](f.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

// Encodes the receiver using a given archiver.
//
// coder: An archiver object.
//
// See: https://developer.apple.com/documentation/Foundation/NSCoding/encode(with:)
func (f NSFileSecurity) EncodeWithCoder(coder INSCoder) {
	objc.Send[struct{}](f.ID, objc.Sel("encodeWithCoder:"), coder)
}

// Protocol methods for NSCopying

// Protocol methods for NSSecureCoding
