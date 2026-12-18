// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SSPSMMutableQoSEntry] class.
var (
	_SSPSMMutableQoSEntryClass     SSPSMMutableQoSEntryClass
	_SSPSMMutableQoSEntryClassOnce sync.Once
)

func getSSPSMMutableQoSEntryClass() SSPSMMutableQoSEntryClass {
	_SSPSMMutableQoSEntryClassOnce.Do(func() {
		_SSPSMMutableQoSEntryClass = SSPSMMutableQoSEntryClass{class: objc.GetClass("SSPSMMutableQoSEntry")}
	})
	return _SSPSMMutableQoSEntryClass
}

// GetSSPSMMutableQoSEntryClass returns the class object for SSPSMMutableQoSEntry.
func GetSSPSMMutableQoSEntryClass() SSPSMMutableQoSEntryClass {
	return getSSPSMMutableQoSEntryClass()
}

type SSPSMMutableQoSEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMMutableQoSEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMMutableQoSEntryClass) Alloc() SSPSMMutableQoSEntry {
	rv := objc.SendIfResponds[SSPSMMutableQoSEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMMutableQoSEntry.SetAccumulatedMs]
//   - [SSPSMMutableQoSEntry.SetQosClass]
type SSPSMMutableQoSEntry struct {
	SSPSMQoSEntry
}

// SSPSMMutableQoSEntryFromID constructs a [SSPSMMutableQoSEntry] from an objc.ID.
func SSPSMMutableQoSEntryFromID(id objc.ID) SSPSMMutableQoSEntry {
	return SSPSMMutableQoSEntry{SSPSMQoSEntry: SSPSMQoSEntryFromID(id)}
}

// Ensure SSPSMMutableQoSEntry implements ISSPSMMutableQoSEntry.
var _ ISSPSMMutableQoSEntry = SSPSMMutableQoSEntry{}

// An interface definition for the [SSPSMMutableQoSEntry] class.
//
// # Methods
//
//   - [ISSPSMMutableQoSEntry.SetAccumulatedMs]
//   - [ISSPSMMutableQoSEntry.SetQosClass]
type ISSPSMMutableQoSEntry interface {
	ISSPSMQoSEntry

	// Topic: Methods

	SetAccumulatedMs(value uint32)
	SetQosClass(value byte)
}

// Init initializes the instance.
func (s SSPSMMutableQoSEntry) Init() SSPSMMutableQoSEntry {
	rv := objc.SendIfResponds[SSPSMMutableQoSEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMMutableQoSEntry) Autorelease() SSPSMMutableQoSEntry {
	rv := objc.SendIfResponds[SSPSMMutableQoSEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMMutableQoSEntry creates a new SSPSMMutableQoSEntry instance.
func NewSSPSMMutableQoSEntry() SSPSMMutableQoSEntry {
	class := getSSPSMMutableQoSEntryClass()
	rv := objc.SendIfResponds[SSPSMMutableQoSEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMMutableQoSEntryWithQosClassAccumulatedMs(class byte, ms uint32) SSPSMMutableQoSEntry {
	instance := getSSPSMMutableQoSEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithQosClass:accumulatedMs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMMutableQoSEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithQosClass:accumulatedMs:"), class, ms)
	return SSPSMMutableQoSEntryFromID(rv)
}

// SetAccumulatedMs sets the accumulatedMs property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableQoSEntry/accumulatedMs
func (s SSPSMMutableQoSEntry) SetAccumulatedMs(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAccumulatedMs:"), value)
}

// SetQosClass sets the qosClass property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableQoSEntry/qosClass
func (s SSPSMMutableQoSEntry) SetQosClass(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setQosClass:"), value)
}
