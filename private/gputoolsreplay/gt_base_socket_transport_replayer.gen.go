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

// The class instance for the [GTBaseSocketTransportReplayer] class.
var (
	_GTBaseSocketTransportReplayerClass     GTBaseSocketTransportReplayerClass
	_GTBaseSocketTransportReplayerClassOnce sync.Once
)

func getGTBaseSocketTransportReplayerClass() GTBaseSocketTransportReplayerClass {
	_GTBaseSocketTransportReplayerClassOnce.Do(func() {
		_GTBaseSocketTransportReplayerClass = GTBaseSocketTransportReplayerClass{class: objc.GetClass("GTBaseSocketTransport_replayer")}
	})
	return _GTBaseSocketTransportReplayerClass
}

// GetGTBaseSocketTransportReplayerClass returns the class object for GTBaseSocketTransport_replayer.
func GetGTBaseSocketTransportReplayerClass() GTBaseSocketTransportReplayerClass {
	return getGTBaseSocketTransportReplayerClass()
}

type GTBaseSocketTransportReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTBaseSocketTransportReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTBaseSocketTransportReplayerClass) Alloc() GTBaseSocketTransportReplayer {
	rv := objc.SendIfResponds[GTBaseSocketTransportReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTBaseSocketTransportReplayer._destroySharedMemoryTransport]
//   - [GTBaseSocketTransportReplayer._readAndAccumulateLoop]
//   - [GTBaseSocketTransportReplayer.CloseSocketDescriptor]
//   - [GTBaseSocketTransportReplayer.CreateNewSharedMemoryTransport]
//   - [GTBaseSocketTransportReplayer.CreateNewSharedMemoryTransportWithURL]
//   - [GTBaseSocketTransportReplayer.DestroySharedMemoryTransport]
//   - [GTBaseSocketTransportReplayer.RelayMessageOverSharedMemoryTransportError]
//   - [GTBaseSocketTransportReplayer.RunWithSocket]
//   - [GTBaseSocketTransportReplayer.ScheduleReadOnWritableSocket]
//   - [GTBaseSocketTransportReplayer.SmTransport]
type GTBaseSocketTransportReplayer struct {
	GTBaseStreamTransportReplayer
}

// GTBaseSocketTransportReplayerFromID constructs a [GTBaseSocketTransportReplayer] from an objc.ID.
func GTBaseSocketTransportReplayerFromID(id objc.ID) GTBaseSocketTransportReplayer {
	return GTBaseSocketTransportReplayer{GTBaseStreamTransportReplayer: GTBaseStreamTransportReplayerFromID(id)}
}

// GTBaseSocketTransport_replayerFromID is an alias for [GTBaseSocketTransportReplayerFromID] for cross-framework compatibility.
func GTBaseSocketTransport_replayerFromID(id objc.ID) GTBaseSocketTransportReplayer {
	return GTBaseSocketTransportReplayerFromID(id)
}

// Ensure GTBaseSocketTransportReplayer implements IGTBaseSocketTransportReplayer.
var _ IGTBaseSocketTransportReplayer = GTBaseSocketTransportReplayer{}

// An interface definition for the [GTBaseSocketTransportReplayer] class.
//
// # Methods
//
//   - [IGTBaseSocketTransportReplayer._destroySharedMemoryTransport]
//   - [IGTBaseSocketTransportReplayer._readAndAccumulateLoop]
//   - [IGTBaseSocketTransportReplayer.CloseSocketDescriptor]
//   - [IGTBaseSocketTransportReplayer.CreateNewSharedMemoryTransport]
//   - [IGTBaseSocketTransportReplayer.CreateNewSharedMemoryTransportWithURL]
//   - [IGTBaseSocketTransportReplayer.DestroySharedMemoryTransport]
//   - [IGTBaseSocketTransportReplayer.RelayMessageOverSharedMemoryTransportError]
//   - [IGTBaseSocketTransportReplayer.RunWithSocket]
//   - [IGTBaseSocketTransportReplayer.ScheduleReadOnWritableSocket]
//   - [IGTBaseSocketTransportReplayer.SmTransport]
type IGTBaseSocketTransportReplayer interface {
	IGTBaseStreamTransportReplayer

	// Topic: Methods

	_destroySharedMemoryTransport()
	_readAndAccumulateLoop()
	CloseSocketDescriptor()
	CreateNewSharedMemoryTransport() objectivec.IObject
	CreateNewSharedMemoryTransportWithURL(url foundation.NSURL) objectivec.IObject
	DestroySharedMemoryTransport()
	RelayMessageOverSharedMemoryTransportError(transport objectivec.IObject) (bool, error)
	RunWithSocket(socket int32)
	ScheduleReadOnWritableSocket()
	SmTransport() IGTSharedMemoryTransportReplayer
}

// Init initializes the instance.
func (g GTBaseSocketTransportReplayer) Init() GTBaseSocketTransportReplayer {
	rv := objc.SendIfResponds[GTBaseSocketTransportReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTBaseSocketTransportReplayer) Autorelease() GTBaseSocketTransportReplayer {
	rv := objc.SendIfResponds[GTBaseSocketTransportReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTBaseSocketTransportReplayer creates a new GTBaseSocketTransportReplayer instance.
func NewGTBaseSocketTransportReplayer() GTBaseSocketTransportReplayer {
	class := getGTBaseSocketTransportReplayerClass()
	rv := objc.SendIfResponds[GTBaseSocketTransportReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTBaseSocketTransportReplayer) _destroySharedMemoryTransport() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_destroySharedMemoryTransport"))
}
func (g GTBaseSocketTransportReplayer) _readAndAccumulateLoop() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_readAndAccumulateLoop"))
}

// ReadAndAccumulateLoop is an exported wrapper for the private method _readAndAccumulateLoop.
func (g GTBaseSocketTransportReplayer) ReadAndAccumulateLoop() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_readAndAccumulateLoop")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_readAndAccumulateLoop"}
		return err
	}
	g._readAndAccumulateLoop()
	return nil
}

// CanReadAndAccumulateLoop reports whether the receiver responds to the private selector _readAndAccumulateLoop.
func (g GTBaseSocketTransportReplayer) CanReadAndAccumulateLoop() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_readAndAccumulateLoop"))
}
func (g GTBaseSocketTransportReplayer) CloseSocketDescriptor() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("closeSocketDescriptor"))
}
func (g GTBaseSocketTransportReplayer) CreateNewSharedMemoryTransport() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("createNewSharedMemoryTransport"))
	return objectivec.Object{ID: rv}
}
func (g GTBaseSocketTransportReplayer) CreateNewSharedMemoryTransportWithURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("createNewSharedMemoryTransportWithURL:"), url)
	return objectivec.Object{ID: rv}
}
func (g GTBaseSocketTransportReplayer) DestroySharedMemoryTransport() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("destroySharedMemoryTransport"))
}
func (g GTBaseSocketTransportReplayer) RelayMessageOverSharedMemoryTransportError(transport objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("relayMessageOverSharedMemoryTransport:error:"), transport, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("relayMessageOverSharedMemoryTransport:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTBaseSocketTransportReplayer) RunWithSocket(socket int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("runWithSocket:"), socket)
}
func (g GTBaseSocketTransportReplayer) ScheduleReadOnWritableSocket() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("scheduleReadOnWritableSocket"))
}

func (g GTBaseSocketTransportReplayer) SmTransport() IGTSharedMemoryTransportReplayer {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("smTransport"))
	return GTSharedMemoryTransportReplayerFromID(objc.ID(rv))
}
