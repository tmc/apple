// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMImmutableQoSEntry] class.
var (
	_SSPSMImmutableQoSEntryClass     SSPSMImmutableQoSEntryClass
	_SSPSMImmutableQoSEntryClassOnce sync.Once
)

func getSSPSMImmutableQoSEntryClass() SSPSMImmutableQoSEntryClass {
	_SSPSMImmutableQoSEntryClassOnce.Do(func() {
		_SSPSMImmutableQoSEntryClass = SSPSMImmutableQoSEntryClass{class: objc.GetClass("SSPSMImmutableQoSEntry")}
	})
	return _SSPSMImmutableQoSEntryClass
}

// GetSSPSMImmutableQoSEntryClass returns the class object for SSPSMImmutableQoSEntry.
func GetSSPSMImmutableQoSEntryClass() SSPSMImmutableQoSEntryClass {
	return getSSPSMImmutableQoSEntryClass()
}

type SSPSMImmutableQoSEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMImmutableQoSEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMImmutableQoSEntryClass) Alloc() SSPSMImmutableQoSEntry {
	rv := objc.SendIfResponds[SSPSMImmutableQoSEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMImmutableQoSEntry.InitWithBufRefRawPointer]
type SSPSMImmutableQoSEntry struct {
	SSPSMQoSEntry
}

// SSPSMImmutableQoSEntryFromID constructs a [SSPSMImmutableQoSEntry] from an objc.ID.
func SSPSMImmutableQoSEntryFromID(id objc.ID) SSPSMImmutableQoSEntry {
	return SSPSMImmutableQoSEntry{SSPSMQoSEntry: SSPSMQoSEntryFromID(id)}
}

// Ensure SSPSMImmutableQoSEntry implements ISSPSMImmutableQoSEntry.
var _ ISSPSMImmutableQoSEntry = SSPSMImmutableQoSEntry{}

// An interface definition for the [SSPSMImmutableQoSEntry] class.
//
// # Methods
//
//   - [ISSPSMImmutableQoSEntry.InitWithBufRefRawPointer]
type ISSPSMImmutableQoSEntry interface {
	ISSPSMQoSEntry

	// Topic: Methods

	InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableQoSEntry
}

// Init initializes the instance.
func (s SSPSMImmutableQoSEntry) Init() SSPSMImmutableQoSEntry {
	rv := objc.SendIfResponds[SSPSMImmutableQoSEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMImmutableQoSEntry) Autorelease() SSPSMImmutableQoSEntry {
	rv := objc.SendIfResponds[SSPSMImmutableQoSEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMImmutableQoSEntry creates a new SSPSMImmutableQoSEntry instance.
func NewSSPSMImmutableQoSEntry() SSPSMImmutableQoSEntry {
	class := getSSPSMImmutableQoSEntryClass()
	rv := objc.SendIfResponds[SSPSMImmutableQoSEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMImmutableQoSEntryWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableQoSEntry {
	instance := getSSPSMImmutableQoSEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:rawPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableQoSEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return SSPSMImmutableQoSEntryFromID(rv)
}

func NewSSPSMImmutableQoSEntryWithQosClassAccumulatedMs(class byte, ms uint32) SSPSMImmutableQoSEntry {
	instance := getSSPSMImmutableQoSEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithQosClass:accumulatedMs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableQoSEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithQosClass:accumulatedMs:"), class, ms)
	return SSPSMImmutableQoSEntryFromID(rv)
}

func (s SSPSMImmutableQoSEntry) InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableQoSEntry {
	rv := objc.SendIfResponds[SSPSMImmutableQoSEntry](s.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return rv
}
