// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XPCModelRunnerConnectionMonitor] class.
var (
	_XPCModelRunnerConnectionMonitorClass     XPCModelRunnerConnectionMonitorClass
	_XPCModelRunnerConnectionMonitorClassOnce sync.Once
)

func getXPCModelRunnerConnectionMonitorClass() XPCModelRunnerConnectionMonitorClass {
	_XPCModelRunnerConnectionMonitorClassOnce.Do(func() {
		_XPCModelRunnerConnectionMonitorClass = XPCModelRunnerConnectionMonitorClass{class: objc.GetClass("XPCModelRunnerConnectionMonitor")}
	})
	return _XPCModelRunnerConnectionMonitorClass
}

// GetXPCModelRunnerConnectionMonitorClass returns the class object for XPCModelRunnerConnectionMonitor.
func GetXPCModelRunnerConnectionMonitorClass() XPCModelRunnerConnectionMonitorClass {
	return getXPCModelRunnerConnectionMonitorClass()
}

type XPCModelRunnerConnectionMonitorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XPCModelRunnerConnectionMonitorClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XPCModelRunnerConnectionMonitorClass) Alloc() XPCModelRunnerConnectionMonitor {
	rv := objc.SendIfResponds[XPCModelRunnerConnectionMonitor](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

type XPCModelRunnerConnectionMonitor struct {
	objectivec.Object
}

// XPCModelRunnerConnectionMonitorFromID constructs a [XPCModelRunnerConnectionMonitor] from an objc.ID.
func XPCModelRunnerConnectionMonitorFromID(id objc.ID) XPCModelRunnerConnectionMonitor {
	return XPCModelRunnerConnectionMonitor{objectivec.Object{ID: id}}
}

// Ensure XPCModelRunnerConnectionMonitor implements IXPCModelRunnerConnectionMonitor.
var _ IXPCModelRunnerConnectionMonitor = XPCModelRunnerConnectionMonitor{}

// An interface definition for the [XPCModelRunnerConnectionMonitor] class.
type IXPCModelRunnerConnectionMonitor interface {
	objectivec.IObject
}

// Init initializes the instance.
func (x XPCModelRunnerConnectionMonitor) Init() XPCModelRunnerConnectionMonitor {
	rv := objc.SendIfResponds[XPCModelRunnerConnectionMonitor](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XPCModelRunnerConnectionMonitor) Autorelease() XPCModelRunnerConnectionMonitor {
	rv := objc.SendIfResponds[XPCModelRunnerConnectionMonitor](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXPCModelRunnerConnectionMonitor creates a new XPCModelRunnerConnectionMonitor instance.
func NewXPCModelRunnerConnectionMonitor() XPCModelRunnerConnectionMonitor {
	class := getXPCModelRunnerConnectionMonitorClass()
	rv := objc.SendIfResponds[XPCModelRunnerConnectionMonitor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_XPCModelRunnerConnectionMonitorClass XPCModelRunnerConnectionMonitorClass) DiagnoseNoXPCResponse(xPCResponse int32) int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_XPCModelRunnerConnectionMonitorClass.class), objc.Sel("diagnoseNoXPCResponse:"), xPCResponse)
	return rv
}
func (_XPCModelRunnerConnectionMonitorClass XPCModelRunnerConnectionMonitorClass) DisableMonitoring() {
	objc.SendIfResponds[struct{}](objc.ID(_XPCModelRunnerConnectionMonitorClass.class), objc.Sel("disableMonitoring"))
}
func (_XPCModelRunnerConnectionMonitorClass XPCModelRunnerConnectionMonitorClass) EnableMonitoring() {
	objc.SendIfResponds[struct{}](objc.ID(_XPCModelRunnerConnectionMonitorClass.class), objc.Sel("enableMonitoring"))
}
