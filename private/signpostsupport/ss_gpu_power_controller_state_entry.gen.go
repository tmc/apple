// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSGpuPowerControllerStateEntry] class.
var (
	_SSGpuPowerControllerStateEntryClass     SSGpuPowerControllerStateEntryClass
	_SSGpuPowerControllerStateEntryClassOnce sync.Once
)

func getSSGpuPowerControllerStateEntryClass() SSGpuPowerControllerStateEntryClass {
	_SSGpuPowerControllerStateEntryClassOnce.Do(func() {
		_SSGpuPowerControllerStateEntryClass = SSGpuPowerControllerStateEntryClass{class: objc.GetClass("SSGpuPowerControllerStateEntry")}
	})
	return _SSGpuPowerControllerStateEntryClass
}

// GetSSGpuPowerControllerStateEntryClass returns the class object for SSGpuPowerControllerStateEntry.
func GetSSGpuPowerControllerStateEntryClass() SSGpuPowerControllerStateEntryClass {
	return getSSGpuPowerControllerStateEntryClass()
}

type SSGpuPowerControllerStateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSGpuPowerControllerStateEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSGpuPowerControllerStateEntryClass) Alloc() SSGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSGpuPowerControllerStateEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSGpuPowerControllerStateEntry._initWithFBParent]
//   - [SSGpuPowerControllerStateEntry.State]
//   - [SSGpuPowerControllerStateEntry.StateName]
type SSGpuPowerControllerStateEntry struct {
	SSPSMEntry
}

// SSGpuPowerControllerStateEntryFromID constructs a [SSGpuPowerControllerStateEntry] from an objc.ID.
func SSGpuPowerControllerStateEntryFromID(id objc.ID) SSGpuPowerControllerStateEntry {
	return SSGpuPowerControllerStateEntry{SSPSMEntry: SSPSMEntryFromID(id)}
}

// Ensure SSGpuPowerControllerStateEntry implements ISSGpuPowerControllerStateEntry.
var _ ISSGpuPowerControllerStateEntry = SSGpuPowerControllerStateEntry{}

// An interface definition for the [SSGpuPowerControllerStateEntry] class.
//
// # Methods
//
//   - [ISSGpuPowerControllerStateEntry._initWithFBParent]
//   - [ISSGpuPowerControllerStateEntry.State]
//   - [ISSGpuPowerControllerStateEntry.StateName]
type ISSGpuPowerControllerStateEntry interface {
	ISSPSMEntry

	// Topic: Methods

	_initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject
	State() byte
	StateName() string
}

// Init initializes the instance.
func (s SSGpuPowerControllerStateEntry) Init() SSGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSGpuPowerControllerStateEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSGpuPowerControllerStateEntry) Autorelease() SSGpuPowerControllerStateEntry {
	rv := objc.SendIfResponds[SSGpuPowerControllerStateEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSGpuPowerControllerStateEntry creates a new SSGpuPowerControllerStateEntry instance.
func NewSSGpuPowerControllerStateEntry() SSGpuPowerControllerStateEntry {
	class := getSSGpuPowerControllerStateEntryClass()
	rv := objc.SendIfResponds[SSGpuPowerControllerStateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSGpuPowerControllerStateEntry) _initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithFB:parent:"), fb, parent)
	return objectivec.Object{ID: rv}
}

// InitWithFBParent is an exported wrapper for the private method _initWithFBParent.
func (s SSGpuPowerControllerStateEntry) InitWithFBParent(fb objectivec.IObject, parent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithFB:parent:"}
		return nil, err
	}
	return s._initWithFBParent(fb, parent), nil
}

// CanInitWithFBParent reports whether the receiver responds to the private selector _initWithFB:parent:.
func (s SSGpuPowerControllerStateEntry) CanInitWithFBParent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:"))
}

func (s SSGpuPowerControllerStateEntry) State() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("state"))
	return rv
}
func (s SSGpuPowerControllerStateEntry) StateName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stateName"))
	return foundation.NSStringFromID(rv).String()
}
