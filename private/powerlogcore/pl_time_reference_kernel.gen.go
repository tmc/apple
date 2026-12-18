// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLTimeReferenceKernel] class.
var (
	_PLTimeReferenceKernelClass     PLTimeReferenceKernelClass
	_PLTimeReferenceKernelClassOnce sync.Once
)

func getPLTimeReferenceKernelClass() PLTimeReferenceKernelClass {
	_PLTimeReferenceKernelClassOnce.Do(func() {
		_PLTimeReferenceKernelClass = PLTimeReferenceKernelClass{class: objc.GetClass("PLTimeReferenceKernel")}
	})
	return _PLTimeReferenceKernelClass
}

// GetPLTimeReferenceKernelClass returns the class object for PLTimeReferenceKernel.
func GetPLTimeReferenceKernelClass() PLTimeReferenceKernelClass {
	return getPLTimeReferenceKernelClass()
}

type PLTimeReferenceKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLTimeReferenceKernelClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLTimeReferenceKernelClass) Alloc() PLTimeReferenceKernel {
	rv := objc.SendIfResponds[PLTimeReferenceKernel](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLTimeReferenceKernel.ContinuousTimeToAbsoluteNs]
//   - [PLTimeReferenceKernel.GetTimebaseInfo]
//   - [PLTimeReferenceKernel.LastKernelTimeRecalibrated]
//   - [PLTimeReferenceKernel.SetLastKernelTimeRecalibrated]
//   - [PLTimeReferenceKernel.LastSystemTimeRecalibrated]
//   - [PLTimeReferenceKernel.SetLastSystemTimeRecalibrated]
//   - [PLTimeReferenceKernel.QuarantineWithExitReason]
//   - [PLTimeReferenceKernel.RebootOccurred]
//   - [PLTimeReferenceKernel.SetRebootOccurred]
//   - [PLTimeReferenceKernel.Resolution]
//   - [PLTimeReferenceKernel.SetSystemReboot]
type PLTimeReferenceKernel struct {
	PLTimeReference
}

// PLTimeReferenceKernelFromID constructs a [PLTimeReferenceKernel] from an objc.ID.
func PLTimeReferenceKernelFromID(id objc.ID) PLTimeReferenceKernel {
	return PLTimeReferenceKernel{PLTimeReference: PLTimeReferenceFromID(id)}
}

// Ensure PLTimeReferenceKernel implements IPLTimeReferenceKernel.
var _ IPLTimeReferenceKernel = PLTimeReferenceKernel{}

// An interface definition for the [PLTimeReferenceKernel] class.
//
// # Methods
//
//   - [IPLTimeReferenceKernel.ContinuousTimeToAbsoluteNs]
//   - [IPLTimeReferenceKernel.GetTimebaseInfo]
//   - [IPLTimeReferenceKernel.LastKernelTimeRecalibrated]
//   - [IPLTimeReferenceKernel.SetLastKernelTimeRecalibrated]
//   - [IPLTimeReferenceKernel.LastSystemTimeRecalibrated]
//   - [IPLTimeReferenceKernel.SetLastSystemTimeRecalibrated]
//   - [IPLTimeReferenceKernel.QuarantineWithExitReason]
//   - [IPLTimeReferenceKernel.RebootOccurred]
//   - [IPLTimeReferenceKernel.SetRebootOccurred]
//   - [IPLTimeReferenceKernel.Resolution]
//   - [IPLTimeReferenceKernel.SetSystemReboot]
type IPLTimeReferenceKernel interface {
	IPLTimeReference

	// Topic: Methods

	ContinuousTimeToAbsoluteNs(ns uint64) uint64
	GetTimebaseInfo() *MachTimebaseInfo
	LastKernelTimeRecalibrated() foundation.NSDate
	SetLastKernelTimeRecalibrated(value foundation.NSDate)
	LastSystemTimeRecalibrated() foundation.NSDate
	SetLastSystemTimeRecalibrated(value foundation.NSDate)
	QuarantineWithExitReason(reason int16)
	RebootOccurred() bool
	SetRebootOccurred(value bool)
	Resolution() float64
	SetSystemReboot(reboot bool)
}

// Init initializes the instance.
func (p PLTimeReferenceKernel) Init() PLTimeReferenceKernel {
	rv := objc.SendIfResponds[PLTimeReferenceKernel](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLTimeReferenceKernel) Autorelease() PLTimeReferenceKernel {
	rv := objc.SendIfResponds[PLTimeReferenceKernel](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLTimeReferenceKernel creates a new PLTimeReferenceKernel instance.
func NewPLTimeReferenceKernel() PLTimeReferenceKernel {
	class := getPLTimeReferenceKernelClass()
	rv := objc.SendIfResponds[PLTimeReferenceKernel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLTimeReferenceKernelWithTimeManagerEntryDefinitionKeyTimeReferenceType(manager objectivec.IObject, key objectivec.IObject, type_ int64) PLTimeReferenceKernel {
	instance := getPLTimeReferenceKernelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTimeManager:entryDefinitionKey:timeReferenceType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLTimeReferenceKernel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTimeManager:entryDefinitionKey:timeReferenceType:"), manager, key, type_)
	return PLTimeReferenceKernelFromID(rv)
}

func (p PLTimeReferenceKernel) ContinuousTimeToAbsoluteNs(ns uint64) uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("continuousTimeToAbsoluteNs:"), ns)
	return rv
}
func (p PLTimeReferenceKernel) GetTimebaseInfo() *MachTimebaseInfo {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("getTimebaseInfo"))
	return (*MachTimebaseInfo)(rv)
}
func (p PLTimeReferenceKernel) QuarantineWithExitReason(reason int16) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("quarantineWithExitReason:"), reason)
}
func (p PLTimeReferenceKernel) Resolution() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("resolution"))
	return rv
}
func (p PLTimeReferenceKernel) SetSystemReboot(reboot bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSystemReboot:"), reboot)
}

func (p PLTimeReferenceKernel) LastKernelTimeRecalibrated() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastKernelTimeRecalibrated"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLTimeReferenceKernel) SetLastKernelTimeRecalibrated(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastKernelTimeRecalibrated:"), value)
}
func (p PLTimeReferenceKernel) LastSystemTimeRecalibrated() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastSystemTimeRecalibrated"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLTimeReferenceKernel) SetLastSystemTimeRecalibrated(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastSystemTimeRecalibrated:"), value)
}
func (p PLTimeReferenceKernel) RebootOccurred() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("rebootOccurred"))
	return rv
}
func (p PLTimeReferenceKernel) SetRebootOccurred(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRebootOccurred:"), value)
}
