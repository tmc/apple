// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMGpuSwPerfStateEntry] class.
var (
	_SSPSMGpuSwPerfStateEntryClass     SSPSMGpuSwPerfStateEntryClass
	_SSPSMGpuSwPerfStateEntryClassOnce sync.Once
)

func getSSPSMGpuSwPerfStateEntryClass() SSPSMGpuSwPerfStateEntryClass {
	_SSPSMGpuSwPerfStateEntryClassOnce.Do(func() {
		_SSPSMGpuSwPerfStateEntryClass = SSPSMGpuSwPerfStateEntryClass{class: objc.GetClass("SSPSMGpuSwPerfStateEntry")}
	})
	return _SSPSMGpuSwPerfStateEntryClass
}

// GetSSPSMGpuSwPerfStateEntryClass returns the class object for SSPSMGpuSwPerfStateEntry.
func GetSSPSMGpuSwPerfStateEntryClass() SSPSMGpuSwPerfStateEntryClass {
	return getSSPSMGpuSwPerfStateEntryClass()
}

type SSPSMGpuSwPerfStateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMGpuSwPerfStateEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMGpuSwPerfStateEntryClass) Alloc() SSPSMGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMGpuSwPerfStateEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMGpuSwPerfStateEntry.CppPointer]
//   - [SSPSMGpuSwPerfStateEntry.Init_]
//   - [SSPSMGpuSwPerfStateEntry.ResidencyPercent]
//   - [SSPSMGpuSwPerfStateEntry.State]
//   - [SSPSMGpuSwPerfStateEntry.InitWithStateResidencyPercent]
type SSPSMGpuSwPerfStateEntry struct {
	objectivec.Object
}

// SSPSMGpuSwPerfStateEntryFromID constructs a [SSPSMGpuSwPerfStateEntry] from an objc.ID.
func SSPSMGpuSwPerfStateEntryFromID(id objc.ID) SSPSMGpuSwPerfStateEntry {
	return SSPSMGpuSwPerfStateEntry{objectivec.Object{ID: id}}
}

// Ensure SSPSMGpuSwPerfStateEntry implements ISSPSMGpuSwPerfStateEntry.
var _ ISSPSMGpuSwPerfStateEntry = SSPSMGpuSwPerfStateEntry{}

// An interface definition for the [SSPSMGpuSwPerfStateEntry] class.
//
// # Methods
//
//   - [ISSPSMGpuSwPerfStateEntry.CppPointer]
//   - [ISSPSMGpuSwPerfStateEntry.Init_]
//   - [ISSPSMGpuSwPerfStateEntry.ResidencyPercent]
//   - [ISSPSMGpuSwPerfStateEntry.State]
//   - [ISSPSMGpuSwPerfStateEntry.InitWithStateResidencyPercent]
type ISSPSMGpuSwPerfStateEntry interface {
	objectivec.IObject

	// Topic: Methods

	CppPointer() objectivec.IObject
	Init_() objectivec.IObject
	ResidencyPercent() byte
	State() byte
	InitWithStateResidencyPercent(state byte, percent byte) SSPSMGpuSwPerfStateEntry
}

// Init initializes the instance.
func (s SSPSMGpuSwPerfStateEntry) Init() SSPSMGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMGpuSwPerfStateEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMGpuSwPerfStateEntry) Autorelease() SSPSMGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMGpuSwPerfStateEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMGpuSwPerfStateEntry creates a new SSPSMGpuSwPerfStateEntry instance.
func NewSSPSMGpuSwPerfStateEntry() SSPSMGpuSwPerfStateEntry {
	class := getSSPSMGpuSwPerfStateEntryClass()
	rv := objc.SendIfResponds[SSPSMGpuSwPerfStateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMGpuSwPerfStateEntryWithStateResidencyPercent(state byte, percent byte) SSPSMGpuSwPerfStateEntry {
	instance := getSSPSMGpuSwPerfStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithState:residencyPercent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMGpuSwPerfStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithState:residencyPercent:"), state, percent)
	return SSPSMGpuSwPerfStateEntryFromID(rv)
}

func NewSSPSMGpuSwPerfStateEntry_() SSPSMGpuSwPerfStateEntry {
	instance := getSSPSMGpuSwPerfStateEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init_")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMGpuSwPerfStateEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init_"))
	return SSPSMGpuSwPerfStateEntryFromID(rv)
}

func (s SSPSMGpuSwPerfStateEntry) Init_() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("init_"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMGpuSwPerfStateEntry) InitWithStateResidencyPercent(state byte, percent byte) SSPSMGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSPSMGpuSwPerfStateEntry](s.ID, objc.Sel("initWithState:residencyPercent:"), state, percent)
	return rv
}

func (s SSPSMGpuSwPerfStateEntry) CppPointer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cppPointer"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMGpuSwPerfStateEntry) ResidencyPercent() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("residencyPercent"))
	return rv
}
func (s SSPSMGpuSwPerfStateEntry) State() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("state"))
	return rv
}
