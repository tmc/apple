// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTSharedMemoryTransportReplayer] class.
var (
	_GTSharedMemoryTransportReplayerClass     GTSharedMemoryTransportReplayerClass
	_GTSharedMemoryTransportReplayerClassOnce sync.Once
)

func getGTSharedMemoryTransportReplayerClass() GTSharedMemoryTransportReplayerClass {
	_GTSharedMemoryTransportReplayerClassOnce.Do(func() {
		_GTSharedMemoryTransportReplayerClass = GTSharedMemoryTransportReplayerClass{class: objc.GetClass("GTSharedMemoryTransport_replayer")}
	})
	return _GTSharedMemoryTransportReplayerClass
}

// GetGTSharedMemoryTransportReplayerClass returns the class object for GTSharedMemoryTransport_replayer.
func GetGTSharedMemoryTransportReplayerClass() GTSharedMemoryTransportReplayerClass {
	return getGTSharedMemoryTransportReplayerClass()
}

type GTSharedMemoryTransportReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTSharedMemoryTransportReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTSharedMemoryTransportReplayerClass) Alloc() GTSharedMemoryTransportReplayer {
	rv := objc.SendIfResponds[GTSharedMemoryTransportReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTSharedMemoryTransportReplayer._accumulateMessageBytes]
//   - [GTSharedMemoryTransportReplayer._calculateVMRegionMapSize]
//   - [GTSharedMemoryTransportReplayer._clientConnect]
//   - [GTSharedMemoryTransportReplayer._computeBytesAvailableToRead]
//   - [GTSharedMemoryTransportReplayer._computeBytesAvailableToWrite]
//   - [GTSharedMemoryTransportReplayer._copyFromSMSize]
//   - [GTSharedMemoryTransportReplayer._copyToSMSize]
//   - [GTSharedMemoryTransportReplayer._createAndRunSources]
//   - [GTSharedMemoryTransportReplayer._dequeueIncomingMessages]
//   - [GTSharedMemoryTransportReplayer._dequeuePacket]
//   - [GTSharedMemoryTransportReplayer._getSharedMemoryNameWithSuffix]
//   - [GTSharedMemoryTransportReplayer._initializeSMRegionSizeNameError]
//   - [GTSharedMemoryTransportReplayer._mapSharedMemoryFileSizeError]
//   - [GTSharedMemoryTransportReplayer._openSMRegionSizeNameError]
//   - [GTSharedMemoryTransportReplayer._relayPacket]
//   - [GTSharedMemoryTransportReplayer._serverConnect]
//   - [GTSharedMemoryTransportReplayer._setupIOBuffers]
//   - [GTSharedMemoryTransportReplayer._tearDownSharedMemory]
//   - [GTSharedMemoryTransportReplayer._updateReaderOffset]
//   - [GTSharedMemoryTransportReplayer.Deferred]
//   - [GTSharedMemoryTransportReplayer.SetRelayTransport]
//   - [GTSharedMemoryTransportReplayer.InitWithMode]
//   - [GTSharedMemoryTransportReplayer.InitWithModeInitialMessageSerial]
//   - [GTSharedMemoryTransportReplayer.SetUrl]
type GTSharedMemoryTransportReplayer struct {
	GTBaseStreamTransportReplayer
}

// GTSharedMemoryTransportReplayerFromID constructs a [GTSharedMemoryTransportReplayer] from an objc.ID.
func GTSharedMemoryTransportReplayerFromID(id objc.ID) GTSharedMemoryTransportReplayer {
	return GTSharedMemoryTransportReplayer{GTBaseStreamTransportReplayer: GTBaseStreamTransportReplayerFromID(id)}
}

// GTSharedMemoryTransport_replayerFromID is an alias for [GTSharedMemoryTransportReplayerFromID] for cross-framework compatibility.
func GTSharedMemoryTransport_replayerFromID(id objc.ID) GTSharedMemoryTransportReplayer {
	return GTSharedMemoryTransportReplayerFromID(id)
}

// Ensure GTSharedMemoryTransportReplayer implements IGTSharedMemoryTransportReplayer.
var _ IGTSharedMemoryTransportReplayer = GTSharedMemoryTransportReplayer{}

// An interface definition for the [GTSharedMemoryTransportReplayer] class.
//
// # Methods
//
//   - [IGTSharedMemoryTransportReplayer._accumulateMessageBytes]
//   - [IGTSharedMemoryTransportReplayer._calculateVMRegionMapSize]
//   - [IGTSharedMemoryTransportReplayer._clientConnect]
//   - [IGTSharedMemoryTransportReplayer._computeBytesAvailableToRead]
//   - [IGTSharedMemoryTransportReplayer._computeBytesAvailableToWrite]
//   - [IGTSharedMemoryTransportReplayer._copyFromSMSize]
//   - [IGTSharedMemoryTransportReplayer._copyToSMSize]
//   - [IGTSharedMemoryTransportReplayer._createAndRunSources]
//   - [IGTSharedMemoryTransportReplayer._dequeueIncomingMessages]
//   - [IGTSharedMemoryTransportReplayer._dequeuePacket]
//   - [IGTSharedMemoryTransportReplayer._getSharedMemoryNameWithSuffix]
//   - [IGTSharedMemoryTransportReplayer._initializeSMRegionSizeNameError]
//   - [IGTSharedMemoryTransportReplayer._mapSharedMemoryFileSizeError]
//   - [IGTSharedMemoryTransportReplayer._openSMRegionSizeNameError]
//   - [IGTSharedMemoryTransportReplayer._relayPacket]
//   - [IGTSharedMemoryTransportReplayer._serverConnect]
//   - [IGTSharedMemoryTransportReplayer._setupIOBuffers]
//   - [IGTSharedMemoryTransportReplayer._tearDownSharedMemory]
//   - [IGTSharedMemoryTransportReplayer._updateReaderOffset]
//   - [IGTSharedMemoryTransportReplayer.Deferred]
//   - [IGTSharedMemoryTransportReplayer.SetRelayTransport]
//   - [IGTSharedMemoryTransportReplayer.InitWithMode]
//   - [IGTSharedMemoryTransportReplayer.InitWithModeInitialMessageSerial]
//   - [IGTSharedMemoryTransportReplayer.SetUrl]
type IGTSharedMemoryTransportReplayer interface {
	IGTBaseStreamTransportReplayer

	// Topic: Methods

	_accumulateMessageBytes()
	_calculateVMRegionMapSize(size uint64) uint64
	_clientConnect(connect *objc.ID) bool
	_computeBytesAvailableToRead() uint64
	_computeBytesAvailableToWrite() uint64
	_copyFromSMSize(sm unsafe.Pointer, size uint64)
	_copyToSMSize(sm unsafe.Pointer, size int64)
	_createAndRunSources(sources *objc.ID) bool
	_dequeueIncomingMessages()
	_dequeuePacket()
	_getSharedMemoryNameWithSuffix(suffix objectivec.IObject) objectivec.IObject
	_initializeSMRegionSizeNameError(sMRegion SmRegionHeaderRef, size uint64, name string) (bool, error)
	_mapSharedMemoryFileSizeError(file int32, size uint64) (unsafe.Pointer, error)
	_openSMRegionSizeNameError(sMRegion SmRegionHeaderRef, size uint64, name string) (bool, error)
	_relayPacket()
	_serverConnect(connect *objc.ID) bool
	_setupIOBuffers()
	_tearDownSharedMemory()
	_updateReaderOffset(offset uint64)
	Deferred() bool
	SetRelayTransport(transport objectivec.IObject)
	InitWithMode(mode int32) GTSharedMemoryTransportReplayer
	InitWithModeInitialMessageSerial(mode int32, serial uint32) GTSharedMemoryTransportReplayer
	SetUrl(value foundation.NSURL)
}

// Init initializes the instance.
func (g GTSharedMemoryTransportReplayer) Init() GTSharedMemoryTransportReplayer {
	rv := objc.SendIfResponds[GTSharedMemoryTransportReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTSharedMemoryTransportReplayer) Autorelease() GTSharedMemoryTransportReplayer {
	rv := objc.SendIfResponds[GTSharedMemoryTransportReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTSharedMemoryTransportReplayer creates a new GTSharedMemoryTransportReplayer instance.
func NewGTSharedMemoryTransportReplayer() GTSharedMemoryTransportReplayer {
	class := getGTSharedMemoryTransportReplayerClass()
	rv := objc.SendIfResponds[GTSharedMemoryTransportReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTSharedMemoryTransportReplayerWithMode(mode int32) GTSharedMemoryTransportReplayer {
	instance := getGTSharedMemoryTransportReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMode:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTSharedMemoryTransportReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMode:"), mode)
	return GTSharedMemoryTransportReplayerFromID(rv)
}

func NewGTSharedMemoryTransportReplayerWithModeInitialMessageSerial(mode int32, serial uint32) GTSharedMemoryTransportReplayer {
	instance := getGTSharedMemoryTransportReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMode:initialMessageSerial:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTSharedMemoryTransportReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMode:initialMessageSerial:"), mode, serial)
	return GTSharedMemoryTransportReplayerFromID(rv)
}

func (g GTSharedMemoryTransportReplayer) _accumulateMessageBytes() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_accumulateMessageBytes"))
}

// AccumulateMessageBytes is an exported wrapper for the private method _accumulateMessageBytes.
func (g GTSharedMemoryTransportReplayer) AccumulateMessageBytes() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_accumulateMessageBytes")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_accumulateMessageBytes"}
		return err
	}
	g._accumulateMessageBytes()
	return nil
}

// CanAccumulateMessageBytes reports whether the receiver responds to the private selector _accumulateMessageBytes.
func (g GTSharedMemoryTransportReplayer) CanAccumulateMessageBytes() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_accumulateMessageBytes"))
}
func (g GTSharedMemoryTransportReplayer) _calculateVMRegionMapSize(size uint64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("_calculateVMRegionMapSize:"), size)
	return rv
}

// CalculateVMRegionMapSize is an exported wrapper for the private method _calculateVMRegionMapSize.
func (g GTSharedMemoryTransportReplayer) CalculateVMRegionMapSize(size uint64) (uint64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_calculateVMRegionMapSize:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculateVMRegionMapSize:"}
		return 0, err
	}
	return g._calculateVMRegionMapSize(size), nil
}

// CanCalculateVMRegionMapSize reports whether the receiver responds to the private selector _calculateVMRegionMapSize:.
func (g GTSharedMemoryTransportReplayer) CanCalculateVMRegionMapSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_calculateVMRegionMapSize:"))
}
func (g GTSharedMemoryTransportReplayer) _clientConnect(connect *objc.ID) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_clientConnect:"), unsafe.Pointer(connect))
	return rv
}

// ClientConnect is an exported wrapper for the private method _clientConnect.
func (g GTSharedMemoryTransportReplayer) ClientConnect(connect *objc.ID) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_clientConnect:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_clientConnect:"}
		return false, err
	}
	return g._clientConnect(connect), nil
}

// CanClientConnect reports whether the receiver responds to the private selector _clientConnect:.
func (g GTSharedMemoryTransportReplayer) CanClientConnect() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_clientConnect:"))
}
func (g GTSharedMemoryTransportReplayer) _computeBytesAvailableToRead() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("_computeBytesAvailableToRead"))
	return rv
}

// ComputeBytesAvailableToRead is an exported wrapper for the private method _computeBytesAvailableToRead.
func (g GTSharedMemoryTransportReplayer) ComputeBytesAvailableToRead() (uint64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_computeBytesAvailableToRead")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_computeBytesAvailableToRead"}
		return 0, err
	}
	return g._computeBytesAvailableToRead(), nil
}

// CanComputeBytesAvailableToRead reports whether the receiver responds to the private selector _computeBytesAvailableToRead.
func (g GTSharedMemoryTransportReplayer) CanComputeBytesAvailableToRead() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_computeBytesAvailableToRead"))
}
func (g GTSharedMemoryTransportReplayer) _computeBytesAvailableToWrite() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("_computeBytesAvailableToWrite"))
	return rv
}

// ComputeBytesAvailableToWrite is an exported wrapper for the private method _computeBytesAvailableToWrite.
func (g GTSharedMemoryTransportReplayer) ComputeBytesAvailableToWrite() (uint64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_computeBytesAvailableToWrite")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_computeBytesAvailableToWrite"}
		return 0, err
	}
	return g._computeBytesAvailableToWrite(), nil
}

// CanComputeBytesAvailableToWrite reports whether the receiver responds to the private selector _computeBytesAvailableToWrite.
func (g GTSharedMemoryTransportReplayer) CanComputeBytesAvailableToWrite() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_computeBytesAvailableToWrite"))
}
func (g GTSharedMemoryTransportReplayer) _copyFromSMSize(sm unsafe.Pointer, size uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_copyFromSM:size:"), sm, size)
}

// CopyFromSMSize is an exported wrapper for the private method _copyFromSMSize.
func (g GTSharedMemoryTransportReplayer) CopyFromSMSize(sm unsafe.Pointer, size uint64) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_copyFromSM:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_copyFromSM:size:"}
		return err
	}
	g._copyFromSMSize(sm, size)
	return nil
}

// CanCopyFromSMSize reports whether the receiver responds to the private selector _copyFromSM:size:.
func (g GTSharedMemoryTransportReplayer) CanCopyFromSMSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_copyFromSM:size:"))
}
func (g GTSharedMemoryTransportReplayer) _copyToSMSize(sm unsafe.Pointer, size int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_copyToSM:size:"), sm, size)
}

// CopyToSMSize is an exported wrapper for the private method _copyToSMSize.
func (g GTSharedMemoryTransportReplayer) CopyToSMSize(sm unsafe.Pointer, size int64) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_copyToSM:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_copyToSM:size:"}
		return err
	}
	g._copyToSMSize(sm, size)
	return nil
}

// CanCopyToSMSize reports whether the receiver responds to the private selector _copyToSM:size:.
func (g GTSharedMemoryTransportReplayer) CanCopyToSMSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_copyToSM:size:"))
}
func (g GTSharedMemoryTransportReplayer) _createAndRunSources(sources *objc.ID) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_createAndRunSources:"), unsafe.Pointer(sources))
	return rv
}

// CreateAndRunSources is an exported wrapper for the private method _createAndRunSources.
func (g GTSharedMemoryTransportReplayer) CreateAndRunSources(sources *objc.ID) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_createAndRunSources:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createAndRunSources:"}
		return false, err
	}
	return g._createAndRunSources(sources), nil
}

// CanCreateAndRunSources reports whether the receiver responds to the private selector _createAndRunSources:.
func (g GTSharedMemoryTransportReplayer) CanCreateAndRunSources() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_createAndRunSources:"))
}
func (g GTSharedMemoryTransportReplayer) _dequeueIncomingMessages() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_dequeueIncomingMessages"))
}

// DequeueIncomingMessages is an exported wrapper for the private method _dequeueIncomingMessages.
func (g GTSharedMemoryTransportReplayer) DequeueIncomingMessages() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_dequeueIncomingMessages")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dequeueIncomingMessages"}
		return err
	}
	g._dequeueIncomingMessages()
	return nil
}

// CanDequeueIncomingMessages reports whether the receiver responds to the private selector _dequeueIncomingMessages.
func (g GTSharedMemoryTransportReplayer) CanDequeueIncomingMessages() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_dequeueIncomingMessages"))
}
func (g GTSharedMemoryTransportReplayer) _dequeuePacket() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_dequeuePacket"))
}

// DequeuePacket is an exported wrapper for the private method _dequeuePacket.
func (g GTSharedMemoryTransportReplayer) DequeuePacket() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_dequeuePacket")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dequeuePacket"}
		return err
	}
	g._dequeuePacket()
	return nil
}

// CanDequeuePacket reports whether the receiver responds to the private selector _dequeuePacket.
func (g GTSharedMemoryTransportReplayer) CanDequeuePacket() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_dequeuePacket"))
}
func (g GTSharedMemoryTransportReplayer) _getSharedMemoryNameWithSuffix(suffix objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_getSharedMemoryNameWithSuffix:"), suffix)
	return objectivec.Object{ID: rv}
}

// GetSharedMemoryNameWithSuffix is an exported wrapper for the private method _getSharedMemoryNameWithSuffix.
func (g GTSharedMemoryTransportReplayer) GetSharedMemoryNameWithSuffix(suffix objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_getSharedMemoryNameWithSuffix:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getSharedMemoryNameWithSuffix:"}
		return nil, err
	}
	return g._getSharedMemoryNameWithSuffix(suffix), nil
}

// CanGetSharedMemoryNameWithSuffix reports whether the receiver responds to the private selector _getSharedMemoryNameWithSuffix:.
func (g GTSharedMemoryTransportReplayer) CanGetSharedMemoryNameWithSuffix() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_getSharedMemoryNameWithSuffix:"))
}
func (g GTSharedMemoryTransportReplayer) _initializeSMRegionSizeNameError(sMRegion SmRegionHeaderRef, size uint64, name string) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_initializeSMRegion:size:name:error:"), sMRegion, size, unsafe.Pointer(unsafe.StringData(name+"\x00")), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_initializeSMRegion:size:name:error: returned NO with nil NSError")
	}
	return rv, nil

}

// InitializeSMRegionSizeNameError is an exported wrapper for the private method _initializeSMRegionSizeNameError.
func (g GTSharedMemoryTransportReplayer) InitializeSMRegionSizeNameError(sMRegion SmRegionHeaderRef, size uint64, name string) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_initializeSMRegion:size:name:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initializeSMRegion:size:name:error:"}
		return false, err
	}
	return g._initializeSMRegionSizeNameError(sMRegion, size, name)
}

// CanInitializeSMRegionSizeNameError reports whether the receiver responds to the private selector _initializeSMRegion:size:name:error:.
func (g GTSharedMemoryTransportReplayer) CanInitializeSMRegionSizeNameError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_initializeSMRegion:size:name:error:"))
}
func (g GTSharedMemoryTransportReplayer) _mapSharedMemoryFileSizeError(file int32, size uint64) (unsafe.Pointer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("_mapSharedMemoryFile:size:error:"), file, size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// MapSharedMemoryFileSizeError is an exported wrapper for the private method _mapSharedMemoryFileSizeError.
func (g GTSharedMemoryTransportReplayer) MapSharedMemoryFileSizeError(file int32, size uint64) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_mapSharedMemoryFile:size:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_mapSharedMemoryFile:size:error:"}
		return nil, err
	}
	return g._mapSharedMemoryFileSizeError(file, size)
}

// CanMapSharedMemoryFileSizeError reports whether the receiver responds to the private selector _mapSharedMemoryFile:size:error:.
func (g GTSharedMemoryTransportReplayer) CanMapSharedMemoryFileSizeError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_mapSharedMemoryFile:size:error:"))
}
func (g GTSharedMemoryTransportReplayer) _openSMRegionSizeNameError(sMRegion SmRegionHeaderRef, size uint64, name string) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_openSMRegion:size:name:error:"), sMRegion, size, unsafe.Pointer(unsafe.StringData(name+"\x00")), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_openSMRegion:size:name:error: returned NO with nil NSError")
	}
	return rv, nil

}

// OpenSMRegionSizeNameError is an exported wrapper for the private method _openSMRegionSizeNameError.
func (g GTSharedMemoryTransportReplayer) OpenSMRegionSizeNameError(sMRegion SmRegionHeaderRef, size uint64, name string) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_openSMRegion:size:name:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_openSMRegion:size:name:error:"}
		return false, err
	}
	return g._openSMRegionSizeNameError(sMRegion, size, name)
}

// CanOpenSMRegionSizeNameError reports whether the receiver responds to the private selector _openSMRegion:size:name:error:.
func (g GTSharedMemoryTransportReplayer) CanOpenSMRegionSizeNameError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_openSMRegion:size:name:error:"))
}
func (g GTSharedMemoryTransportReplayer) _relayPacket() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_relayPacket"))
}

// RelayPacket is an exported wrapper for the private method _relayPacket.
func (g GTSharedMemoryTransportReplayer) RelayPacket() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_relayPacket")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_relayPacket"}
		return err
	}
	g._relayPacket()
	return nil
}

// CanRelayPacket reports whether the receiver responds to the private selector _relayPacket.
func (g GTSharedMemoryTransportReplayer) CanRelayPacket() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_relayPacket"))
}
func (g GTSharedMemoryTransportReplayer) _serverConnect(connect *objc.ID) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_serverConnect:"), unsafe.Pointer(connect))
	return rv
}

// ServerConnect is an exported wrapper for the private method _serverConnect.
func (g GTSharedMemoryTransportReplayer) ServerConnect(connect *objc.ID) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_serverConnect:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_serverConnect:"}
		return false, err
	}
	return g._serverConnect(connect), nil
}

// CanServerConnect reports whether the receiver responds to the private selector _serverConnect:.
func (g GTSharedMemoryTransportReplayer) CanServerConnect() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_serverConnect:"))
}
func (g GTSharedMemoryTransportReplayer) _setupIOBuffers() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_setupIOBuffers"))
}

// SetupIOBuffers is an exported wrapper for the private method _setupIOBuffers.
func (g GTSharedMemoryTransportReplayer) SetupIOBuffers() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_setupIOBuffers")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupIOBuffers"}
		return err
	}
	g._setupIOBuffers()
	return nil
}

// CanSetupIOBuffers reports whether the receiver responds to the private selector _setupIOBuffers.
func (g GTSharedMemoryTransportReplayer) CanSetupIOBuffers() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_setupIOBuffers"))
}
func (g GTSharedMemoryTransportReplayer) _tearDownSharedMemory() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_tearDownSharedMemory"))
}

// TearDownSharedMemory is an exported wrapper for the private method _tearDownSharedMemory.
func (g GTSharedMemoryTransportReplayer) TearDownSharedMemory() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_tearDownSharedMemory")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_tearDownSharedMemory"}
		return err
	}
	g._tearDownSharedMemory()
	return nil
}

// CanTearDownSharedMemory reports whether the receiver responds to the private selector _tearDownSharedMemory.
func (g GTSharedMemoryTransportReplayer) CanTearDownSharedMemory() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_tearDownSharedMemory"))
}
func (g GTSharedMemoryTransportReplayer) _updateReaderOffset(offset uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_updateReaderOffset:"), offset)
}

// UpdateReaderOffset is an exported wrapper for the private method _updateReaderOffset.
func (g GTSharedMemoryTransportReplayer) UpdateReaderOffset(offset uint64) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_updateReaderOffset:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateReaderOffset:"}
		return err
	}
	g._updateReaderOffset(offset)
	return nil
}

// CanUpdateReaderOffset reports whether the receiver responds to the private selector _updateReaderOffset:.
func (g GTSharedMemoryTransportReplayer) CanUpdateReaderOffset() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_updateReaderOffset:"))
}
func (g GTSharedMemoryTransportReplayer) SetRelayTransport(transport objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRelayTransport:"), transport)
}
func (g GTSharedMemoryTransportReplayer) InitWithMode(mode int32) GTSharedMemoryTransportReplayer {
	rv := objc.SendIfResponds[GTSharedMemoryTransportReplayer](g.ID, objc.Sel("initWithMode:"), mode)
	return rv
}
func (g GTSharedMemoryTransportReplayer) InitWithModeInitialMessageSerial(mode int32, serial uint32) GTSharedMemoryTransportReplayer {
	rv := objc.SendIfResponds[GTSharedMemoryTransportReplayer](g.ID, objc.Sel("initWithMode:initialMessageSerial:"), mode, serial)
	return rv
}

func (g GTSharedMemoryTransportReplayer) Deferred() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("deferred"))
	return rv
}

// SetUrl sets the url property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/GPUToolsReplay/GTSharedMemoryTransport_replayer/url
func (g GTSharedMemoryTransportReplayer) SetUrl(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUrl:"), value)
}
