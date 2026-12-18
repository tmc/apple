// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SSPSMMutableGpuSwPerfStateEntry] class.
var (
	_SSPSMMutableGpuSwPerfStateEntryClass     SSPSMMutableGpuSwPerfStateEntryClass
	_SSPSMMutableGpuSwPerfStateEntryClassOnce sync.Once
)

func getSSPSMMutableGpuSwPerfStateEntryClass() SSPSMMutableGpuSwPerfStateEntryClass {
	_SSPSMMutableGpuSwPerfStateEntryClassOnce.Do(func() {
		_SSPSMMutableGpuSwPerfStateEntryClass = SSPSMMutableGpuSwPerfStateEntryClass{class: objc.GetClass("SSPSMMutableGpuSwPerfStateEntry")}
	})
	return _SSPSMMutableGpuSwPerfStateEntryClass
}

// GetSSPSMMutableGpuSwPerfStateEntryClass returns the class object for SSPSMMutableGpuSwPerfStateEntry.
func GetSSPSMMutableGpuSwPerfStateEntryClass() SSPSMMutableGpuSwPerfStateEntryClass {
	return getSSPSMMutableGpuSwPerfStateEntryClass()
}

type SSPSMMutableGpuSwPerfStateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMMutableGpuSwPerfStateEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMMutableGpuSwPerfStateEntryClass) Alloc() SSPSMMutableGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMMutableGpuSwPerfStateEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMMutableGpuSwPerfStateEntry.SetResidencyPercent]
//   - [SSPSMMutableGpuSwPerfStateEntry.SetState]
type SSPSMMutableGpuSwPerfStateEntry struct {
	SSPSMGpuSwPerfStateEntry
}

// SSPSMMutableGpuSwPerfStateEntryFromID constructs a [SSPSMMutableGpuSwPerfStateEntry] from an objc.ID.
func SSPSMMutableGpuSwPerfStateEntryFromID(id objc.ID) SSPSMMutableGpuSwPerfStateEntry {
	return SSPSMMutableGpuSwPerfStateEntry{SSPSMGpuSwPerfStateEntry: SSPSMGpuSwPerfStateEntryFromID(id)}
}

// Ensure SSPSMMutableGpuSwPerfStateEntry implements ISSPSMMutableGpuSwPerfStateEntry.
var _ ISSPSMMutableGpuSwPerfStateEntry = SSPSMMutableGpuSwPerfStateEntry{}

// An interface definition for the [SSPSMMutableGpuSwPerfStateEntry] class.
//
// # Methods
//
//   - [ISSPSMMutableGpuSwPerfStateEntry.SetResidencyPercent]
//   - [ISSPSMMutableGpuSwPerfStateEntry.SetState]
type ISSPSMMutableGpuSwPerfStateEntry interface {
	ISSPSMGpuSwPerfStateEntry

	// Topic: Methods

	SetResidencyPercent(value byte)
	SetState(value byte)
}

// Init initializes the instance.
func (s SSPSMMutableGpuSwPerfStateEntry) Init() SSPSMMutableGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMMutableGpuSwPerfStateEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMMutableGpuSwPerfStateEntry) Autorelease() SSPSMMutableGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMMutableGpuSwPerfStateEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMMutableGpuSwPerfStateEntry creates a new SSPSMMutableGpuSwPerfStateEntry instance.
func NewSSPSMMutableGpuSwPerfStateEntry() SSPSMMutableGpuSwPerfStateEntry {
	class := getSSPSMMutableGpuSwPerfStateEntryClass()
	rv := objc.SendIfResponds[SSPSMMutableGpuSwPerfStateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMMutableGpuSwPerfStateEntryWithStateResidencyPercent(state byte, percent byte) SSPSMMutableGpuSwPerfStateEntry {
	instance := getSSPSMMutableGpuSwPerfStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithState:residencyPercent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMMutableGpuSwPerfStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithState:residencyPercent:"), state, percent)
	return SSPSMMutableGpuSwPerfStateEntryFromID(rv)
}

// SetResidencyPercent sets the residencyPercent property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableGpuSwPerfStateEntry/residencyPercent
func (s SSPSMMutableGpuSwPerfStateEntry) SetResidencyPercent(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setResidencyPercent:"), value)
}

// SetState sets the state property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableGpuSwPerfStateEntry/state
func (s SSPSMMutableGpuSwPerfStateEntry) SetState(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setState:"), value)
}
