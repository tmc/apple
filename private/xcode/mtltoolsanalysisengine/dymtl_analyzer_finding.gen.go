// Code generated from Apple documentation for mtltoolsanalysisengine. DO NOT EDIT.

package mtltoolsanalysisengine

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYMTLAnalyzerFinding] class.
var (
	_DYMTLAnalyzerFindingClass     DYMTLAnalyzerFindingClass
	_DYMTLAnalyzerFindingClassOnce sync.Once
)

func getDYMTLAnalyzerFindingClass() DYMTLAnalyzerFindingClass {
	_DYMTLAnalyzerFindingClassOnce.Do(func() {
		_DYMTLAnalyzerFindingClass = DYMTLAnalyzerFindingClass{class: objc.GetClass("DYMTLAnalyzerFinding")}
	})
	return _DYMTLAnalyzerFindingClass
}

// GetDYMTLAnalyzerFindingClass returns the class object for DYMTLAnalyzerFinding.
func GetDYMTLAnalyzerFindingClass() DYMTLAnalyzerFindingClass {
	return getDYMTLAnalyzerFindingClass()
}

type DYMTLAnalyzerFindingClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYMTLAnalyzerFindingClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYMTLAnalyzerFindingClass) Alloc() DYMTLAnalyzerFinding {
	rv := objc.SendIfResponds[DYMTLAnalyzerFinding](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYMTLAnalyzerFinding.Synopsis]
//   - [DYMTLAnalyzerFinding.LocalizedKind]
//   - [DYMTLAnalyzerFinding.IsFrameStatistics]
//   - [DYMTLAnalyzerFinding.IsEncoderStatistics]
//   - [DYMTLAnalyzerFinding.IsRedundantCall]
//   - [DYMTLAnalyzerFinding.IsRedundantCallOrQuery]
//   - [DYMTLAnalyzerFinding.IsInefficientStateUpdate]
//   - [DYMTLAnalyzerFinding.IsBufferDataCompletelyUpdated]
//   - [DYMTLAnalyzerFinding.IsTextureImageCompletelyUpdated]
//   - [DYMTLAnalyzerFinding.InitWithPlatformUnsorted]
//   - [DYMTLAnalyzerFinding.InitWithPlatform]
type DYMTLAnalyzerFinding struct {
	objectivec.Object
}

// DYMTLAnalyzerFindingFromID constructs a [DYMTLAnalyzerFinding] from an objc.ID.
func DYMTLAnalyzerFindingFromID(id objc.ID) DYMTLAnalyzerFinding {
	return DYMTLAnalyzerFinding{objectivec.Object{ID: id}}
}

// NOTE: DYMTLAnalyzerFinding struct embeds objectivec.Object (parent type unavailable) but
// IDYMTLAnalyzerFinding embeds the parent interface; skip compile-time assertion.

// An interface definition for the [DYMTLAnalyzerFinding] class.
//
// # Methods
//
//   - [IDYMTLAnalyzerFinding.Synopsis]
//   - [IDYMTLAnalyzerFinding.LocalizedKind]
//   - [IDYMTLAnalyzerFinding.IsFrameStatistics]
//   - [IDYMTLAnalyzerFinding.IsEncoderStatistics]
//   - [IDYMTLAnalyzerFinding.IsRedundantCall]
//   - [IDYMTLAnalyzerFinding.IsRedundantCallOrQuery]
//   - [IDYMTLAnalyzerFinding.IsInefficientStateUpdate]
//   - [IDYMTLAnalyzerFinding.IsBufferDataCompletelyUpdated]
//   - [IDYMTLAnalyzerFinding.IsTextureImageCompletelyUpdated]
//   - [IDYMTLAnalyzerFinding.InitWithPlatformUnsorted]
//   - [IDYMTLAnalyzerFinding.InitWithPlatform]
type IDYMTLAnalyzerFinding interface {
	IDYAnalyzerFinding

	// Topic: Methods

	Synopsis() objectivec.IObject
	LocalizedKind() objectivec.IObject
	IsFrameStatistics() bool
	IsEncoderStatistics() bool
	IsRedundantCall() bool
	IsRedundantCallOrQuery() bool
	IsInefficientStateUpdate() bool
	IsBufferDataCompletelyUpdated() bool
	IsTextureImageCompletelyUpdated() bool
	InitWithPlatformUnsorted(platform int, unsorted bool) DYMTLAnalyzerFinding
	InitWithPlatform(platform int) DYMTLAnalyzerFinding
}

// Init initializes the instance.
func (d DYMTLAnalyzerFinding) Init() DYMTLAnalyzerFinding {
	rv := objc.SendIfResponds[DYMTLAnalyzerFinding](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYMTLAnalyzerFinding) Autorelease() DYMTLAnalyzerFinding {
	rv := objc.SendIfResponds[DYMTLAnalyzerFinding](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYMTLAnalyzerFinding creates a new DYMTLAnalyzerFinding instance.
func NewDYMTLAnalyzerFinding() DYMTLAnalyzerFinding {
	class := getDYMTLAnalyzerFindingClass()
	rv := objc.SendIfResponds[DYMTLAnalyzerFinding](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYMTLAnalyzerFindingWithPlatform(platform int) DYMTLAnalyzerFinding {
	instance := getDYMTLAnalyzerFindingClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlatform:"), platform)
	return DYMTLAnalyzerFindingFromID(rv)
}

func NewDYMTLAnalyzerFindingWithPlatformUnsorted(platform int, unsorted bool) DYMTLAnalyzerFinding {
	instance := getDYMTLAnalyzerFindingClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlatform:unsorted:"), platform, unsorted)
	return DYMTLAnalyzerFindingFromID(rv)
}

func (d DYMTLAnalyzerFinding) Synopsis() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("synopsis"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLAnalyzerFinding) LocalizedKind() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("localizedKind"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLAnalyzerFinding) IsFrameStatistics() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isFrameStatistics"))
	return rv
}
func (d DYMTLAnalyzerFinding) IsEncoderStatistics() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isEncoderStatistics"))
	return rv
}
func (d DYMTLAnalyzerFinding) IsRedundantCall() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRedundantCall"))
	return rv
}
func (d DYMTLAnalyzerFinding) IsRedundantCallOrQuery() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isRedundantCallOrQuery"))
	return rv
}
func (d DYMTLAnalyzerFinding) IsInefficientStateUpdate() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isInefficientStateUpdate"))
	return rv
}
func (d DYMTLAnalyzerFinding) IsBufferDataCompletelyUpdated() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isBufferDataCompletelyUpdated"))
	return rv
}
func (d DYMTLAnalyzerFinding) IsTextureImageCompletelyUpdated() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isTextureImageCompletelyUpdated"))
	return rv
}
func (d DYMTLAnalyzerFinding) InitWithPlatformUnsorted(platform int, unsorted bool) DYMTLAnalyzerFinding {
	rv := objc.SendIfResponds[DYMTLAnalyzerFinding](d.ID, objc.Sel("initWithPlatform:unsorted:"), platform, unsorted)
	return rv
}
func (d DYMTLAnalyzerFinding) InitWithPlatform(platform int) DYMTLAnalyzerFinding {
	rv := objc.SendIfResponds[DYMTLAnalyzerFinding](d.ID, objc.Sel("initWithPlatform:"), platform)
	return rv
}
