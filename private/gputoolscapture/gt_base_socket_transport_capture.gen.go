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

// The class instance for the [GTBaseSocketTransportCapture] class.
var (
	_GTBaseSocketTransportCaptureClass     GTBaseSocketTransportCaptureClass
	_GTBaseSocketTransportCaptureClassOnce sync.Once
)

func getGTBaseSocketTransportCaptureClass() GTBaseSocketTransportCaptureClass {
	_GTBaseSocketTransportCaptureClassOnce.Do(func() {
		_GTBaseSocketTransportCaptureClass = GTBaseSocketTransportCaptureClass{class: objc.GetClass("GTBaseSocketTransport_capture")}
	})
	return _GTBaseSocketTransportCaptureClass
}

// GetGTBaseSocketTransportCaptureClass returns the class object for GTBaseSocketTransport_capture.
func GetGTBaseSocketTransportCaptureClass() GTBaseSocketTransportCaptureClass {
	return getGTBaseSocketTransportCaptureClass()
}

type GTBaseSocketTransportCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTBaseSocketTransportCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTBaseSocketTransportCaptureClass) Alloc() GTBaseSocketTransportCapture {
	rv := objc.SendIfResponds[GTBaseSocketTransportCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTBaseSocketTransportCapture._destroySharedMemoryTransport]
//   - [GTBaseSocketTransportCapture._readAndAccumulateLoop]
//   - [GTBaseSocketTransportCapture.CloseSocketDescriptor]
//   - [GTBaseSocketTransportCapture.CreateNewSharedMemoryTransport]
//   - [GTBaseSocketTransportCapture.CreateNewSharedMemoryTransportWithURL]
//   - [GTBaseSocketTransportCapture.DestroySharedMemoryTransport]
//   - [GTBaseSocketTransportCapture.RelayMessageOverSharedMemoryTransportError]
//   - [GTBaseSocketTransportCapture.RunWithSocket]
//   - [GTBaseSocketTransportCapture.ScheduleReadOnWritableSocket]
//   - [GTBaseSocketTransportCapture.SmTransport]
type GTBaseSocketTransportCapture struct {
	GTBaseStreamTransportCapture
}

// GTBaseSocketTransportCaptureFromID constructs a [GTBaseSocketTransportCapture] from an objc.ID.
func GTBaseSocketTransportCaptureFromID(id objc.ID) GTBaseSocketTransportCapture {
	return GTBaseSocketTransportCapture{GTBaseStreamTransportCapture: GTBaseStreamTransportCaptureFromID(id)}
}

// GTBaseSocketTransport_captureFromID is an alias for [GTBaseSocketTransportCaptureFromID] for cross-framework compatibility.
func GTBaseSocketTransport_captureFromID(id objc.ID) GTBaseSocketTransportCapture {
	return GTBaseSocketTransportCaptureFromID(id)
}

// Ensure GTBaseSocketTransportCapture implements IGTBaseSocketTransportCapture.
var _ IGTBaseSocketTransportCapture = GTBaseSocketTransportCapture{}

// An interface definition for the [GTBaseSocketTransportCapture] class.
//
// # Methods
//
//   - [IGTBaseSocketTransportCapture._destroySharedMemoryTransport]
//   - [IGTBaseSocketTransportCapture._readAndAccumulateLoop]
//   - [IGTBaseSocketTransportCapture.CloseSocketDescriptor]
//   - [IGTBaseSocketTransportCapture.CreateNewSharedMemoryTransport]
//   - [IGTBaseSocketTransportCapture.CreateNewSharedMemoryTransportWithURL]
//   - [IGTBaseSocketTransportCapture.DestroySharedMemoryTransport]
//   - [IGTBaseSocketTransportCapture.RelayMessageOverSharedMemoryTransportError]
//   - [IGTBaseSocketTransportCapture.RunWithSocket]
//   - [IGTBaseSocketTransportCapture.ScheduleReadOnWritableSocket]
//   - [IGTBaseSocketTransportCapture.SmTransport]
type IGTBaseSocketTransportCapture interface {
	IGTBaseStreamTransportCapture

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
	SmTransport() IGTSharedMemoryTransportCapture
}

// Init initializes the instance.
func (g GTBaseSocketTransportCapture) Init() GTBaseSocketTransportCapture {
	rv := objc.SendIfResponds[GTBaseSocketTransportCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTBaseSocketTransportCapture) Autorelease() GTBaseSocketTransportCapture {
	rv := objc.SendIfResponds[GTBaseSocketTransportCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTBaseSocketTransportCapture creates a new GTBaseSocketTransportCapture instance.
func NewGTBaseSocketTransportCapture() GTBaseSocketTransportCapture {
	class := getGTBaseSocketTransportCaptureClass()
	rv := objc.SendIfResponds[GTBaseSocketTransportCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTBaseSocketTransportCapture) _destroySharedMemoryTransport() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_destroySharedMemoryTransport"))
}
func (g GTBaseSocketTransportCapture) _readAndAccumulateLoop() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_readAndAccumulateLoop"))
}

// ReadAndAccumulateLoop is an exported wrapper for the private method _readAndAccumulateLoop.
func (g GTBaseSocketTransportCapture) ReadAndAccumulateLoop() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_readAndAccumulateLoop")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_readAndAccumulateLoop"}
		return err
	}
	g._readAndAccumulateLoop()
	return nil
}

// CanReadAndAccumulateLoop reports whether the receiver responds to the private selector _readAndAccumulateLoop.
func (g GTBaseSocketTransportCapture) CanReadAndAccumulateLoop() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_readAndAccumulateLoop"))
}
func (g GTBaseSocketTransportCapture) CloseSocketDescriptor() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("closeSocketDescriptor"))
}
func (g GTBaseSocketTransportCapture) CreateNewSharedMemoryTransport() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("createNewSharedMemoryTransport"))
	return objectivec.Object{ID: rv}
}
func (g GTBaseSocketTransportCapture) CreateNewSharedMemoryTransportWithURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("createNewSharedMemoryTransportWithURL:"), url)
	return objectivec.Object{ID: rv}
}
func (g GTBaseSocketTransportCapture) DestroySharedMemoryTransport() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("destroySharedMemoryTransport"))
}
func (g GTBaseSocketTransportCapture) RelayMessageOverSharedMemoryTransportError(transport objectivec.IObject) (bool, error) {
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
func (g GTBaseSocketTransportCapture) RunWithSocket(socket int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("runWithSocket:"), socket)
}
func (g GTBaseSocketTransportCapture) ScheduleReadOnWritableSocket() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("scheduleReadOnWritableSocket"))
}

func (g GTBaseSocketTransportCapture) SmTransport() IGTSharedMemoryTransportCapture {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("smTransport"))
	return GTSharedMemoryTransportCaptureFromID(objc.ID(rv))
}
