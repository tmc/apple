// Code generated from Apple documentation for mtltoolsanalysisengine. DO NOT EDIT.

package mtltoolsanalysisengine

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYMTLAnalyzerHeuristic] class.
var (
	_DYMTLAnalyzerHeuristicClass     DYMTLAnalyzerHeuristicClass
	_DYMTLAnalyzerHeuristicClassOnce sync.Once
)

func getDYMTLAnalyzerHeuristicClass() DYMTLAnalyzerHeuristicClass {
	_DYMTLAnalyzerHeuristicClassOnce.Do(func() {
		_DYMTLAnalyzerHeuristicClass = DYMTLAnalyzerHeuristicClass{class: objc.GetClass("DYMTLAnalyzerHeuristic")}
	})
	return _DYMTLAnalyzerHeuristicClass
}

// GetDYMTLAnalyzerHeuristicClass returns the class object for DYMTLAnalyzerHeuristic.
func GetDYMTLAnalyzerHeuristicClass() DYMTLAnalyzerHeuristicClass {
	return getDYMTLAnalyzerHeuristicClass()
}

type DYMTLAnalyzerHeuristicClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYMTLAnalyzerHeuristicClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYMTLAnalyzerHeuristicClass) Alloc() DYMTLAnalyzerHeuristic {
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristic](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYMTLAnalyzerHeuristic.Finding]
//   - [DYMTLAnalyzerHeuristic.FindingWithUnsorted]
//   - [DYMTLAnalyzerHeuristic.ObjectDescriptionObjectID]
type DYMTLAnalyzerHeuristic struct {
	objectivec.Object
}

// DYMTLAnalyzerHeuristicFromID constructs a [DYMTLAnalyzerHeuristic] from an objc.ID.
func DYMTLAnalyzerHeuristicFromID(id objc.ID) DYMTLAnalyzerHeuristic {
	return DYMTLAnalyzerHeuristic{objectivec.Object{ID: id}}
}

// NOTE: DYMTLAnalyzerHeuristic struct embeds objectivec.Object (parent type unavailable) but
// IDYMTLAnalyzerHeuristic embeds the parent interface; skip compile-time assertion.

// An interface definition for the [DYMTLAnalyzerHeuristic] class.
//
// # Methods
//
//   - [IDYMTLAnalyzerHeuristic.Finding]
//   - [IDYMTLAnalyzerHeuristic.FindingWithUnsorted]
//   - [IDYMTLAnalyzerHeuristic.ObjectDescriptionObjectID]
type IDYMTLAnalyzerHeuristic interface {
	IDYAnalyzerHeuristic

	// Topic: Methods

	Finding() objectivec.IObject
	FindingWithUnsorted(unsorted bool) objectivec.IObject
	ObjectDescriptionObjectID(objectDescription int64, objectID uint64) objectivec.IObject
}

// Init initializes the instance.
func (d DYMTLAnalyzerHeuristic) Init() DYMTLAnalyzerHeuristic {
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristic](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYMTLAnalyzerHeuristic) Autorelease() DYMTLAnalyzerHeuristic {
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristic](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYMTLAnalyzerHeuristic creates a new DYMTLAnalyzerHeuristic instance.
func NewDYMTLAnalyzerHeuristic() DYMTLAnalyzerHeuristic {
	class := getDYMTLAnalyzerHeuristicClass()
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristic](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DYMTLAnalyzerHeuristic) Finding() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("finding"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLAnalyzerHeuristic) FindingWithUnsorted(unsorted bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("findingWithUnsorted:"), unsorted)
	return objectivec.Object{ID: rv}
}
func (d DYMTLAnalyzerHeuristic) ObjectDescriptionObjectID(objectDescription int64, objectID uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("objectDescription:objectID:"), objectDescription, objectID)
	return objectivec.Object{ID: rv}
}

func (_DYMTLAnalyzerHeuristicClass DYMTLAnalyzerHeuristicClass) SupportsAPI(api uint32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYMTLAnalyzerHeuristicClass.class), objc.Sel("supportsAPI:"), api)
	return rv
}
