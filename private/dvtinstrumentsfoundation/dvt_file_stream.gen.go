// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTFileStream] class.
var (
	_DVTFileStreamClass     DVTFileStreamClass
	_DVTFileStreamClassOnce sync.Once
)

func getDVTFileStreamClass() DVTFileStreamClass {
	_DVTFileStreamClassOnce.Do(func() {
		_DVTFileStreamClass = DVTFileStreamClass{class: objc.GetClass("DVTFileStream")}
	})
	return _DVTFileStreamClass
}

// GetDVTFileStreamClass returns the class object for DVTFileStream.
func GetDVTFileStreamClass() DVTFileStreamClass {
	return getDVTFileStreamClass()
}

type DVTFileStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTFileStreamClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTFileStreamClass) Alloc() DVTFileStream {
	rv := objc.SendIfResponds[DVTFileStream](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTFileStream._updateFileSize]
//   - [DVTFileStream.File]
//   - [DVTFileStream.FileURL]
//   - [DVTFileStream.HasData]
//   - [DVTFileStream.PeekError]
//   - [DVTFileStream.ReadError]
//   - [DVTFileStream.ReadToEnd]
//   - [DVTFileStream.SupportsPeek]
//   - [DVTFileStream.InitWithURL]
//   - [DVTFileStream.DebugDescription]
//   - [DVTFileStream.Description]
//   - [DVTFileStream.Hash]
//   - [DVTFileStream.Superclass]
type DVTFileStream struct {
	objectivec.Object
}

// DVTFileStreamFromID constructs a [DVTFileStream] from an objc.ID.
func DVTFileStreamFromID(id objc.ID) DVTFileStream {
	return DVTFileStream{objectivec.Object{ID: id}}
}

// Ensure DVTFileStream implements IDVTFileStream.
var _ IDVTFileStream = DVTFileStream{}

// An interface definition for the [DVTFileStream] class.
//
// # Methods
//
//   - [IDVTFileStream._updateFileSize]
//   - [IDVTFileStream.File]
//   - [IDVTFileStream.FileURL]
//   - [IDVTFileStream.HasData]
//   - [IDVTFileStream.PeekError]
//   - [IDVTFileStream.ReadError]
//   - [IDVTFileStream.ReadToEnd]
//   - [IDVTFileStream.SupportsPeek]
//   - [IDVTFileStream.InitWithURL]
//   - [IDVTFileStream.DebugDescription]
//   - [IDVTFileStream.Description]
//   - [IDVTFileStream.Hash]
//   - [IDVTFileStream.Superclass]
type IDVTFileStream interface {
	objectivec.IObject

	// Topic: Methods

	_updateFileSize()
	File() foundation.FileHandle
	FileURL() foundation.NSURL
	HasData() bool
	PeekError(peek uint64) (objectivec.IObject, error)
	ReadError(read uint64) (objectivec.IObject, error)
	ReadToEnd(end *objc.ID) objectivec.IObject
	SupportsPeek() bool
	InitWithURL(url foundation.NSURL) DVTFileStream
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DVTFileStream) Init() DVTFileStream {
	rv := objc.SendIfResponds[DVTFileStream](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTFileStream) Autorelease() DVTFileStream {
	rv := objc.SendIfResponds[DVTFileStream](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTFileStream creates a new DVTFileStream instance.
func NewDVTFileStream() DVTFileStream {
	class := getDVTFileStreamClass()
	rv := objc.SendIfResponds[DVTFileStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVTFileStreamWithURL(url foundation.NSURL) DVTFileStream {
	instance := getDVTFileStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DVTFileStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:"), url)
	return DVTFileStreamFromID(rv)
}

func (d DVTFileStream) _updateFileSize() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_updateFileSize"))
}

// UpdateFileSize is an exported wrapper for the private method _updateFileSize.
func (d DVTFileStream) UpdateFileSize() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_updateFileSize")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateFileSize"}
		return err
	}
	d._updateFileSize()
	return nil
}

// CanUpdateFileSize reports whether the receiver responds to the private selector _updateFileSize.
func (d DVTFileStream) CanUpdateFileSize() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_updateFileSize"))
}
func (d DVTFileStream) HasData() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasData"))
	return rv
}
func (d DVTFileStream) PeekError(peek uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("peek:error:"), peek, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DVTFileStream) ReadError(read uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("read:error:"), read, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DVTFileStream) ReadToEnd(end *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("readToEnd:"), unsafe.Pointer(end))
	return objectivec.Object{ID: rv}
}
func (d DVTFileStream) InitWithURL(url foundation.NSURL) DVTFileStream {
	rv := objc.SendIfResponds[DVTFileStream](d.ID, objc.Sel("initWithURL:"), url)
	return rv
}

func (d DVTFileStream) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DVTFileStream) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DVTFileStream) File() foundation.FileHandle {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("file"))
	return foundation.FileHandleFromID(objc.ID(rv))
}
func (d DVTFileStream) FileURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fileURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (d DVTFileStream) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DVTFileStream) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
func (d DVTFileStream) SupportsPeek() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("supportsPeek"))
	return rv
}
