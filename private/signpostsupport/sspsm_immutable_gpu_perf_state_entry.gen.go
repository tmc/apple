// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMImmutableGpuPerfStateEntry] class.
var (
	_SSPSMImmutableGpuPerfStateEntryClass     SSPSMImmutableGpuPerfStateEntryClass
	_SSPSMImmutableGpuPerfStateEntryClassOnce sync.Once
)

func getSSPSMImmutableGpuPerfStateEntryClass() SSPSMImmutableGpuPerfStateEntryClass {
	_SSPSMImmutableGpuPerfStateEntryClassOnce.Do(func() {
		_SSPSMImmutableGpuPerfStateEntryClass = SSPSMImmutableGpuPerfStateEntryClass{class: objc.GetClass("SSPSMImmutableGpuPerfStateEntry")}
	})
	return _SSPSMImmutableGpuPerfStateEntryClass
}

// GetSSPSMImmutableGpuPerfStateEntryClass returns the class object for SSPSMImmutableGpuPerfStateEntry.
func GetSSPSMImmutableGpuPerfStateEntryClass() SSPSMImmutableGpuPerfStateEntryClass {
	return getSSPSMImmutableGpuPerfStateEntryClass()
}

type SSPSMImmutableGpuPerfStateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMImmutableGpuPerfStateEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMImmutableGpuPerfStateEntryClass) Alloc() SSPSMImmutableGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMImmutableGpuPerfStateEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMImmutableGpuPerfStateEntry.InitWithBufRefRawPointer]
type SSPSMImmutableGpuPerfStateEntry struct {
	SSPSMGpuPerfStateEntry
}

// SSPSMImmutableGpuPerfStateEntryFromID constructs a [SSPSMImmutableGpuPerfStateEntry] from an objc.ID.
func SSPSMImmutableGpuPerfStateEntryFromID(id objc.ID) SSPSMImmutableGpuPerfStateEntry {
	return SSPSMImmutableGpuPerfStateEntry{SSPSMGpuPerfStateEntry: SSPSMGpuPerfStateEntryFromID(id)}
}

// Ensure SSPSMImmutableGpuPerfStateEntry implements ISSPSMImmutableGpuPerfStateEntry.
var _ ISSPSMImmutableGpuPerfStateEntry = SSPSMImmutableGpuPerfStateEntry{}

// An interface definition for the [SSPSMImmutableGpuPerfStateEntry] class.
//
// # Methods
//
//   - [ISSPSMImmutableGpuPerfStateEntry.InitWithBufRefRawPointer]
type ISSPSMImmutableGpuPerfStateEntry interface {
	ISSPSMGpuPerfStateEntry

	// Topic: Methods

	InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableGpuPerfStateEntry
}

// Init initializes the instance.
func (s SSPSMImmutableGpuPerfStateEntry) Init() SSPSMImmutableGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMImmutableGpuPerfStateEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMImmutableGpuPerfStateEntry) Autorelease() SSPSMImmutableGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMImmutableGpuPerfStateEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMImmutableGpuPerfStateEntry creates a new SSPSMImmutableGpuPerfStateEntry instance.
func NewSSPSMImmutableGpuPerfStateEntry() SSPSMImmutableGpuPerfStateEntry {
	class := getSSPSMImmutableGpuPerfStateEntryClass()
	rv := objc.SendIfResponds[SSPSMImmutableGpuPerfStateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMImmutableGpuPerfStateEntryWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableGpuPerfStateEntry {
	instance := getSSPSMImmutableGpuPerfStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:rawPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableGpuPerfStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return SSPSMImmutableGpuPerfStateEntryFromID(rv)
}

func NewSSPSMImmutableGpuPerfStateEntryWithStateResidencyPercent(state byte, percent byte) SSPSMImmutableGpuPerfStateEntry {
	instance := getSSPSMImmutableGpuPerfStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithState:residencyPercent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableGpuPerfStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithState:residencyPercent:"), state, percent)
	return SSPSMImmutableGpuPerfStateEntryFromID(rv)
}

func (s SSPSMImmutableGpuPerfStateEntry) InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMImmutableGpuPerfStateEntry](s.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return rv
}
