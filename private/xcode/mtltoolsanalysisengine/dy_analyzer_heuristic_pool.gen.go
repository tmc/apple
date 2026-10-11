// Code generated from Apple documentation for mtltoolsanalysisengine. DO NOT EDIT.

package mtltoolsanalysisengine

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYAnalyzerHeuristicPool] class.
var (
	_DYAnalyzerHeuristicPoolClass     DYAnalyzerHeuristicPoolClass
	_DYAnalyzerHeuristicPoolClassOnce sync.Once
)

func getDYAnalyzerHeuristicPoolClass() DYAnalyzerHeuristicPoolClass {
	_DYAnalyzerHeuristicPoolClassOnce.Do(func() {
		_DYAnalyzerHeuristicPoolClass = DYAnalyzerHeuristicPoolClass{class: objc.GetClass("DYAnalyzerHeuristicPool")}
	})
	return _DYAnalyzerHeuristicPoolClass
}

// GetDYAnalyzerHeuristicPoolClass returns the class object for DYAnalyzerHeuristicPool.
func GetDYAnalyzerHeuristicPoolClass() DYAnalyzerHeuristicPoolClass {
	return getDYAnalyzerHeuristicPoolClass()
}

type DYAnalyzerHeuristicPoolClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYAnalyzerHeuristicPoolClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYAnalyzerHeuristicPoolClass) Alloc() DYAnalyzerHeuristicPool {
	rv := objc.SendIfResponds[DYAnalyzerHeuristicPool](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// A parent class referenced by other mtltoolsanalysisengine classes. [Full Topic]
type DYAnalyzerHeuristicPool struct {
	objectivec.Object
}

// DYAnalyzerHeuristicPoolFromID constructs a [DYAnalyzerHeuristicPool] from an objc.ID.
//
// A parent class referenced by other mtltoolsanalysisengine classes.
func DYAnalyzerHeuristicPoolFromID(id objc.ID) DYAnalyzerHeuristicPool {
	return DYAnalyzerHeuristicPool{objectivec.Object{ID: id}}
}

// Ensure DYAnalyzerHeuristicPool implements IDYAnalyzerHeuristicPool.
var _ IDYAnalyzerHeuristicPool = DYAnalyzerHeuristicPool{}

// An interface definition for the [DYAnalyzerHeuristicPool] class.
type IDYAnalyzerHeuristicPool interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DYAnalyzerHeuristicPool) Init() DYAnalyzerHeuristicPool {
	rv := objc.SendIfResponds[DYAnalyzerHeuristicPool](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYAnalyzerHeuristicPool) Autorelease() DYAnalyzerHeuristicPool {
	rv := objc.SendIfResponds[DYAnalyzerHeuristicPool](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYAnalyzerHeuristicPool creates a new DYAnalyzerHeuristicPool instance.
func NewDYAnalyzerHeuristicPool() DYAnalyzerHeuristicPool {
	class := getDYAnalyzerHeuristicPoolClass()
	rv := objc.SendIfResponds[DYAnalyzerHeuristicPool](objc.ID(class.class), objc.Sel("new"))
	return rv
}
