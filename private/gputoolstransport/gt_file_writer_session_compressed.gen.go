// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTFileWriterSessionCompressed] class.
var (
	_GTFileWriterSessionCompressedClass     GTFileWriterSessionCompressedClass
	_GTFileWriterSessionCompressedClassOnce sync.Once
)

func getGTFileWriterSessionCompressedClass() GTFileWriterSessionCompressedClass {
	_GTFileWriterSessionCompressedClassOnce.Do(func() {
		_GTFileWriterSessionCompressedClass = GTFileWriterSessionCompressedClass{class: objc.GetClass("GTFileWriterSessionCompressed")}
	})
	return _GTFileWriterSessionCompressedClass
}

// GetGTFileWriterSessionCompressedClass returns the class object for GTFileWriterSessionCompressed.
func GetGTFileWriterSessionCompressedClass() GTFileWriterSessionCompressedClass {
	return getGTFileWriterSessionCompressedClass()
}

type GTFileWriterSessionCompressedClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTFileWriterSessionCompressedClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTFileWriterSessionCompressedClass) Alloc() GTFileWriterSessionCompressed {
	rv := objc.SendIfResponds[GTFileWriterSessionCompressed](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTFileWriterSessionCompressed.Finish]
//   - [GTFileWriterSessionCompressed._finalizeCompressedFileData]
//   - [GTFileWriterSessionCompressed._writeCompressedFileDataLengthError]
//   - [GTFileWriterSessionCompressed.WriteFileDataCompletionHandler]
//   - [GTFileWriterSessionCompressed.InitWithFileEntriesRelativeToURLOptionsError]
//   - [GTFileWriterSessionCompressed.Hash]
//   - [GTFileWriterSessionCompressed.Superclass]
//   - [GTFileWriterSessionCompressed.Description]
//   - [GTFileWriterSessionCompressed.DebugDescription]
type GTFileWriterSessionCompressed struct {
	objectivec.Object
}

// GTFileWriterSessionCompressedFromID constructs a [GTFileWriterSessionCompressed] from an objc.ID.
func GTFileWriterSessionCompressedFromID(id objc.ID) GTFileWriterSessionCompressed {
	return GTFileWriterSessionCompressed{objectivec.Object{ID: id}}
}

// Ensure GTFileWriterSessionCompressed implements IGTFileWriterSessionCompressed.
var _ IGTFileWriterSessionCompressed = GTFileWriterSessionCompressed{}

// An interface definition for the [GTFileWriterSessionCompressed] class.
//
// # Methods
//
//   - [IGTFileWriterSessionCompressed.Finish]
//   - [IGTFileWriterSessionCompressed._finalizeCompressedFileData]
//   - [IGTFileWriterSessionCompressed._writeCompressedFileDataLengthError]
//   - [IGTFileWriterSessionCompressed.WriteFileDataCompletionHandler]
//   - [IGTFileWriterSessionCompressed.InitWithFileEntriesRelativeToURLOptionsError]
//   - [IGTFileWriterSessionCompressed.Hash]
//   - [IGTFileWriterSessionCompressed.Superclass]
//   - [IGTFileWriterSessionCompressed.Description]
//   - [IGTFileWriterSessionCompressed.DebugDescription]
type IGTFileWriterSessionCompressed interface {
	objectivec.IObject

	// Topic: Methods

	Finish(finish []objectivec.IObject) bool
	_finalizeCompressedFileData(data []objectivec.IObject) bool
	_writeCompressedFileDataLengthError(data string, length uint64) (bool, error)
	WriteFileDataCompletionHandler(data objectivec.IObject, handler unsafe.Pointer)
	InitWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (GTFileWriterSessionCompressed, error)
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (g GTFileWriterSessionCompressed) Init() GTFileWriterSessionCompressed {
	rv := objc.SendIfResponds[GTFileWriterSessionCompressed](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTFileWriterSessionCompressed) Autorelease() GTFileWriterSessionCompressed {
	rv := objc.SendIfResponds[GTFileWriterSessionCompressed](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTFileWriterSessionCompressed creates a new GTFileWriterSessionCompressed instance.
func NewGTFileWriterSessionCompressed() GTFileWriterSessionCompressed {
	class := getGTFileWriterSessionCompressedClass()
	rv := objc.SendIfResponds[GTFileWriterSessionCompressed](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTFileWriterSessionCompressedWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (GTFileWriterSessionCompressed, error) {
	var errorPtr objc.ID
	instance := getGTFileWriterSessionCompressedClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFileEntries:relativeToURL:options:error:"), entries, url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return GTFileWriterSessionCompressed{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return GTFileWriterSessionCompressed{}, objc.ErrInitFailed
	}
	return GTFileWriterSessionCompressedFromID(rv), nil
}

func (g GTFileWriterSessionCompressed) Finish(finish []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("finish:"), objectivec.IObjectSliceToNSArray(finish))
	return rv
}
func (g GTFileWriterSessionCompressed) _finalizeCompressedFileData(data []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_finalizeCompressedFileData:"), objectivec.IObjectSliceToNSArray(data))
	return rv
}

// FinalizeCompressedFileData is an exported wrapper for the private method _finalizeCompressedFileData.
func (g GTFileWriterSessionCompressed) FinalizeCompressedFileData(data []objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_finalizeCompressedFileData:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_finalizeCompressedFileData:"}
		return false, err
	}
	return g._finalizeCompressedFileData(data), nil
}

// CanFinalizeCompressedFileData reports whether the receiver responds to the private selector _finalizeCompressedFileData:.
func (g GTFileWriterSessionCompressed) CanFinalizeCompressedFileData() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_finalizeCompressedFileData:"))
}
func (g GTFileWriterSessionCompressed) _writeCompressedFileDataLengthError(data string, length uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](g.ID, objc.Sel("_writeCompressedFileData:length:error:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), length, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_writeCompressedFileData:length:error: returned NO with nil NSError")
	}
	return rv, nil

}

// WriteCompressedFileDataLengthError is an exported wrapper for the private method _writeCompressedFileDataLengthError.
func (g GTFileWriterSessionCompressed) WriteCompressedFileDataLengthError(data string, length uint64) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_writeCompressedFileData:length:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_writeCompressedFileData:length:error:"}
		return false, err
	}
	return g._writeCompressedFileDataLengthError(data, length)
}

// CanWriteCompressedFileDataLengthError reports whether the receiver responds to the private selector _writeCompressedFileData:length:error:.
func (g GTFileWriterSessionCompressed) CanWriteCompressedFileDataLengthError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_writeCompressedFileData:length:error:"))
}
func (g GTFileWriterSessionCompressed) WriteFileDataCompletionHandler(data objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("writeFileData:completionHandler:"), data, handler)
}
func (g GTFileWriterSessionCompressed) InitWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (GTFileWriterSessionCompressed, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](g.ID, objc.Sel("initWithFileEntries:relativeToURL:options:error:"), entries, url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return GTFileWriterSessionCompressed{}, foundation.NSErrorFrom(errorPtr)
	}
	return GTFileWriterSessionCompressedFromID(rv), nil

}

func (_GTFileWriterSessionCompressedClass GTFileWriterSessionCompressedClass) SessionWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](objc.ID(_GTFileWriterSessionCompressedClass.class), objc.Sel("sessionWithFileEntries:relativeToURL:options:error:"), entries, url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (g GTFileWriterSessionCompressed) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTFileWriterSessionCompressed) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](g.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (g GTFileWriterSessionCompressed) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTFileWriterSessionCompressed) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
