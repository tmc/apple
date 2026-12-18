// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SSPSMMutableLostPerfEntry] class.
var (
	_SSPSMMutableLostPerfEntryClass     SSPSMMutableLostPerfEntryClass
	_SSPSMMutableLostPerfEntryClassOnce sync.Once
)

func getSSPSMMutableLostPerfEntryClass() SSPSMMutableLostPerfEntryClass {
	_SSPSMMutableLostPerfEntryClassOnce.Do(func() {
		_SSPSMMutableLostPerfEntryClass = SSPSMMutableLostPerfEntryClass{class: objc.GetClass("SSPSMMutableLostPerfEntry")}
	})
	return _SSPSMMutableLostPerfEntryClass
}

// GetSSPSMMutableLostPerfEntryClass returns the class object for SSPSMMutableLostPerfEntry.
func GetSSPSMMutableLostPerfEntryClass() SSPSMMutableLostPerfEntryClass {
	return getSSPSMMutableLostPerfEntryClass()
}

type SSPSMMutableLostPerfEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMMutableLostPerfEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMMutableLostPerfEntryClass) Alloc() SSPSMMutableLostPerfEntry {
	rv := objc.SendIfResponds[SSPSMMutableLostPerfEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMMutableLostPerfEntry.SetReason]
//   - [SSPSMMutableLostPerfEntry.SetResidencyPercent]
type SSPSMMutableLostPerfEntry struct {
	SSPSMLostPerfEntry
}

// SSPSMMutableLostPerfEntryFromID constructs a [SSPSMMutableLostPerfEntry] from an objc.ID.
func SSPSMMutableLostPerfEntryFromID(id objc.ID) SSPSMMutableLostPerfEntry {
	return SSPSMMutableLostPerfEntry{SSPSMLostPerfEntry: SSPSMLostPerfEntryFromID(id)}
}

// Ensure SSPSMMutableLostPerfEntry implements ISSPSMMutableLostPerfEntry.
var _ ISSPSMMutableLostPerfEntry = SSPSMMutableLostPerfEntry{}

// An interface definition for the [SSPSMMutableLostPerfEntry] class.
//
// # Methods
//
//   - [ISSPSMMutableLostPerfEntry.SetReason]
//   - [ISSPSMMutableLostPerfEntry.SetResidencyPercent]
type ISSPSMMutableLostPerfEntry interface {
	ISSPSMLostPerfEntry

	// Topic: Methods

	SetReason(value byte)
	SetResidencyPercent(value byte)
}

// Init initializes the instance.
func (s SSPSMMutableLostPerfEntry) Init() SSPSMMutableLostPerfEntry {
	rv := objc.SendIfResponds[SSPSMMutableLostPerfEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMMutableLostPerfEntry) Autorelease() SSPSMMutableLostPerfEntry {
	rv := objc.SendIfResponds[SSPSMMutableLostPerfEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMMutableLostPerfEntry creates a new SSPSMMutableLostPerfEntry instance.
func NewSSPSMMutableLostPerfEntry() SSPSMMutableLostPerfEntry {
	class := getSSPSMMutableLostPerfEntryClass()
	rv := objc.SendIfResponds[SSPSMMutableLostPerfEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMMutableLostPerfEntryWithReasonResidencyPercent(reason byte, percent byte) SSPSMMutableLostPerfEntry {
	instance := getSSPSMMutableLostPerfEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithReason:residencyPercent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMMutableLostPerfEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithReason:residencyPercent:"), reason, percent)
	return SSPSMMutableLostPerfEntryFromID(rv)
}

// SetReason sets the reason property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableLostPerfEntry/reason
func (s SSPSMMutableLostPerfEntry) SetReason(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setReason:"), value)
}

// SetResidencyPercent sets the residencyPercent property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableLostPerfEntry/residencyPercent
func (s SSPSMMutableLostPerfEntry) SetResidencyPercent(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setResidencyPercent:"), value)
}
