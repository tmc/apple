// Code generated from Apple documentation for mtltoolsanalysisengine. DO NOT EDIT.

package mtltoolsanalysisengine

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYAnalyzerHeuristic] class.
var (
	_DYAnalyzerHeuristicClass     DYAnalyzerHeuristicClass
	_DYAnalyzerHeuristicClassOnce sync.Once
)

func getDYAnalyzerHeuristicClass() DYAnalyzerHeuristicClass {
	_DYAnalyzerHeuristicClassOnce.Do(func() {
		_DYAnalyzerHeuristicClass = DYAnalyzerHeuristicClass{class: objc.GetClass("DYAnalyzerHeuristic")}
	})
	return _DYAnalyzerHeuristicClass
}

// GetDYAnalyzerHeuristicClass returns the class object for DYAnalyzerHeuristic.
func GetDYAnalyzerHeuristicClass() DYAnalyzerHeuristicClass {
	return getDYAnalyzerHeuristicClass()
}

type DYAnalyzerHeuristicClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYAnalyzerHeuristicClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYAnalyzerHeuristicClass) Alloc() DYAnalyzerHeuristic {
	rv := objc.SendIfResponds[DYAnalyzerHeuristic](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// A parent class referenced by other mtltoolsanalysisengine classes. [Full Topic]
type DYAnalyzerHeuristic struct {
	objectivec.Object
}

// DYAnalyzerHeuristicFromID constructs a [DYAnalyzerHeuristic] from an objc.ID.
//
// A parent class referenced by other mtltoolsanalysisengine classes.
func DYAnalyzerHeuristicFromID(id objc.ID) DYAnalyzerHeuristic {
	return DYAnalyzerHeuristic{objectivec.Object{ID: id}}
}

// Ensure DYAnalyzerHeuristic implements IDYAnalyzerHeuristic.
var _ IDYAnalyzerHeuristic = DYAnalyzerHeuristic{}

// An interface definition for the [DYAnalyzerHeuristic] class.
type IDYAnalyzerHeuristic interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DYAnalyzerHeuristic) Init() DYAnalyzerHeuristic {
	rv := objc.SendIfResponds[DYAnalyzerHeuristic](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYAnalyzerHeuristic) Autorelease() DYAnalyzerHeuristic {
	rv := objc.SendIfResponds[DYAnalyzerHeuristic](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYAnalyzerHeuristic creates a new DYAnalyzerHeuristic instance.
func NewDYAnalyzerHeuristic() DYAnalyzerHeuristic {
	class := getDYAnalyzerHeuristicClass()
	rv := objc.SendIfResponds[DYAnalyzerHeuristic](objc.ID(class.class), objc.Sel("new"))
	return rv
}
