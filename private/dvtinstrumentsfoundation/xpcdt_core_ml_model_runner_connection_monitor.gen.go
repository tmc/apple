// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XPCDTCoreMLModelRunnerConnectionMonitor] class.
var (
	_XPCDTCoreMLModelRunnerConnectionMonitorClass     XPCDTCoreMLModelRunnerConnectionMonitorClass
	_XPCDTCoreMLModelRunnerConnectionMonitorClassOnce sync.Once
)

func getXPCDTCoreMLModelRunnerConnectionMonitorClass() XPCDTCoreMLModelRunnerConnectionMonitorClass {
	_XPCDTCoreMLModelRunnerConnectionMonitorClassOnce.Do(func() {
		_XPCDTCoreMLModelRunnerConnectionMonitorClass = XPCDTCoreMLModelRunnerConnectionMonitorClass{class: objc.GetClass("XPCDTCoreMLModelRunnerConnectionMonitor")}
	})
	return _XPCDTCoreMLModelRunnerConnectionMonitorClass
}

// GetXPCDTCoreMLModelRunnerConnectionMonitorClass returns the class object for XPCDTCoreMLModelRunnerConnectionMonitor.
func GetXPCDTCoreMLModelRunnerConnectionMonitorClass() XPCDTCoreMLModelRunnerConnectionMonitorClass {
	return getXPCDTCoreMLModelRunnerConnectionMonitorClass()
}

type XPCDTCoreMLModelRunnerConnectionMonitorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XPCDTCoreMLModelRunnerConnectionMonitorClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XPCDTCoreMLModelRunnerConnectionMonitorClass) Alloc() XPCDTCoreMLModelRunnerConnectionMonitor {
	rv := objc.SendIfResponds[XPCDTCoreMLModelRunnerConnectionMonitor](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

type XPCDTCoreMLModelRunnerConnectionMonitor struct {
	objectivec.Object
}

// XPCDTCoreMLModelRunnerConnectionMonitorFromID constructs a [XPCDTCoreMLModelRunnerConnectionMonitor] from an objc.ID.
func XPCDTCoreMLModelRunnerConnectionMonitorFromID(id objc.ID) XPCDTCoreMLModelRunnerConnectionMonitor {
	return XPCDTCoreMLModelRunnerConnectionMonitor{objectivec.Object{ID: id}}
}

// Ensure XPCDTCoreMLModelRunnerConnectionMonitor implements IXPCDTCoreMLModelRunnerConnectionMonitor.
var _ IXPCDTCoreMLModelRunnerConnectionMonitor = XPCDTCoreMLModelRunnerConnectionMonitor{}

// An interface definition for the [XPCDTCoreMLModelRunnerConnectionMonitor] class.
type IXPCDTCoreMLModelRunnerConnectionMonitor interface {
	objectivec.IObject
}

// Init initializes the instance.
func (x XPCDTCoreMLModelRunnerConnectionMonitor) Init() XPCDTCoreMLModelRunnerConnectionMonitor {
	rv := objc.SendIfResponds[XPCDTCoreMLModelRunnerConnectionMonitor](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XPCDTCoreMLModelRunnerConnectionMonitor) Autorelease() XPCDTCoreMLModelRunnerConnectionMonitor {
	rv := objc.SendIfResponds[XPCDTCoreMLModelRunnerConnectionMonitor](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXPCDTCoreMLModelRunnerConnectionMonitor creates a new XPCDTCoreMLModelRunnerConnectionMonitor instance.
func NewXPCDTCoreMLModelRunnerConnectionMonitor() XPCDTCoreMLModelRunnerConnectionMonitor {
	class := getXPCDTCoreMLModelRunnerConnectionMonitorClass()
	rv := objc.SendIfResponds[XPCDTCoreMLModelRunnerConnectionMonitor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_XPCDTCoreMLModelRunnerConnectionMonitorClass XPCDTCoreMLModelRunnerConnectionMonitorClass) DiagnoseNoXPCResponse(xPCResponse int32) int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_XPCDTCoreMLModelRunnerConnectionMonitorClass.class), objc.Sel("diagnoseNoXPCResponse:"), xPCResponse)
	return rv
}
func (_XPCDTCoreMLModelRunnerConnectionMonitorClass XPCDTCoreMLModelRunnerConnectionMonitorClass) DisableMonitoring() {
	objc.SendIfResponds[struct{}](objc.ID(_XPCDTCoreMLModelRunnerConnectionMonitorClass.class), objc.Sel("disableMonitoring"))
}
func (_XPCDTCoreMLModelRunnerConnectionMonitorClass XPCDTCoreMLModelRunnerConnectionMonitorClass) EnableMonitoring() {
	objc.SendIfResponds[struct{}](objc.ID(_XPCDTCoreMLModelRunnerConnectionMonitorClass.class), objc.Sel("enableMonitoring"))
}
