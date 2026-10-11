// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTProcessControlServiceAuthorizedMethods protocol.
type DTProcessControlServiceAuthorizedMethods interface {
	objectivec.IObject

	// InsertViewDebuggingLibrariesForPid protocol.
	InsertViewDebuggingLibrariesForPid(pid int32) objectivec.IObject

	// IsPidDebuggable protocol.
	IsPidDebuggable(debuggable objectivec.IObject) objectivec.IObject

	// KillPid protocol.
	KillPid(pid objectivec.IObject)

	// LaunchSuspendedProcessWithDevicePathBundleIdentifierEnvironmentArgumentsOptions protocol.
	LaunchSuspendedProcessWithDevicePathBundleIdentifierEnvironmentArgumentsOptions(path objectivec.IObject, identifier objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) objectivec.IObject

	// RequestDisableMemoryLimitsForPid protocol.
	RequestDisableMemoryLimitsForPid(pid int32) objectivec.IObject

	// ResumePid protocol.
	ResumePid(pid objectivec.IObject)

	// SendProcessControlEventToPid protocol.
	SendProcessControlEventToPid(event objectivec.IObject, pid objectivec.IObject)

	// SendSignalToPid protocol.
	SendSignalToPid(signal objectivec.IObject, pid objectivec.IObject)

	// StartObservingPid protocol.
	StartObservingPid(pid objectivec.IObject)

	// StopObservingPid protocol.
	StopObservingPid(pid objectivec.IObject)

	// SuspendPid protocol.
	SuspendPid(pid objectivec.IObject)
}

// DTProcessControlServiceAuthorizedMethodsObject wraps an existing Objective-C object that conforms to the DTProcessControlServiceAuthorizedMethods protocol.
type DTProcessControlServiceAuthorizedMethodsObject struct {
	objectivec.Object
}

func (o DTProcessControlServiceAuthorizedMethodsObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTProcessControlServiceAuthorizedMethodsObjectFromID constructs a [DTProcessControlServiceAuthorizedMethodsObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTProcessControlServiceAuthorizedMethodsObjectFromID(id objc.ID) DTProcessControlServiceAuthorizedMethodsObject {
	return DTProcessControlServiceAuthorizedMethodsObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTProcessControlServiceAuthorizedMethodsObject) InsertViewDebuggingLibrariesForPid(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("insertViewDebuggingLibrariesForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (o DTProcessControlServiceAuthorizedMethodsObject) IsPidDebuggable(debuggable objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("isPidDebuggable:"), debuggable)
	return objectivec.Object{ID: rv}
}
func (o DTProcessControlServiceAuthorizedMethodsObject) KillPid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("killPid:"), pid)
}
func (o DTProcessControlServiceAuthorizedMethodsObject) LaunchSuspendedProcessWithDevicePathBundleIdentifierEnvironmentArgumentsOptions(path objectivec.IObject, identifier objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("launchSuspendedProcessWithDevicePath:bundleIdentifier:environment:arguments:options:"), path, identifier, environment, arguments, options)
	return objectivec.Object{ID: rv}
}
func (o DTProcessControlServiceAuthorizedMethodsObject) RequestDisableMemoryLimitsForPid(pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("requestDisableMemoryLimitsForPid:"), pid)
	return objectivec.Object{ID: rv}
}
func (o DTProcessControlServiceAuthorizedMethodsObject) ResumePid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resumePid:"), pid)
}
func (o DTProcessControlServiceAuthorizedMethodsObject) SendProcessControlEventToPid(event objectivec.IObject, pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendProcessControlEvent:toPid:"), event, pid)
}
func (o DTProcessControlServiceAuthorizedMethodsObject) SendSignalToPid(signal objectivec.IObject, pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendSignal:toPid:"), signal, pid)
}
func (o DTProcessControlServiceAuthorizedMethodsObject) StartObservingPid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startObservingPid:"), pid)
}
func (o DTProcessControlServiceAuthorizedMethodsObject) StopObservingPid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopObservingPid:"), pid)
}
func (o DTProcessControlServiceAuthorizedMethodsObject) SuspendPid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("suspendPid:"), pid)
}
