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
//   - [GTFileWriterSessionCompressed._finalizeCompressedFileData]
//   - [GTFileWriterSessionCompressed._writeCompressedFileDataLengthError]
//   - [GTFileWriterSessionCompressed.Finish]
//   - [GTFileWriterSessionCompressed.WriteFileDataCompletionHandler]
//   - [GTFileWriterSessionCompressed.InitWithFileEntriesRelativeToURLOptionsError]
//   - [GTFileWriterSessionCompressed.DebugDescription]
//   - [GTFileWriterSessionCompressed.Description]
//   - [GTFileWriterSessionCompressed.Hash]
//   - [GTFileWriterSessionCompressed.Superclass]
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
//   - [IGTFileWriterSessionCompressed._finalizeCompressedFileData]
//   - [IGTFileWriterSessionCompressed._writeCompressedFileDataLengthError]
//   - [IGTFileWriterSessionCompressed.Finish]
//   - [IGTFileWriterSessionCompressed.WriteFileDataCompletionHandler]
//   - [IGTFileWriterSessionCompressed.InitWithFileEntriesRelativeToURLOptionsError]
//   - [IGTFileWriterSessionCompressed.DebugDescription]
//   - [IGTFileWriterSessionCompressed.Description]
//   - [IGTFileWriterSessionCompressed.Hash]
//   - [IGTFileWriterSessionCompressed.Superclass]
type IGTFileWriterSessionCompressed interface {
	objectivec.IObject

	// Topic: Methods

	_finalizeCompressedFileData(data *objc.ID) bool
	_writeCompressedFileDataLengthError(data string, length uint64) (bool, error)
	Finish(finish *objc.ID) bool
	WriteFileDataCompletionHandler(data objectivec.IObject, handler ErrorHandler)
	InitWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (GTFileWriterSessionCompressed, error)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFileEntries:relativeToURL:options:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTFileWriterSessionCompressed{}, &objc.UnrecognizedSelectorError{Selector: "initWithFileEntries:relativeToURL:options:error:"}
	}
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

func (g GTFileWriterSessionCompressed) _finalizeCompressedFileData(data *objc.ID) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_finalizeCompressedFileData:"), unsafe.Pointer(data))
	return rv
}

// FinalizeCompressedFileData is an exported wrapper for the private method _finalizeCompressedFileData.
func (g GTFileWriterSessionCompressed) FinalizeCompressedFileData(data *objc.ID) (bool, error) {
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
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_writeCompressedFileData:length:error:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), length, unsafe.Pointer(&errorPtr))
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
func (g GTFileWriterSessionCompressed) Finish(finish *objc.ID) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("finish:"), unsafe.Pointer(finish))
	return rv
}
func (g GTFileWriterSessionCompressed) WriteFileDataCompletionHandler(data objectivec.IObject, handler ErrorHandler) {
	_block1, _ := NewErrorBlock(handler)
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("writeFileData:completionHandler:"), data, _block1)
}
func (g GTFileWriterSessionCompressed) InitWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (GTFileWriterSessionCompressed, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("initWithFileEntries:relativeToURL:options:error:"), entries, url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return GTFileWriterSessionCompressed{}, foundation.NSErrorFrom(errorPtr)
	}
	return GTFileWriterSessionCompressedFromID(rv), nil

}

func (_GTFileWriterSessionCompressedClass GTFileWriterSessionCompressedClass) SessionWithFileEntriesRelativeToURLOptionsError(entries objectivec.IObject, url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTFileWriterSessionCompressedClass.class), objc.Sel("sessionWithFileEntries:relativeToURL:options:error:"), entries, url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (g GTFileWriterSessionCompressed) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTFileWriterSessionCompressed) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTFileWriterSessionCompressed) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTFileWriterSessionCompressed) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}

// WriteFileData is a synchronous wrapper around [GTFileWriterSessionCompressed.WriteFileDataCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFileWriterSessionCompressed) WriteFileData(ctx context.Context, data objectivec.IObject) error {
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
