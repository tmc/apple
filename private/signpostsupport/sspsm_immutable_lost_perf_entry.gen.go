// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMImmutableLostPerfEntry] class.
var (
	_SSPSMImmutableLostPerfEntryClass     SSPSMImmutableLostPerfEntryClass
	_SSPSMImmutableLostPerfEntryClassOnce sync.Once
)

func getSSPSMImmutableLostPerfEntryClass() SSPSMImmutableLostPerfEntryClass {
	_SSPSMImmutableLostPerfEntryClassOnce.Do(func() {
		_SSPSMImmutableLostPerfEntryClass = SSPSMImmutableLostPerfEntryClass{class: objc.GetClass("SSPSMImmutableLostPerfEntry")}
	})
	return _SSPSMImmutableLostPerfEntryClass
}

// GetSSPSMImmutableLostPerfEntryClass returns the class object for SSPSMImmutableLostPerfEntry.
func GetSSPSMImmutableLostPerfEntryClass() SSPSMImmutableLostPerfEntryClass {
	return getSSPSMImmutableLostPerfEntryClass()
}

type SSPSMImmutableLostPerfEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMImmutableLostPerfEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMImmutableLostPerfEntryClass) Alloc() SSPSMImmutableLostPerfEntry {
	rv := objc.SendIfResponds[SSPSMImmutableLostPerfEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMImmutableLostPerfEntry.InitWithBufRefRawPointer]
type SSPSMImmutableLostPerfEntry struct {
	SSPSMLostPerfEntry
}

// SSPSMImmutableLostPerfEntryFromID constructs a [SSPSMImmutableLostPerfEntry] from an objc.ID.
func SSPSMImmutableLostPerfEntryFromID(id objc.ID) SSPSMImmutableLostPerfEntry {
	return SSPSMImmutableLostPerfEntry{SSPSMLostPerfEntry: SSPSMLostPerfEntryFromID(id)}
}

// Ensure SSPSMImmutableLostPerfEntry implements ISSPSMImmutableLostPerfEntry.
var _ ISSPSMImmutableLostPerfEntry = SSPSMImmutableLostPerfEntry{}

// An interface definition for the [SSPSMImmutableLostPerfEntry] class.
//
// # Methods
//
//   - [ISSPSMImmutableLostPerfEntry.InitWithBufRefRawPointer]
type ISSPSMImmutableLostPerfEntry interface {
	ISSPSMLostPerfEntry

	// Topic: Methods

	InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableLostPerfEntry
}

// Init initializes the instance.
func (s SSPSMImmutableLostPerfEntry) Init() SSPSMImmutableLostPerfEntry {
	rv := objc.SendIfResponds[SSPSMImmutableLostPerfEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMImmutableLostPerfEntry) Autorelease() SSPSMImmutableLostPerfEntry {
	rv := objc.SendIfResponds[SSPSMImmutableLostPerfEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMImmutableLostPerfEntry creates a new SSPSMImmutableLostPerfEntry instance.
func NewSSPSMImmutableLostPerfEntry() SSPSMImmutableLostPerfEntry {
	class := getSSPSMImmutableLostPerfEntryClass()
	rv := objc.SendIfResponds[SSPSMImmutableLostPerfEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMImmutableLostPerfEntryWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableLostPerfEntry {
	instance := getSSPSMImmutableLostPerfEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:rawPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableLostPerfEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return SSPSMImmutableLostPerfEntryFromID(rv)
}

func NewSSPSMImmutableLostPerfEntryWithReasonResidencyPercent(reason byte, percent byte) SSPSMImmutableLostPerfEntry {
	instance := getSSPSMImmutableLostPerfEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithReason:residencyPercent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableLostPerfEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithReason:residencyPercent:"), reason, percent)
	return SSPSMImmutableLostPerfEntryFromID(rv)
}

func (s SSPSMImmutableLostPerfEntry) InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableLostPerfEntry {
	rv := objc.SendIfResponds[SSPSMImmutableLostPerfEntry](s.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return rv
}
