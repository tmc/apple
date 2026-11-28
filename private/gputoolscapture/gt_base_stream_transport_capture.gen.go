// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTBaseStreamTransportCapture] class.
var (
	_GTBaseStreamTransportCaptureClass     GTBaseStreamTransportCaptureClass
	_GTBaseStreamTransportCaptureClassOnce sync.Once
)

func getGTBaseStreamTransportCaptureClass() GTBaseStreamTransportCaptureClass {
	_GTBaseStreamTransportCaptureClassOnce.Do(func() {
		_GTBaseStreamTransportCaptureClass = GTBaseStreamTransportCaptureClass{class: objc.GetClass("GTBaseStreamTransport_capture")}
	})
	return _GTBaseStreamTransportCaptureClass
}

// GetGTBaseStreamTransportCaptureClass returns the class object for GTBaseStreamTransport_capture.
func GetGTBaseStreamTransportCaptureClass() GTBaseStreamTransportCaptureClass {
	return getGTBaseStreamTransportCaptureClass()
}

type GTBaseStreamTransportCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTBaseStreamTransportCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTBaseStreamTransportCaptureClass) Alloc() GTBaseStreamTransportCapture {
	rv := objc.SendIfResponds[GTBaseStreamTransportCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTBaseStreamTransportCapture._allocateMessageBuffer]
//   - [GTBaseStreamTransportCapture._clearBuffers]
//   - [GTBaseStreamTransportCapture._performReadSize]
//   - [GTBaseStreamTransportCapture._readSize]
//   - [GTBaseStreamTransportCapture._readAndAccumulate]
//   - [GTBaseStreamTransportCapture._relayBufferSize]
//   - [GTBaseStreamTransportCapture._relayBufferInnerSize]
//   - [GTBaseStreamTransportCapture._syncTmuToHeaderIoBlock]
//   - [GTBaseStreamTransportCapture._unpackAndDispatchMessage]
//   - [GTBaseStreamTransportCapture._waitEAGAIN]
//   - [GTBaseStreamTransportCapture._writeSize]
//   - [GTBaseStreamTransportCapture._writeBuffers]
type GTBaseStreamTransportCapture struct {
	GTTransportCapture
}

// GTBaseStreamTransportCaptureFromID constructs a [GTBaseStreamTransportCapture] from an objc.ID.
func GTBaseStreamTransportCaptureFromID(id objc.ID) GTBaseStreamTransportCapture {
	return GTBaseStreamTransportCapture{GTTransportCapture: GTTransportCaptureFromID(id)}
}

// GTBaseStreamTransport_captureFromID is an alias for [GTBaseStreamTransportCaptureFromID] for cross-framework compatibility.
func GTBaseStreamTransport_captureFromID(id objc.ID) GTBaseStreamTransportCapture {
	return GTBaseStreamTransportCaptureFromID(id)
}

// Ensure GTBaseStreamTransportCapture implements IGTBaseStreamTransportCapture.
var _ IGTBaseStreamTransportCapture = GTBaseStreamTransportCapture{}

// An interface definition for the [GTBaseStreamTransportCapture] class.
//
// # Methods
//
//   - [IGTBaseStreamTransportCapture._allocateMessageBuffer]
//   - [IGTBaseStreamTransportCapture._clearBuffers]
//   - [IGTBaseStreamTransportCapture._performReadSize]
//   - [IGTBaseStreamTransportCapture._readSize]
//   - [IGTBaseStreamTransportCapture._readAndAccumulate]
//   - [IGTBaseStreamTransportCapture._relayBufferSize]
//   - [IGTBaseStreamTransportCapture._relayBufferInnerSize]
//   - [IGTBaseStreamTransportCapture._syncTmuToHeaderIoBlock]
//   - [IGTBaseStreamTransportCapture._unpackAndDispatchMessage]
//   - [IGTBaseStreamTransportCapture._waitEAGAIN]
//   - [IGTBaseStreamTransportCapture._writeSize]
//   - [IGTBaseStreamTransportCapture._writeBuffers]
type IGTBaseStreamTransportCapture interface {
	IGTTransportCapture

	// Topic: Methods

	_allocateMessageBuffer()
	_clearBuffers()
	_performReadSize(read unsafe.Pointer, size uint64) int64
	_readSize(_read unsafe.Pointer, size uint64) int64
	_readAndAccumulate() int64
	_relayBufferSize(buffer unsafe.Pointer, size uint64) int64
	_relayBufferInnerSize(inner unsafe.Pointer, size uint64) int64
	_syncTmuToHeaderIoBlock(header *DyTransportMessageUnpackS, block VoidHandler) int64
	_unpackAndDispatchMessage()
	_waitEAGAIN()
	_writeSize(_write unsafe.Pointer, size uint64) int64
	_writeBuffers(buffers []objectivec.IObject) int64
}

// Init initializes the instance.
func (g GTBaseStreamTransportCapture) Init() GTBaseStreamTransportCapture {
	rv := objc.SendIfResponds[GTBaseStreamTransportCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTBaseStreamTransportCapture) Autorelease() GTBaseStreamTransportCapture {
	rv := objc.SendIfResponds[GTBaseStreamTransportCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTBaseStreamTransportCapture creates a new GTBaseStreamTransportCapture instance.
func NewGTBaseStreamTransportCapture() GTBaseStreamTransportCapture {
	class := getGTBaseStreamTransportCaptureClass()
	rv := objc.SendIfResponds[GTBaseStreamTransportCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTBaseStreamTransportCapture) _allocateMessageBuffer() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_allocateMessageBuffer"))
}

// AllocateMessageBuffer is an exported wrapper for the private method _allocateMessageBuffer.
func (g GTBaseStreamTransportCapture) AllocateMessageBuffer() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_allocateMessageBuffer")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_allocateMessageBuffer"}
		return err
	}
	g._allocateMessageBuffer()
	return nil
}

// CanAllocateMessageBuffer reports whether the receiver responds to the private selector _allocateMessageBuffer.
func (g GTBaseStreamTransportCapture) CanAllocateMessageBuffer() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_allocateMessageBuffer"))
}
func (g GTBaseStreamTransportCapture) _clearBuffers() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_clearBuffers"))
}

// ClearBuffers is an exported wrapper for the private method _clearBuffers.
func (g GTBaseStreamTransportCapture) ClearBuffers() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_clearBuffers")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_clearBuffers"}
		return err
	}
	g._clearBuffers()
	return nil
}

// CanClearBuffers reports whether the receiver responds to the private selector _clearBuffers.
func (g GTBaseStreamTransportCapture) CanClearBuffers() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_clearBuffers"))
}
func (g GTBaseStreamTransportCapture) _performReadSize(read unsafe.Pointer, size uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_performRead:size:"), read, size)
	return rv
}

// PerformReadSize is an exported wrapper for the private method _performReadSize.
func (g GTBaseStreamTransportCapture) PerformReadSize(read unsafe.Pointer, size uint64) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_performRead:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_performRead:size:"}
		return 0, err
	}
	return g._performReadSize(read, size), nil
}

// CanPerformReadSize reports whether the receiver responds to the private selector _performRead:size:.
func (g GTBaseStreamTransportCapture) CanPerformReadSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_performRead:size:"))
}
func (g GTBaseStreamTransportCapture) _readSize(_read unsafe.Pointer, size uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_read:size:"), _read, size)
	return rv
}

// ReadSize is an exported wrapper for the private method _readSize.
func (g GTBaseStreamTransportCapture) ReadSize(_read unsafe.Pointer, size uint64) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_read:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_read:size:"}
		return 0, err
	}
	return g._readSize(_read, size), nil
}

// CanReadSize reports whether the receiver responds to the private selector _read:size:.
func (g GTBaseStreamTransportCapture) CanReadSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_read:size:"))
}
func (g GTBaseStreamTransportCapture) _readAndAccumulate() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_readAndAccumulate"))
	return rv
}

// ReadAndAccumulate is an exported wrapper for the private method _readAndAccumulate.
func (g GTBaseStreamTransportCapture) ReadAndAccumulate() (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_readAndAccumulate")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_readAndAccumulate"}
		return 0, err
	}
	return g._readAndAccumulate(), nil
}

// CanReadAndAccumulate reports whether the receiver responds to the private selector _readAndAccumulate.
func (g GTBaseStreamTransportCapture) CanReadAndAccumulate() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_readAndAccumulate"))
}
func (g GTBaseStreamTransportCapture) _relayBufferSize(buffer unsafe.Pointer, size uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_relayBuffer:size:"), buffer, size)
	return rv
}

// RelayBufferSize is an exported wrapper for the private method _relayBufferSize.
func (g GTBaseStreamTransportCapture) RelayBufferSize(buffer unsafe.Pointer, size uint64) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_relayBuffer:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_relayBuffer:size:"}
		return 0, err
	}
	return g._relayBufferSize(buffer, size), nil
}

// CanRelayBufferSize reports whether the receiver responds to the private selector _relayBuffer:size:.
func (g GTBaseStreamTransportCapture) CanRelayBufferSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_relayBuffer:size:"))
}
func (g GTBaseStreamTransportCapture) _relayBufferInnerSize(inner unsafe.Pointer, size uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_relayBufferInner:size:"), inner, size)
	return rv
}

// RelayBufferInnerSize is an exported wrapper for the private method _relayBufferInnerSize.
func (g GTBaseStreamTransportCapture) RelayBufferInnerSize(inner unsafe.Pointer, size uint64) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_relayBufferInner:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_relayBufferInner:size:"}
		return 0, err
	}
	return g._relayBufferInnerSize(inner, size), nil
}

// CanRelayBufferInnerSize reports whether the receiver responds to the private selector _relayBufferInner:size:.
func (g GTBaseStreamTransportCapture) CanRelayBufferInnerSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_relayBufferInner:size:"))
}
func (g GTBaseStreamTransportCapture) _syncTmuToHeaderIoBlock(header *DyTransportMessageUnpackS, block VoidHandler) int64 {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_syncTmuToHeader:ioBlock:"), header, _block1)
	return rv
}

// SyncTmuToHeaderIoBlock is an exported wrapper for the private method _syncTmuToHeaderIoBlock.
func (g GTBaseStreamTransportCapture) SyncTmuToHeaderIoBlock(header *DyTransportMessageUnpackS, block VoidHandler) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_syncTmuToHeader:ioBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncTmuToHeader:ioBlock:"}
		return 0, err
	}
	return g._syncTmuToHeaderIoBlock(header, block), nil
}

// CanSyncTmuToHeaderIoBlock reports whether the receiver responds to the private selector _syncTmuToHeader:ioBlock:.
func (g GTBaseStreamTransportCapture) CanSyncTmuToHeaderIoBlock() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_syncTmuToHeader:ioBlock:"))
}
func (g GTBaseStreamTransportCapture) _unpackAndDispatchMessage() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_unpackAndDispatchMessage"))
}

// UnpackAndDispatchMessage is an exported wrapper for the private method _unpackAndDispatchMessage.
func (g GTBaseStreamTransportCapture) UnpackAndDispatchMessage() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_unpackAndDispatchMessage")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_unpackAndDispatchMessage"}
		return err
	}
	g._unpackAndDispatchMessage()
	return nil
}

// CanUnpackAndDispatchMessage reports whether the receiver responds to the private selector _unpackAndDispatchMessage.
func (g GTBaseStreamTransportCapture) CanUnpackAndDispatchMessage() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_unpackAndDispatchMessage"))
}
func (g GTBaseStreamTransportCapture) _waitEAGAIN() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_waitEAGAIN"))
}

// WaitEAGAIN is an exported wrapper for the private method _waitEAGAIN.
func (g GTBaseStreamTransportCapture) WaitEAGAIN() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_waitEAGAIN")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_waitEAGAIN"}
		return err
	}
	g._waitEAGAIN()
	return nil
}

// CanWaitEAGAIN reports whether the receiver responds to the private selector _waitEAGAIN.
func (g GTBaseStreamTransportCapture) CanWaitEAGAIN() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_waitEAGAIN"))
}
func (g GTBaseStreamTransportCapture) _writeSize(_write unsafe.Pointer, size uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_write:size:"), _write, size)
	return rv
}

// WriteSize is an exported wrapper for the private method _writeSize.
func (g GTBaseStreamTransportCapture) WriteSize(_write unsafe.Pointer, size uint64) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_write:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_write:size:"}
		return 0, err
	}
	return g._writeSize(_write, size), nil
}

// CanWriteSize reports whether the receiver responds to the private selector _write:size:.
func (g GTBaseStreamTransportCapture) CanWriteSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_write:size:"))
}
func (g GTBaseStreamTransportCapture) _writeBuffers(buffers []objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_writeBuffers:"), objectivec.IObjectSliceToNSArray(buffers))
	return rv
}

// WriteBuffers is an exported wrapper for the private method _writeBuffers.
func (g GTBaseStreamTransportCapture) WriteBuffers(buffers []objectivec.IObject) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_writeBuffers:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_writeBuffers:"}
		return 0, err
	}
	return g._writeBuffers(buffers), nil
}

// CanWriteBuffers reports whether the receiver responds to the private selector _writeBuffers:.
func (g GTBaseStreamTransportCapture) CanWriteBuffers() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_writeBuffers:"))
}

// _syncTmuToHeaderIoBlockSync is a synchronous wrapper around [GTBaseStreamTransportCapture._syncTmuToHeaderIoBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTBaseStreamTransportCapture) _syncTmuToHeaderIoBlockSync(ctx context.Context, header *DyTransportMessageUnpackS) error {
	done := make(chan struct{}, 1)
	g._syncTmuToHeaderIoBlock(header, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
