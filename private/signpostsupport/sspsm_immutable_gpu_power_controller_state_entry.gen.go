// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMImmutableGpuPowerControllerStateEntry] class.
var (
	_SSPSMImmutableGpuPowerControllerStateEntryClass     SSPSMImmutableGpuPowerControllerStateEntryClass
	_SSPSMImmutableGpuPowerControllerStateEntryClassOnce sync.Once
)

func getSSPSMImmutableGpuPowerControllerStateEntryClass() SSPSMImmutableGpuPowerControllerStateEntryClass {
	_SSPSMImmutableGpuPowerControllerStateEntryClassOnce.Do(func() {
		_SSPSMImmutableGpuPowerControllerStateEntryClass = SSPSMImmutableGpuPowerControllerStateEntryClass{class: objc.GetClass("SSPSMImmutableGpuPowerControllerStateEntry")}
	})
	return _SSPSMImmutableGpuPowerControllerStateEntryClass
}

// GetSSPSMImmutableGpuPowerControllerStateEntryClass returns the class object for SSPSMImmutableGpuPowerControllerStateEntry.
func GetSSPSMImmutableGpuPowerControllerStateEntryClass() SSPSMImmutableGpuPowerControllerStateEntryClass {
	return getSSPSMImmutableGpuPowerControllerStateEntryClass()
}

type SSPSMImmutableGpuPowerControllerStateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMImmutableGpuPowerControllerStateEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMImmutableGpuPowerControllerStateEntryClass) Alloc() SSPSMImmutableGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSPSMImmutableGpuPowerControllerStateEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMImmutableGpuPowerControllerStateEntry.InitWithBufRefRawPointer]
type SSPSMImmutableGpuPowerControllerStateEntry struct {
	SSPSMGpuPowerControllerStateEntry
}

// SSPSMImmutableGpuPowerControllerStateEntryFromID constructs a [SSPSMImmutableGpuPowerControllerStateEntry] from an objc.ID.
func SSPSMImmutableGpuPowerControllerStateEntryFromID(id objc.ID) SSPSMImmutableGpuPowerControllerStateEntry {
	return SSPSMImmutableGpuPowerControllerStateEntry{SSPSMGpuPowerControllerStateEntry: SSPSMGpuPowerControllerStateEntryFromID(id)}
}

// Ensure SSPSMImmutableGpuPowerControllerStateEntry implements ISSPSMImmutableGpuPowerControllerStateEntry.
var _ ISSPSMImmutableGpuPowerControllerStateEntry = SSPSMImmutableGpuPowerControllerStateEntry{}

// An interface definition for the [SSPSMImmutableGpuPowerControllerStateEntry] class.
//
// # Methods
//
//   - [ISSPSMImmutableGpuPowerControllerStateEntry.InitWithBufRefRawPointer]
type ISSPSMImmutableGpuPowerControllerStateEntry interface {
	ISSPSMGpuPowerControllerStateEntry

	// Topic: Methods

	InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableGpuPowerControllerStateEntry
}

// Init initializes the instance.
func (s SSPSMImmutableGpuPowerControllerStateEntry) Init() SSPSMImmutableGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSPSMImmutableGpuPowerControllerStateEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMImmutableGpuPowerControllerStateEntry) Autorelease() SSPSMImmutableGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSPSMImmutableGpuPowerControllerStateEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMImmutableGpuPowerControllerStateEntry creates a new SSPSMImmutableGpuPowerControllerStateEntry instance.
func NewSSPSMImmutableGpuPowerControllerStateEntry() SSPSMImmutableGpuPowerControllerStateEntry {
	class := getSSPSMImmutableGpuPowerControllerStateEntryClass()
	rv := objc.SendIfResponds[SSPSMImmutableGpuPowerControllerStateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMImmutableGpuPowerControllerStateEntryWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableGpuPowerControllerStateEntry {
	instance := getSSPSMImmutableGpuPowerControllerStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:rawPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableGpuPowerControllerStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return SSPSMImmutableGpuPowerControllerStateEntryFromID(rv)
}

func NewSSPSMImmutableGpuPowerControllerStateEntryWithStateResidencyPercent(state byte, percent byte) SSPSMImmutableGpuPowerControllerStateEntry {
	instance := getSSPSMImmutableGpuPowerControllerStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithState:residencyPercent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableGpuPowerControllerStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithState:residencyPercent:"), state, percent)
	return SSPSMImmutableGpuPowerControllerStateEntryFromID(rv)
}

func (s SSPSMImmutableGpuPowerControllerStateEntry) InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSPSMImmutableGpuPowerControllerStateEntry](s.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return rv
}
