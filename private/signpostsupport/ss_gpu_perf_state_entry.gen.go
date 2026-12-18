// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSGpuPerfStateEntry] class.
var (
	_SSGpuPerfStateEntryClass     SSGpuPerfStateEntryClass
	_SSGpuPerfStateEntryClassOnce sync.Once
)

func getSSGpuPerfStateEntryClass() SSGpuPerfStateEntryClass {
	_SSGpuPerfStateEntryClassOnce.Do(func() {
		_SSGpuPerfStateEntryClass = SSGpuPerfStateEntryClass{class: objc.GetClass("SSGpuPerfStateEntry")}
	})
	return _SSGpuPerfStateEntryClass
}

// GetSSGpuPerfStateEntryClass returns the class object for SSGpuPerfStateEntry.
func GetSSGpuPerfStateEntryClass() SSGpuPerfStateEntryClass {
	return getSSGpuPerfStateEntryClass()
}

type SSGpuPerfStateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSGpuPerfStateEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSGpuPerfStateEntryClass) Alloc() SSGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSGpuPerfStateEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSGpuPerfStateEntry._initWithFBParent]
//   - [SSGpuPerfStateEntry.State]
//   - [SSGpuPerfStateEntry.StateName]
type SSGpuPerfStateEntry struct {
	SSPSMEntry
}

// SSGpuPerfStateEntryFromID constructs a [SSGpuPerfStateEntry] from an objc.ID.
func SSGpuPerfStateEntryFromID(id objc.ID) SSGpuPerfStateEntry {
	return SSGpuPerfStateEntry{SSPSMEntry: SSPSMEntryFromID(id)}
}

// Ensure SSGpuPerfStateEntry implements ISSGpuPerfStateEntry.
var _ ISSGpuPerfStateEntry = SSGpuPerfStateEntry{}

// An interface definition for the [SSGpuPerfStateEntry] class.
//
// # Methods
//
//   - [ISSGpuPerfStateEntry._initWithFBParent]
//   - [ISSGpuPerfStateEntry.State]
//   - [ISSGpuPerfStateEntry.StateName]
type ISSGpuPerfStateEntry interface {
	ISSPSMEntry

	// Topic: Methods

	_initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject
	State() byte
	StateName() string
}

// Init initializes the instance.
func (s SSGpuPerfStateEntry) Init() SSGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSGpuPerfStateEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSGpuPerfStateEntry) Autorelease() SSGpuPerfStateEntry {
	rv := objc.SendIfResponds[SSGpuPerfStateEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSGpuPerfStateEntry creates a new SSGpuPerfStateEntry instance.
func NewSSGpuPerfStateEntry() SSGpuPerfStateEntry {
	class := getSSGpuPerfStateEntryClass()
	rv := objc.SendIfResponds[SSGpuPerfStateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSGpuPerfStateEntry) _initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithFB:parent:"), fb, parent)
	return objectivec.Object{ID: rv}
}

// InitWithFBParent is an exported wrapper for the private method _initWithFBParent.
func (s SSGpuPerfStateEntry) InitWithFBParent(fb objectivec.IObject, parent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithFB:parent:"}
		return nil, err
	}
	return s._initWithFBParent(fb, parent), nil
}

// CanInitWithFBParent reports whether the receiver responds to the private selector _initWithFB:parent:.
func (s SSGpuPerfStateEntry) CanInitWithFBParent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:"))
}

func (s SSGpuPerfStateEntry) State() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("state"))
	return rv
}
func (s SSGpuPerfStateEntry) StateName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stateName"))
	return foundation.NSStringFromID(rv).String()
}
