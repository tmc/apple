// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMHighCadenceBufferChanges] class.
var (
	_SSPSMHighCadenceBufferChangesClass     SSPSMHighCadenceBufferChangesClass
	_SSPSMHighCadenceBufferChangesClassOnce sync.Once
)

func getSSPSMHighCadenceBufferChangesClass() SSPSMHighCadenceBufferChangesClass {
	_SSPSMHighCadenceBufferChangesClassOnce.Do(func() {
		_SSPSMHighCadenceBufferChangesClass = SSPSMHighCadenceBufferChangesClass{class: objc.GetClass("SSPSMHighCadenceBufferChanges")}
	})
	return _SSPSMHighCadenceBufferChangesClass
}

// GetSSPSMHighCadenceBufferChangesClass returns the class object for SSPSMHighCadenceBufferChanges.
func GetSSPSMHighCadenceBufferChangesClass() SSPSMHighCadenceBufferChangesClass {
	return getSSPSMHighCadenceBufferChangesClass()
}

type SSPSMHighCadenceBufferChangesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMHighCadenceBufferChangesClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMHighCadenceBufferChangesClass) Alloc() SSPSMHighCadenceBufferChanges {
	rv := objc.SendIfResponds[SSPSMHighCadenceBufferChanges](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SSPSMHighCadenceBufferChanges struct {
	objectivec.Object
}

// SSPSMHighCadenceBufferChangesFromID constructs a [SSPSMHighCadenceBufferChanges] from an objc.ID.
func SSPSMHighCadenceBufferChangesFromID(id objc.ID) SSPSMHighCadenceBufferChanges {
	return SSPSMHighCadenceBufferChanges{objectivec.Object{ID: id}}
}

// Ensure SSPSMHighCadenceBufferChanges implements ISSPSMHighCadenceBufferChanges.
var _ ISSPSMHighCadenceBufferChanges = SSPSMHighCadenceBufferChanges{}

// An interface definition for the [SSPSMHighCadenceBufferChanges] class.
type ISSPSMHighCadenceBufferChanges interface {
	objectivec.IObject
}

// Init initializes the instance.
func (s SSPSMHighCadenceBufferChanges) Init() SSPSMHighCadenceBufferChanges {
	rv := objc.SendIfResponds[SSPSMHighCadenceBufferChanges](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMHighCadenceBufferChanges) Autorelease() SSPSMHighCadenceBufferChanges {
	rv := objc.SendIfResponds[SSPSMHighCadenceBufferChanges](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMHighCadenceBufferChanges creates a new SSPSMHighCadenceBufferChanges instance.
func NewSSPSMHighCadenceBufferChanges() SSPSMHighCadenceBufferChanges {
	class := getSSPSMHighCadenceBufferChangesClass()
	rv := objc.SendIfResponds[SSPSMHighCadenceBufferChanges](objc.ID(class.class), objc.Sel("new"))
	return rv
}
