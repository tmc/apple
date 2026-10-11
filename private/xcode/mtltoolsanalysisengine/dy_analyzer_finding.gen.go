// Code generated from Apple documentation for mtltoolsanalysisengine. DO NOT EDIT.

package mtltoolsanalysisengine

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYAnalyzerFinding] class.
var (
	_DYAnalyzerFindingClass     DYAnalyzerFindingClass
	_DYAnalyzerFindingClassOnce sync.Once
)

func getDYAnalyzerFindingClass() DYAnalyzerFindingClass {
	_DYAnalyzerFindingClassOnce.Do(func() {
		_DYAnalyzerFindingClass = DYAnalyzerFindingClass{class: objc.GetClass("DYAnalyzerFinding")}
	})
	return _DYAnalyzerFindingClass
}

// GetDYAnalyzerFindingClass returns the class object for DYAnalyzerFinding.
func GetDYAnalyzerFindingClass() DYAnalyzerFindingClass {
	return getDYAnalyzerFindingClass()
}

type DYAnalyzerFindingClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYAnalyzerFindingClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYAnalyzerFindingClass) Alloc() DYAnalyzerFinding {
	rv := objc.SendIfResponds[DYAnalyzerFinding](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// A parent class referenced by other mtltoolsanalysisengine classes. [Full Topic]
type DYAnalyzerFinding struct {
	objectivec.Object
}

// DYAnalyzerFindingFromID constructs a [DYAnalyzerFinding] from an objc.ID.
//
// A parent class referenced by other mtltoolsanalysisengine classes.
func DYAnalyzerFindingFromID(id objc.ID) DYAnalyzerFinding {
	return DYAnalyzerFinding{objectivec.Object{ID: id}}
}

// Ensure DYAnalyzerFinding implements IDYAnalyzerFinding.
var _ IDYAnalyzerFinding = DYAnalyzerFinding{}

// An interface definition for the [DYAnalyzerFinding] class.
type IDYAnalyzerFinding interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DYAnalyzerFinding) Init() DYAnalyzerFinding {
	rv := objc.SendIfResponds[DYAnalyzerFinding](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYAnalyzerFinding) Autorelease() DYAnalyzerFinding {
	rv := objc.SendIfResponds[DYAnalyzerFinding](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYAnalyzerFinding creates a new DYAnalyzerFinding instance.
func NewDYAnalyzerFinding() DYAnalyzerFinding {
	class := getDYAnalyzerFindingClass()
	rv := objc.SendIfResponds[DYAnalyzerFinding](objc.ID(class.class), objc.Sel("new"))
	return rv
}
