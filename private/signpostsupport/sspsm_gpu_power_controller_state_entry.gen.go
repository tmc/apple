// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMGpuPowerControllerStateEntry] class.
var (
	_SSPSMGpuPowerControllerStateEntryClass     SSPSMGpuPowerControllerStateEntryClass
	_SSPSMGpuPowerControllerStateEntryClassOnce sync.Once
)

func getSSPSMGpuPowerControllerStateEntryClass() SSPSMGpuPowerControllerStateEntryClass {
	_SSPSMGpuPowerControllerStateEntryClassOnce.Do(func() {
		_SSPSMGpuPowerControllerStateEntryClass = SSPSMGpuPowerControllerStateEntryClass{class: objc.GetClass("SSPSMGpuPowerControllerStateEntry")}
	})
	return _SSPSMGpuPowerControllerStateEntryClass
}

// GetSSPSMGpuPowerControllerStateEntryClass returns the class object for SSPSMGpuPowerControllerStateEntry.
func GetSSPSMGpuPowerControllerStateEntryClass() SSPSMGpuPowerControllerStateEntryClass {
	return getSSPSMGpuPowerControllerStateEntryClass()
}

type SSPSMGpuPowerControllerStateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMGpuPowerControllerStateEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMGpuPowerControllerStateEntryClass) Alloc() SSPSMGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSPSMGpuPowerControllerStateEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMGpuPowerControllerStateEntry.CppPointer]
//   - [SSPSMGpuPowerControllerStateEntry.Init_]
//   - [SSPSMGpuPowerControllerStateEntry.ResidencyPercent]
//   - [SSPSMGpuPowerControllerStateEntry.State]
//   - [SSPSMGpuPowerControllerStateEntry.InitWithStateResidencyPercent]
type SSPSMGpuPowerControllerStateEntry struct {
	objectivec.Object
}

// SSPSMGpuPowerControllerStateEntryFromID constructs a [SSPSMGpuPowerControllerStateEntry] from an objc.ID.
func SSPSMGpuPowerControllerStateEntryFromID(id objc.ID) SSPSMGpuPowerControllerStateEntry {
	return SSPSMGpuPowerControllerStateEntry{objectivec.Object{ID: id}}
}

// Ensure SSPSMGpuPowerControllerStateEntry implements ISSPSMGpuPowerControllerStateEntry.
var _ ISSPSMGpuPowerControllerStateEntry = SSPSMGpuPowerControllerStateEntry{}

// An interface definition for the [SSPSMGpuPowerControllerStateEntry] class.
//
// # Methods
//
//   - [ISSPSMGpuPowerControllerStateEntry.CppPointer]
//   - [ISSPSMGpuPowerControllerStateEntry.Init_]
//   - [ISSPSMGpuPowerControllerStateEntry.ResidencyPercent]
//   - [ISSPSMGpuPowerControllerStateEntry.State]
//   - [ISSPSMGpuPowerControllerStateEntry.InitWithStateResidencyPercent]
type ISSPSMGpuPowerControllerStateEntry interface {
	objectivec.IObject

	// Topic: Methods

	CppPointer() objectivec.IObject
	Init_() objectivec.IObject
	ResidencyPercent() byte
	State() byte
	InitWithStateResidencyPercent(state byte, percent byte) SSPSMGpuPowerControllerStateEntry
}

// Init initializes the instance.
func (s SSPSMGpuPowerControllerStateEntry) Init() SSPSMGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSPSMGpuPowerControllerStateEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMGpuPowerControllerStateEntry) Autorelease() SSPSMGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSPSMGpuPowerControllerStateEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMGpuPowerControllerStateEntry creates a new SSPSMGpuPowerControllerStateEntry instance.
func NewSSPSMGpuPowerControllerStateEntry() SSPSMGpuPowerControllerStateEntry {
	class := getSSPSMGpuPowerControllerStateEntryClass()
	rv := objc.SendIfResponds[SSPSMGpuPowerControllerStateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMGpuPowerControllerStateEntryWithStateResidencyPercent(state byte, percent byte) SSPSMGpuPowerControllerStateEntry {
	instance := getSSPSMGpuPowerControllerStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithState:residencyPercent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMGpuPowerControllerStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithState:residencyPercent:"), state, percent)
	return SSPSMGpuPowerControllerStateEntryFromID(rv)
}

func NewSSPSMGpuPowerControllerStateEntry_() SSPSMGpuPowerControllerStateEntry {
	instance := getSSPSMGpuPowerControllerStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init_")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMGpuPowerControllerStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init_"))
	return SSPSMGpuPowerControllerStateEntryFromID(rv)
}

func (s SSPSMGpuPowerControllerStateEntry) Init_() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("init_"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMGpuPowerControllerStateEntry) InitWithStateResidencyPercent(state byte, percent byte) SSPSMGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSPSMGpuPowerControllerStateEntry](s.ID, objc.Sel("initWithState:residencyPercent:"), state, percent)
	return rv
}

func (s SSPSMGpuPowerControllerStateEntry) CppPointer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cppPointer"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMGpuPowerControllerStateEntry) ResidencyPercent() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("residencyPercent"))
	return rv
}
func (s SSPSMGpuPowerControllerStateEntry) State() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("state"))
	return rv
}
