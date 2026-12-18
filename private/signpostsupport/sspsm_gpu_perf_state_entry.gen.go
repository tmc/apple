// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMGpuPerfStateEntry] class.
var (
	_SSPSMGpuPerfStateEntryClass     SSPSMGpuPerfStateEntryClass
	_SSPSMGpuPerfStateEntryClassOnce sync.Once
)

func getSSPSMGpuPerfStateEntryClass() SSPSMGpuPerfStateEntryClass {
	_SSPSMGpuPerfStateEntryClassOnce.Do(func() {
		_SSPSMGpuPerfStateEntryClass = SSPSMGpuPerfStateEntryClass{class: objc.GetClass("SSPSMGpuPerfStateEntry")}
	})
	return _SSPSMGpuPerfStateEntryClass
}

// GetSSPSMGpuPerfStateEntryClass returns the class object for SSPSMGpuPerfStateEntry.
func GetSSPSMGpuPerfStateEntryClass() SSPSMGpuPerfStateEntryClass {
	return getSSPSMGpuPerfStateEntryClass()
}

type SSPSMGpuPerfStateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMGpuPerfStateEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMGpuPerfStateEntryClass) Alloc() SSPSMGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMGpuPerfStateEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMGpuPerfStateEntry.CppPointer]
//   - [SSPSMGpuPerfStateEntry.Init_]
//   - [SSPSMGpuPerfStateEntry.ResidencyPercent]
//   - [SSPSMGpuPerfStateEntry.State]
//   - [SSPSMGpuPerfStateEntry.InitWithStateResidencyPercent]
type SSPSMGpuPerfStateEntry struct {
	objectivec.Object
}

// SSPSMGpuPerfStateEntryFromID constructs a [SSPSMGpuPerfStateEntry] from an objc.ID.
func SSPSMGpuPerfStateEntryFromID(id objc.ID) SSPSMGpuPerfStateEntry {
	return SSPSMGpuPerfStateEntry{objectivec.Object{ID: id}}
}

// Ensure SSPSMGpuPerfStateEntry implements ISSPSMGpuPerfStateEntry.
var _ ISSPSMGpuPerfStateEntry = SSPSMGpuPerfStateEntry{}

// An interface definition for the [SSPSMGpuPerfStateEntry] class.
//
// # Methods
//
//   - [ISSPSMGpuPerfStateEntry.CppPointer]
//   - [ISSPSMGpuPerfStateEntry.Init_]
//   - [ISSPSMGpuPerfStateEntry.ResidencyPercent]
//   - [ISSPSMGpuPerfStateEntry.State]
//   - [ISSPSMGpuPerfStateEntry.InitWithStateResidencyPercent]
type ISSPSMGpuPerfStateEntry interface {
	objectivec.IObject

	// Topic: Methods

	CppPointer() objectivec.IObject
	Init_() objectivec.IObject
	ResidencyPercent() byte
	State() byte
	InitWithStateResidencyPercent(state byte, percent byte) SSPSMGpuPerfStateEntry
}

// Init initializes the instance.
func (s SSPSMGpuPerfStateEntry) Init() SSPSMGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMGpuPerfStateEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMGpuPerfStateEntry) Autorelease() SSPSMGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMGpuPerfStateEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMGpuPerfStateEntry creates a new SSPSMGpuPerfStateEntry instance.
func NewSSPSMGpuPerfStateEntry() SSPSMGpuPerfStateEntry {
	class := getSSPSMGpuPerfStateEntryClass()
	rv := objc.SendIfResponds[SSPSMGpuPerfStateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMGpuPerfStateEntryWithStateResidencyPercent(state byte, percent byte) SSPSMGpuPerfStateEntry {
	instance := getSSPSMGpuPerfStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithState:residencyPercent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMGpuPerfStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithState:residencyPercent:"), state, percent)
	return SSPSMGpuPerfStateEntryFromID(rv)
}

func NewSSPSMGpuPerfStateEntry_() SSPSMGpuPerfStateEntry {
	instance := getSSPSMGpuPerfStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init_")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMGpuPerfStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init_"))
	return SSPSMGpuPerfStateEntryFromID(rv)
}

func (s SSPSMGpuPerfStateEntry) Init_() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("init_"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMGpuPerfStateEntry) InitWithStateResidencyPercent(state byte, percent byte) SSPSMGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMGpuPerfStateEntry](s.ID, objc.Sel("initWithState:residencyPercent:"), state, percent)
	return rv
}

func (s SSPSMGpuPerfStateEntry) CppPointer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cppPointer"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMGpuPerfStateEntry) ResidencyPercent() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("residencyPercent"))
	return rv
}
func (s SSPSMGpuPerfStateEntry) State() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("state"))
	return rv
}
