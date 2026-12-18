// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSGpuSwPerfStateEntry] class.
var (
	_SSGpuSwPerfStateEntryClass     SSGpuSwPerfStateEntryClass
	_SSGpuSwPerfStateEntryClassOnce sync.Once
)

func getSSGpuSwPerfStateEntryClass() SSGpuSwPerfStateEntryClass {
	_SSGpuSwPerfStateEntryClassOnce.Do(func() {
		_SSGpuSwPerfStateEntryClass = SSGpuSwPerfStateEntryClass{class: objc.GetClass("SSGpuSwPerfStateEntry")}
	})
	return _SSGpuSwPerfStateEntryClass
}

// GetSSGpuSwPerfStateEntryClass returns the class object for SSGpuSwPerfStateEntry.
func GetSSGpuSwPerfStateEntryClass() SSGpuSwPerfStateEntryClass {
	return getSSGpuSwPerfStateEntryClass()
}

type SSGpuSwPerfStateEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSGpuSwPerfStateEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSGpuSwPerfStateEntryClass) Alloc() SSGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSGpuSwPerfStateEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSGpuSwPerfStateEntry._initWithFBParent]
//   - [SSGpuSwPerfStateEntry.State]
//   - [SSGpuSwPerfStateEntry.StateName]
type SSGpuSwPerfStateEntry struct {
	SSPSMEntry
}

// SSGpuSwPerfStateEntryFromID constructs a [SSGpuSwPerfStateEntry] from an objc.ID.
func SSGpuSwPerfStateEntryFromID(id objc.ID) SSGpuSwPerfStateEntry {
	return SSGpuSwPerfStateEntry{SSPSMEntry: SSPSMEntryFromID(id)}
}

// Ensure SSGpuSwPerfStateEntry implements ISSGpuSwPerfStateEntry.
var _ ISSGpuSwPerfStateEntry = SSGpuSwPerfStateEntry{}

// An interface definition for the [SSGpuSwPerfStateEntry] class.
//
// # Methods
//
//   - [ISSGpuSwPerfStateEntry._initWithFBParent]
//   - [ISSGpuSwPerfStateEntry.State]
//   - [ISSGpuSwPerfStateEntry.StateName]
type ISSGpuSwPerfStateEntry interface {
	ISSPSMEntry

	// Topic: Methods

	_initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject
	State() byte
	StateName() string
}

// Init initializes the instance.
func (s SSGpuSwPerfStateEntry) Init() SSGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSGpuSwPerfStateEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSGpuSwPerfStateEntry) Autorelease() SSGpuSwPerfStateEntry {
	rv := objc.SendIfResponds[SSGpuSwPerfStateEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSGpuSwPerfStateEntry creates a new SSGpuSwPerfStateEntry instance.
func NewSSGpuSwPerfStateEntry() SSGpuSwPerfStateEntry {
	class := getSSGpuSwPerfStateEntryClass()
	rv := objc.SendIfResponds[SSGpuSwPerfStateEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSGpuSwPerfStateEntry) _initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithFB:parent:"), fb, parent)
	return objectivec.Object{ID: rv}
}

// InitWithFBParent is an exported wrapper for the private method _initWithFBParent.
func (s SSGpuSwPerfStateEntry) InitWithFBParent(fb objectivec.IObject, parent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithFB:parent:"}
		return nil, err
	}
	return s._initWithFBParent(fb, parent), nil
}

// CanInitWithFBParent reports whether the receiver responds to the private selector _initWithFB:parent:.
func (s SSGpuSwPerfStateEntry) CanInitWithFBParent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:"))
}

func (s SSGpuSwPerfStateEntry) State() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("state"))
	return rv
}
func (s SSGpuSwPerfStateEntry) StateName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stateName"))
	return foundation.NSStringFromID(rv).String()
}
