// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMClusterEntryBuilder] class.
var (
	_SSPSMClusterEntryBuilderClass     SSPSMClusterEntryBuilderClass
	_SSPSMClusterEntryBuilderClassOnce sync.Once
)

func getSSPSMClusterEntryBuilderClass() SSPSMClusterEntryBuilderClass {
	_SSPSMClusterEntryBuilderClassOnce.Do(func() {
		_SSPSMClusterEntryBuilderClass = SSPSMClusterEntryBuilderClass{class: objc.GetClass("SSPSMClusterEntryBuilder")}
	})
	return _SSPSMClusterEntryBuilderClass
}

// GetSSPSMClusterEntryBuilderClass returns the class object for SSPSMClusterEntryBuilder.
func GetSSPSMClusterEntryBuilderClass() SSPSMClusterEntryBuilderClass {
	return getSSPSMClusterEntryBuilderClass()
}

type SSPSMClusterEntryBuilderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMClusterEntryBuilderClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMClusterEntryBuilderClass) Alloc() SSPSMClusterEntryBuilder {
	rv := objc.SendIfResponds[SSPSMClusterEntryBuilder](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SSPSMClusterEntryBuilder struct {
	objectivec.Object
}

// SSPSMClusterEntryBuilderFromID constructs a [SSPSMClusterEntryBuilder] from an objc.ID.
func SSPSMClusterEntryBuilderFromID(id objc.ID) SSPSMClusterEntryBuilder {
	return SSPSMClusterEntryBuilder{objectivec.Object{ID: id}}
}

// Ensure SSPSMClusterEntryBuilder implements ISSPSMClusterEntryBuilder.
var _ ISSPSMClusterEntryBuilder = SSPSMClusterEntryBuilder{}

// An interface definition for the [SSPSMClusterEntryBuilder] class.
type ISSPSMClusterEntryBuilder interface {
	objectivec.IObject
}

// Init initializes the instance.
func (s SSPSMClusterEntryBuilder) Init() SSPSMClusterEntryBuilder {
	rv := objc.SendIfResponds[SSPSMClusterEntryBuilder](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMClusterEntryBuilder) Autorelease() SSPSMClusterEntryBuilder {
	rv := objc.SendIfResponds[SSPSMClusterEntryBuilder](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMClusterEntryBuilder creates a new SSPSMClusterEntryBuilder instance.
func NewSSPSMClusterEntryBuilder() SSPSMClusterEntryBuilder {
	class := getSSPSMClusterEntryBuilderClass()
	rv := objc.SendIfResponds[SSPSMClusterEntryBuilder](objc.ID(class.class), objc.Sel("new"))
	return rv
}
