// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderProfilerShaderInfo] class.
var (
	_DYShaderProfilerShaderInfoClass     DYShaderProfilerShaderInfoClass
	_DYShaderProfilerShaderInfoClassOnce sync.Once
)

func getDYShaderProfilerShaderInfoClass() DYShaderProfilerShaderInfoClass {
	_DYShaderProfilerShaderInfoClassOnce.Do(func() {
		_DYShaderProfilerShaderInfoClass = DYShaderProfilerShaderInfoClass{class: objc.GetClass("DYShaderProfilerShaderInfo")}
	})
	return _DYShaderProfilerShaderInfoClass
}

// GetDYShaderProfilerShaderInfoClass returns the class object for DYShaderProfilerShaderInfo.
func GetDYShaderProfilerShaderInfoClass() DYShaderProfilerShaderInfoClass {
	return getDYShaderProfilerShaderInfoClass()
}

type DYShaderProfilerShaderInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderProfilerShaderInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderProfilerShaderInfoClass) Alloc() DYShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[DYShaderProfilerShaderInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// A parent class referenced by other mtltoolsshaderprofiler classes. [Full Topic]
type DYShaderProfilerShaderInfo struct {
	objectivec.Object
}

// DYShaderProfilerShaderInfoFromID constructs a [DYShaderProfilerShaderInfo] from an objc.ID.
//
// A parent class referenced by other mtltoolsshaderprofiler classes.
func DYShaderProfilerShaderInfoFromID(id objc.ID) DYShaderProfilerShaderInfo {
	return DYShaderProfilerShaderInfo{objectivec.Object{ID: id}}
}

// Ensure DYShaderProfilerShaderInfo implements IDYShaderProfilerShaderInfo.
var _ IDYShaderProfilerShaderInfo = DYShaderProfilerShaderInfo{}

// An interface definition for the [DYShaderProfilerShaderInfo] class.
type IDYShaderProfilerShaderInfo interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DYShaderProfilerShaderInfo) Init() DYShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[DYShaderProfilerShaderInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderProfilerShaderInfo) Autorelease() DYShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[DYShaderProfilerShaderInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderProfilerShaderInfo creates a new DYShaderProfilerShaderInfo instance.
func NewDYShaderProfilerShaderInfo() DYShaderProfilerShaderInfo {
	class := getDYShaderProfilerShaderInfoClass()
	rv := objc.SendIfResponds[DYShaderProfilerShaderInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}
