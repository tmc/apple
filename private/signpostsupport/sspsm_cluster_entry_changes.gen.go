// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMClusterEntryChanges] class.
var (
	_SSPSMClusterEntryChangesClass     SSPSMClusterEntryChangesClass
	_SSPSMClusterEntryChangesClassOnce sync.Once
)

func getSSPSMClusterEntryChangesClass() SSPSMClusterEntryChangesClass {
	_SSPSMClusterEntryChangesClassOnce.Do(func() {
		_SSPSMClusterEntryChangesClass = SSPSMClusterEntryChangesClass{class: objc.GetClass("SSPSMClusterEntryChanges")}
	})
	return _SSPSMClusterEntryChangesClass
}

// GetSSPSMClusterEntryChangesClass returns the class object for SSPSMClusterEntryChanges.
func GetSSPSMClusterEntryChangesClass() SSPSMClusterEntryChangesClass {
	return getSSPSMClusterEntryChangesClass()
}

type SSPSMClusterEntryChangesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMClusterEntryChangesClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMClusterEntryChangesClass) Alloc() SSPSMClusterEntryChanges {
	rv := objc.SendIfResponds[SSPSMClusterEntryChanges](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SSPSMClusterEntryChanges struct {
	objectivec.Object
}

// SSPSMClusterEntryChangesFromID constructs a [SSPSMClusterEntryChanges] from an objc.ID.
func SSPSMClusterEntryChangesFromID(id objc.ID) SSPSMClusterEntryChanges {
	return SSPSMClusterEntryChanges{objectivec.Object{ID: id}}
}

// Ensure SSPSMClusterEntryChanges implements ISSPSMClusterEntryChanges.
var _ ISSPSMClusterEntryChanges = SSPSMClusterEntryChanges{}

// An interface definition for the [SSPSMClusterEntryChanges] class.
type ISSPSMClusterEntryChanges interface {
	objectivec.IObject
}

// Init initializes the instance.
func (s SSPSMClusterEntryChanges) Init() SSPSMClusterEntryChanges {
	rv := objc.SendIfResponds[SSPSMClusterEntryChanges](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMClusterEntryChanges) Autorelease() SSPSMClusterEntryChanges {
	rv := objc.SendIfResponds[SSPSMClusterEntryChanges](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMClusterEntryChanges creates a new SSPSMClusterEntryChanges instance.
func NewSSPSMClusterEntryChanges() SSPSMClusterEntryChanges {
	class := getSSPSMClusterEntryChangesClass()
	rv := objc.SendIfResponds[SSPSMClusterEntryChanges](objc.ID(class.class), objc.Sel("new"))
	return rv
}
