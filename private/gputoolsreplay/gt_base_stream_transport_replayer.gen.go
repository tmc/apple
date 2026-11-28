// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTBaseStreamTransportReplayer] class.
var (
	_GTBaseStreamTransportReplayerClass     GTBaseStreamTransportReplayerClass
	_GTBaseStreamTransportReplayerClassOnce sync.Once
)

func getGTBaseStreamTransportReplayerClass() GTBaseStreamTransportReplayerClass {
	_GTBaseStreamTransportReplayerClassOnce.Do(func() {
		_GTBaseStreamTransportReplayerClass = GTBaseStreamTransportReplayerClass{class: objc.GetClass("GTBaseStreamTransport_replayer")}
	})
	return _GTBaseStreamTransportReplayerClass
}

// GetGTBaseStreamTransportReplayerClass returns the class object for GTBaseStreamTransport_replayer.
func GetGTBaseStreamTransportReplayerClass() GTBaseStreamTransportReplayerClass {
	return getGTBaseStreamTransportReplayerClass()
}

type GTBaseStreamTransportReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTBaseStreamTransportReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTBaseStreamTransportReplayerClass) Alloc() GTBaseStreamTransportReplayer {
	rv := objc.SendIfResponds[GTBaseStreamTransportReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTBaseStreamTransportReplayer._allocateMessageBuffer]
//   - [GTBaseStreamTransportReplayer._clearBuffers]
//   - [GTBaseStreamTransportReplayer._performReadSize]
//   - [GTBaseStreamTransportReplayer._readSize]
//   - [GTBaseStreamTransportReplayer._readAndAccumulate]
//   - [GTBaseStreamTransportReplayer._relayBufferSize]
//   - [GTBaseStreamTransportReplayer._relayBufferInnerSize]
//   - [GTBaseStreamTransportReplayer._syncTmuToHeaderIoBlock]
//   - [GTBaseStreamTransportReplayer._unpackAndDispatchMessage]
//   - [GTBaseStreamTransportReplayer._waitEAGAIN]
//   - [GTBaseStreamTransportReplayer._writeSize]
//   - [GTBaseStreamTransportReplayer._writeBuffers]
type GTBaseStreamTransportReplayer struct {
	GTTransportReplayer
}

// GTBaseStreamTransportReplayerFromID constructs a [GTBaseStreamTransportReplayer] from an objc.ID.
func GTBaseStreamTransportReplayerFromID(id objc.ID) GTBaseStreamTransportReplayer {
	return GTBaseStreamTransportReplayer{GTTransportReplayer: GTTransportReplayerFromID(id)}
}

// GTBaseStreamTransport_replayerFromID is an alias for [GTBaseStreamTransportReplayerFromID] for cross-framework compatibility.
func GTBaseStreamTransport_replayerFromID(id objc.ID) GTBaseStreamTransportReplayer {
	return GTBaseStreamTransportReplayerFromID(id)
}

// Ensure GTBaseStreamTransportReplayer implements IGTBaseStreamTransportReplayer.
var _ IGTBaseStreamTransportReplayer = GTBaseStreamTransportReplayer{}

// An interface definition for the [GTBaseStreamTransportReplayer] class.
//
// # Methods
//
//   - [IGTBaseStreamTransportReplayer._allocateMessageBuffer]
//   - [IGTBaseStreamTransportReplayer._clearBuffers]
//   - [IGTBaseStreamTransportReplayer._performReadSize]
//   - [IGTBaseStreamTransportReplayer._readSize]
//   - [IGTBaseStreamTransportReplayer._readAndAccumulate]
//   - [IGTBaseStreamTransportReplayer._relayBufferSize]
//   - [IGTBaseStreamTransportReplayer._relayBufferInnerSize]
//   - [IGTBaseStreamTransportReplayer._syncTmuToHeaderIoBlock]
//   - [IGTBaseStreamTransportReplayer._unpackAndDispatchMessage]
//   - [IGTBaseStreamTransportReplayer._waitEAGAIN]
//   - [IGTBaseStreamTransportReplayer._writeSize]
//   - [IGTBaseStreamTransportReplayer._writeBuffers]
type IGTBaseStreamTransportReplayer interface {
	IGTTransportReplayer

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
func (g GTBaseStreamTransportReplayer) Init() GTBaseStreamTransportReplayer {
	rv := objc.SendIfResponds[GTBaseStreamTransportReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTBaseStreamTransportReplayer) Autorelease() GTBaseStreamTransportReplayer {
	rv := objc.SendIfResponds[GTBaseStreamTransportReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTBaseStreamTransportReplayer creates a new GTBaseStreamTransportReplayer instance.
func NewGTBaseStreamTransportReplayer() GTBaseStreamTransportReplayer {
	class := getGTBaseStreamTransportReplayerClass()
	rv := objc.SendIfResponds[GTBaseStreamTransportReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTBaseStreamTransportReplayer) _allocateMessageBuffer() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_allocateMessageBuffer"))
}

// AllocateMessageBuffer is an exported wrapper for the private method _allocateMessageBuffer.
func (g GTBaseStreamTransportReplayer) AllocateMessageBuffer() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_allocateMessageBuffer")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_allocateMessageBuffer"}
		return err
	}
	g._allocateMessageBuffer()
	return nil
}

// CanAllocateMessageBuffer reports whether the receiver responds to the private selector _allocateMessageBuffer.
func (g GTBaseStreamTransportReplayer) CanAllocateMessageBuffer() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_allocateMessageBuffer"))
}
func (g GTBaseStreamTransportReplayer) _clearBuffers() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_clearBuffers"))
}

// ClearBuffers is an exported wrapper for the private method _clearBuffers.
func (g GTBaseStreamTransportReplayer) ClearBuffers() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_clearBuffers")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_clearBuffers"}
		return err
	}
	g._clearBuffers()
	return nil
}

// CanClearBuffers reports whether the receiver responds to the private selector _clearBuffers.
func (g GTBaseStreamTransportReplayer) CanClearBuffers() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_clearBuffers"))
}
func (g GTBaseStreamTransportReplayer) _performReadSize(read unsafe.Pointer, size uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_performRead:size:"), read, size)
	return rv
}

// PerformReadSize is an exported wrapper for the private method _performReadSize.
func (g GTBaseStreamTransportReplayer) PerformReadSize(read unsafe.Pointer, size uint64) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_performRead:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_performRead:size:"}
		return 0, err
	}
	return g._performReadSize(read, size), nil
}

// CanPerformReadSize reports whether the receiver responds to the private selector _performRead:size:.
func (g GTBaseStreamTransportReplayer) CanPerformReadSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_performRead:size:"))
}
func (g GTBaseStreamTransportReplayer) _readSize(_read unsafe.Pointer, size uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_read:size:"), _read, size)
	return rv
}

// ReadSize is an exported wrapper for the private method _readSize.
func (g GTBaseStreamTransportReplayer) ReadSize(_read unsafe.Pointer, size uint64) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_read:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_read:size:"}
		return 0, err
	}
	return g._readSize(_read, size), nil
}

// CanReadSize reports whether the receiver responds to the private selector _read:size:.
func (g GTBaseStreamTransportReplayer) CanReadSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_read:size:"))
}
func (g GTBaseStreamTransportReplayer) _readAndAccumulate() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_readAndAccumulate"))
	return rv
}

// ReadAndAccumulate is an exported wrapper for the private method _readAndAccumulate.
func (g GTBaseStreamTransportReplayer) ReadAndAccumulate() (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_readAndAccumulate")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_readAndAccumulate"}
		return 0, err
	}
	return g._readAndAccumulate(), nil
}

// CanReadAndAccumulate reports whether the receiver responds to the private selector _readAndAccumulate.
func (g GTBaseStreamTransportReplayer) CanReadAndAccumulate() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_readAndAccumulate"))
}
func (g GTBaseStreamTransportReplayer) _relayBufferSize(buffer unsafe.Pointer, size uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_relayBuffer:size:"), buffer, size)
	return rv
}

// RelayBufferSize is an exported wrapper for the private method _relayBufferSize.
func (g GTBaseStreamTransportReplayer) RelayBufferSize(buffer unsafe.Pointer, size uint64) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_relayBuffer:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_relayBuffer:size:"}
		return 0, err
	}
	return g._relayBufferSize(buffer, size), nil
}

// CanRelayBufferSize reports whether the receiver responds to the private selector _relayBuffer:size:.
func (g GTBaseStreamTransportReplayer) CanRelayBufferSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_relayBuffer:size:"))
}
func (g GTBaseStreamTransportReplayer) _relayBufferInnerSize(inner unsafe.Pointer, size uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_relayBufferInner:size:"), inner, size)
	return rv
}

// RelayBufferInnerSize is an exported wrapper for the private method _relayBufferInnerSize.
func (g GTBaseStreamTransportReplayer) RelayBufferInnerSize(inner unsafe.Pointer, size uint64) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_relayBufferInner:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_relayBufferInner:size:"}
		return 0, err
	}
	return g._relayBufferInnerSize(inner, size), nil
}

// CanRelayBufferInnerSize reports whether the receiver responds to the private selector _relayBufferInner:size:.
func (g GTBaseStreamTransportReplayer) CanRelayBufferInnerSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_relayBufferInner:size:"))
}
func (g GTBaseStreamTransportReplayer) _syncTmuToHeaderIoBlock(header *DyTransportMessageUnpackS, block VoidHandler) int64 {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_syncTmuToHeader:ioBlock:"), header, _block1)
	return rv
}

// SyncTmuToHeaderIoBlock is an exported wrapper for the private method _syncTmuToHeaderIoBlock.
func (g GTBaseStreamTransportReplayer) SyncTmuToHeaderIoBlock(header *DyTransportMessageUnpackS, block VoidHandler) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_syncTmuToHeader:ioBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_syncTmuToHeader:ioBlock:"}
		return 0, err
	}
	return g._syncTmuToHeaderIoBlock(header, block), nil
}

// CanSyncTmuToHeaderIoBlock reports whether the receiver responds to the private selector _syncTmuToHeader:ioBlock:.
func (g GTBaseStreamTransportReplayer) CanSyncTmuToHeaderIoBlock() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_syncTmuToHeader:ioBlock:"))
}
func (g GTBaseStreamTransportReplayer) _unpackAndDispatchMessage() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_unpackAndDispatchMessage"))
}

// UnpackAndDispatchMessage is an exported wrapper for the private method _unpackAndDispatchMessage.
func (g GTBaseStreamTransportReplayer) UnpackAndDispatchMessage() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_unpackAndDispatchMessage")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_unpackAndDispatchMessage"}
		return err
	}
	g._unpackAndDispatchMessage()
	return nil
}

// CanUnpackAndDispatchMessage reports whether the receiver responds to the private selector _unpackAndDispatchMessage.
func (g GTBaseStreamTransportReplayer) CanUnpackAndDispatchMessage() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_unpackAndDispatchMessage"))
}
func (g GTBaseStreamTransportReplayer) _waitEAGAIN() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_waitEAGAIN"))
}

// WaitEAGAIN is an exported wrapper for the private method _waitEAGAIN.
func (g GTBaseStreamTransportReplayer) WaitEAGAIN() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_waitEAGAIN")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_waitEAGAIN"}
		return err
	}
	g._waitEAGAIN()
	return nil
}

// CanWaitEAGAIN reports whether the receiver responds to the private selector _waitEAGAIN.
func (g GTBaseStreamTransportReplayer) CanWaitEAGAIN() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_waitEAGAIN"))
}
func (g GTBaseStreamTransportReplayer) _writeSize(_write unsafe.Pointer, size uint64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_write:size:"), _write, size)
	return rv
}

// WriteSize is an exported wrapper for the private method _writeSize.
func (g GTBaseStreamTransportReplayer) WriteSize(_write unsafe.Pointer, size uint64) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_write:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_write:size:"}
		return 0, err
	}
	return g._writeSize(_write, size), nil
}

// CanWriteSize reports whether the receiver responds to the private selector _write:size:.
func (g GTBaseStreamTransportReplayer) CanWriteSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_write:size:"))
}
func (g GTBaseStreamTransportReplayer) _writeBuffers(buffers []objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_writeBuffers:"), objectivec.IObjectSliceToNSArray(buffers))
	return rv
}

// WriteBuffers is an exported wrapper for the private method _writeBuffers.
func (g GTBaseStreamTransportReplayer) WriteBuffers(buffers []objectivec.IObject) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_writeBuffers:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_writeBuffers:"}
		return 0, err
	}
	return g._writeBuffers(buffers), nil
}

// CanWriteBuffers reports whether the receiver responds to the private selector _writeBuffers:.
func (g GTBaseStreamTransportReplayer) CanWriteBuffers() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_writeBuffers:"))
}

// _syncTmuToHeaderIoBlockSync is a synchronous wrapper around [GTBaseStreamTransportReplayer._syncTmuToHeaderIoBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTBaseStreamTransportReplayer) _syncTmuToHeaderIoBlockSync(ctx context.Context, header *DyTransportMessageUnpackS) error {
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
