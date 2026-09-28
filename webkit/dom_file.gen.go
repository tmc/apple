// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMFile] class.
var (
	_DOMFileClass     DOMFileClass
	_DOMFileClassOnce sync.Once
)

func getDOMFileClass() DOMFileClass {
	_DOMFileClassOnce.Do(func() {
		_DOMFileClass = DOMFileClass{class: objc.GetClass("DOMFile")}
	})
	return _DOMFileClass
}

// GetDOMFileClass returns the class object for DOMFile.
func GetDOMFileClass() DOMFileClass {
	return getDOMFileClass()
}

type DOMFileClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMFileClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMFileClass) Alloc() DOMFile {
	rv := objc.Send[DOMFile](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMFile.Name]
//
// See: https://developer.apple.com/documentation/WebKit/DOMFile
type DOMFile struct {
	DOMBlob
}

// DOMFileFromID constructs a [DOMFile] from an objc.ID.
func DOMFileFromID(id objc.ID) DOMFile {
	return DOMFile{DOMBlob: DOMBlobFromID(id)}
}

// NOTE: DOMFile adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMFile] class.
//
// # Instance Properties
//
//   - [IDOMFile.Name]
//
// See: https://developer.apple.com/documentation/WebKit/DOMFile
type IDOMFile interface {
	IDOMBlob

	// Topic: Instance Properties

	Name() string
}

// Init initializes the instance.
func (d DOMFile) Init() DOMFile {
	rv := objc.Send[DOMFile](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMFile) Autorelease() DOMFile {
	rv := objc.Send[DOMFile](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMFile creates a new DOMFile instance.
func NewDOMFile() DOMFile {
	class := getDOMFileClass()
	rv := objc.Send[DOMFile](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMFile/name
func (d DOMFile) Name() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
