// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderAnalyzer] class.
var (
	_DYShaderAnalyzerClass     DYShaderAnalyzerClass
	_DYShaderAnalyzerClassOnce sync.Once
)

func getDYShaderAnalyzerClass() DYShaderAnalyzerClass {
	_DYShaderAnalyzerClassOnce.Do(func() {
		_DYShaderAnalyzerClass = DYShaderAnalyzerClass{class: objc.GetClass("DYShaderAnalyzer")}
	})
	return _DYShaderAnalyzerClass
}

// GetDYShaderAnalyzerClass returns the class object for DYShaderAnalyzer.
func GetDYShaderAnalyzerClass() DYShaderAnalyzerClass {
	return getDYShaderAnalyzerClass()
}

type DYShaderAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderAnalyzerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderAnalyzerClass) Alloc() DYShaderAnalyzer {
	rv := objc.SendIfResponds[DYShaderAnalyzer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// A parent class referenced by other mtltoolsshaderprofiler classes. [Full Topic]
type DYShaderAnalyzer struct {
	objectivec.Object
}

// DYShaderAnalyzerFromID constructs a [DYShaderAnalyzer] from an objc.ID.
//
// A parent class referenced by other mtltoolsshaderprofiler classes.
func DYShaderAnalyzerFromID(id objc.ID) DYShaderAnalyzer {
	return DYShaderAnalyzer{objectivec.Object{ID: id}}
}

// Ensure DYShaderAnalyzer implements IDYShaderAnalyzer.
var _ IDYShaderAnalyzer = DYShaderAnalyzer{}

// An interface definition for the [DYShaderAnalyzer] class.
type IDYShaderAnalyzer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DYShaderAnalyzer) Init() DYShaderAnalyzer {
	rv := objc.SendIfResponds[DYShaderAnalyzer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderAnalyzer) Autorelease() DYShaderAnalyzer {
	rv := objc.SendIfResponds[DYShaderAnalyzer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderAnalyzer creates a new DYShaderAnalyzer instance.
func NewDYShaderAnalyzer() DYShaderAnalyzer {
	class := getDYShaderAnalyzerClass()
	rv := objc.SendIfResponds[DYShaderAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
