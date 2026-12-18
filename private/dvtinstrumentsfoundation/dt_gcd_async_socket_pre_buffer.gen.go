// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DtGCDAsyncSocketPreBuffer] class.
var (
	_DtGCDAsyncSocketPreBufferClass     DtGCDAsyncSocketPreBufferClass
	_DtGCDAsyncSocketPreBufferClassOnce sync.Once
)

func getDtGCDAsyncSocketPreBufferClass() DtGCDAsyncSocketPreBufferClass {
	_DtGCDAsyncSocketPreBufferClassOnce.Do(func() {
		_DtGCDAsyncSocketPreBufferClass = DtGCDAsyncSocketPreBufferClass{class: objc.GetClass("_DT_GCDAsyncSocketPreBuffer")}
	})
	return _DtGCDAsyncSocketPreBufferClass
}

// GetDtGCDAsyncSocketPreBufferClass returns the class object for _DT_GCDAsyncSocketPreBuffer.
func GetDtGCDAsyncSocketPreBufferClass() DtGCDAsyncSocketPreBufferClass {
	return getDtGCDAsyncSocketPreBufferClass()
}

type DtGCDAsyncSocketPreBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DtGCDAsyncSocketPreBufferClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DtGCDAsyncSocketPreBufferClass) Alloc() DtGCDAsyncSocketPreBuffer {
	rv := objc.SendIfResponds[DtGCDAsyncSocketPreBuffer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DtGCDAsyncSocketPreBuffer.AvailableBytes]
//   - [DtGCDAsyncSocketPreBuffer.AvailableSpace]
//   - [DtGCDAsyncSocketPreBuffer.DidRead]
//   - [DtGCDAsyncSocketPreBuffer.DidWrite]
//   - [DtGCDAsyncSocketPreBuffer.EnsureCapacityForWrite]
//   - [DtGCDAsyncSocketPreBuffer.GetReadBufferAvailableBytes]
//   - [DtGCDAsyncSocketPreBuffer.GetWriteBufferAvailableSpace]
//   - [DtGCDAsyncSocketPreBuffer.ReadBuffer]
//   - [DtGCDAsyncSocketPreBuffer.Reset]
//   - [DtGCDAsyncSocketPreBuffer.WriteBuffer]
//   - [DtGCDAsyncSocketPreBuffer.InitWithCapacity]
type DtGCDAsyncSocketPreBuffer struct {
	objectivec.Object
}

// DtGCDAsyncSocketPreBufferFromID constructs a [DtGCDAsyncSocketPreBuffer] from an objc.ID.
func DtGCDAsyncSocketPreBufferFromID(id objc.ID) DtGCDAsyncSocketPreBuffer {
	return DtGCDAsyncSocketPreBuffer{objectivec.Object{ID: id}}
}

// Ensure DtGCDAsyncSocketPreBuffer implements IDtGCDAsyncSocketPreBuffer.
var _ IDtGCDAsyncSocketPreBuffer = DtGCDAsyncSocketPreBuffer{}

// An interface definition for the [DtGCDAsyncSocketPreBuffer] class.
//
// # Methods
//
//   - [IDtGCDAsyncSocketPreBuffer.AvailableBytes]
//   - [IDtGCDAsyncSocketPreBuffer.AvailableSpace]
//   - [IDtGCDAsyncSocketPreBuffer.DidRead]
//   - [IDtGCDAsyncSocketPreBuffer.DidWrite]
//   - [IDtGCDAsyncSocketPreBuffer.EnsureCapacityForWrite]
//   - [IDtGCDAsyncSocketPreBuffer.GetReadBufferAvailableBytes]
//   - [IDtGCDAsyncSocketPreBuffer.GetWriteBufferAvailableSpace]
//   - [IDtGCDAsyncSocketPreBuffer.ReadBuffer]
//   - [IDtGCDAsyncSocketPreBuffer.Reset]
//   - [IDtGCDAsyncSocketPreBuffer.WriteBuffer]
//   - [IDtGCDAsyncSocketPreBuffer.InitWithCapacity]
type IDtGCDAsyncSocketPreBuffer interface {
	objectivec.IObject

	// Topic: Methods

	AvailableBytes() uint64
	AvailableSpace() uint64
	DidRead(read uint64)
	DidWrite(write uint64)
	EnsureCapacityForWrite(write uint64)
	GetReadBufferAvailableBytes(buffer *int8, bytes *uint64)
	GetWriteBufferAvailableSpace(buffer *int8, space *uint64)
	ReadBuffer() string
	Reset()
	WriteBuffer() string
	InitWithCapacity(capacity uint64) DtGCDAsyncSocketPreBuffer
}

// Init initializes the instance.
func (d DtGCDAsyncSocketPreBuffer) Init() DtGCDAsyncSocketPreBuffer {
	rv := objc.SendIfResponds[DtGCDAsyncSocketPreBuffer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DtGCDAsyncSocketPreBuffer) Autorelease() DtGCDAsyncSocketPreBuffer {
	rv := objc.SendIfResponds[DtGCDAsyncSocketPreBuffer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDtGCDAsyncSocketPreBuffer creates a new DtGCDAsyncSocketPreBuffer instance.
func NewDtGCDAsyncSocketPreBuffer() DtGCDAsyncSocketPreBuffer {
	class := getDtGCDAsyncSocketPreBufferClass()
	rv := objc.SendIfResponds[DtGCDAsyncSocketPreBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDtGCDAsyncSocketPreBufferWithCapacity(capacity uint64) DtGCDAsyncSocketPreBuffer {
	instance := getDtGCDAsyncSocketPreBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCapacity:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DtGCDAsyncSocketPreBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCapacity:"), capacity)
	return DtGCDAsyncSocketPreBufferFromID(rv)
}

func (d DtGCDAsyncSocketPreBuffer) AvailableBytes() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("availableBytes"))
	return rv
}
func (d DtGCDAsyncSocketPreBuffer) AvailableSpace() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("availableSpace"))
	return rv
}
func (d DtGCDAsyncSocketPreBuffer) DidRead(read uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("didRead:"), read)
}
func (d DtGCDAsyncSocketPreBuffer) DidWrite(write uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("didWrite:"), write)
}
func (d DtGCDAsyncSocketPreBuffer) EnsureCapacityForWrite(write uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("ensureCapacityForWrite:"), write)
}
func (d DtGCDAsyncSocketPreBuffer) GetReadBufferAvailableBytes(buffer *int8, bytes *uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("getReadBuffer:availableBytes:"), buffer, unsafe.Pointer(bytes))
}
func (d DtGCDAsyncSocketPreBuffer) GetWriteBufferAvailableSpace(buffer *int8, space *uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("getWriteBuffer:availableSpace:"), buffer, unsafe.Pointer(space))
}
func (d DtGCDAsyncSocketPreBuffer) ReadBuffer() string {
	rv := objc.SendIfResponds[*byte](d.ID, objc.Sel("readBuffer"))
	return objc.GoString(rv)
}
func (d DtGCDAsyncSocketPreBuffer) Reset() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("reset"))
}
func (d DtGCDAsyncSocketPreBuffer) WriteBuffer() string {
	rv := objc.SendIfResponds[*byte](d.ID, objc.Sel("writeBuffer"))
	return objc.GoString(rv)
}
func (d DtGCDAsyncSocketPreBuffer) InitWithCapacity(capacity uint64) DtGCDAsyncSocketPreBuffer {
	rv := objc.SendIfResponds[DtGCDAsyncSocketPreBuffer](d.ID, objc.Sel("initWithCapacity:"), capacity)
	return rv
}
