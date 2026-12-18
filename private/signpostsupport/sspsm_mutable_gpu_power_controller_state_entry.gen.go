// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SSPSMMutableGpuPowerControllerStateEntry] class.
var (
	_SSPSMMutableGpuPowerControllerStateEntryClass     SSPSMMutableGpuPowerControllerStateEntryClass
	_SSPSMMutableGpuPowerControllerStateEntryClassOnce sync.Once
)

func getSSPSMMutableGpuPowerControllerStateEntryClass() SSPSMMutableGpuPowerControllerStateEntryClass {
	_SSPSMMutableGpuPowerControllerStateEntryClassOnce.Do(func() {
		_SSPSMMutableGpuPowerControllerStateEntryClass = SSPSMMutableGpuPowerControllerStateEntryClass{class: objc.GetClass("SSPSMMutableGpuPowerControllerStateEntry")}
	})
	return _SSPSMMutableGpuPowerControllerStateEntryClass
}

// GetSSPSMMutableGpuPowerControllerStateEntryClass returns the class object for SSPSMMutableGpuPowerControllerStateEntry.
func GetSSPSMMutableGpuPowerControllerStateEntryClass() SSPSMMutableGpuPowerControllerStateEntryClass {
	return getSSPSMMutableGpuPowerControllerStateEntryClass()
}

type SSPSMMutableGpuPowerControllerStateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMMutableGpuPowerControllerStateEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMMutableGpuPowerControllerStateEntryClass) Alloc() SSPSMMutableGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSPSMMutableGpuPowerControllerStateEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMMutableGpuPowerControllerStateEntry.SetResidencyPercent]
//   - [SSPSMMutableGpuPowerControllerStateEntry.SetState]
type SSPSMMutableGpuPowerControllerStateEntry struct {
	SSPSMGpuPowerControllerStateEntry
}

// SSPSMMutableGpuPowerControllerStateEntryFromID constructs a [SSPSMMutableGpuPowerControllerStateEntry] from an objc.ID.
func SSPSMMutableGpuPowerControllerStateEntryFromID(id objc.ID) SSPSMMutableGpuPowerControllerStateEntry {
	return SSPSMMutableGpuPowerControllerStateEntry{SSPSMGpuPowerControllerStateEntry: SSPSMGpuPowerControllerStateEntryFromID(id)}
}

// Ensure SSPSMMutableGpuPowerControllerStateEntry implements ISSPSMMutableGpuPowerControllerStateEntry.
var _ ISSPSMMutableGpuPowerControllerStateEntry = SSPSMMutableGpuPowerControllerStateEntry{}

// An interface definition for the [SSPSMMutableGpuPowerControllerStateEntry] class.
//
// # Methods
//
//   - [ISSPSMMutableGpuPowerControllerStateEntry.SetResidencyPercent]
//   - [ISSPSMMutableGpuPowerControllerStateEntry.SetState]
type ISSPSMMutableGpuPowerControllerStateEntry interface {
	ISSPSMGpuPowerControllerStateEntry

	// Topic: Methods

	SetResidencyPercent(value byte)
	SetState(value byte)
}

// Init initializes the instance.
func (s SSPSMMutableGpuPowerControllerStateEntry) Init() SSPSMMutableGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSPSMMutableGpuPowerControllerStateEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMMutableGpuPowerControllerStateEntry) Autorelease() SSPSMMutableGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSPSMMutableGpuPowerControllerStateEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMMutableGpuPowerControllerStateEntry creates a new SSPSMMutableGpuPowerControllerStateEntry instance.
func NewSSPSMMutableGpuPowerControllerStateEntry() SSPSMMutableGpuPowerControllerStateEntry {
	class := getSSPSMMutableGpuPowerControllerStateEntryClass()
	rv := objc.SendIfResponds[SSPSMMutableGpuPowerControllerStateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMMutableGpuPowerControllerStateEntryWithStateResidencyPercent(state byte, percent byte) SSPSMMutableGpuPowerControllerStateEntry {
	instance := getSSPSMMutableGpuPowerControllerStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithState:residencyPercent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMMutableGpuPowerControllerStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithState:residencyPercent:"), state, percent)
	return SSPSMMutableGpuPowerControllerStateEntryFromID(rv)
}

// SetResidencyPercent sets the residencyPercent property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableGpuPowerControllerStateEntry/residencyPercent
func (s SSPSMMutableGpuPowerControllerStateEntry) SetResidencyPercent(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setResidencyPercent:"), value)
}

// SetState sets the state property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableGpuPowerControllerStateEntry/state
func (s SSPSMMutableGpuPowerControllerStateEntry) SetState(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setState:"), value)
}
