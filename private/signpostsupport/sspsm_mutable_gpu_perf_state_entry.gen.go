// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SSPSMMutableGpuPerfStateEntry] class.
var (
	_SSPSMMutableGpuPerfStateEntryClass     SSPSMMutableGpuPerfStateEntryClass
	_SSPSMMutableGpuPerfStateEntryClassOnce sync.Once
)

func getSSPSMMutableGpuPerfStateEntryClass() SSPSMMutableGpuPerfStateEntryClass {
	_SSPSMMutableGpuPerfStateEntryClassOnce.Do(func() {
		_SSPSMMutableGpuPerfStateEntryClass = SSPSMMutableGpuPerfStateEntryClass{class: objc.GetClass("SSPSMMutableGpuPerfStateEntry")}
	})
	return _SSPSMMutableGpuPerfStateEntryClass
}

// GetSSPSMMutableGpuPerfStateEntryClass returns the class object for SSPSMMutableGpuPerfStateEntry.
func GetSSPSMMutableGpuPerfStateEntryClass() SSPSMMutableGpuPerfStateEntryClass {
	return getSSPSMMutableGpuPerfStateEntryClass()
}

type SSPSMMutableGpuPerfStateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMMutableGpuPerfStateEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMMutableGpuPerfStateEntryClass) Alloc() SSPSMMutableGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMMutableGpuPerfStateEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMMutableGpuPerfStateEntry.SetResidencyPercent]
//   - [SSPSMMutableGpuPerfStateEntry.SetState]
type SSPSMMutableGpuPerfStateEntry struct {
	SSPSMGpuPerfStateEntry
}

// SSPSMMutableGpuPerfStateEntryFromID constructs a [SSPSMMutableGpuPerfStateEntry] from an objc.ID.
func SSPSMMutableGpuPerfStateEntryFromID(id objc.ID) SSPSMMutableGpuPerfStateEntry {
	return SSPSMMutableGpuPerfStateEntry{SSPSMGpuPerfStateEntry: SSPSMGpuPerfStateEntryFromID(id)}
}

// Ensure SSPSMMutableGpuPerfStateEntry implements ISSPSMMutableGpuPerfStateEntry.
var _ ISSPSMMutableGpuPerfStateEntry = SSPSMMutableGpuPerfStateEntry{}

// An interface definition for the [SSPSMMutableGpuPerfStateEntry] class.
//
// # Methods
//
//   - [ISSPSMMutableGpuPerfStateEntry.SetResidencyPercent]
//   - [ISSPSMMutableGpuPerfStateEntry.SetState]
type ISSPSMMutableGpuPerfStateEntry interface {
	ISSPSMGpuPerfStateEntry

	// Topic: Methods

	SetResidencyPercent(value byte)
	SetState(value byte)
}

// Init initializes the instance.
func (s SSPSMMutableGpuPerfStateEntry) Init() SSPSMMutableGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMMutableGpuPerfStateEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMMutableGpuPerfStateEntry) Autorelease() SSPSMMutableGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMMutableGpuPerfStateEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMMutableGpuPerfStateEntry creates a new SSPSMMutableGpuPerfStateEntry instance.
func NewSSPSMMutableGpuPerfStateEntry() SSPSMMutableGpuPerfStateEntry {
	class := getSSPSMMutableGpuPerfStateEntryClass()
	rv := objc.SendIfResponds[SSPSMMutableGpuPerfStateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMMutableGpuPerfStateEntryWithStateResidencyPercent(state byte, percent byte) SSPSMMutableGpuPerfStateEntry {
	instance := getSSPSMMutableGpuPerfStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithState:residencyPercent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMMutableGpuPerfStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithState:residencyPercent:"), state, percent)
	return SSPSMMutableGpuPerfStateEntryFromID(rv)
}

// SetResidencyPercent sets the residencyPercent property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableGpuPerfStateEntry/residencyPercent
func (s SSPSMMutableGpuPerfStateEntry) SetResidencyPercent(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setResidencyPercent:"), value)
}

// SetState sets the state property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableGpuPerfStateEntry/state
func (s SSPSMMutableGpuPerfStateEntry) SetState(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setState:"), value)
}
