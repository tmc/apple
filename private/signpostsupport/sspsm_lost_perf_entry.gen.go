// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMLostPerfEntry] class.
var (
	_SSPSMLostPerfEntryClass     SSPSMLostPerfEntryClass
	_SSPSMLostPerfEntryClassOnce sync.Once
)

func getSSPSMLostPerfEntryClass() SSPSMLostPerfEntryClass {
	_SSPSMLostPerfEntryClassOnce.Do(func() {
		_SSPSMLostPerfEntryClass = SSPSMLostPerfEntryClass{class: objc.GetClass("SSPSMLostPerfEntry")}
	})
	return _SSPSMLostPerfEntryClass
}

// GetSSPSMLostPerfEntryClass returns the class object for SSPSMLostPerfEntry.
func GetSSPSMLostPerfEntryClass() SSPSMLostPerfEntryClass {
	return getSSPSMLostPerfEntryClass()
}

type SSPSMLostPerfEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMLostPerfEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMLostPerfEntryClass) Alloc() SSPSMLostPerfEntry {
	rv := objc.SendIfResponds[SSPSMLostPerfEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMLostPerfEntry.CppPointer]
//   - [SSPSMLostPerfEntry.Init_]
//   - [SSPSMLostPerfEntry.Reason]
//   - [SSPSMLostPerfEntry.ResidencyPercent]
//   - [SSPSMLostPerfEntry.InitWithReasonResidencyPercent]
type SSPSMLostPerfEntry struct {
	objectivec.Object
}

// SSPSMLostPerfEntryFromID constructs a [SSPSMLostPerfEntry] from an objc.ID.
func SSPSMLostPerfEntryFromID(id objc.ID) SSPSMLostPerfEntry {
	return SSPSMLostPerfEntry{objectivec.Object{ID: id}}
}

// Ensure SSPSMLostPerfEntry implements ISSPSMLostPerfEntry.
var _ ISSPSMLostPerfEntry = SSPSMLostPerfEntry{}

// An interface definition for the [SSPSMLostPerfEntry] class.
//
// # Methods
//
//   - [ISSPSMLostPerfEntry.CppPointer]
//   - [ISSPSMLostPerfEntry.Init_]
//   - [ISSPSMLostPerfEntry.Reason]
//   - [ISSPSMLostPerfEntry.ResidencyPercent]
//   - [ISSPSMLostPerfEntry.InitWithReasonResidencyPercent]
type ISSPSMLostPerfEntry interface {
	objectivec.IObject

	// Topic: Methods

	CppPointer() objectivec.IObject
	Init_() objectivec.IObject
	Reason() byte
	ResidencyPercent() byte
	InitWithReasonResidencyPercent(reason byte, percent byte) SSPSMLostPerfEntry
}

// Init initializes the instance.
func (s SSPSMLostPerfEntry) Init() SSPSMLostPerfEntry {
	rv := objc.SendIfResponds[SSPSMLostPerfEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMLostPerfEntry) Autorelease() SSPSMLostPerfEntry {
	rv := objc.SendIfResponds[SSPSMLostPerfEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMLostPerfEntry creates a new SSPSMLostPerfEntry instance.
func NewSSPSMLostPerfEntry() SSPSMLostPerfEntry {
	class := getSSPSMLostPerfEntryClass()
	rv := objc.SendIfResponds[SSPSMLostPerfEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMLostPerfEntryWithReasonResidencyPercent(reason byte, percent byte) SSPSMLostPerfEntry {
	instance := getSSPSMLostPerfEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithReason:residencyPercent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMLostPerfEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithReason:residencyPercent:"), reason, percent)
	return SSPSMLostPerfEntryFromID(rv)
}

func NewSSPSMLostPerfEntry_() SSPSMLostPerfEntry {
	instance := getSSPSMLostPerfEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init_")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMLostPerfEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init_"))
	return SSPSMLostPerfEntryFromID(rv)
}

func (s SSPSMLostPerfEntry) Init_() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("init_"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMLostPerfEntry) InitWithReasonResidencyPercent(reason byte, percent byte) SSPSMLostPerfEntry {
	rv := objc.SendIfResponds[SSPSMLostPerfEntry](s.ID, objc.Sel("initWithReason:residencyPercent:"), reason, percent)
	return rv
}

func (s SSPSMLostPerfEntry) CppPointer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cppPointer"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMLostPerfEntry) Reason() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("reason"))
	return rv
}
func (s SSPSMLostPerfEntry) ResidencyPercent() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("residencyPercent"))
	return rv
}
