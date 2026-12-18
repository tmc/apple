// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTSharedMemoryTransportCapture] class.
var (
	_GTSharedMemoryTransportCaptureClass     GTSharedMemoryTransportCaptureClass
	_GTSharedMemoryTransportCaptureClassOnce sync.Once
)

func getGTSharedMemoryTransportCaptureClass() GTSharedMemoryTransportCaptureClass {
	_GTSharedMemoryTransportCaptureClassOnce.Do(func() {
		_GTSharedMemoryTransportCaptureClass = GTSharedMemoryTransportCaptureClass{class: objc.GetClass("GTSharedMemoryTransport_capture")}
	})
	return _GTSharedMemoryTransportCaptureClass
}

// GetGTSharedMemoryTransportCaptureClass returns the class object for GTSharedMemoryTransport_capture.
func GetGTSharedMemoryTransportCaptureClass() GTSharedMemoryTransportCaptureClass {
	return getGTSharedMemoryTransportCaptureClass()
}

type GTSharedMemoryTransportCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTSharedMemoryTransportCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTSharedMemoryTransportCaptureClass) Alloc() GTSharedMemoryTransportCapture {
	rv := objc.SendIfResponds[GTSharedMemoryTransportCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTSharedMemoryTransportCapture._accumulateMessageBytes]
//   - [GTSharedMemoryTransportCapture._calculateVMRegionMapSize]
//   - [GTSharedMemoryTransportCapture._clientConnect]
//   - [GTSharedMemoryTransportCapture._computeBytesAvailableToRead]
//   - [GTSharedMemoryTransportCapture._computeBytesAvailableToWrite]
//   - [GTSharedMemoryTransportCapture._copyFromSMSize]
//   - [GTSharedMemoryTransportCapture._copyToSMSize]
//   - [GTSharedMemoryTransportCapture._createAndRunSources]
//   - [GTSharedMemoryTransportCapture._dequeueIncomingMessages]
//   - [GTSharedMemoryTransportCapture._dequeuePacket]
//   - [GTSharedMemoryTransportCapture._getSharedMemoryNameWithSuffix]
//   - [GTSharedMemoryTransportCapture._initializeSMRegionSizeNameError]
//   - [GTSharedMemoryTransportCapture._mapSharedMemoryFileSizeError]
//   - [GTSharedMemoryTransportCapture._openSMRegionSizeNameError]
//   - [GTSharedMemoryTransportCapture._relayPacket]
//   - [GTSharedMemoryTransportCapture._serverConnect]
//   - [GTSharedMemoryTransportCapture._setupIOBuffers]
//   - [GTSharedMemoryTransportCapture._tearDownSharedMemory]
//   - [GTSharedMemoryTransportCapture._updateReaderOffset]
//   - [GTSharedMemoryTransportCapture.Deferred]
//   - [GTSharedMemoryTransportCapture.SetRelayTransport]
//   - [GTSharedMemoryTransportCapture.InitWithMode]
//   - [GTSharedMemoryTransportCapture.InitWithModeInitialMessageSerial]
//   - [GTSharedMemoryTransportCapture.SetUrl]
type GTSharedMemoryTransportCapture struct {
	GTBaseStreamTransportCapture
}

// GTSharedMemoryTransportCaptureFromID constructs a [GTSharedMemoryTransportCapture] from an objc.ID.
func GTSharedMemoryTransportCaptureFromID(id objc.ID) GTSharedMemoryTransportCapture {
	return GTSharedMemoryTransportCapture{GTBaseStreamTransportCapture: GTBaseStreamTransportCaptureFromID(id)}
}

// GTSharedMemoryTransport_captureFromID is an alias for [GTSharedMemoryTransportCaptureFromID] for cross-framework compatibility.
func GTSharedMemoryTransport_captureFromID(id objc.ID) GTSharedMemoryTransportCapture {
	return GTSharedMemoryTransportCaptureFromID(id)
}

// Ensure GTSharedMemoryTransportCapture implements IGTSharedMemoryTransportCapture.
var _ IGTSharedMemoryTransportCapture = GTSharedMemoryTransportCapture{}

// An interface definition for the [GTSharedMemoryTransportCapture] class.
//
// # Methods
//
//   - [IGTSharedMemoryTransportCapture._accumulateMessageBytes]
//   - [IGTSharedMemoryTransportCapture._calculateVMRegionMapSize]
//   - [IGTSharedMemoryTransportCapture._clientConnect]
//   - [IGTSharedMemoryTransportCapture._computeBytesAvailableToRead]
//   - [IGTSharedMemoryTransportCapture._computeBytesAvailableToWrite]
//   - [IGTSharedMemoryTransportCapture._copyFromSMSize]
//   - [IGTSharedMemoryTransportCapture._copyToSMSize]
//   - [IGTSharedMemoryTransportCapture._createAndRunSources]
//   - [IGTSharedMemoryTransportCapture._dequeueIncomingMessages]
//   - [IGTSharedMemoryTransportCapture._dequeuePacket]
//   - [IGTSharedMemoryTransportCapture._getSharedMemoryNameWithSuffix]
//   - [IGTSharedMemoryTransportCapture._initializeSMRegionSizeNameError]
//   - [IGTSharedMemoryTransportCapture._mapSharedMemoryFileSizeError]
//   - [IGTSharedMemoryTransportCapture._openSMRegionSizeNameError]
//   - [IGTSharedMemoryTransportCapture._relayPacket]
//   - [IGTSharedMemoryTransportCapture._serverConnect]
//   - [IGTSharedMemoryTransportCapture._setupIOBuffers]
//   - [IGTSharedMemoryTransportCapture._tearDownSharedMemory]
//   - [IGTSharedMemoryTransportCapture._updateReaderOffset]
//   - [IGTSharedMemoryTransportCapture.Deferred]
//   - [IGTSharedMemoryTransportCapture.SetRelayTransport]
//   - [IGTSharedMemoryTransportCapture.InitWithMode]
//   - [IGTSharedMemoryTransportCapture.InitWithModeInitialMessageSerial]
//   - [IGTSharedMemoryTransportCapture.SetUrl]
type IGTSharedMemoryTransportCapture interface {
	IGTBaseStreamTransportCapture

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
	InitWithMode(mode int32) GTSharedMemoryTransportCapture
	InitWithModeInitialMessageSerial(mode int32, serial uint32) GTSharedMemoryTransportCapture
	SetUrl(value foundation.NSURL)
}

// Init initializes the instance.
func (g GTSharedMemoryTransportCapture) Init() GTSharedMemoryTransportCapture {
	rv := objc.SendIfResponds[GTSharedMemoryTransportCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTSharedMemoryTransportCapture) Autorelease() GTSharedMemoryTransportCapture {
	rv := objc.SendIfResponds[GTSharedMemoryTransportCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTSharedMemoryTransportCapture creates a new GTSharedMemoryTransportCapture instance.
func NewGTSharedMemoryTransportCapture() GTSharedMemoryTransportCapture {
	class := getGTSharedMemoryTransportCaptureClass()
	rv := objc.SendIfResponds[GTSharedMemoryTransportCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTSharedMemoryTransportCaptureWithMode(mode int32) GTSharedMemoryTransportCapture {
	instance := getGTSharedMemoryTransportCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMode:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTSharedMemoryTransportCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMode:"), mode)
	return GTSharedMemoryTransportCaptureFromID(rv)
}

func NewGTSharedMemoryTransportCaptureWithModeInitialMessageSerial(mode int32, serial uint32) GTSharedMemoryTransportCapture {
	instance := getGTSharedMemoryTransportCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMode:initialMessageSerial:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTSharedMemoryTransportCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMode:initialMessageSerial:"), mode, serial)
	return GTSharedMemoryTransportCaptureFromID(rv)
}

func (g GTSharedMemoryTransportCapture) _accumulateMessageBytes() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_accumulateMessageBytes"))
}

// AccumulateMessageBytes is an exported wrapper for the private method _accumulateMessageBytes.
func (g GTSharedMemoryTransportCapture) AccumulateMessageBytes() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_accumulateMessageBytes")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_accumulateMessageBytes"}
		return err
	}
	g._accumulateMessageBytes()
	return nil
}

// CanAccumulateMessageBytes reports whether the receiver responds to the private selector _accumulateMessageBytes.
func (g GTSharedMemoryTransportCapture) CanAccumulateMessageBytes() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_accumulateMessageBytes"))
}
func (g GTSharedMemoryTransportCapture) _calculateVMRegionMapSize(size uint64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("_calculateVMRegionMapSize:"), size)
	return rv
}

// CalculateVMRegionMapSize is an exported wrapper for the private method _calculateVMRegionMapSize.
func (g GTSharedMemoryTransportCapture) CalculateVMRegionMapSize(size uint64) (uint64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_calculateVMRegionMapSize:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculateVMRegionMapSize:"}
		return 0, err
	}
	return g._calculateVMRegionMapSize(size), nil
}

// CanCalculateVMRegionMapSize reports whether the receiver responds to the private selector _calculateVMRegionMapSize:.
func (g GTSharedMemoryTransportCapture) CanCalculateVMRegionMapSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_calculateVMRegionMapSize:"))
}
func (g GTSharedMemoryTransportCapture) _clientConnect(connect *objc.ID) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_clientConnect:"), unsafe.Pointer(connect))
	return rv
}

// ClientConnect is an exported wrapper for the private method _clientConnect.
func (g GTSharedMemoryTransportCapture) ClientConnect(connect *objc.ID) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_clientConnect:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_clientConnect:"}
		return false, err
	}
	return g._clientConnect(connect), nil
}

// CanClientConnect reports whether the receiver responds to the private selector _clientConnect:.
func (g GTSharedMemoryTransportCapture) CanClientConnect() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_clientConnect:"))
}
func (g GTSharedMemoryTransportCapture) _computeBytesAvailableToRead() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("_computeBytesAvailableToRead"))
	return rv
}

// ComputeBytesAvailableToRead is an exported wrapper for the private method _computeBytesAvailableToRead.
func (g GTSharedMemoryTransportCapture) ComputeBytesAvailableToRead() (uint64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_computeBytesAvailableToRead")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_computeBytesAvailableToRead"}
		return 0, err
	}
	return g._computeBytesAvailableToRead(), nil
}

// CanComputeBytesAvailableToRead reports whether the receiver responds to the private selector _computeBytesAvailableToRead.
func (g GTSharedMemoryTransportCapture) CanComputeBytesAvailableToRead() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_computeBytesAvailableToRead"))
}
func (g GTSharedMemoryTransportCapture) _computeBytesAvailableToWrite() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("_computeBytesAvailableToWrite"))
	return rv
}

// ComputeBytesAvailableToWrite is an exported wrapper for the private method _computeBytesAvailableToWrite.
func (g GTSharedMemoryTransportCapture) ComputeBytesAvailableToWrite() (uint64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_computeBytesAvailableToWrite")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_computeBytesAvailableToWrite"}
		return 0, err
	}
	return g._computeBytesAvailableToWrite(), nil
}

// CanComputeBytesAvailableToWrite reports whether the receiver responds to the private selector _computeBytesAvailableToWrite.
func (g GTSharedMemoryTransportCapture) CanComputeBytesAvailableToWrite() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_computeBytesAvailableToWrite"))
}
func (g GTSharedMemoryTransportCapture) _copyFromSMSize(sm unsafe.Pointer, size uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_copyFromSM:size:"), sm, size)
}

// CopyFromSMSize is an exported wrapper for the private method _copyFromSMSize.
func (g GTSharedMemoryTransportCapture) CopyFromSMSize(sm unsafe.Pointer, size uint64) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_copyFromSM:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_copyFromSM:size:"}
		return err
	}
	g._copyFromSMSize(sm, size)
	return nil
}

// CanCopyFromSMSize reports whether the receiver responds to the private selector _copyFromSM:size:.
func (g GTSharedMemoryTransportCapture) CanCopyFromSMSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_copyFromSM:size:"))
}
func (g GTSharedMemoryTransportCapture) _copyToSMSize(sm unsafe.Pointer, size int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_copyToSM:size:"), sm, size)
}

// CopyToSMSize is an exported wrapper for the private method _copyToSMSize.
func (g GTSharedMemoryTransportCapture) CopyToSMSize(sm unsafe.Pointer, size int64) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_copyToSM:size:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_copyToSM:size:"}
		return err
	}
	g._copyToSMSize(sm, size)
	return nil
}

// CanCopyToSMSize reports whether the receiver responds to the private selector _copyToSM:size:.
func (g GTSharedMemoryTransportCapture) CanCopyToSMSize() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_copyToSM:size:"))
}
func (g GTSharedMemoryTransportCapture) _createAndRunSources(sources *objc.ID) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_createAndRunSources:"), unsafe.Pointer(sources))
	return rv
}

// CreateAndRunSources is an exported wrapper for the private method _createAndRunSources.
func (g GTSharedMemoryTransportCapture) CreateAndRunSources(sources *objc.ID) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_createAndRunSources:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createAndRunSources:"}
		return false, err
	}
	return g._createAndRunSources(sources), nil
}

// CanCreateAndRunSources reports whether the receiver responds to the private selector _createAndRunSources:.
func (g GTSharedMemoryTransportCapture) CanCreateAndRunSources() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_createAndRunSources:"))
}
func (g GTSharedMemoryTransportCapture) _dequeueIncomingMessages() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_dequeueIncomingMessages"))
}

// DequeueIncomingMessages is an exported wrapper for the private method _dequeueIncomingMessages.
func (g GTSharedMemoryTransportCapture) DequeueIncomingMessages() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_dequeueIncomingMessages")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dequeueIncomingMessages"}
		return err
	}
	g._dequeueIncomingMessages()
	return nil
}

// CanDequeueIncomingMessages reports whether the receiver responds to the private selector _dequeueIncomingMessages.
func (g GTSharedMemoryTransportCapture) CanDequeueIncomingMessages() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_dequeueIncomingMessages"))
}
func (g GTSharedMemoryTransportCapture) _dequeuePacket() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_dequeuePacket"))
}

// DequeuePacket is an exported wrapper for the private method _dequeuePacket.
func (g GTSharedMemoryTransportCapture) DequeuePacket() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_dequeuePacket")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dequeuePacket"}
		return err
	}
	g._dequeuePacket()
	return nil
}

// CanDequeuePacket reports whether the receiver responds to the private selector _dequeuePacket.
func (g GTSharedMemoryTransportCapture) CanDequeuePacket() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_dequeuePacket"))
}
func (g GTSharedMemoryTransportCapture) _getSharedMemoryNameWithSuffix(suffix objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_getSharedMemoryNameWithSuffix:"), suffix)
	return objectivec.Object{ID: rv}
}

// GetSharedMemoryNameWithSuffix is an exported wrapper for the private method _getSharedMemoryNameWithSuffix.
func (g GTSharedMemoryTransportCapture) GetSharedMemoryNameWithSuffix(suffix objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_getSharedMemoryNameWithSuffix:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getSharedMemoryNameWithSuffix:"}
		return nil, err
	}
	return g._getSharedMemoryNameWithSuffix(suffix), nil
}

// CanGetSharedMemoryNameWithSuffix reports whether the receiver responds to the private selector _getSharedMemoryNameWithSuffix:.
func (g GTSharedMemoryTransportCapture) CanGetSharedMemoryNameWithSuffix() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_getSharedMemoryNameWithSuffix:"))
}
func (g GTSharedMemoryTransportCapture) _initializeSMRegionSizeNameError(sMRegion SmRegionHeaderRef, size uint64, name string) (bool, error) {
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
func (g GTSharedMemoryTransportCapture) InitializeSMRegionSizeNameError(sMRegion SmRegionHeaderRef, size uint64, name string) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_initializeSMRegion:size:name:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initializeSMRegion:size:name:error:"}
		return false, err
	}
	return g._initializeSMRegionSizeNameError(sMRegion, size, name)
}

// CanInitializeSMRegionSizeNameError reports whether the receiver responds to the private selector _initializeSMRegion:size:name:error:.
func (g GTSharedMemoryTransportCapture) CanInitializeSMRegionSizeNameError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_initializeSMRegion:size:name:error:"))
}
func (g GTSharedMemoryTransportCapture) _mapSharedMemoryFileSizeError(file int32, size uint64) (unsafe.Pointer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("_mapSharedMemoryFile:size:error:"), file, size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// MapSharedMemoryFileSizeError is an exported wrapper for the private method _mapSharedMemoryFileSizeError.
func (g GTSharedMemoryTransportCapture) MapSharedMemoryFileSizeError(file int32, size uint64) (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_mapSharedMemoryFile:size:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_mapSharedMemoryFile:size:error:"}
		return nil, err
	}
	return g._mapSharedMemoryFileSizeError(file, size)
}

// CanMapSharedMemoryFileSizeError reports whether the receiver responds to the private selector _mapSharedMemoryFile:size:error:.
func (g GTSharedMemoryTransportCapture) CanMapSharedMemoryFileSizeError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_mapSharedMemoryFile:size:error:"))
}
func (g GTSharedMemoryTransportCapture) _openSMRegionSizeNameError(sMRegion SmRegionHeaderRef, size uint64, name string) (bool, error) {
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
func (g GTSharedMemoryTransportCapture) OpenSMRegionSizeNameError(sMRegion SmRegionHeaderRef, size uint64, name string) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_openSMRegion:size:name:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_openSMRegion:size:name:error:"}
		return false, err
	}
	return g._openSMRegionSizeNameError(sMRegion, size, name)
}

// CanOpenSMRegionSizeNameError reports whether the receiver responds to the private selector _openSMRegion:size:name:error:.
func (g GTSharedMemoryTransportCapture) CanOpenSMRegionSizeNameError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_openSMRegion:size:name:error:"))
}
func (g GTSharedMemoryTransportCapture) _relayPacket() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_relayPacket"))
}

// RelayPacket is an exported wrapper for the private method _relayPacket.
func (g GTSharedMemoryTransportCapture) RelayPacket() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_relayPacket")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_relayPacket"}
		return err
	}
	g._relayPacket()
	return nil
}

// CanRelayPacket reports whether the receiver responds to the private selector _relayPacket.
func (g GTSharedMemoryTransportCapture) CanRelayPacket() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_relayPacket"))
}
func (g GTSharedMemoryTransportCapture) _serverConnect(connect *objc.ID) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_serverConnect:"), unsafe.Pointer(connect))
	return rv
}

// ServerConnect is an exported wrapper for the private method _serverConnect.
func (g GTSharedMemoryTransportCapture) ServerConnect(connect *objc.ID) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_serverConnect:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_serverConnect:"}
		return false, err
	}
	return g._serverConnect(connect), nil
}

// CanServerConnect reports whether the receiver responds to the private selector _serverConnect:.
func (g GTSharedMemoryTransportCapture) CanServerConnect() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_serverConnect:"))
}
func (g GTSharedMemoryTransportCapture) _setupIOBuffers() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_setupIOBuffers"))
}

// SetupIOBuffers is an exported wrapper for the private method _setupIOBuffers.
func (g GTSharedMemoryTransportCapture) SetupIOBuffers() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_setupIOBuffers")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupIOBuffers"}
		return err
	}
	g._setupIOBuffers()
	return nil
}

// CanSetupIOBuffers reports whether the receiver responds to the private selector _setupIOBuffers.
func (g GTSharedMemoryTransportCapture) CanSetupIOBuffers() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_setupIOBuffers"))
}
func (g GTSharedMemoryTransportCapture) _tearDownSharedMemory() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_tearDownSharedMemory"))
}

// TearDownSharedMemory is an exported wrapper for the private method _tearDownSharedMemory.
func (g GTSharedMemoryTransportCapture) TearDownSharedMemory() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_tearDownSharedMemory")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_tearDownSharedMemory"}
		return err
	}
	g._tearDownSharedMemory()
	return nil
}

// CanTearDownSharedMemory reports whether the receiver responds to the private selector _tearDownSharedMemory.
func (g GTSharedMemoryTransportCapture) CanTearDownSharedMemory() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_tearDownSharedMemory"))
}
func (g GTSharedMemoryTransportCapture) _updateReaderOffset(offset uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_updateReaderOffset:"), offset)
}

// UpdateReaderOffset is an exported wrapper for the private method _updateReaderOffset.
func (g GTSharedMemoryTransportCapture) UpdateReaderOffset(offset uint64) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_updateReaderOffset:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateReaderOffset:"}
		return err
	}
	g._updateReaderOffset(offset)
	return nil
}

// CanUpdateReaderOffset reports whether the receiver responds to the private selector _updateReaderOffset:.
func (g GTSharedMemoryTransportCapture) CanUpdateReaderOffset() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_updateReaderOffset:"))
}
func (g GTSharedMemoryTransportCapture) SetRelayTransport(transport objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRelayTransport:"), transport)
}
func (g GTSharedMemoryTransportCapture) InitWithMode(mode int32) GTSharedMemoryTransportCapture {
	rv := objc.SendIfResponds[GTSharedMemoryTransportCapture](g.ID, objc.Sel("initWithMode:"), mode)
	return rv
}
func (g GTSharedMemoryTransportCapture) InitWithModeInitialMessageSerial(mode int32, serial uint32) GTSharedMemoryTransportCapture {
	rv := objc.SendIfResponds[GTSharedMemoryTransportCapture](g.ID, objc.Sel("initWithMode:initialMessageSerial:"), mode, serial)
	return rv
}

func (g GTSharedMemoryTransportCapture) Deferred() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("deferred"))
	return rv
}

// SetUrl sets the url property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/GPUToolsCapture/GTSharedMemoryTransport_capture/url
func (g GTSharedMemoryTransportCapture) SetUrl(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUrl:"), value)
}
