// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XPCDTCoreAIModelRunnerConnectionMonitor] class.
var (
	_XPCDTCoreAIModelRunnerConnectionMonitorClass     XPCDTCoreAIModelRunnerConnectionMonitorClass
	_XPCDTCoreAIModelRunnerConnectionMonitorClassOnce sync.Once
)

func getXPCDTCoreAIModelRunnerConnectionMonitorClass() XPCDTCoreAIModelRunnerConnectionMonitorClass {
	_XPCDTCoreAIModelRunnerConnectionMonitorClassOnce.Do(func() {
		_XPCDTCoreAIModelRunnerConnectionMonitorClass = XPCDTCoreAIModelRunnerConnectionMonitorClass{class: objc.GetClass("XPCDTCoreAIModelRunnerConnectionMonitor")}
	})
	return _XPCDTCoreAIModelRunnerConnectionMonitorClass
}

// GetXPCDTCoreAIModelRunnerConnectionMonitorClass returns the class object for XPCDTCoreAIModelRunnerConnectionMonitor.
func GetXPCDTCoreAIModelRunnerConnectionMonitorClass() XPCDTCoreAIModelRunnerConnectionMonitorClass {
	return getXPCDTCoreAIModelRunnerConnectionMonitorClass()
}

type XPCDTCoreAIModelRunnerConnectionMonitorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XPCDTCoreAIModelRunnerConnectionMonitorClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XPCDTCoreAIModelRunnerConnectionMonitorClass) Alloc() XPCDTCoreAIModelRunnerConnectionMonitor {
	rv := objc.SendIfResponds[XPCDTCoreAIModelRunnerConnectionMonitor](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

type XPCDTCoreAIModelRunnerConnectionMonitor struct {
	objectivec.Object
}

// XPCDTCoreAIModelRunnerConnectionMonitorFromID constructs a [XPCDTCoreAIModelRunnerConnectionMonitor] from an objc.ID.
func XPCDTCoreAIModelRunnerConnectionMonitorFromID(id objc.ID) XPCDTCoreAIModelRunnerConnectionMonitor {
	return XPCDTCoreAIModelRunnerConnectionMonitor{objectivec.Object{ID: id}}
}

// Ensure XPCDTCoreAIModelRunnerConnectionMonitor implements IXPCDTCoreAIModelRunnerConnectionMonitor.
var _ IXPCDTCoreAIModelRunnerConnectionMonitor = XPCDTCoreAIModelRunnerConnectionMonitor{}

// An interface definition for the [XPCDTCoreAIModelRunnerConnectionMonitor] class.
type IXPCDTCoreAIModelRunnerConnectionMonitor interface {
	objectivec.IObject
}

// Init initializes the instance.
func (x XPCDTCoreAIModelRunnerConnectionMonitor) Init() XPCDTCoreAIModelRunnerConnectionMonitor {
	rv := objc.SendIfResponds[XPCDTCoreAIModelRunnerConnectionMonitor](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XPCDTCoreAIModelRunnerConnectionMonitor) Autorelease() XPCDTCoreAIModelRunnerConnectionMonitor {
	rv := objc.SendIfResponds[XPCDTCoreAIModelRunnerConnectionMonitor](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXPCDTCoreAIModelRunnerConnectionMonitor creates a new XPCDTCoreAIModelRunnerConnectionMonitor instance.
func NewXPCDTCoreAIModelRunnerConnectionMonitor() XPCDTCoreAIModelRunnerConnectionMonitor {
	class := getXPCDTCoreAIModelRunnerConnectionMonitorClass()
	rv := objc.SendIfResponds[XPCDTCoreAIModelRunnerConnectionMonitor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_XPCDTCoreAIModelRunnerConnectionMonitorClass XPCDTCoreAIModelRunnerConnectionMonitorClass) DiagnoseNoXPCResponse(xPCResponse int32) int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_XPCDTCoreAIModelRunnerConnectionMonitorClass.class), objc.Sel("diagnoseNoXPCResponse:"), xPCResponse)
	return rv
}
func (_XPCDTCoreAIModelRunnerConnectionMonitorClass XPCDTCoreAIModelRunnerConnectionMonitorClass) DisableMonitoring() {
	objc.SendIfResponds[struct{}](objc.ID(_XPCDTCoreAIModelRunnerConnectionMonitorClass.class), objc.Sel("disableMonitoring"))
}
func (_XPCDTCoreAIModelRunnerConnectionMonitorClass XPCDTCoreAIModelRunnerConnectionMonitorClass) EnableMonitoring() {
	objc.SendIfResponds[struct{}](objc.ID(_XPCDTCoreAIModelRunnerConnectionMonitorClass.class), objc.Sel("enableMonitoring"))
}
