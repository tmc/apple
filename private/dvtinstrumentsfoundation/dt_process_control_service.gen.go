// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTProcessControlService] class.
var (
	_DTProcessControlServiceClass     DTProcessControlServiceClass
	_DTProcessControlServiceClassOnce sync.Once
)

func getDTProcessControlServiceClass() DTProcessControlServiceClass {
	_DTProcessControlServiceClassOnce.Do(func() {
		_DTProcessControlServiceClass = DTProcessControlServiceClass{class: objc.GetClass("DTProcessControlService")}
	})
	return _DTProcessControlServiceClass
}

// GetDTProcessControlServiceClass returns the class object for DTProcessControlService.
func GetDTProcessControlServiceClass() DTProcessControlServiceClass {
	return getDTProcessControlServiceClass()
}

type DTProcessControlServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTProcessControlServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTProcessControlServiceClass) Alloc() DTProcessControlService {
	rv := objc.SendIfResponds[DTProcessControlService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTProcessControlService._performMemoryWarningForPid]
//   - [DTProcessControlService.CleanupPid]
//   - [DTProcessControlService.HandleRedirectionIterationForFileDescriptorForPidWithDispatchSource]
//   - [DTProcessControlService.InsertViewDebuggingLibrariesForPid]
//   - [DTProcessControlService.IsPidDebuggable]
//   - [DTProcessControlService.KillPid]
//   - [DTProcessControlService.LaunchSuspendedProcessWithDevicePathBundleIdentifierEnvironmentArguments]
//   - [DTProcessControlService.LaunchSuspendedProcessWithDevicePathBundleIdentifierEnvironmentArgumentsOptions]
//   - [DTProcessControlService.MaybeRedirectFromFileDescriptorFromPidWithScratchBufferOfByteLength]
//   - [DTProcessControlService.RequestDisableMemoryLimitsForPid]
//   - [DTProcessControlService.ResumePid]
//   - [DTProcessControlService.SendProcessControlEventToPid]
//   - [DTProcessControlService.SendSignalToPid]
//   - [DTProcessControlService.StartObservingPid]
//   - [DTProcessControlService.StopObservingPid]
//   - [DTProcessControlService.SuspendPid]
//   - [DTProcessControlService.WatchOutputFileDescriptorForPid]
//   - [DTProcessControlService.WatchOutputFileNameDirectoryForPid]
//   - [DTProcessControlService.InitWithChannel]
//   - [DTProcessControlService.DebugDescription]
//   - [DTProcessControlService.Description]
//   - [DTProcessControlService.Hash]
//   - [DTProcessControlService.Superclass]
type DTProcessControlService struct {
	objectivec.Object
}

// DTProcessControlServiceFromID constructs a [DTProcessControlService] from an objc.ID.
func DTProcessControlServiceFromID(id objc.ID) DTProcessControlService {
	return DTProcessControlService{objectivec.Object{ID: id}}
}

// NOTE: DTProcessControlService embeds objectivec.Object because the parent type is
// unavailable, but IDTProcessControlService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTProcessControlService] class.
//
// # Methods
//
//   - [IDTProcessControlService._performMemoryWarningForPid]
//   - [IDTProcessControlService.CleanupPid]
//   - [IDTProcessControlService.HandleRedirectionIterationForFileDescriptorForPidWithDispatchSource]
//   - [IDTProcessControlService.InsertViewDebuggingLibrariesForPid]
//   - [IDTProcessControlService.IsPidDebuggable]
//   - [IDTProcessControlService.KillPid]
//   - [IDTProcessControlService.LaunchSuspendedProcessWithDevicePathBundleIdentifierEnvironmentArguments]
//   - [IDTProcessControlService.LaunchSuspendedProcessWithDevicePathBundleIdentifierEnvironmentArgumentsOptions]
//   - [IDTProcessControlService.MaybeRedirectFromFileDescriptorFromPidWithScratchBufferOfByteLength]
//   - [IDTProcessControlService.RequestDisableMemoryLimitsForPid]
//   - [IDTProcessControlService.ResumePid]
//   - [IDTProcessControlService.SendProcessControlEventToPid]
//   - [IDTProcessControlService.SendSignalToPid]
//   - [IDTProcessControlService.StartObservingPid]
//   - [IDTProcessControlService.StopObservingPid]
//   - [IDTProcessControlService.SuspendPid]
//   - [IDTProcessControlService.WatchOutputFileDescriptorForPid]
//   - [IDTProcessControlService.WatchOutputFileNameDirectoryForPid]
//   - [IDTProcessControlService.InitWithChannel]
//   - [IDTProcessControlService.DebugDescription]
//   - [IDTProcessControlService.Description]
//   - [IDTProcessControlService.Hash]
//   - [IDTProcessControlService.Superclass]
type IDTProcessControlService interface {
	IDTXService

	// Topic: Methods

	_performMemoryWarningForPid(pid int32)
	CleanupPid(pid int32) int32
	HandleRedirectionIterationForFileDescriptorForPidWithDispatchSource(descriptor int32, pid int32, source objectivec.IObject)
	InsertViewDebuggingLibrariesForPid(pid int32) objectivec.IObject
	IsPidDebuggable(debuggable objectivec.IObject) objectivec.IObject
	KillPid(pid objectivec.IObject)
	LaunchSuspendedProcessWithDevicePathBundleIdentifierEnvironmentArguments(path objectivec.IObject, identifier objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject) objectivec.IObject
	LaunchSuspendedProcessWithDevicePathBundleIdentifierEnvironmentArgumentsOptions(path objectivec.IObject, identifier objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) objectivec.IObject
	MaybeRedirectFromFileDescriptorFromPidWithScratchBufferOfByteLength(descriptor int32, pid int32, buffer string, length uint64) int32
	RequestDisableMemoryLimitsForPid(pid int32) objectivec.IObject
	ResumePid(pid objectivec.IObject)
	SendProcessControlEventToPid(event objectivec.IObject, pid objectivec.IObject)
	SendSignalToPid(signal objectivec.IObject, pid objectivec.IObject)
	StartObservingPid(pid objectivec.IObject)
	StopObservingPid(pid objectivec.IObject)
	SuspendPid(pid objectivec.IObject)
	WatchOutputFileDescriptorForPid(descriptor int32, pid int32)
	WatchOutputFileNameDirectoryForPid(name objectivec.IObject, directory objectivec.IObject, pid int32)
	InitWithChannel(channel objectivec.IObject) DTProcessControlService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTProcessControlService) Init() DTProcessControlService {
	rv := objc.SendIfResponds[DTProcessControlService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTProcessControlService) Autorelease() DTProcessControlService {
	rv := objc.SendIfResponds[DTProcessControlService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTProcessControlService creates a new DTProcessControlService instance.
func NewDTProcessControlService() DTProcessControlService {
	class := getDTProcessControlServiceClass()
	rv := objc.SendIfResponds[DTProcessControlService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTProcessControlServiceWithChannel(channel objectivec.IObject) DTProcessControlService {
	instance := getDTProcessControlServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTProcessControlService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTProcessControlServiceFromID(rv)
}

func (d DTProcessControlService) _performMemoryWarningForPid(pid int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_performMemoryWarningForPid:"), pid)
}

// PerformMemoryWarningForPid is an exported wrapper for the private method _performMemoryWarningForPid.
func (d DTProcessControlService) PerformMemoryWarningForPid(pid int32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_performMemoryWarningForPid:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_performMemoryWarningForPid:"}
		return err
	}
	d._performMemoryWarningForPid(pid)
	return nil
}

// CanPerformMemoryWarningForPid reports whether the receiver responds to the private selector _performMemoryWarningForPid:.
func (d DTProcessControlService) CanPerformMemoryWarningForPid() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_performMemoryWarningForPid:"))
}
func (d DTProcessControlService) CleanupPid(pid int32) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("cleanupPid:"), pid)
	return rv
}
func (d DTProcessControlService) HandleRedirectionIterationForFileDescriptorForPidWithDispatchSource(descriptor int32, pid int32, source objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("handleRedirectionIterationForFileDescriptor:forPid:withDispatchSource:"), descriptor, pid, source)
}
func (d DTProcessControlService) InsertViewDebuggingLibrariesForPid(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("insertViewDebuggingLibrariesForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (d DTProcessControlService) IsPidDebuggable(debuggable objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("isPidDebuggable:"), debuggable)
	return objectivec.Object{ID: rv}
}
func (d DTProcessControlService) KillPid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("killPid:"), pid)
}
func (d DTProcessControlService) LaunchSuspendedProcessWithDevicePathBundleIdentifierEnvironmentArguments(path objectivec.IObject, identifier objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("launchSuspendedProcessWithDevicePath:bundleIdentifier:environment:arguments:"), path, identifier, environment, arguments)
	return objectivec.Object{ID: rv}
}
func (d DTProcessControlService) LaunchSuspendedProcessWithDevicePathBundleIdentifierEnvironmentArgumentsOptions(path objectivec.IObject, identifier objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("launchSuspendedProcessWithDevicePath:bundleIdentifier:environment:arguments:options:"), path, identifier, environment, arguments, options)
	return objectivec.Object{ID: rv}
}
func (d DTProcessControlService) MaybeRedirectFromFileDescriptorFromPidWithScratchBufferOfByteLength(descriptor int32, pid int32, buffer string, length uint64) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("maybeRedirectFromFileDescriptor:fromPid:withScratchBuffer:ofByteLength:"), descriptor, pid, unsafe.Pointer(unsafe.StringData(buffer+"\x00")), length)
	return rv
}
func (d DTProcessControlService) RequestDisableMemoryLimitsForPid(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("requestDisableMemoryLimitsForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (d DTProcessControlService) ResumePid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("resumePid:"), pid)
}
func (d DTProcessControlService) SendProcessControlEventToPid(event objectivec.IObject, pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendProcessControlEvent:toPid:"), event, pid)
}
func (d DTProcessControlService) SendSignalToPid(signal objectivec.IObject, pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendSignal:toPid:"), signal, pid)
}
func (d DTProcessControlService) StartObservingPid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startObservingPid:"), pid)
}
func (d DTProcessControlService) StopObservingPid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stopObservingPid:"), pid)
}
func (d DTProcessControlService) SuspendPid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("suspendPid:"), pid)
}
func (d DTProcessControlService) WatchOutputFileDescriptorForPid(descriptor int32, pid int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("watchOutputFileDescriptor:forPid:"), descriptor, pid)
}
func (d DTProcessControlService) WatchOutputFileNameDirectoryForPid(name objectivec.IObject, directory objectivec.IObject, pid int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("watchOutputFileName:directory:forPid:"), name, directory, pid)
}
func (d DTProcessControlService) InitWithChannel(channel objectivec.IObject) DTProcessControlService {
	rv := objc.SendIfResponds[DTProcessControlService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTProcessControlServiceClass DTProcessControlServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTProcessControlServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTProcessControlService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTProcessControlService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTProcessControlService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTProcessControlService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
