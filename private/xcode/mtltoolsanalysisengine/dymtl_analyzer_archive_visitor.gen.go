// Code generated from Apple documentation for mtltoolsanalysisengine. DO NOT EDIT.

package mtltoolsanalysisengine

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYMTLAnalyzerArchiveVisitor] class.
var (
	_DYMTLAnalyzerArchiveVisitorClass     DYMTLAnalyzerArchiveVisitorClass
	_DYMTLAnalyzerArchiveVisitorClassOnce sync.Once
)

func getDYMTLAnalyzerArchiveVisitorClass() DYMTLAnalyzerArchiveVisitorClass {
	_DYMTLAnalyzerArchiveVisitorClassOnce.Do(func() {
		_DYMTLAnalyzerArchiveVisitorClass = DYMTLAnalyzerArchiveVisitorClass{class: objc.GetClass("DYMTLAnalyzerArchiveVisitor")}
	})
	return _DYMTLAnalyzerArchiveVisitorClass
}

// GetDYMTLAnalyzerArchiveVisitorClass returns the class object for DYMTLAnalyzerArchiveVisitor.
func GetDYMTLAnalyzerArchiveVisitorClass() DYMTLAnalyzerArchiveVisitorClass {
	return getDYMTLAnalyzerArchiveVisitorClass()
}

type DYMTLAnalyzerArchiveVisitorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYMTLAnalyzerArchiveVisitorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYMTLAnalyzerArchiveVisitorClass) Alloc() DYMTLAnalyzerArchiveVisitor {
	rv := objc.SendIfResponds[DYMTLAnalyzerArchiveVisitor](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYMTLAnalyzerArchiveVisitor.GenerateFindingsAndAddToSingleFrameMode]
type DYMTLAnalyzerArchiveVisitor struct {
	objectivec.Object
}

// DYMTLAnalyzerArchiveVisitorFromID constructs a [DYMTLAnalyzerArchiveVisitor] from an objc.ID.
func DYMTLAnalyzerArchiveVisitorFromID(id objc.ID) DYMTLAnalyzerArchiveVisitor {
	return DYMTLAnalyzerArchiveVisitor{objectivec.Object{ID: id}}
}

// NOTE: DYMTLAnalyzerArchiveVisitor embeds objectivec.Object because the parent type is
// unavailable, but IDYMTLAnalyzerArchiveVisitor embeds IDYAnalyzerArchiveVisitor, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DYMTLAnalyzerArchiveVisitor] class.
//
// # Methods
//
//   - [IDYMTLAnalyzerArchiveVisitor.GenerateFindingsAndAddToSingleFrameMode]
type IDYMTLAnalyzerArchiveVisitor interface {
	IDYAnalyzerArchiveVisitor

	// Topic: Methods

	GenerateFindingsAndAddToSingleFrameMode(to objectivec.IObject, mode bool) objectivec.IObject
}

// Init initializes the instance.
func (d DYMTLAnalyzerArchiveVisitor) Init() DYMTLAnalyzerArchiveVisitor {
	rv := objc.SendIfResponds[DYMTLAnalyzerArchiveVisitor](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYMTLAnalyzerArchiveVisitor) Autorelease() DYMTLAnalyzerArchiveVisitor {
	rv := objc.SendIfResponds[DYMTLAnalyzerArchiveVisitor](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYMTLAnalyzerArchiveVisitor creates a new DYMTLAnalyzerArchiveVisitor instance.
func NewDYMTLAnalyzerArchiveVisitor() DYMTLAnalyzerArchiveVisitor {
	class := getDYMTLAnalyzerArchiveVisitorClass()
	rv := objc.SendIfResponds[DYMTLAnalyzerArchiveVisitor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DYMTLAnalyzerArchiveVisitor) GenerateFindingsAndAddToSingleFrameMode(to objectivec.IObject, mode bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("generateFindingsAndAddTo:singleFrameMode:"), to, mode)
	return objectivec.Object{ID: rv}
}
