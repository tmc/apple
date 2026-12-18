// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTInstrumentServer] class.
var (
	_DTInstrumentServerClass     DTInstrumentServerClass
	_DTInstrumentServerClassOnce sync.Once
)

func getDTInstrumentServerClass() DTInstrumentServerClass {
	_DTInstrumentServerClassOnce.Do(func() {
		_DTInstrumentServerClass = DTInstrumentServerClass{class: objc.GetClass("DTInstrumentServer")}
	})
	return _DTInstrumentServerClass
}

// GetDTInstrumentServerClass returns the class object for DTInstrumentServer.
func GetDTInstrumentServerClass() DTInstrumentServerClass {
	return getDTInstrumentServerClass()
}

type DTInstrumentServerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTInstrumentServerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTInstrumentServerClass) Alloc() DTInstrumentServer {
	rv := objc.SendIfResponds[DTInstrumentServer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTInstrumentServer._blessSimulatorHub]
//   - [DTInstrumentServer._notifyOfTFPCommunicationsPort]
//   - [DTInstrumentServer._promoteAuthorization]
//   - [DTInstrumentServer.Cancel]
//   - [DTInstrumentServer.Connection]
//   - [DTInstrumentServer.LoadServicesAtPath]
//   - [DTInstrumentServer.Resume]
//   - [DTInstrumentServer.SetMaxConnectionEnqueue]
//   - [DTInstrumentServer.InitWithTransport]
//   - [DTInstrumentServer.DebugDescription]
//   - [DTInstrumentServer.Description]
//   - [DTInstrumentServer.Hash]
//   - [DTInstrumentServer.Superclass]
type DTInstrumentServer struct {
	objectivec.Object
}

// DTInstrumentServerFromID constructs a [DTInstrumentServer] from an objc.ID.
func DTInstrumentServerFromID(id objc.ID) DTInstrumentServer {
	return DTInstrumentServer{objectivec.Object{ID: id}}
}

// Ensure DTInstrumentServer implements IDTInstrumentServer.
var _ IDTInstrumentServer = DTInstrumentServer{}

// An interface definition for the [DTInstrumentServer] class.
//
// # Methods
//
//   - [IDTInstrumentServer._blessSimulatorHub]
//   - [IDTInstrumentServer._notifyOfTFPCommunicationsPort]
//   - [IDTInstrumentServer._promoteAuthorization]
//   - [IDTInstrumentServer.Cancel]
//   - [IDTInstrumentServer.Connection]
//   - [IDTInstrumentServer.LoadServicesAtPath]
//   - [IDTInstrumentServer.Resume]
//   - [IDTInstrumentServer.SetMaxConnectionEnqueue]
//   - [IDTInstrumentServer.InitWithTransport]
//   - [IDTInstrumentServer.DebugDescription]
//   - [IDTInstrumentServer.Description]
//   - [IDTInstrumentServer.Hash]
//   - [IDTInstrumentServer.Superclass]
type IDTInstrumentServer interface {
	objectivec.IObject

	// Topic: Methods

	_blessSimulatorHub(hub int32) objectivec.IObject
	_notifyOfTFPCommunicationsPort(port uint32)
	_promoteAuthorization(authorization objectivec.IObject)
	Cancel()
	Connection() unsafe.Pointer
	LoadServicesAtPath(path objectivec.IObject)
	Resume()
	SetMaxConnectionEnqueue(enqueue uint64)
	InitWithTransport(transport objectivec.IObject) DTInstrumentServer
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTInstrumentServer) Init() DTInstrumentServer {
	rv := objc.SendIfResponds[DTInstrumentServer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTInstrumentServer) Autorelease() DTInstrumentServer {
	rv := objc.SendIfResponds[DTInstrumentServer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTInstrumentServer creates a new DTInstrumentServer instance.
func NewDTInstrumentServer() DTInstrumentServer {
	class := getDTInstrumentServerClass()
	rv := objc.SendIfResponds[DTInstrumentServer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTInstrumentServerWithTransport(transport objectivec.IObject) DTInstrumentServer {
	instance := getDTInstrumentServerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTransport:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTInstrumentServer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTransport:"), transport)
	return DTInstrumentServerFromID(rv)
}

func (d DTInstrumentServer) _blessSimulatorHub(hub int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_blessSimulatorHub:"), hub)
	return objectivec.Object{ID: rv}
}

// BlessSimulatorHub is an exported wrapper for the private method _blessSimulatorHub.
func (d DTInstrumentServer) BlessSimulatorHub(hub int32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_blessSimulatorHub:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_blessSimulatorHub:"}
		return nil, err
	}
	return d._blessSimulatorHub(hub), nil
}

// CanBlessSimulatorHub reports whether the receiver responds to the private selector _blessSimulatorHub:.
func (d DTInstrumentServer) CanBlessSimulatorHub() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_blessSimulatorHub:"))
}
func (d DTInstrumentServer) _notifyOfTFPCommunicationsPort(port uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_notifyOfTFPCommunicationsPort:"), port)
}

// NotifyOfTFPCommunicationsPort is an exported wrapper for the private method _notifyOfTFPCommunicationsPort.
func (d DTInstrumentServer) NotifyOfTFPCommunicationsPort(port uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_notifyOfTFPCommunicationsPort:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_notifyOfTFPCommunicationsPort:"}
		return err
	}
	d._notifyOfTFPCommunicationsPort(port)
	return nil
}

// CanNotifyOfTFPCommunicationsPort reports whether the receiver responds to the private selector _notifyOfTFPCommunicationsPort:.
func (d DTInstrumentServer) CanNotifyOfTFPCommunicationsPort() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_notifyOfTFPCommunicationsPort:"))
}
func (d DTInstrumentServer) _promoteAuthorization(authorization objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_promoteAuthorization:"), authorization)
}

// PromoteAuthorization is an exported wrapper for the private method _promoteAuthorization.
func (d DTInstrumentServer) PromoteAuthorization(authorization objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_promoteAuthorization:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_promoteAuthorization:"}
		return err
	}
	d._promoteAuthorization(authorization)
	return nil
}

// CanPromoteAuthorization reports whether the receiver responds to the private selector _promoteAuthorization:.
func (d DTInstrumentServer) CanPromoteAuthorization() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_promoteAuthorization:"))
}
func (d DTInstrumentServer) Cancel() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("cancel"))
}
func (d DTInstrumentServer) LoadServicesAtPath(path objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("loadServicesAtPath:"), path)
}
func (d DTInstrumentServer) Resume() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resume"))
}
func (d DTInstrumentServer) SetMaxConnectionEnqueue(enqueue uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMaxConnectionEnqueue:"), enqueue)
}
func (d DTInstrumentServer) InitWithTransport(transport objectivec.IObject) DTInstrumentServer {
	rv := objc.SendIfResponds[DTInstrumentServer](d.ID, objc.Sel("initWithTransport:"), transport)
	return rv
}

func (_DTInstrumentServerClass DTInstrumentServerClass) _taskInvalidForPid(invalid uint32, pid int32) {
	objc.SendIfResponds[struct{}](objc.ID(_DTInstrumentServerClass.class), objc.Sel("_taskInvalid:forPid:"), invalid, pid)
}

// TaskInvalidForPid is an exported wrapper for the private method _taskInvalidForPid.
func (_DTInstrumentServerClass DTInstrumentServerClass) TaskInvalidForPid(invalid uint32, pid int32) error {
	if !objc.RespondsToSelector(objc.ID(_DTInstrumentServerClass.class), objc.Sel("_taskInvalid:forPid:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_taskInvalid:forPid:"}
		return err
	}
	_DTInstrumentServerClass._taskInvalidForPid(invalid, pid)
	return nil
}

// CanTaskInvalidForPid reports whether the receiver responds to the private selector _taskInvalid:forPid:.
func (_DTInstrumentServerClass DTInstrumentServerClass) CanTaskInvalidForPid() bool {
	return objc.RespondsToSelector(objc.ID(_DTInstrumentServerClass.class), objc.Sel("_taskInvalid:forPid:"))
}
func (_DTInstrumentServerClass DTInstrumentServerClass) _tfpPortReceived(received uint32) {
	objc.SendIfResponds[struct{}](objc.ID(_DTInstrumentServerClass.class), objc.Sel("_tfpPortReceived:"), received)
}

// TfpPortReceived is an exported wrapper for the private method _tfpPortReceived.
func (_DTInstrumentServerClass DTInstrumentServerClass) TfpPortReceived(received uint32) error {
	if !objc.RespondsToSelector(objc.ID(_DTInstrumentServerClass.class), objc.Sel("_tfpPortReceived:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_tfpPortReceived:"}
		return err
	}
	_DTInstrumentServerClass._tfpPortReceived(received)
	return nil
}

// CanTfpPortReceived reports whether the receiver responds to the private selector _tfpPortReceived:.
func (_DTInstrumentServerClass DTInstrumentServerClass) CanTfpPortReceived() bool {
	return objc.RespondsToSelector(objc.ID(_DTInstrumentServerClass.class), objc.Sel("_tfpPortReceived:"))
}
func (_DTInstrumentServerClass DTInstrumentServerClass) TakeOwnershipOfSharedAuthorization(authorization AuthorizationOpaqueRefRef) {
	objc.SendIfResponds[struct{}](objc.ID(_DTInstrumentServerClass.class), objc.Sel("takeOwnershipOfSharedAuthorization:"), authorization)
}
func (_DTInstrumentServerClass DTInstrumentServerClass) TaskForPid(pid int32) uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_DTInstrumentServerClass.class), objc.Sel("taskForPid:"), pid)
	return rv
}
func (_DTInstrumentServerClass DTInstrumentServerClass) Xr_isAppleInternal() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTInstrumentServerClass.class), objc.Sel("xr_isAppleInternal"))
	return rv
}

func (d DTInstrumentServer) Connection() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("connection"))
	return rv
}
func (d DTInstrumentServer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTInstrumentServer) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTInstrumentServer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTInstrumentServer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
