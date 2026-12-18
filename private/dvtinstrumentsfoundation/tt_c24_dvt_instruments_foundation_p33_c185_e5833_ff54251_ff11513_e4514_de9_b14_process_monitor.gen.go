// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ProcessMonitor] class.
var (
	_ProcessMonitorClass     ProcessMonitorClass
	_ProcessMonitorClassOnce sync.Once
)

func getProcessMonitorClass() ProcessMonitorClass {
	_ProcessMonitorClassOnce.Do(func() {
		_ProcessMonitorClass = ProcessMonitorClass{class: objc.GetClass("_TtC24DVTInstrumentsFoundationP33_C185E5833FF54251FF11513E4514DE9B14ProcessMonitor")}
	})
	return _ProcessMonitorClass
}

// GetProcessMonitorClass returns the class object for _TtC24DVTInstrumentsFoundationP33_C185E5833FF54251FF11513E4514DE9B14ProcessMonitor.
func GetProcessMonitorClass() ProcessMonitorClass {
	return getProcessMonitorClass()
}

type ProcessMonitorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc ProcessMonitorClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc ProcessMonitorClass) Alloc() ProcessMonitor {
	rv := objc.SendIfResponds[ProcessMonitor](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type ProcessMonitor struct {
	objectivec.Object
}

// ProcessMonitorFromID constructs a [ProcessMonitor] from an objc.ID.
func ProcessMonitorFromID(id objc.ID) ProcessMonitor {
	return ProcessMonitor{objectivec.Object{ID: id}}
}

// Ensure ProcessMonitor implements IProcessMonitor.
var _ IProcessMonitor = ProcessMonitor{}

// An interface definition for the [ProcessMonitor] class.
type IProcessMonitor interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (p ProcessMonitor) Autorelease() ProcessMonitor {
	rv := objc.SendIfResponds[ProcessMonitor](p.ID, objc.Sel("autorelease"))
	return rv
}
