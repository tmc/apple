// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMMediumCadenceBufferChanges] class.
var (
	_SSPSMMediumCadenceBufferChangesClass     SSPSMMediumCadenceBufferChangesClass
	_SSPSMMediumCadenceBufferChangesClassOnce sync.Once
)

func getSSPSMMediumCadenceBufferChangesClass() SSPSMMediumCadenceBufferChangesClass {
	_SSPSMMediumCadenceBufferChangesClassOnce.Do(func() {
		_SSPSMMediumCadenceBufferChangesClass = SSPSMMediumCadenceBufferChangesClass{class: objc.GetClass("SSPSMMediumCadenceBufferChanges")}
	})
	return _SSPSMMediumCadenceBufferChangesClass
}

// GetSSPSMMediumCadenceBufferChangesClass returns the class object for SSPSMMediumCadenceBufferChanges.
func GetSSPSMMediumCadenceBufferChangesClass() SSPSMMediumCadenceBufferChangesClass {
	return getSSPSMMediumCadenceBufferChangesClass()
}

type SSPSMMediumCadenceBufferChangesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMMediumCadenceBufferChangesClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMMediumCadenceBufferChangesClass) Alloc() SSPSMMediumCadenceBufferChanges {
	rv := objc.SendIfResponds[SSPSMMediumCadenceBufferChanges](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SSPSMMediumCadenceBufferChanges struct {
	objectivec.Object
}

// SSPSMMediumCadenceBufferChangesFromID constructs a [SSPSMMediumCadenceBufferChanges] from an objc.ID.
func SSPSMMediumCadenceBufferChangesFromID(id objc.ID) SSPSMMediumCadenceBufferChanges {
	return SSPSMMediumCadenceBufferChanges{objectivec.Object{ID: id}}
}

// Ensure SSPSMMediumCadenceBufferChanges implements ISSPSMMediumCadenceBufferChanges.
var _ ISSPSMMediumCadenceBufferChanges = SSPSMMediumCadenceBufferChanges{}

// An interface definition for the [SSPSMMediumCadenceBufferChanges] class.
type ISSPSMMediumCadenceBufferChanges interface {
	objectivec.IObject
}

// Init initializes the instance.
func (s SSPSMMediumCadenceBufferChanges) Init() SSPSMMediumCadenceBufferChanges {
	rv := objc.SendIfResponds[SSPSMMediumCadenceBufferChanges](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMMediumCadenceBufferChanges) Autorelease() SSPSMMediumCadenceBufferChanges {
	rv := objc.SendIfResponds[SSPSMMediumCadenceBufferChanges](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMMediumCadenceBufferChanges creates a new SSPSMMediumCadenceBufferChanges instance.
func NewSSPSMMediumCadenceBufferChanges() SSPSMMediumCadenceBufferChanges {
	class := getSSPSMMediumCadenceBufferChangesClass()
	rv := objc.SendIfResponds[SSPSMMediumCadenceBufferChanges](objc.ID(class.class), objc.Sel("new"))
	return rv
}
