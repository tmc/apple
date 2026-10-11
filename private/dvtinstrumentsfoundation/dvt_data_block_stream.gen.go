// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTDataBlockStream] class.
var (
	_DVTDataBlockStreamClass     DVTDataBlockStreamClass
	_DVTDataBlockStreamClassOnce sync.Once
)

func getDVTDataBlockStreamClass() DVTDataBlockStreamClass {
	_DVTDataBlockStreamClassOnce.Do(func() {
		_DVTDataBlockStreamClass = DVTDataBlockStreamClass{class: objc.GetClass("DVTDataBlockStream")}
	})
	return _DVTDataBlockStreamClass
}

// GetDVTDataBlockStreamClass returns the class object for DVTDataBlockStream.
func GetDVTDataBlockStreamClass() DVTDataBlockStreamClass {
	return getDVTDataBlockStreamClass()
}

type DVTDataBlockStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTDataBlockStreamClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTDataBlockStreamClass) Alloc() DVTDataBlockStream {
	rv := objc.SendIfResponds[DVTDataBlockStream](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTDataBlockStream.CreateNextStream]
//   - [DVTDataBlockStream.HasData]
//   - [DVTDataBlockStream.HasSpace]
//   - [DVTDataBlockStream.PeekError]
//   - [DVTDataBlockStream.ReadError]
//   - [DVTDataBlockStream.SupportsPeek]
//   - [DVTDataBlockStream.WriteError]
//   - [DVTDataBlockStream.DebugDescription]
//   - [DVTDataBlockStream.Description]
//   - [DVTDataBlockStream.Hash]
//   - [DVTDataBlockStream.Superclass]
type DVTDataBlockStream struct {
	objectivec.Object
}

// DVTDataBlockStreamFromID constructs a [DVTDataBlockStream] from an objc.ID.
func DVTDataBlockStreamFromID(id objc.ID) DVTDataBlockStream {
	return DVTDataBlockStream{objectivec.Object{ID: id}}
}

// Ensure DVTDataBlockStream implements IDVTDataBlockStream.
var _ IDVTDataBlockStream = DVTDataBlockStream{}

// An interface definition for the [DVTDataBlockStream] class.
//
// # Methods
//
//   - [IDVTDataBlockStream.CreateNextStream]
//   - [IDVTDataBlockStream.HasData]
//   - [IDVTDataBlockStream.HasSpace]
//   - [IDVTDataBlockStream.PeekError]
//   - [IDVTDataBlockStream.ReadError]
//   - [IDVTDataBlockStream.SupportsPeek]
//   - [IDVTDataBlockStream.WriteError]
//   - [IDVTDataBlockStream.DebugDescription]
//   - [IDVTDataBlockStream.Description]
//   - [IDVTDataBlockStream.Hash]
//   - [IDVTDataBlockStream.Superclass]
type IDVTDataBlockStream interface {
	objectivec.IObject

	// Topic: Methods

	CreateNextStream(stream []objectivec.IObject) objectivec.IObject
	HasData() bool
	HasSpace() bool
	PeekError(peek uint64) (objectivec.IObject, error)
	ReadError(read uint64) (objectivec.IObject, error)
	SupportsPeek() bool
	WriteError(write objectivec.IObject) (int64, error)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DVTDataBlockStream) Init() DVTDataBlockStream {
	rv := objc.SendIfResponds[DVTDataBlockStream](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTDataBlockStream) Autorelease() DVTDataBlockStream {
	rv := objc.SendIfResponds[DVTDataBlockStream](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTDataBlockStream creates a new DVTDataBlockStream instance.
func NewDVTDataBlockStream() DVTDataBlockStream {
	class := getDVTDataBlockStreamClass()
	rv := objc.SendIfResponds[DVTDataBlockStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DVTDataBlockStream) CreateNextStream(stream []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createNextStream:"), objectivec.IObjectSliceToNSArray(stream))
	return objectivec.Object{ID: rv}
}
func (d DVTDataBlockStream) HasData() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasData"))
	return rv
}
func (d DVTDataBlockStream) HasSpace() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasSpace"))
	return rv
}
func (d DVTDataBlockStream) PeekError(peek uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("peek:error:"), peek, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DVTDataBlockStream) ReadError(read uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("read:error:"), read, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DVTDataBlockStream) WriteError(write objectivec.IObject) (int64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("write:error:"), write, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

func (d DVTDataBlockStream) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DVTDataBlockStream) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DVTDataBlockStream) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DVTDataBlockStream) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
func (d DVTDataBlockStream) SupportsPeek() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("supportsPeek"))
	return rv
}
