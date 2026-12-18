// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTFileWriterSessionUncompressed] class.
var (
	_GTFileWriterSessionUncompressedClass     GTFileWriterSessionUncompressedClass
	_GTFileWriterSessionUncompressedClassOnce sync.Once
)

func getGTFileWriterSessionUncompressedClass() GTFileWriterSessionUncompressedClass {
	_GTFileWriterSessionUncompressedClassOnce.Do(func() {
		_GTFileWriterSessionUncompressedClass = GTFileWriterSessionUncompressedClass{class: objc.GetClass("GTFileWriterSessionUncompressed")}
	})
	return _GTFileWriterSessionUncompressedClass
}

// GetGTFileWriterSessionUncompressedClass returns the class object for GTFileWriterSessionUncompressed.
func GetGTFileWriterSessionUncompressedClass() GTFileWriterSessionUncompressedClass {
	return getGTFileWriterSessionUncompressedClass()
}

type GTFileWriterSessionUncompressedClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTFileWriterSessionUncompressedClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTFileWriterSessionUncompressedClass) Alloc() GTFileWriterSessionUncompressed {
	rv := objc.SendIfResponds[GTFileWriterSessionUncompressed](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTFileWriterSessionUncompressed._closeCurrentFileDescriptor]
//   - [GTFileWriterSessionUncompressed._getCurrentFileDescriptor]
//   - [GTFileWriterSessionUncompressed._openNextFile]
//   - [GTFileWriterSessionUncompressed._writeUncompressedFileDataLengthError]
//   - [GTFileWriterSessionUncompressed.Finish]
//   - [GTFileWriterSessionUncompressed.WriteFileDataCompletionHandler]
//   - [GTFileWriterSessionUncompressed.InitWithFileEntriesRelativeToURLOptionsError]
//   - [GTFileWriterSessionUncompressed.DebugDescription]
//   - [GTFileWriterSessionUncompressed.Description]
//   - [GTFileWriterSessionUncompressed.Hash]
//   - [GTFileWriterSessionUncompressed.Superclass]
type GTFileWriterSessionUncompressed struct {
	objectivec.Object
}

// GTFileWriterSessionUncompressedFromID constructs a [GTFileWriterSessionUncompressed] from an objc.ID.
func GTFileWriterSessionUncompressedFromID(id objc.ID) GTFileWriterSessionUncompressed {
	return GTFileWriterSessionUncompressed{objectivec.Object{ID: id}}
}

// Ensure GTFileWriterSessionUncompressed implements IGTFileWriterSessionUncompressed.
var _ IGTFileWriterSessionUncompressed = GTFileWriterSessionUncompressed{}

// An interface definition for the [GTFileWriterSessionUncompressed] class.
//
// # Methods
//
//   - [IGTFileWriterSessionUncompressed._closeCurrentFileDescriptor]
//   - [IGTFileWriterSessionUncompressed._getCurrentFileDescriptor]
//   - [IGTFileWriterSessionUncompressed._openNextFile]
//   - [IGTFileWriterSessionUncompressed._writeUncompressedFileDataLengthError]
//   - [IGTFileWriterSessionUncompressed.Finish]
//   - [IGTFileWriterSessionUncompressed.WriteFileDataCompletionHandler]
//   - [IGTFileWriterSessionUncompressed.InitWithFileEntriesRelativeToURLOptionsError]
//   - [IGTFileWriterSessionUncompressed.DebugDescription]
//   - [IGTFileWriterSessionUncompressed.Description]
//   - [IGTFileWriterSessionUncompressed.Hash]
//   - [IGTFileWriterSessionUncompressed.Superclass]
type IGTFileWriterSessionUncompressed interface {
	objectivec.IObject

	// Topic: Methods

	_closeCurrentFileDescriptor(descriptor *objc.ID) bool
	_getCurrentFileDescriptor(descriptor *objc.ID) int32
	_openNextFile(file *objc.ID) int32
	_writeUncompressedFileDataLengthError(data string, length uint64) (bool, error)
	Finish(finish *objc.ID) bool
	WriteFileDataCompletionHandler(data objectivec.IObject, handler ErrorHandler)
	InitWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (GTFileWriterSessionUncompressed, error)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GTFileWriterSessionUncompressed) Init() GTFileWriterSessionUncompressed {
	rv := objc.SendIfResponds[GTFileWriterSessionUncompressed](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTFileWriterSessionUncompressed) Autorelease() GTFileWriterSessionUncompressed {
	rv := objc.SendIfResponds[GTFileWriterSessionUncompressed](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTFileWriterSessionUncompressed creates a new GTFileWriterSessionUncompressed instance.
func NewGTFileWriterSessionUncompressed() GTFileWriterSessionUncompressed {
	class := getGTFileWriterSessionUncompressedClass()
	rv := objc.SendIfResponds[GTFileWriterSessionUncompressed](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTFileWriterSessionUncompressedWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (GTFileWriterSessionUncompressed, error) {
	var errorPtr objc.ID
	instance := getGTFileWriterSessionUncompressedClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFileEntries:relativeToURL:options:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTFileWriterSessionUncompressed{}, &objc.UnrecognizedSelectorError{Selector: "initWithFileEntries:relativeToURL:options:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFileEntries:relativeToURL:options:error:"), entries, url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return GTFileWriterSessionUncompressed{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return GTFileWriterSessionUncompressed{}, objc.ErrInitFailed
	}
	return GTFileWriterSessionUncompressedFromID(rv), nil
}

func (g GTFileWriterSessionUncompressed) _closeCurrentFileDescriptor(descriptor *objc.ID) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_closeCurrentFileDescriptor:"), unsafe.Pointer(descriptor))
	return rv
}

// CloseCurrentFileDescriptor is an exported wrapper for the private method _closeCurrentFileDescriptor.
func (g GTFileWriterSessionUncompressed) CloseCurrentFileDescriptor(descriptor *objc.ID) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_closeCurrentFileDescriptor:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_closeCurrentFileDescriptor:"}
		return false, err
	}
	return g._closeCurrentFileDescriptor(descriptor), nil
}

// CanCloseCurrentFileDescriptor reports whether the receiver responds to the private selector _closeCurrentFileDescriptor:.
func (g GTFileWriterSessionUncompressed) CanCloseCurrentFileDescriptor() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_closeCurrentFileDescriptor:"))
}
func (g GTFileWriterSessionUncompressed) _getCurrentFileDescriptor(descriptor *objc.ID) int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("_getCurrentFileDescriptor:"), unsafe.Pointer(descriptor))
	return rv
}

// GetCurrentFileDescriptor is an exported wrapper for the private method _getCurrentFileDescriptor.
func (g GTFileWriterSessionUncompressed) GetCurrentFileDescriptor(descriptor *objc.ID) (int32, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_getCurrentFileDescriptor:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getCurrentFileDescriptor:"}
		return 0, err
	}
	return g._getCurrentFileDescriptor(descriptor), nil
}

// CanGetCurrentFileDescriptor reports whether the receiver responds to the private selector _getCurrentFileDescriptor:.
func (g GTFileWriterSessionUncompressed) CanGetCurrentFileDescriptor() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_getCurrentFileDescriptor:"))
}
func (g GTFileWriterSessionUncompressed) _openNextFile(file *objc.ID) int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("_openNextFile:"), unsafe.Pointer(file))
	return rv
}

// OpenNextFile is an exported wrapper for the private method _openNextFile.
func (g GTFileWriterSessionUncompressed) OpenNextFile(file *objc.ID) (int32, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_openNextFile:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_openNextFile:"}
		return 0, err
	}
	return g._openNextFile(file), nil
}

// CanOpenNextFile reports whether the receiver responds to the private selector _openNextFile:.
func (g GTFileWriterSessionUncompressed) CanOpenNextFile() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_openNextFile:"))
}
func (g GTFileWriterSessionUncompressed) _writeUncompressedFileDataLengthError(data string, length uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_writeUncompressedFileData:length:error:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), length, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_writeUncompressedFileData:length:error: returned NO with nil NSError")
	}
	return rv, nil

}

// WriteUncompressedFileDataLengthError is an exported wrapper for the private method _writeUncompressedFileDataLengthError.
func (g GTFileWriterSessionUncompressed) WriteUncompressedFileDataLengthError(data string, length uint64) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_writeUncompressedFileData:length:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_writeUncompressedFileData:length:error:"}
		return false, err
	}
	return g._writeUncompressedFileDataLengthError(data, length)
}

// CanWriteUncompressedFileDataLengthError reports whether the receiver responds to the private selector _writeUncompressedFileData:length:error:.
func (g GTFileWriterSessionUncompressed) CanWriteUncompressedFileDataLengthError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_writeUncompressedFileData:length:error:"))
}
func (g GTFileWriterSessionUncompressed) Finish(finish *objc.ID) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("finish:"), unsafe.Pointer(finish))
	return rv
}
func (g GTFileWriterSessionUncompressed) WriteFileDataCompletionHandler(data objectivec.IObject, handler ErrorHandler) {
	_block1, _ := NewErrorBlock(handler)
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("writeFileData:completionHandler:"), data, _block1)
}
func (g GTFileWriterSessionUncompressed) InitWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (GTFileWriterSessionUncompressed, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("initWithFileEntries:relativeToURL:options:error:"), entries, url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return GTFileWriterSessionUncompressed{}, foundation.NSErrorFrom(errorPtr)
	}
	return GTFileWriterSessionUncompressedFromID(rv), nil

}

func (_GTFileWriterSessionUncompressedClass GTFileWriterSessionUncompressedClass) SessionWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTFileWriterSessionUncompressedClass.class), objc.Sel("sessionWithFileEntries:relativeToURL:options:error:"), entries, url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (g GTFileWriterSessionUncompressed) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTFileWriterSessionUncompressed) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTFileWriterSessionUncompressed) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTFileWriterSessionUncompressed) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}

// WriteFileData is a synchronous wrapper around [GTFileWriterSessionUncompressed.WriteFileDataCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFileWriterSessionUncompressed) WriteFileData(ctx context.Context, data objectivec.IObject) error {
	done := make(chan error, 1)
	g.WriteFileDataCompletionHandler(data, func(err error) {
		done <- err
	})
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
