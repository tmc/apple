// Code generated from Apple documentation for mtltoolsanalysisengine. DO NOT EDIT.

package mtltoolsanalysisengine

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYAnalyzerArchiveVisitor] class.
var (
	_DYAnalyzerArchiveVisitorClass     DYAnalyzerArchiveVisitorClass
	_DYAnalyzerArchiveVisitorClassOnce sync.Once
)

func getDYAnalyzerArchiveVisitorClass() DYAnalyzerArchiveVisitorClass {
	_DYAnalyzerArchiveVisitorClassOnce.Do(func() {
		_DYAnalyzerArchiveVisitorClass = DYAnalyzerArchiveVisitorClass{class: objc.GetClass("DYAnalyzerArchiveVisitor")}
	})
	return _DYAnalyzerArchiveVisitorClass
}

// GetDYAnalyzerArchiveVisitorClass returns the class object for DYAnalyzerArchiveVisitor.
func GetDYAnalyzerArchiveVisitorClass() DYAnalyzerArchiveVisitorClass {
	return getDYAnalyzerArchiveVisitorClass()
}

type DYAnalyzerArchiveVisitorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYAnalyzerArchiveVisitorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYAnalyzerArchiveVisitorClass) Alloc() DYAnalyzerArchiveVisitor {
	rv := objc.SendIfResponds[DYAnalyzerArchiveVisitor](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// A parent class referenced by other mtltoolsanalysisengine classes. [Full Topic]
type DYAnalyzerArchiveVisitor struct {
	objectivec.Object
}

// DYAnalyzerArchiveVisitorFromID constructs a [DYAnalyzerArchiveVisitor] from an objc.ID.
//
// A parent class referenced by other mtltoolsanalysisengine classes.
func DYAnalyzerArchiveVisitorFromID(id objc.ID) DYAnalyzerArchiveVisitor {
	return DYAnalyzerArchiveVisitor{objectivec.Object{ID: id}}
}

// Ensure DYAnalyzerArchiveVisitor implements IDYAnalyzerArchiveVisitor.
var _ IDYAnalyzerArchiveVisitor = DYAnalyzerArchiveVisitor{}

// An interface definition for the [DYAnalyzerArchiveVisitor] class.
type IDYAnalyzerArchiveVisitor interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DYAnalyzerArchiveVisitor) Init() DYAnalyzerArchiveVisitor {
	rv := objc.SendIfResponds[DYAnalyzerArchiveVisitor](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYAnalyzerArchiveVisitor) Autorelease() DYAnalyzerArchiveVisitor {
	rv := objc.SendIfResponds[DYAnalyzerArchiveVisitor](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYAnalyzerArchiveVisitor creates a new DYAnalyzerArchiveVisitor instance.
func NewDYAnalyzerArchiveVisitor() DYAnalyzerArchiveVisitor {
	class := getDYAnalyzerArchiveVisitorClass()
	rv := objc.SendIfResponds[DYAnalyzerArchiveVisitor](objc.ID(class.class), objc.Sel("new"))
	return rv
}
