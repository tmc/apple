// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMImmutableGpuSwPerfStateEntry] class.
var (
	_SSPSMImmutableGpuSwPerfStateEntryClass     SSPSMImmutableGpuSwPerfStateEntryClass
	_SSPSMImmutableGpuSwPerfStateEntryClassOnce sync.Once
)

func getSSPSMImmutableGpuSwPerfStateEntryClass() SSPSMImmutableGpuSwPerfStateEntryClass {
	_SSPSMImmutableGpuSwPerfStateEntryClassOnce.Do(func() {
		_SSPSMImmutableGpuSwPerfStateEntryClass = SSPSMImmutableGpuSwPerfStateEntryClass{class: objc.GetClass("SSPSMImmutableGpuSwPerfStateEntry")}
	})
	return _SSPSMImmutableGpuSwPerfStateEntryClass
}

// GetSSPSMImmutableGpuSwPerfStateEntryClass returns the class object for SSPSMImmutableGpuSwPerfStateEntry.
func GetSSPSMImmutableGpuSwPerfStateEntryClass() SSPSMImmutableGpuSwPerfStateEntryClass {
	return getSSPSMImmutableGpuSwPerfStateEntryClass()
}

type SSPSMImmutableGpuSwPerfStateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMImmutableGpuSwPerfStateEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMImmutableGpuSwPerfStateEntryClass) Alloc() SSPSMImmutableGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMImmutableGpuSwPerfStateEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMImmutableGpuSwPerfStateEntry.InitWithBufRefRawPointer]
type SSPSMImmutableGpuSwPerfStateEntry struct {
	SSPSMGpuSwPerfStateEntry
}

// SSPSMImmutableGpuSwPerfStateEntryFromID constructs a [SSPSMImmutableGpuSwPerfStateEntry] from an objc.ID.
func SSPSMImmutableGpuSwPerfStateEntryFromID(id objc.ID) SSPSMImmutableGpuSwPerfStateEntry {
	return SSPSMImmutableGpuSwPerfStateEntry{SSPSMGpuSwPerfStateEntry: SSPSMGpuSwPerfStateEntryFromID(id)}
}

// Ensure SSPSMImmutableGpuSwPerfStateEntry implements ISSPSMImmutableGpuSwPerfStateEntry.
var _ ISSPSMImmutableGpuSwPerfStateEntry = SSPSMImmutableGpuSwPerfStateEntry{}

// An interface definition for the [SSPSMImmutableGpuSwPerfStateEntry] class.
//
// # Methods
//
//   - [ISSPSMImmutableGpuSwPerfStateEntry.InitWithBufRefRawPointer]
type ISSPSMImmutableGpuSwPerfStateEntry interface {
	ISSPSMGpuSwPerfStateEntry

	// Topic: Methods

	InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableGpuSwPerfStateEntry
}

// Init initializes the instance.
func (s SSPSMImmutableGpuSwPerfStateEntry) Init() SSPSMImmutableGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMImmutableGpuSwPerfStateEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMImmutableGpuSwPerfStateEntry) Autorelease() SSPSMImmutableGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMImmutableGpuSwPerfStateEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMImmutableGpuSwPerfStateEntry creates a new SSPSMImmutableGpuSwPerfStateEntry instance.
func NewSSPSMImmutableGpuSwPerfStateEntry() SSPSMImmutableGpuSwPerfStateEntry {
	class := getSSPSMImmutableGpuSwPerfStateEntryClass()
	rv := objc.SendIfResponds[SSPSMImmutableGpuSwPerfStateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMImmutableGpuSwPerfStateEntryWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableGpuSwPerfStateEntry {
	instance := getSSPSMImmutableGpuSwPerfStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:rawPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableGpuSwPerfStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return SSPSMImmutableGpuSwPerfStateEntryFromID(rv)
}

func NewSSPSMImmutableGpuSwPerfStateEntryWithStateResidencyPercent(state byte, percent byte) SSPSMImmutableGpuSwPerfStateEntry {
	instance := getSSPSMImmutableGpuSwPerfStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithState:residencyPercent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableGpuSwPerfStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithState:residencyPercent:"), state, percent)
	return SSPSMImmutableGpuSwPerfStateEntryFromID(rv)
}

func (s SSPSMImmutableGpuSwPerfStateEntry) InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMImmutableGpuSwPerfStateEntry](s.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return rv
}
